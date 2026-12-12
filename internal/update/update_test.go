package update

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, code int, body string) string {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("no token must be sent")
		}
		w.WriteHeader(code)
		io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func TestLatest(t *testing.T) {
	r, err := Latest(context.Background(), serve(t, 200, `{"tag_name":"v1.2.3","html_url":"https://github.com/o/r/releases/tag/v1.2.3"}`))
	if err != nil || r.Version != "1.2.3" || r.URL != "https://github.com/o/r/releases/tag/v1.2.3" {
		t.Fatal(r, err)
	}
	for _, c := range []struct {
		code int
		body string
	}{
		{404, `{"message":"Not Found"}`}, // no release yet
		{200, `{"tag_name":"v1.2.3","html_url":"http://evil.example/x"}`},
		{200, `<html>`},
	} {
		if _, err := Latest(context.Background(), serve(t, c.code, c.body)); err == nil {
			t.Errorf("%d %s: no error", c.code, c.body)
		}
	}
}
