package main

import (
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		raw      string
		upstream string
		fork     string
	}{
		{"0.15.0+gwg605.0", "0.15.0", "gwg605.0"},
		{"0.15.0+gwg605.0-dev", "0.15.0", "gwg605.0-dev"},
		{"0.15.0", "0.15.0", ""},
		{" 0.15.0+gwg605.1 ", "0.15.0", "gwg605.1"},
	}

	for _, test := range tests {
		got := parseVersion(test.raw)
		if got.Upstream != test.upstream {
			t.Errorf("parseVersion(%q).Upstream = %q, want %q", test.raw, got.Upstream, test.upstream)
		}
		if got.Fork != test.fork {
			t.Errorf("parseVersion(%q).Fork = %q, want %q", test.raw, got.Fork, test.fork)
		}
	}
}

func TestShortCommit(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"650b5a0", "650b5a0"},
		{" 650b5a0 ", "650b5a0"},
		{"650b5a0130e2f87cfa908325ffdc4c97735f8ffb", "650b5a0130e2"},
	}

	for _, test := range tests {
		if got := shortCommit(test.raw); got != test.want {
			t.Errorf("shortCommit(%q) = %q, want %q", test.raw, got, test.want)
		}
	}
}

func TestFormatVersionSummary(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		revision string
		modified bool
		want     string
	}{
		{
			name:     "release",
			version:  "0.15.0+gwg605.0",
			revision: "650b5a0130e2f87cfa908325ffdc4c97735f8ffb",
			want:     "rest-server 0.15.0+gwg605.0 (upstream 0.15.0, commit 650b5a0130e2)",
		},
		{
			name:     "dev",
			version:  "0.15.0+gwg605.0-dev",
			revision: "650b5a0",
			want:     "rest-server 0.15.0+gwg605.0-dev (upstream 0.15.0, commit 650b5a0)",
		},
		{
			name:     "dirty",
			version:  "0.15.0+gwg605.1",
			revision: "650b5a0",
			modified: true,
			want:     "rest-server 0.15.0+gwg605.1 (upstream 0.15.0, commit 650b5a0-dirty)",
		},
		{
			name:     "no fork suffix",
			version:  "0.15.0",
			revision: "",
			want:     "rest-server 0.15.0 (upstream 0.15.0, commit unknown)",
		},
		{
			name:     "unknown dirty",
			version:  "0.15.0+gwg605.0",
			revision: "",
			modified: true,
			want:     "rest-server 0.15.0+gwg605.0 (upstream 0.15.0, commit unknown-dirty)",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := formatVersionSummary(test.version, test.revision, test.modified)
			if got != test.want {
				t.Errorf("formatVersionSummary() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFormatVersionInfo(t *testing.T) {
	summary := "rest-server 0.15.0+gwg605.0 (upstream 0.15.0, commit 650b5a0)"
	got := formatVersionInfo("0.15.0+gwg605.0", "650b5a0", false)
	if !strings.HasPrefix(got, summary+" compiled with ") {
		t.Errorf("formatVersionInfo() = %q, want prefix %q", got, summary+" compiled with ")
	}
}
