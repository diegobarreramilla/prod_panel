// Package update asks GitHub for ProdPanel's latest release, to tell the user
// when there is a newer one. It never downloads or installs anything: each
// system's installer or package manager does that.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Endpoint is the latest release of ProdPanel's repository. It is public: the
// request carries no token.
const Endpoint = "https://api.github.com/repos/diegobarreramilla/prod_panel/releases/latest"

// Every is how often to ask.
const Every = 24 * time.Hour

// Release is a published version and the page to download it from.
type Release struct {
	Version string `json:"version"` // 1.2.3
	URL     string `json:"url"`
}

var client = &http.Client{Timeout: 20 * time.Second}

// Latest gives the newest release. Drafts and pre-releases are not "latest"
// for GitHub, so they never show.
func Latest(ctx context.Context, endpoint string) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "prodpanel")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: %s", resp.Status)
	}
	var r struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return nil, fmt.Errorf("update: %w", err)
	}
	// The panel opens only https:// links; this one must also be GitHub's.
	if !strings.HasPrefix(r.HTMLURL, "https://github.com/") {
		return nil, fmt.Errorf("update: unexpected page %q", r.HTMLURL)
	}
	return &Release{Version: strings.TrimPrefix(r.TagName, "v"), URL: r.HTMLURL}, nil
}
