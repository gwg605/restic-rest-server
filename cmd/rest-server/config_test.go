package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	restserver "github.com/restic/rest-server"
)

func writeConfigFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigAllFields(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
	}{
		{
			name: "json",
			file: "server.json",
			content: `{
		"cpu-profile": "cpu.prof",
		"debug": true,
		"listen": "127.0.0.1:1234",
		"log": "access.log",
		"max-size": 12345,
		"path": "/data",
		"tls": true,
		"tls-cert": "cert.pem",
		"tls-key": "key.pem",
		"tls-min-ver": "1.3",
		"no-auth": true,
		"htpasswd-file": ".htpasswd",
		"proxy-auth-username": "X-User",
		"no-verify-upload": true,
		"append-only": true,
		"private-repos": true,
		"prometheus": true,
		"prometheus-no-auth": true,
		"group-accessible-repos": true,
		"proxy-headers": true,
		"repo-policies": {
			"user/*": {"append-only": false},
			"*/backup": {"append-only": true}
		}
	}`,
		},
		{
			name: "yaml",
			file: "server.yaml",
			content: `cpu-profile: cpu.prof
debug: true
listen: "127.0.0.1:1234"
log: access.log
max-size: 12345
path: /data
tls: true
tls-cert: cert.pem
tls-key: key.pem
tls-min-ver: "1.3"
no-auth: true
htpasswd-file: .htpasswd
proxy-auth-username: X-User
no-verify-upload: true
append-only: true
private-repos: true
prometheus: true
prometheus-no-auth: true
group-accessible-repos: true
proxy-headers: true
repo-policies:
  "user/*":
    append-only: false
  "*/backup":
    append-only: true
`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeConfigFile(t, test.file, test.content)

			cfg, err := defaultConfigRegistry().load(path)
			if err != nil {
				t.Fatalf("load config: %v", err)
			}

			app := newRestServerApp()
			if err := cfg.applyFlags(app.CmdRoot.Flags()); err != nil {
				t.Fatalf("applyFlags: %v", err)
			}
			if err := cfg.applyPolicies(&app.Server); err != nil {
				t.Fatalf("applyPolicies: %v", err)
			}

			if app.CPUProfile != "cpu.prof" {
				t.Errorf("cpu-profile = %q, want %q", app.CPUProfile, "cpu.prof")
			}
			want := &restserver.Server{
				Debug:                true,
				Listen:               "127.0.0.1:1234",
				Log:                  "access.log",
				MaxRepoSize:          12345,
				Path:                 "/data",
				TLS:                  true,
				TLSCert:              "cert.pem",
				TLSKey:               "key.pem",
				TLSMinVer:            "1.3",
				NoAuth:               true,
				HtpasswdPath:         ".htpasswd",
				ProxyAuthUsername:    "X-User",
				NoVerifyUpload:       true,
				AppendOnly:           true,
				PrivateRepos:         true,
				Prometheus:           true,
				PrometheusNoAuth:     true,
				GroupAccessibleRepos: true,
				ProxyHeaders:         true,
				RepoPolicies: restserver.RepoPolicies{
					"user/*":   {AppendOnly: false},
					"*/backup": {AppendOnly: true},
				},
			}
			if !reflect.DeepEqual(&app.Server, want) {
				t.Errorf("applied server config:\n got: %+v\nwant: %+v", &app.Server, want)
			}
		})
	}
}

