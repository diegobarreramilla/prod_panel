// Package github fetches the user's activity with a single GraphQL query.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

const Endpoint = "https://api.github.com/graphql"

// Error carries a code the UI can translate.
type Error struct {
	Code   string // unauthorized, offline, http, response, keyring
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return "github " + e.Code
	}
	return "github " + e.Code + ": " + e.Detail
}

var ErrUnauthorized = &Error{Code: "unauthorized"}

// Window is the period covered by "recent" figures.
const Window = 30 * 24 * time.Hour

type Day struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// Repo is a repository the user worked on lately, theirs or anyone's: with
// commits (GitHub only counts those on the default branch), pull requests
// opened or reviews given.
type Repo struct {
	Name    string    `json:"name"`
	URL     string    `json:"url"`
	Commits int       `json:"commits"`
	Pulls   int       `json:"pulls"`
	Reviews int       `json:"reviews"`
	Last    time.Time `json:"last"`
}

// Pull is an open pull request.
type Pull struct {
	Title   string    `json:"title"`
	URL     string    `json:"url"`
	Repo    string    `json:"repo"`
	Number  int       `json:"number"`
	Author  string    `json:"author"`
	Created time.Time `json:"created"`
	Draft   bool      `json:"draft"`
	CI      string    `json:"ci"` // success, failure, pending, or "" without checks
}

type Data struct {
	Login     string    `json:"login"`
	SyncedAt  time.Time `json:"synced_at"`
	Merged    int       `json:"merged"`
	Open      int       `json:"open"`
	Review    int       `json:"review"`
	Commits   int       `json:"commits"`
	YearTotal int       `json:"year_total"`
	Days      []Day     `json:"days"`
	Repos     []Repo    `json:"repos"`
	// The token's OAuth scopes; null when GitHub does not say, as with
	// fine-grained tokens.
	Scopes  []string `json:"scopes"`
	Pulls   []Pull   `json:"pulls"`   // the user's, newest activity first
	Reviews []Pull   `json:"reviews"` // waiting for the user, oldest first
	// By login. Avatars holds images as data URIs.
	AvatarURLs map[string]string `json:"avatar_urls"`
	Avatars    map[string]string `json:"avatars"`
}

const query = `query($from: DateTime!, $merged: String!) {
  viewer {
    login
    avatarUrl(size: 48)
    year: contributionsCollection {
      contributionCalendar { totalContributions weeks { contributionDays { date contributionCount } } }
    }
    recent: contributionsCollection(from: $from) {
      totalCommitContributions
      commitContributionsByRepository(maxRepositories: 25) {
        repository { nameWithOwner url }
        contributions(first: 1) { totalCount nodes { occurredAt } }
      }
      pullRequestContributionsByRepository(maxRepositories: 25) {
        repository { nameWithOwner url }
        contributions(first: 1) { totalCount nodes { occurredAt } }
      }
      pullRequestReviewContributionsByRepository(maxRepositories: 25) {
        repository { nameWithOwner url }
        contributions(first: 1) { totalCount nodes { occurredAt } }
      }
    }
  }
  merged: search(type: ISSUE, query: $merged) { issueCount }
  open: search(type: ISSUE, query: "is:pr is:open archived:false author:@me sort:updated-desc", first: 10) { issueCount nodes { ...pull } }
  review: search(type: ISSUE, query: "is:pr is:open archived:false review-requested:@me sort:created-asc", first: 10) { issueCount nodes { ...pull } }
}
fragment pull on PullRequest {
  title url number isDraft createdAt
  repository { nameWithOwner }
  author { login avatarUrl(size: 48) }
  statusCheckRollup { state }
}`

type pullNode struct {
	Title, URL        string
	Number            int
	IsDraft           bool
	CreatedAt         time.Time
	Repository        struct{ NameWithOwner string }
	Author            *struct{ Login, AvatarURL string } // null if the account was deleted
	StatusCheckRollup *struct{ State string }
}

type pullSearch struct {
	IssueCount int
	Nodes      []pullNode
}

// pulls also collects the authors' avatars.
func (s pullSearch) pulls(avatars map[string]string) []Pull {
	out := []Pull{}
	for _, n := range s.Nodes {
		if n.URL == "" { // a node this token may not read
			continue
		}
		p := Pull{Title: n.Title, URL: n.URL, Repo: n.Repository.NameWithOwner, Number: n.Number,
			Author: "ghost", Created: n.CreatedAt, Draft: n.IsDraft}
		if n.Author != nil {
			p.Author = n.Author.Login
			if n.Author.AvatarURL != "" {
				avatars[p.Author] = n.Author.AvatarURL
			}
		}
		if n.StatusCheckRollup != nil {
			switch n.StatusCheckRollup.State {
			case "SUCCESS":
				p.CI = "success"
			case "FAILURE", "ERROR":
				p.CI = "failure"
			default:
				p.CI = "pending"
			}
		}
		out = append(out, p)
	}
	return out
}

