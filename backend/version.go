package main

import (
	"cmp"
	_ "embed"
	"runtime/debug"
	"strings"
)

// VERSION is the single place the semantic version is defined (VER-1).
//
//go:embed VERSION
var semver string

// commit is set by the nix build, which has no .git for Go to stamp from.
var commit string

// version is shown in the dashboard footer (VER-3).
var version = strings.TrimSpace(semver) + "-" + cmp.Or(commit, vcsCommit())

// vcsCommit reads the commit Go stamps into builds made inside a git checkout.
func vcsCommit() string {
	rev, dirty := "unknown", ""
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return rev
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value[:min(7, len(s.Value))]
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "-dirty"
			}
		}
	}
	return rev + dirty
}
