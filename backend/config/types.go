package config

import "time"

// Config mirrors config.toml.
type Config struct {
	Username               string   `toml:"username"`
	PollingIntervalSeconds int      `toml:"polling_interval_seconds"`
	Port                   int      `toml:"port"`
	Repos                  []string `toml:"repos"`
	Lists                  []List   `toml:"lists"`
}

type List struct {
	Name   string  `toml:"name"`
	Groups []Group `toml:"groups"`
}

// Group is a condition group: conditions joined by AND. A list's groups are joined by OR (COND-1).
type Group struct {
	Conditions []Condition `toml:"conditions"`
}

// Condition is one fact with its parameter, optionally negated (COND-2).
// User is "me", "anybody" or a username; Count is for approvals_at_least.
type Condition struct {
	Fact    string `toml:"fact"`
	Negated bool   `toml:"negated,omitempty"`
	User    string `toml:"user,omitempty"`
	Count   int    `toml:"count,omitempty"`
}

func (c Config) PollingInterval() time.Duration {
	return time.Duration(c.PollingIntervalSeconds) * time.Second
}
