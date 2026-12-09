package github

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
)

const service, account = "prodpanel", "github"

// Token looks in the environment, the system keyring and the gh CLI, in that
// order. An empty string means GitHub is not connected.
func Token() (string, error) {
	if t := os.Getenv("PRODPANEL_GITHUB_TOKEN"); t != "" {
		return t, nil
	}
	t, kerr := keyring.Get(service, account)
	if kerr == nil && t != "" {
		return t, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "gh", "auth", "token").Output(); err == nil {
		if t := strings.TrimSpace(string(out)); t != "" {
			return t, nil
		}
	}
	if errors.Is(kerr, keyring.ErrNotFound) {
		kerr = nil
	}
	return "", kerr
}

func SaveToken(t string) error { return keyring.Set(service, account, t) }

func DeleteToken() error {
	if err := keyring.Delete(service, account); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
