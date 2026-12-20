package restserver

import (
	"fmt"
	"path"
)

// RepoPolicy holds per-repository overrides.
type RepoPolicy struct {
	AppendOnly bool
}

// RepoPolicies maps repository path patterns to their policy.
type RepoPolicies map[string]RepoPolicy

// Validate checks that all policy patterns use valid path.Match syntax.
func (p RepoPolicies) Validate() error {
	for pattern := range p {
		if _, err := path.Match(pattern, ""); err != nil {
			return fmt.Errorf("invalid repo policy pattern %q: %w", pattern, err)
		}
	}
	return nil
}

// Resolve returns the effective append-only value for repoPath.
// An exact match wins over glob patterns. If multiple glob patterns match,
// true wins over false. Without a match, fallback is returned.
func (p RepoPolicies) Resolve(repoPath string, fallback bool) bool {
	if rule, ok := p[repoPath]; ok {
		return rule.AppendOnly
	}

	matchedFalse := false
	for pattern, rule := range p {
		matched, err := path.Match(pattern, repoPath)
		if err != nil || !matched {
			continue
		}
		if rule.AppendOnly {
			return true
		}
		matchedFalse = true
	}
	if matchedFalse {
		return false
	}

	return fallback
}
