package github

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
)

const (
	avatarBytes = 512 << 10
	avatarSide  = 512
)

// LoadAvatars fills d.Avatars, downloading only what prev does not have. A
// missing avatar is not an error: the UI falls back to an initial.
func LoadAvatars(ctx context.Context, d, prev *Data) {
	d.Avatars = map[string]string{}
	for login, u := range d.AvatarURLs {
		if prev != nil && prev.AvatarURLs[login] == u && prev.Avatars[login] != "" {
			d.Avatars[login] = prev.Avatars[login]
			continue
		}
		a, err := fetchAvatar(ctx, u)
		if err != nil {
			log.Printf("avatar: %v", err)
			continue
		}
		d.Avatars[login] = a
	}
}

func fetchAvatar(ctx context.Context, raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.HasSuffix(u.Hostname(), ".githubusercontent.com") {
		return "", fmt.Errorf("unexpected address %q", raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, avatarBytes))
	if err != nil {
		return "", err
	}
	return roundAvatar(b)
}

// roundAvatar returns a circular PNG as a data URI: the panel's software
// renderer cannot clip to a circle.
func roundAvatar(b []byte) (string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > avatarSide || cfg.Height > avatarSide {
		return "", fmt.Errorf("unexpected size %dx%d", cfg.Width, cfg.Height)
	}
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	r := src.Bounds()
	n := min(r.Dx(), r.Dy())
	x0, y0 := r.Min.X+(r.Dx()-n)/2, r.Min.Y+(r.Dy()-n)/2
	dst := image.NewNRGBA(image.Rect(0, 0, n, n))
	c := float64(n) / 2
	for y := range n {
		for x := range n {
			p := color.NRGBAModel.Convert(src.At(x0+x, y0+y)).(color.NRGBA)
			edge := c - math.Hypot(float64(x)+0.5-c, float64(y)+0.5-c) + 0.5
			p.A = uint8(float64(p.A) * min(max(edge, 0), 1))
			dst.SetNRGBA(x, y, p)
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}
