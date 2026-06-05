package op

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Client wraps the `op` CLI for reading vault items.
type Client struct {
	vault string
	item  string
}

func NewClient(vault, item string) *Client {
	return &Client{vault: vault, item: item}
}

func (c *Client) ListVaults() ([]Vault, error) {
	if err := c.checkOP(); err != nil {
		return nil, err
	}
	out, err := opCommand("vault", "list", "--format", "json").Output()
	if err != nil {
		return nil, fmt.Errorf("op vault list: %s", exitMessage(err))
	}
	var vaults []Vault
	if err := json.Unmarshal(out, &vaults); err != nil {
		return nil, fmt.Errorf("parse op vault list output: %w", err)
	}
	return vaults, nil
}

// ListSecureNotes returns the Secure Notes in the configured vault.
func (c *Client) ListSecureNotes() ([]ListedItem, error) {
	if err := c.checkOP(); err != nil {
		return nil, err
	}

	args := []string{"item", "list", "--categories", "Secure Note", "--vault", c.vault, "--format", "json"}
	out, err := opCommand(args...).Output()
	if err != nil {
		return nil, fmt.Errorf("op item list: %s", exitMessage(err))
	}

	var items []ListedItem
	if err := json.Unmarshal(out, &items); err != nil {
		return nil, fmt.Errorf("parse op list output: %w", err)
	}
	return items, nil
}

// GetItem fetches the configured item from the vault and returns the parsed result.
func (c *Client) GetItem() (*Item, error) {
	return c.GetItemByID(c.item)
}

// GetItemByID fetches one item from the configured vault and returns the parsed result.
func (c *Client) GetItemByID(id string) (*Item, error) {
	if err := c.checkOP(); err != nil {
		return nil, err
	}

	item, err := c.getItemByIDNoCheck(id)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (c *Client) getItemByIDNoCheck(id string) (*Item, error) {
	args := []string{"item", "get", id, "--vault", c.vault, "--format", "json"}
	out, err := opCommand(args...).Output()
	if err != nil {
		return nil, fmt.Errorf("op item get: %s", exitMessage(err))
	}
	var item Item
	if err := json.Unmarshal(out, &item); err != nil {
		return nil, fmt.Errorf("parse op output: %w", err)
	}
	return &item, nil
}

// GetSecureNotes fetches all Secure Notes from the configured vault.
func (c *Client) GetSecureNotes() ([]Item, error) {
	listed, err := c.ListSecureNotes()
	if err != nil {
		return nil, err
	}
	items := make([]Item, len(listed))
	errs := make(chan error, 1)
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup

	for i, li := range listed {
		i, li := i, li
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			item, err := c.getItemByIDNoCheck(li.ID)
			if err != nil {
				select {
				case errs <- err:
				default:
				}
				return
			}
			items[i] = *item
		}()
	}
	wg.Wait()

	select {
	case err := <-errs:
		return nil, err
	default:
	}
	return items, nil
}

func (c *Client) UpsertSecureNote(title, content string) error {
	if err := c.checkOP(); err != nil {
		return err
	}
	if c.secureNoteExists(title) {
		args := []string{"item", "edit", title, "--vault", c.vault, "notesPlain=" + content}
		if out, err := opCommand(args...).CombinedOutput(); err != nil {
			return fmt.Errorf("op item edit: %s", outputMessage(err, out))
		}
		return nil
	}
	args := []string{"item", "create", "--category", "Secure Note", "--title", title, "--vault", c.vault, "notesPlain=" + content}
	if out, err := opCommand(args...).CombinedOutput(); err != nil {
		return fmt.Errorf("op item create: %s", outputMessage(err, out))
	}
	return nil
}

func (c *Client) secureNoteExists(title string) bool {
	args := []string{"item", "get", title, "--vault", c.vault, "--format", "json"}
	return opCommand(args...).Run() == nil
}

// IsSignedIn returns true if `op whoami` succeeds.
func (c *Client) IsSignedIn() bool {
	err := opCommand("whoami").Run()
	return err == nil
}

func (c *Client) SignIn() error {
	if c.IsSignedIn() {
		return nil
	}
	if err := opCommand("signin").Run(); err != nil {
		return fmt.Errorf("op signin: %s", exitMessage(err))
	}
	return nil
}

// Version returns the installed op CLI version string.
func (c *Client) Version() (string, error) {
	out, err := opCommand("--version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *Client) checkOP() error {
	if _, err := opPath(); err != nil {
		return fmt.Errorf("1Password CLI (op) not found in PATH — install from https://developer.1password.com/docs/cli")
	}
	if !c.IsSignedIn() {
		return fmt.Errorf("not signed in to 1Password — run: op signin")
	}
	return nil
}

func opCommand(args ...string) *exec.Cmd {
	path, err := opPath()
	if err != nil {
		path = "op"
	}
	return exec.Command(path, args...)
}

func opPath() (string, error) {
	if path, err := exec.LookPath("op"); err == nil {
		return path, nil
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, ".local", "bin", "op"),
		"/opt/homebrew/bin/op",
		"/usr/local/bin/op",
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

func isExitError(err error, target **exec.ExitError) bool {
	ee, ok := err.(*exec.ExitError)
	if ok {
		*target = ee
	}
	return ok
}

func exitMessage(err error) string {
	var exitErr *exec.ExitError
	msg := err.Error()
	if ok := isExitError(err, &exitErr); ok {
		msg = strings.TrimSpace(string(exitErr.Stderr))
	}
	return msg
}

func outputMessage(err error, out []byte) string {
	msg := strings.TrimSpace(string(out))
	if msg != "" {
		return msg
	}
	return exitMessage(err)
}