func TestLoadConfigErrors(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		content  string
		wantText string
	}{
		{
			name:     "unknown field",
			file:     "server.json",
			content:  `{"append-only": true, "unknown": 1}`,
			wantText: "unknown field",
		},
		{
			name:     "trailing data",
			file:     "server.json",
			content:  `{"append-only": true} {"append-only": false}`,
			wantText: "unexpected trailing data",
		},
		{
			name:     "invalid json",
			file:     "server.json",
			content:  `{"append-only":`,
			wantText: "unexpected EOF",
		},
		{
			name:     "empty file",
			file:     "server.json",
			content:  "",
			wantText: "EOF",
		},
		{
			name:     "invalid tls min version",
			file:     "server.json",
			content:  `{"tls-min-ver": "1.1"}`,
			wantText: "tls-min-ver",
		},
		{
			name:     "unsupported extension",
			file:     "server.toml",
			content:  `append-only = true`,
			wantText: "unsupported config file extension",
		},
		{
			name:     "no extension",
			file:     "server",
			content:  `{}`,
			wantText: "unsupported config file extension",
		},
		{
			name:     "repo policy missing append-only",
			file:     "server.json",
			content:  `{"repo-policies": {"user/*": {}}}`,
			wantText: "append-only is required",
		},
		{
			name:     "repo policy unknown field",
			file:     "server.json",
			content:  `{"repo-policies": {"user/*": {"append-only": true, "unknown": true}}}`,
			wantText: "unknown field",
		},
		{
			name:     "repo policy invalid pattern",
			file:     "server.json",
			content:  `{"repo-policies": {"user/[": {"append-only": true}}}`,
			wantText: "invalid repo policy pattern",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeConfigFile(t, test.file, test.content)
			_, err := defaultConfigRegistry().load(path)
			if err == nil {
				t.Fatalf("load config succeeded, want error containing %q", test.wantText)
			}
			if !strings.Contains(err.Error(), test.wantText) {
				t.Errorf("load config error = %q, want substring %q", err, test.wantText)
			}
		})
	}

	if _, err := defaultConfigRegistry().load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("load config on missing file succeeded, want error")
	}
}

func TestLoadConfigYAMLErrors(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantText string
	}{
		{
			name:     "unknown top-level field",
			content:  "append-only: true\nunknown: 1\n",
			wantText: "not found",
		},
		{
			name: "unknown nested field",
			content: `repo-policies:
  "user/*":
    append-only: true
    unknown: true
`,
			wantText: "not found",
		},
		{
			name:     "duplicate key",
			content:  "append-only: true\nappend-only: false\n",
			wantText: "already defined",
		},
		{
			name:     "invalid syntax",
			content:  "append-only: [true\n",
			wantText: "yaml config",
		},
		{
			name:     "empty file",
			content:  "",
			wantText: "EOF",
		},
		{
			name: "multiple documents",
			content: `append-only: true
---
append-only: false
`,
			wantText: "unexpected trailing data",
		},
		{
			name: "repo policy missing append-only",
			content: `repo-policies:
  "user/*": {}
`,
			wantText: "append-only is required",
		},
		{
			name: "repo policy invalid pattern",
			content: `repo-policies:
  "user/[":
    append-only: true
`,
			wantText: "invalid repo policy pattern",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeConfigFile(t, "server.yaml", test.content)
			_, err := defaultConfigRegistry().load(path)
			if err == nil {
				t.Fatalf("load config succeeded, want error containing %q", test.wantText)
			}
			if !strings.Contains(err.Error(), test.wantText) {
				t.Errorf("load config error = %q, want substring %q", err, test.wantText)
			}
		})
	}
}

func TestLoadConfigYAMLExtensions(t *testing.T) {
	for _, name := range []string{"server.yaml", "server.yml", "server.YAML", "server.YML"} {
		t.Run(name, func(t *testing.T) {
			path := writeConfigFile(t, name, "append-only: true\n")
			cfg, err := defaultConfigRegistry().load(path)
			if err != nil {
				t.Fatalf("load config: %v", err)
			}
			if cfg.AppendOnly == nil || !*cfg.AppendOnly {
				t.Errorf("append-only = %v, want true", cfg.AppendOnly)
			}
		})
	}
}

