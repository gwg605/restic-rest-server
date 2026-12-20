package restserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoPoliciesResolve(t *testing.T) {
	tests := []struct {
		name       string
		policies   RepoPolicies
		repoPath   string
		fallback   bool
		wantAppend bool
	}{
		{
			name:       "no policies uses fallback true",
			policies:   nil,
			repoPath:   "user/repo",
			fallback:   true,
			wantAppend: true,
		},
		{
			name:       "no policies uses fallback false",
			policies:   RepoPolicies{},
			repoPath:   "user/repo",
			fallback:   false,
			wantAppend: false,
		},
		{
			name: "exact match wins",
			policies: RepoPolicies{
				"user/repo": {AppendOnly: false},
				"user/*":    {AppendOnly: true},
				"*/*":       {AppendOnly: true},
			},
			repoPath:   "user/repo",
			fallback:   true,
			wantAppend: false,
		},
		{
			name: "exact owner match",
			policies: RepoPolicies{
				"user": {AppendOnly: true},
				"*":    {AppendOnly: false},
			},
			repoPath:   "user",
			fallback:   false,
			wantAppend: true,
		},
		{
			name: "owner glob does not match nested repo",
			policies: RepoPolicies{
				"user/*": {AppendOnly: false},
			},
			repoPath:   "user",
			fallback:   true,
			wantAppend: true,
		},
		{
			name: "glob matches owner repo",
			policies: RepoPolicies{
				"user/*": {AppendOnly: false},
			},
			repoPath:   "user/repo",
			fallback:   true,
			wantAppend: false,
		},
		{
			name: "glob matching true wins over false",
			policies: RepoPolicies{
				"user/*":   {AppendOnly: false},
				"*/backup": {AppendOnly: true},
			},
			repoPath:   "user/backup",
			fallback:   false,
			wantAppend: true,
		},
		{
			name: "exact false wins over matching glob true",
			policies: RepoPolicies{
				"user/backup": {AppendOnly: false},
				"*/backup":    {AppendOnly: true},
			},
			repoPath:   "user/backup",
			fallback:   true,
			wantAppend: false,
		},
		{
			name: "glob backup matches any owner",
			policies: RepoPolicies{
				"*/backup": {AppendOnly: true},
			},
			repoPath:   "other/backup",
			fallback:   false,
			wantAppend: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.policies.Resolve(test.repoPath, test.fallback)
			if got != test.wantAppend {
				t.Errorf("Resolve(%q, %v) = %v, want %v", test.repoPath, test.fallback, got, test.wantAppend)
			}
		})
	}
}

func TestRepoPoliciesValidate(t *testing.T) {
	valid := RepoPolicies{
		"user/*":    {AppendOnly: false},
		"*/backup":  {AppendOnly: true},
		"user/repo": {AppendOnly: false},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() on valid policies: %v", err)
	}

	invalid := RepoPolicies{
		"user/[": {AppendOnly: true},
	}
	err := invalid.Validate()
	if err == nil {
		t.Fatal("Validate() on invalid pattern succeeded, want error")
	}
	if !strings.Contains(err.Error(), "invalid repo policy pattern") {
		t.Errorf("Validate() error = %q, want invalid pattern error", err)
	}
}

func TestServerRepoPoliciesDelete(t *testing.T) {
	base := t.TempDir()
	policies := RepoPolicies{
		"user/*":      {AppendOnly: false},
		"*/backup":    {AppendOnly: true},
		"user/backup": {AppendOnly: false},
	}
	srv := &Server{
		Path:         base,
		NoAuth:       true,
		AppendOnly:   true,
		RepoPolicies: policies,
	}

	repos := []string{"user/repo", "user/backup", "other/backup", "other/repo"}
	for _, repo := range repos {
		dir := filepath.Join(base, filepath.FromSlash(repo))
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "config"), []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "glob false allows delete",
			path:       "/user/repo/config",
			wantStatus: http.StatusOK,
		},
		{
			name:       "exact false overrides glob true",
			path:       "/user/backup/config",
			wantStatus: http.StatusOK,
		},
		{
			name:       "glob true protects repo",
			path:       "/other/backup/config",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "fallback global append-only protects repo",
			path:       "/other/repo/config",
			wantStatus: http.StatusForbidden,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, test.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != test.wantStatus {
				t.Errorf("DELETE %s returned %d, want %d", test.path, rec.Code, test.wantStatus)
			}
		})
	}

	lockPath := "/other/backup/locks/" + strings.Repeat("a", 64)
	req := httptest.NewRequest(http.MethodDelete, lockPath, nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("DELETE lock returned %d, want %d", rec.Code, http.StatusOK)
	}
}