// byRepository is one kind of contribution, grouped by repository, the latest
// first.
type byRepository []struct {
	Repository    struct{ NameWithOwner, URL string }
	Contributions struct {
		TotalCount int
		Nodes      []struct{ OccurredAt time.Time }
	}
}

type response struct {
	Data struct {
		Viewer struct {
			Login, AvatarURL string
			Year             struct {
				ContributionCalendar struct {
					TotalContributions int
					Weeks              []struct {
						ContributionDays []struct {
							Date              string
							ContributionCount int
						}
					}
				}
			}
			Recent struct {
				TotalCommitContributions                   int
				CommitContributionsByRepository            byRepository
				PullRequestContributionsByRepository       byRepository
				PullRequestReviewContributionsByRepository byRepository
			}
		}
		Merged, Open, Review pullSearch
	}
	Errors []struct{ Message string }
}

var client = &http.Client{Timeout: 25 * time.Second}

func Fetch(ctx context.Context, endpoint, token string, now time.Time) (*Data, error) {
	since := now.Add(-Window).UTC()
	body, _ := json.Marshal(map[string]any{"query": query, "variables": map[string]string{
		"from":   since.Format(time.RFC3339),
		"merged": "is:pr is:merged author:@me merged:>=" + since.Format(time.DateOnly),
	}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "prodpanel")
	resp, err := client.Do(req)
	if err != nil {
		return nil, &Error{"offline", err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &Error{"http", resp.Status}
	}
	scopes := scopesOf(resp.Header)
	var r response
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&r); err != nil {
		return nil, &Error{"response", err.Error()}
	}
	v := r.Data.Viewer
	// Partial errors (e.g. one organisation requiring SSO) still carry data.
	if v.Login == "" {
		if len(r.Errors) > 0 {
			return nil, &Error{"response", r.Errors[0].Message}
		}
		return nil, &Error{"response", ""}
	}
	cal := v.Year.ContributionCalendar
	d := &Data{
		Login: v.Login, SyncedAt: now, YearTotal: cal.TotalContributions,
		Merged: r.Data.Merged.IssueCount, Open: r.Data.Open.IssueCount, Review: r.Data.Review.IssueCount,
		Commits: v.Recent.TotalCommitContributions, Days: []Day{}, Repos: []Repo{},
		AvatarURLs: map[string]string{v.Login: v.AvatarURL}, Scopes: scopes,
	}
	d.Pulls = r.Data.Open.pulls(d.AvatarURLs)
	d.Reviews = r.Data.Review.pulls(d.AvatarURLs)
	for _, w := range cal.Weeks {
		for _, day := range w.ContributionDays {
			d.Days = append(d.Days, Day{day.Date, day.ContributionCount})
		}
	}
	d.Repos = mergeRepos(v.Recent.CommitContributionsByRepository,
		v.Recent.PullRequestContributionsByRepository, v.Recent.PullRequestReviewContributionsByRepository)
	return d, nil
}

// scopesOf reads X-OAuth-Scopes: "repo, read:user". Missing, it gives nil.
func scopesOf(h http.Header) []string {
	v, ok := h["X-Oauth-Scopes"]
	if !ok || len(v) == 0 {
		return nil
	}
	out := []string{}
	for _, s := range strings.Split(v[0], ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// CanReadPrivate tells whether the token may read private repositories. When
// that is unknown it says yes, so as not to ask to connect again for nothing.
func (d *Data) CanReadPrivate() bool {
	return d == nil || d.Scopes == nil || slices.Contains(d.Scopes, "repo")
}

// mergeRepos joins the kinds of contribution into one list, the latest first.
func mergeRepos(commits, pulls, reviews byRepository) []Repo {
	byName := map[string]*Repo{}
	out := []Repo{}
	add := func(list byRepository, count func(*Repo) *int) {
		for _, c := range list {
			r := byName[c.Repository.NameWithOwner]
			if r == nil {
				r = &Repo{Name: c.Repository.NameWithOwner, URL: c.Repository.URL}
				byName[r.Name] = r
			}
			*count(r) += c.Contributions.TotalCount
			if n := c.Contributions.Nodes; len(n) > 0 && n[0].OccurredAt.After(r.Last) {
				r.Last = n[0].OccurredAt
			}
		}
	}
	add(commits, func(r *Repo) *int { return &r.Commits })
	add(pulls, func(r *Repo) *int { return &r.Pulls })
	add(reviews, func(r *Repo) *int { return &r.Reviews })
	for _, r := range byName {
		if r.Name != "" {
			out = append(out, *r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Last.Equal(out[j].Last) {
			return out[i].Last.After(out[j].Last)
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Streak counts consecutive days with contributions. A still-empty last day
// does not break it: the day is not over.
func Streak(days []Day) int {
	n := 0
	for i := len(days) - 1; i >= 0; i-- {
		if days[i].Count > 0 {
			n++
		} else if i != len(days)-1 {
			break
		}
	}
	return n
}
