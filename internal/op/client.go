package op

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Client wraps the `op` CLI for reading vault items.
type Client struct {
	vault string
	item  string
}

func NewClient(vault, item string) *Client {
	return &Client{vault: vault, item: item}
}

// GetItem fetches the configured item from the vault and returns the parsed result.
func (c *Client) GetItem() (*Item, error) {
	if err := c.checkOP(); err != nil {
		return nil, err
	}

	args := []string{"item", "get", c.item, "--vault", c.vault, "--format", "json"}
	out, err := exec.Command("op", args...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		msg := err.Error()
		if ok := isExitError(err, &exitErr); ok {
			msg = strings.TrimSpace(string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("op item get: %s", msg)
	}

	var item Item
	if err := json.Unmarshal(out, &item); err != nil {
		return nil, fmt.Errorf("parse op output: %w", err)
	}
	return &item, nil
}

// IsSignedIn returns true if `op whoami` succeeds.
func (c *Client) IsSignedIn() bool {
	err := exec.Command("op", "whoami").Run()
	return err == nil
}

// Version returns the installed op CLI version string.
func (c *Client) Version() (string, error) {
	out, err := exec.Command("op", "--version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *Client) checkOP() error {
	if _, err := exec.LookPath("op"); err != nil {
		return fmt.Errorf("1Password CLI (op) not found in PATH — install from https://developer.1password.com/docs/cli")
	}
	if !c.IsSignedIn() {
		return fmt.Errorf("not signed in to 1Password — run: op signin")
	}
	return nil
}

func isExitError(err error, target **exec.ExitError) bool {
	ee, ok := err.(*exec.ExitError)
	if ok {
		*target = ee
	}
	return ok
}
