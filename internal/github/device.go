package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ClientID is ProdPanel's OAuth app on GitHub. It is public: the device flow
// needs no secret.
const ClientID = "Ov23liKS3nXlny82Tzkb"

// Scopes: public activity only, or also private repositories. GitHub has no
// read-only scope for those: "repo" includes writing.
const (
	ScopePublic  = "read:user"
	ScopePrivate = "read:user repo"
)

// DeviceEndpoints are GitHub's; tests point them elsewhere.
type DeviceEndpoints struct{ Code, Token string }

// slowDown is how much longer to wait when GitHub asks for it.
var slowDown = 5 * time.Second

var GitHubDevice = DeviceEndpoints{
	Code:  "https://github.com/login/device/code",
	Token: "https://github.com/login/oauth/access_token",
}

// DeviceCode is what the person needs to authorize this device: open URL and
// type UserCode there before Expires.
type DeviceCode struct {
	UserCode string    `json:"user_code"`
	URL      string    `json:"url"`
	Expires  time.Time `json:"expires"`
	device   string
	interval time.Duration
}

// Login errors, as Error codes so that the interface can explain them.
var (
	ErrDenied  = &Error{Code: "login_denied"}
	ErrExpired = &Error{Code: "login_expired"}
)

func post(ctx context.Context, endpoint string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return &Error{Code: "offline", Detail: err.Error()}
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return &Error{Code: "http", Detail: res.Status}
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// StartLogin asks GitHub for a code to authorize this device with.
func StartLogin(ctx context.Context, ep DeviceEndpoints, scope string, now time.Time) (*DeviceCode, error) {
	var r struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
		Error           string `json:"error_description"`
	}
	if err := post(ctx, ep.Code, url.Values{"client_id": {ClientID}, "scope": {scope}}, &r); err != nil {
		return nil, err
	}
	if r.DeviceCode == "" || !strings.HasPrefix(r.VerificationURI, "https://") {
		return nil, &Error{Code: "response", Detail: r.Error}
	}
	return &DeviceCode{UserCode: r.UserCode, URL: r.VerificationURI, Expires: now.Add(time.Duration(r.ExpiresIn) * time.Second),
		device: r.DeviceCode, interval: time.Duration(max(r.Interval, 1)) * time.Second}, nil
}

// FinishLogin waits until the person authorizes the code, and returns the
// token. It ends with ErrDenied, ErrExpired or when ctx is cancelled.
func FinishLogin(ctx context.Context, ep DeviceEndpoints, dc *DeviceCode) (string, error) {
	interval := dc.interval
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(interval):
		}
		var r struct {
			Token    string `json:"access_token"`
			Error    string `json:"error"`
			Interval int    `json:"interval"`
		}
		err := post(ctx, ep.Token, url.Values{"client_id": {ClientID}, "device_code": {dc.device},
			"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}}, &r)
		var ge *Error
		switch {
		case errors.As(err, &ge) && ge.Code == "offline":
			continue // try again on the next turn
		case err != nil:
			return "", err
		case r.Token != "":
			return r.Token, nil
		case r.Error == "authorization_pending":
		case r.Error == "slow_down": // GitHub asks for a longer wait
			interval = max(time.Duration(r.Interval)*time.Second, interval+slowDown)
		case r.Error == "access_denied":
			return "", ErrDenied
		case r.Error == "expired_token":
			return "", ErrExpired
		default:
			return "", &Error{Code: "response", Detail: fmt.Sprint(r.Error)}
		}
	}
}
