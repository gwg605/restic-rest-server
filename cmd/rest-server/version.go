package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

const shortCommitLength = 12

// commit is set at build time via ldflags (see .goreleaser.yml). When empty,
// the VCS revision embedded by the Go toolchain is used instead.
var commit = ""

type parsedVersion struct {
	Full     string
	Upstream string
	Fork     string
}

func parseVersion(raw string) parsedVersion {
	v := strings.TrimSpace(raw)
	base, fork, hasFork := strings.Cut(v, "+")
	parsed := parsedVersion{
		Full:     v,
		Upstream: base,
	}
	if hasFork {
		parsed.Fork = fork
	}
	return parsed
}

func shortCommit(raw string) string {
	c := strings.TrimSpace(raw)
	if len(c) > shortCommitLength {
		return c[:shortCommitLength]
	}
	return c
}

func vcsInfo() (revision string, modified bool) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", false
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}
	return revision, modified
}

func resolveCommit() (revision string, modified bool) {
	revision, modified = vcsInfo()
	if c := strings.TrimSpace(commit); c != "" {
		revision = c
	}
	return shortCommit(revision), modified
}

func formatVersionSummary(fullVersion, revision string, modified bool) string {
	parsed := parseVersion(fullVersion)
	commitLabel := "unknown"
	if c := shortCommit(revision); c != "" {
		commitLabel = c
		if modified {
			commitLabel += "-dirty"
		}
	} else if modified {
		commitLabel = "unknown-dirty"
	}
	return fmt.Sprintf("rest-server %s (upstream %s, commit %s)", parsed.Full, parsed.Upstream, commitLabel)
}

func formatVersionInfo(fullVersion, revision string, modified bool) string {
	summary := formatVersionSummary(fullVersion, revision, modified)
	return fmt.Sprintf("%s compiled with %s on %s/%s", summary, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func versionInfo() string {
	revision, modified := resolveCommit()
	return formatVersionInfo(version, revision, modified)
}