func TestApplyConfigPrecedence(t *testing.T) {
	path := writeConfigFile(t, "server.json", `{
		"append-only": true,
		"private-repos": false,
		"no-auth": true,
		"listen": "127.0.0.1:1111",
		"path": "/from/config",
		"tls-min-ver": "1.3",
		"max-size": 100,
		"cpu-profile": "/from/config/cpu.prof",
		"repo-policies": {
			"*/backup": {"append-only": true}
		}
	}`)

	app := newRestServerApp()
	err := app.CmdRoot.ParseFlags([]string{
		"-c", path,
		"--append-only=false",
		"--private-repos",
		"--no-auth=false",
		"--listen", "127.0.0.1:2222",
		"--debug",
	})
	if err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}
	if err := app.applyConfig(app.CmdRoot, nil); err != nil {
		t.Fatalf("applyConfig: %v", err)
	}

	if app.Server.AppendOnly {
		t.Error("append-only = true, want false from CLI override")
	}
	if !app.Server.PrivateRepos {
		t.Error("private-repos = false, want true from CLI override")
	}
	if app.Server.NoAuth {
		t.Error("no-auth = true, want false from CLI override")
	}
	if app.Server.Listen != "127.0.0.1:2222" {
		t.Errorf("listen = %q, want CLI value", app.Server.Listen)
	}
	if app.Server.Debug != true {
		t.Errorf("debug = %v, want true from CLI flag", app.Server.Debug)
	}
	if app.Server.Path != "/from/config" {
		t.Errorf("path = %q, want config value", app.Server.Path)
	}
	if app.Server.TLSMinVer != "1.3" {
		t.Errorf("tls-min-ver = %q, want config value", app.Server.TLSMinVer)
	}
	if app.Server.MaxRepoSize != 100 {
		t.Errorf("max-size = %d, want config value", app.Server.MaxRepoSize)
	}
	if app.CPUProfile != "/from/config/cpu.prof" {
		t.Errorf("cpu-profile = %q, want config value", app.CPUProfile)
	}
	if !app.Server.RepoPolicies.Resolve("user/backup", false) {
		t.Error("repo policy for */backup was not applied")
	}
}

func TestApplyConfigErrors(t *testing.T) {
	path := writeConfigFile(t, "server.json", `{"unknown": true}`)

	app := newRestServerApp()
	if err := app.CmdRoot.ParseFlags([]string{"--config", path}); err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}
	if err := app.applyConfig(app.CmdRoot, nil); err == nil {
		t.Fatal("applyConfig() succeeded, want error")
	}
}

func TestHttpListenWithConfig(t *testing.T) {
	td := t.TempDir()
	dataDir := filepath.Join(td, "data")
	if err := os.MkdirAll(filepath.Join(dataDir, "repo1"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "repo1", "config"), []byte("foo"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		format   string
		noAuth   bool
		extraRun []string
	}{
		{name: "json config only", format: "json", noAuth: true},
		{name: "json CLI overrides config", format: "json", noAuth: false, extraRun: []string{"--no-auth"}},
		{name: "yaml config only", format: "yaml", noAuth: true},
		{name: "yaml CLI overrides config", format: "yaml", noAuth: false, extraRun: []string{"--no-auth"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fileName := "server." + test.format
			var content []byte
			var err error
			if test.format == "json" {
				content, err = json.Marshal(map[string]any{
					"no-auth": test.noAuth,
					"path":    dataDir,
					"listen":  "127.0.0.1:0",
				})
				if err != nil {
					t.Fatal(err)
				}
			} else {
				content = []byte(fmt.Sprintf("no-auth: %t\npath: %q\nlisten: \"127.0.0.1:0\"\n", test.noAuth, dataDir))
			}
			configPath := writeConfigFile(t, fileName, string(content))
			args := append([]string{"--config", configPath}, test.extraRun...)

			err = testServerWithArgs(args, 10*time.Second, func(ctx context.Context, app *restServerApp) error {
				listenAddr := app.ListenerAddress()
				if listenAddr == nil {
					return &url.Error{}
				}
				port := strings.Split(listenAddr.String(), ":")[1]
				req, err := http.NewRequestWithContext(
					ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%s/repo1/config", port), nil,
				)
				if err != nil {
					return err
				}
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}
				if err := resp.Body.Close(); err != nil {
					return err
				}
				if resp.StatusCode != http.StatusOK {
					return fmt.Errorf("GET /repo1/config returned %d, want %d", resp.StatusCode, http.StatusOK)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
