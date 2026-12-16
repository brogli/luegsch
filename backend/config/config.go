package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Fact names (COND table).
const (
	Author              = "author"
	Reviewer            = "reviewer"
	ApprovedBy          = "approved_by"
	ApprovalsAtLeast    = "approvals_at_least"
	HasUnresolvedThread = "has_unresolved_thread"
	AwaitingReplyFrom   = "awaiting_reply_from"
	Draft               = "draft"
	RequestedChangesBy  = "requested_changes_by"
	Mergeable           = "mergeable"
	Mentioned           = "mentioned"
)

// ParseRepoURL splits a repo URL like https://gitlab.com/group/sub/project into host and path (MR-17).
func ParseRepoURL(raw string) (host, path string, err error) {
	u, perr := url.Parse(raw)
	if perr != nil {
		return "", "", fmt.Errorf("repo %q must be a GitLab URL like https://gitlab.com/group/project", raw)
	}
	path = strings.Trim(u.Path, "/")
	switch {
	case (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		return "", "", fmt.Errorf("repo %q must be a GitLab URL like https://gitlab.com/group/project", raw)
	case !strings.Contains(path, "/") || strings.Contains(path, "/-/") || strings.HasSuffix(path, "/-"):
		return "", "", fmt.Errorf("repo %q must point to a repo (group/project), not to a page inside it", raw)
	}
	return u.Host, path, nil
}

// RepoPaths returns the manually added repos as group/project.
// Call after Validate.
func (c Config) RepoPaths() []string {
	paths := make([]string, len(c.Repos))
	for i, r := range c.Repos {
		_, paths[i], _ = ParseRepoURL(r)
	}
	return paths
}

// Default returns the configuration used when config.toml is missing (CFG-3, MR-12).
func Default() Config {
	return Config{
		PollingIntervalSeconds: 60,
		Port:                   8484,
		Repos:                  []string{},
		Lists: []List{
			{Name: "To review", Groups: []Group{{Conditions: []Condition{
				{Fact: Reviewer, User: "me"},
				{Fact: ApprovedBy, User: "me", Negated: true},
				{Fact: RequestedChangesBy, User: "me", Negated: true},
				{Fact: Draft, Negated: true},
			}}}},
			{Name: "Awaiting my reply", Groups: []Group{
				{Conditions: []Condition{{Fact: AwaitingReplyFrom, User: "me"}}},
				{Conditions: []Condition{{Fact: Mentioned, User: "me"}}},
			}},
			{Name: "My MRs with open threads", Groups: []Group{{Conditions: []Condition{
				{Fact: Author, User: "me"},
				{Fact: HasUnresolvedThread},
				{Fact: Draft, Negated: true},
			}}}},
			{Name: "Ready to merge", Groups: []Group{{Conditions: []Condition{
				{Fact: Author, User: "me"},
				{Fact: Mergeable},
				{Fact: HasUnresolvedThread, Negated: true},
			}}}},
			{Name: "My drafts", Groups: []Group{{Conditions: []Condition{
				{Fact: Author, User: "me"},
				{Fact: Draft},
			}}}},
		},
	}
}

// Load reads path, creating it with defaults if missing (CFG-3).
// A parse or validation error leaves the file untouched (CFG-7).
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		c := Default()
		return c, Save(path, c)
	}
	if err != nil {
		return Config{}, err
	}
	c := Default() // keys absent from the file keep their defaults
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&c); err != nil {
		var de *toml.DecodeError
		if errors.As(err, &de) {
			err = errors.New(de.String())
		}
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Validate returns all problems found, joined.
func (c Config) Validate() error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if c.PollingIntervalSeconds < 1 {
		add("polling_interval_seconds must be at least 1, got %d", c.PollingIntervalSeconds)
	}
	if c.Port < 1 || c.Port > 65535 {
		add("port must be 1..65535, got %d", c.Port)
	}
	seen := map[string]bool{}
	for _, r := range c.Repos {
		_, path, err := ParseRepoURL(r)
		if err != nil {
			errs = append(errs, err)
		}
		if seen[path] {
			add("repo %q is listed twice", r)
		}
		seen[path] = true
	}
	for _, l := range c.Lists {
		if l.Name == "" {
			add("a list has an empty name")
		}
		if len(l.Groups) == 0 {
			add("list %q has no condition group", l.Name)
		}
		for _, g := range l.Groups {
			for _, cond := range g.Conditions {
				if err := cond.validate(); err != nil {
					add("list %q: %w", l.Name, err)
				}
			}
		}
	}
	return errors.Join(errs...)
}

func (c Condition) validate() error {
	switch c.Fact {
	case Author, Reviewer, ApprovedBy, AwaitingReplyFrom, RequestedChangesBy, Mentioned:
		if c.User == "" || c.Count != 0 {
			return fmt.Errorf("%s needs a user and no count", c.Fact)
		}
	case ApprovalsAtLeast:
		if c.User != "" || c.Count < 0 {
			return fmt.Errorf("%s needs a count >= 0 and no user", c.Fact)
		}
	case HasUnresolvedThread, Draft, Mergeable:
		if c.User != "" || c.Count != 0 {
			return fmt.Errorf("%s takes no parameter", c.Fact)
		}
	default:
		return fmt.Errorf("unknown fact %q", c.Fact)
	}
	return nil
}

// Save rewrites the whole file atomically (CFG-4).
func Save(path string, c Config) error {
	data, err := toml.Marshal(c)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.toml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
