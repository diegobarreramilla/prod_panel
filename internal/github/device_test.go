package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDeviceLogin(t *testing.T) {
	var polls atomic.Int32
	slowDown = time.Millisecond
	answers := []string{`{"error":"authorization_pending"}`, `{"error":"slow_down"}`, `{"access_token":"gho_abc","token_type":"bearer"}`}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Header.Get("Accept") != "application/json" || r.Form.Get("client_id") != ClientID {
			t.Errorf("bad request %v %v", r.Header, r.Form)
		}
		switch r.URL.Path {
		case "/code":
			if r.Form.Get("scope") != ScopePrivate {
				t.Errorf("scope %q", r.Form.Get("scope"))
			}
			w.Write([]byte(`{"device_code":"dev","user_code":"WDJB-MJHT","verification_uri":"https://github.com/login/device","expires_in":900,"interval":0}`))
		case "/token":
			if r.Form.Get("device_code") != "dev" || r.Form.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" {
				t.Errorf("bad poll %v", r.Form)
			}
			w.Write([]byte(answers[min(int(polls.Add(1))-1, len(answers)-1)]))
		}
	}))
	defer srv.Close()
	ep := DeviceEndpoints{Code: srv.URL + "/code", Token: srv.URL + "/token"}

	now := time.Now()
	dc, err := StartLogin(context.Background(), ep, ScopePrivate, now)
	if err != nil || dc.UserCode != "WDJB-MJHT" || dc.URL != "https://github.com/login/device" || !dc.Expires.Equal(now.Add(15*time.Minute)) {
		t.Fatal(dc, err)
	}
	dc.interval = time.Millisecond
	tok, err := FinishLogin(context.Background(), ep, dc)
	if err != nil || tok != "gho_abc" || polls.Load() != 3 {
		t.Fatal(tok, err, polls.Load())
	}

	answers = []string{`{"error":"access_denied"}`}
	polls.Store(0)
	if _, err := FinishLogin(context.Background(), ep, dc); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	answers = []string{`{"error":"authorization_pending"}`}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := FinishLogin(ctx, ep, dc); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
