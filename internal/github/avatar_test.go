package github

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"testing"
)

func TestRoundAvatar(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	var b bytes.Buffer
	png.Encode(&b, img)
	uri, err := roundAvatar(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(uri, "data:image/png;base64,"))
	out, err := png.Decode(bytes.NewReader(raw))
	if err != nil || out.Bounds().Dx() != 30 || out.Bounds().Dy() != 30 {
		t.Fatal(out, err)
	}
	if _, _, _, a := out.At(0, 0).RGBA(); a != 0 {
		t.Error("the corner must be transparent")
	}
	if _, _, _, a := out.At(15, 15).RGBA(); a != 0xffff {
		t.Error("the center must be opaque")
	}
	if _, err := roundAvatar([]byte("nope")); err == nil {
		t.Error("accepted garbage")
	}
}

func TestAvatarsOnlyFromGitHub(t *testing.T) {
	for _, u := range []string{"http://avatars.githubusercontent.com/u/1", "https://example.com/a.png",
		"https://githubusercontent.com.evil.test/a", "file:///etc/passwd", ":"} {
		if _, err := fetchAvatar(context.Background(), u); err == nil || !strings.Contains(err.Error(), "unexpected address") {
			t.Errorf("%s: %v", u, err)
		}
	}
}

func TestLoadAvatarsReusesPrevious(t *testing.T) {
	prev := &Data{AvatarURLs: map[string]string{"ana": "bad:1"}, Avatars: map[string]string{"ana": "x"}}
	d := &Data{AvatarURLs: map[string]string{"ana": "bad:1", "leo": "bad:2"}}
	LoadAvatars(context.Background(), d, prev)
	if len(d.Avatars) != 1 || d.Avatars["ana"] != "x" {
		t.Fatal(d.Avatars)
	}
}
