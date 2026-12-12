package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func serve(t *testing.T, code int, body string) string {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Error("missing token")
		}
		if code == 200 {
			w.Header().Set("X-OAuth-Scopes", "read:user, repo")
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
	  {"repository":{"nameWithOwner":"a/new","url":"u"},"contributions":{"totalCount":1,"nodes":[{"occurredAt":"2026-01-05T00:00:00Z"}]}}],
	  "pullRequestContributionsByRepository":[
	  {"repository":{"nameWithOwner":"leo/theirs","url":"t"},"contributions":{"totalCount":2,"nodes":[{"occurredAt":"2026-01-07T00:00:00Z"}]}},
	  {"repository":{"nameWithOwner":"a/old","url":"u"},"contributions":{"totalCount":1,"nodes":[{"occurredAt":"2026-01-02T00:00:00Z"}]}}],
	  "pullRequestReviewContributionsByRepository":[
	  {"repository":{"nameWithOwner":"org/team","url":"o"},"contributions":{"totalCount":3,"nodes":[{"occurredAt":"2026-01-06T00:00:00Z"}]}}]}},
	 "merged":{"issueCount":4},"open":{"issueCount":2,"nodes":[
	   {"title":"T","url":"u","number":7,"isDraft":true,"repository":{"nameWithOwner":"a/b"},"author":{"login":"ana"},"statusCheckRollup":{"state":"ERROR"}},
	   {"title":"P","url":"u","statusCheckRollup":{"state":"EXPECTED"}}, null, {}]},
	 "review":{"issueCount":1,"nodes":[{"title":"R","url":"u","author":{"login":"leo","avatarUrl":"x"}}]}},
	 "errors":[{"message":"SSO"}]}`)
	d, err := Fetch(context.Background(), u, "tok", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if d.Login != "ana" || d.AvatarURLs["ana"] == "" || d.Merged != 4 || d.Open != 2 || d.Review != 1 || d.YearTotal != 7 ||
		len(d.Days) != 1 {
		t.Fatalf("%+v", d)
	}
	if !slices.Equal(d.Scopes, []string{"read:user", "repo"}) || !d.CanReadPrivate() {
		t.Fatal("scopes:", d.Scopes)
	}
	// Someone else's repositories count too, through pull requests and reviews.
	var names []string
	for _, r := range d.Repos {
		names = append(names, r.Name)
	}
	if !slices.Equal(names, []string{"leo/theirs", "org/team", "a/new", "a/old"}) {
		t.Fatal("the latest first:", names)
	}
	if old := d.Repos[3]; old.Commits != 9 || old.Pulls != 1 || old.Reviews != 0 || !old.Last.Equal(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("one repository, every kind: %+v", old)
	}
	if r := d.Repos[0]; r.Pulls != 2 || r.Commits != 0 || r.URL != "t" {
		t.Fatalf("%+v", r)
	}
	if len(d.Pulls) != 2 || d.Pulls[0].CI != "failure" || !d.Pulls[0].Draft || d.Pulls[0].Repo != "a/b" ||
		d.Pulls[1].CI != "pending" || d.Pulls[1].Author != "ghost" ||
		len(d.Reviews) != 1 || d.Reviews[0].CI != "" || d.AvatarURLs["leo"] != "x" {
		t.Fatalf("%+v %+v", d.Pulls, d.Reviews)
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

func TestCanReadPrivate(t *testing.T) {
	for _, c := range []struct {
		header []string // nil: no header
		want   bool
	}{{nil, true}, {[]string{""}, false}, {[]string{"read:user"}, false}, {[]string{"read:user, repo"}, true}} {
		h := http.Header{}
		if c.header != nil {
			h["X-Oauth-Scopes"] = c.header
		}
		d := &Data{Scopes: scopesOf(h)}
		if d.CanReadPrivate() != c.want {
			t.Errorf("%q: %v", c.header, !c.want)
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
