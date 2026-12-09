package gitlocal

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	originRE = regexp.MustCompile(`^\s*\[remote "origin"\]`)
	urlRE    = regexp.MustCompile(`^\s*url\s*=\s*(\S+)`)
	githubRE = regexp.MustCompile(`^(?:https://(?:[^@/]+@)?|ssh://git@|git@|git://)github\.com[:/]([\w.-]+)/([\w.-]+?)(?:\.git)?/?$`)
)

// GitHubURL returns the web address of the repository's origin, or "" if it is
// not on github.com. Credentials in the remote are never part of the result.
func GitHubURL(repo string) string {
	b, err := os.ReadFile(filepath.Join(repo, ".git", "config"))
	if err != nil {
		return ""
	}
	inOrigin := false
	for l := range strings.Lines(string(b)) {
		if strings.HasPrefix(strings.TrimSpace(l), "[") {
			inOrigin = originRE.MatchString(l)
		} else if m := urlRE.FindStringSubmatch(l); inOrigin && m != nil {
			if g := githubRE.FindStringSubmatch(m[1]); g != nil {
				return "https://github.com/" + g[1] + "/" + g[2]
			}
			return ""
		}
	}
	return ""
}
