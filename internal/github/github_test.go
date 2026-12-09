package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serve(t *testing.T, code int, body string) string {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Error("missing token")
		}
		w.WriteHeader(code)
		io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func TestFetch(t *testing.T) {
	u := serve(t, 200, `{"data":{"viewer":{"login":"ana","avatarUrl":"https://avatars.githubusercontent.com/u/1",
	 "year":{"contributionCalendar":{"totalContributions":7,"weeks":[{"contributionDays":[{"date":"2026-01-01","contributionCount":3}]}]}},
	 "recent":{"totalCommitContributions":5,"commitContributionsByRepository":[
	  {"repository":{"nameWithOwner":"a/old","url":"u"},"contributions":{"totalCount":9,"nodes":[{"occurredAt":"2026-01-01T00:00:00Z"}]}},
	  {"repository":{"nameWithOwner":"a/new","url":"u"},"contributions":{"totalCount":1,"nodes":[{"occurredAt":"2026-01-05T00:00:00Z"}]}}]}},
	 "merged":{"issueCount":4},"open":{"issueCount":2},"review":{"issueCount":1}},
	 "errors":[{"message":"SSO"}]}`)
	d, err := Fetch(context.Background(), u, "tok", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if d.Login != "ana" || d.AvatarURLs["ana"] == "" || d.Merged != 4 || d.Open != 2 || d.Review != 1 || d.YearTotal != 7 ||
		len(d.Days) != 1 || len(d.Repos) != 2 || d.Repos[0].Name != "a/new" {
		t.Fatalf("%+v", d)
	}
}

func TestFetchErrors(t *testing.T) {
	if _, err := Fetch(context.Background(), serve(t, 401, ``), "tok", time.Now()); !errors.Is(err, ErrUnauthorized) {
		t.Fatal(err)
	}
	for _, b := range []string{`{"errors":[{"message":"boom"}]}`, `{}`, `<html>`} {
		if _, err := Fetch(context.Background(), serve(t, 200, b), "tok", time.Now()); err == nil {
			t.Fatal(b)
		}
	}
}

func TestStreak(t *testing.T) {
	for _, c := range []struct {
		counts []int
		want   int
	}{{nil, 0}, {[]int{0, 1, 2}, 2}, {[]int{1, 1, 0}, 2}, {[]int{1, 0, 0}, 0}, {[]int{1, 0, 1, 0}, 1}} {
		var d []Day
		for _, n := range c.counts {
			d = append(d, Day{Count: n})
		}
		if got := Streak(d); got != c.want {
			t.Errorf("%v: got %d want %d", c.counts, got, c.want)
		}
	}
}
