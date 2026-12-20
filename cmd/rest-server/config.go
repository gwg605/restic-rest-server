package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	restserver "github.com/restic/rest-server"
)

type repoPolicyConfig struct {
	AppendOnly *bool `json:"append-only" yaml:"append-only"`
}

// fileConfig is the format-independent representation of a configuration file.
// Pointer fields distinguish an omitted value from a zero value.
type fileConfig struct {
	CPUProfile *string `json:"cpu-profile" yaml:"cpu-profile"`

	Debug                *bool                       `json:"debug" yaml:"debug"`
	Listen               *string                     `json:"listen" yaml:"listen"`
	Log                  *string                     `json:"log" yaml:"log"`
	MaxRepoSize          *int64                      `json:"max-size" yaml:"max-size"`
	Path                 *string                     `json:"path" yaml:"path"`
	TLS                  *bool                       `json:"tls" yaml:"tls"`
	TLSCert              *string                     `json:"tls-cert" yaml:"tls-cert"`
	TLSKey               *string                     `json:"tls-key" yaml:"tls-key"`
	TLSMinVer            *string                     `json:"tls-min-ver" yaml:"tls-min-ver"`
	NoAuth               *bool                       `json:"no-auth" yaml:"no-auth"`
	HtpasswdPath         *string                     `json:"htpasswd-file" yaml:"htpasswd-file"`
	ProxyAuthUsername    *string                     `json:"proxy-auth-username" yaml:"proxy-auth-username"`
	NoVerifyUpload       *bool                       `json:"no-verify-upload" yaml:"no-verify-upload"`
	AppendOnly           *bool                       `json:"append-only" yaml:"append-only"`
	PrivateRepos         *bool                       `json:"private-repos" yaml:"private-repos"`
	Prometheus           *bool                       `json:"prometheus" yaml:"prometheus"`
	PrometheusNoAuth     *bool                       `json:"prometheus-no-auth" yaml:"prometheus-no-auth"`
	GroupAccessibleRepos *bool                       `json:"group-accessible-repos" yaml:"group-accessible-repos"`
	ProxyHeaders         *bool                       `json:"proxy-headers" yaml:"proxy-headers"`
	RepoPolicies         map[string]repoPolicyConfig `json:"repo-policies" yaml:"repo-policies"`
}

// configLoader decodes a configuration file format into fileConfig.
// To add a new format, implement this interface and add it to the registry in
// defaultConfigRegistry.
type configLoader interface {
	Decode(data []byte, dst *fileConfig) error
}

type configLoaderRegistry struct {
	loaders map[string]configLoader
}

type loaderEntry struct {
	ext    string
	loader configLoader
}

func newConfigLoaderRegistry(entries ...loaderEntry) configLoaderRegistry {
	r := configLoaderRegistry{loaders: make(map[string]configLoader, len(entries))}
	for _, e := range entries {
		r.loaders[strings.ToLower(e.ext)] = e.loader
	}
	return r
}

func (r configLoaderRegistry) formats() []string {
	formats := make([]string, 0, len(r.loaders))
	for ext := range r.loaders {
		formats = append(formats, ext)
	}
	sort.Strings(formats)
	return formats
}

func (r configLoaderRegistry) load(path string) (*fileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	loader, ok := r.loaders[ext]
	if !ok {
		return nil, fmt.Errorf(
			"unsupported config file extension %q (supported: %s)",
			ext, strings.Join(r.formats(), ", "),
		)
	}
	var cfg fileConfig
	if err := loader.Decode(data, &cfg); err != nil {
		return nil, fmt.Errorf("%s config: %w", strings.TrimPrefix(ext, "."), err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *fileConfig) Validate() error {
	if c.TLSMinVer != nil && *c.TLSMinVer != "1.2" && *c.TLSMinVer != "1.3" {
		return fmt.Errorf("tls-min-ver: unsupported value %q (allowed: 1.2, 1.3)", *c.TLSMinVer)
	}
	_, err := c.repoPolicies()
	return err
}

type flagSet interface {
	Changed(name string) bool
	Set(name, value string) error
}

func setStringFlag(flags flagSet, name string, value *string) error {
	if value == nil || flags.Changed(name) {
		return nil
	}
	return flags.Set(name, *value)
}

func setBoolFlag(flags flagSet, name string, value *bool) error {
	if value == nil || flags.Changed(name) {
		return nil
	}
	return flags.Set(name, strconv.FormatBool(*value))
}

func setInt64Flag(flags flagSet, name string, value *int64) error {
	if value == nil || flags.Changed(name) {
		return nil
	}
	return flags.Set(name, strconv.FormatInt(*value, 10))
}

func (c *fileConfig) applyFlags(flags flagSet) error {
	setters := []func() error{
		func() error { return setStringFlag(flags, "cpu-profile", c.CPUProfile) },
		func() error { return setBoolFlag(flags, "debug", c.Debug) },
		func() error { return setStringFlag(flags, "listen", c.Listen) },
		func() error { return setStringFlag(flags, "log", c.Log) },
		func() error { return setInt64Flag(flags, "max-size", c.MaxRepoSize) },
		func() error { return setStringFlag(flags, "path", c.Path) },
		func() error { return setBoolFlag(flags, "tls", c.TLS) },
		func() error { return setStringFlag(flags, "tls-cert", c.TLSCert) },
		func() error { return setStringFlag(flags, "tls-key", c.TLSKey) },
		func() error { return setStringFlag(flags, "tls-min-ver", c.TLSMinVer) },
		func() error { return setBoolFlag(flags, "no-auth", c.NoAuth) },
		func() error { return setStringFlag(flags, "htpasswd-file", c.HtpasswdPath) },
		func() error { return setStringFlag(flags, "proxy-auth-username", c.ProxyAuthUsername) },
		func() error { return setBoolFlag(flags, "no-verify-upload", c.NoVerifyUpload) },
		func() error { return setBoolFlag(flags, "append-only", c.AppendOnly) },
		func() error { return setBoolFlag(flags, "private-repos", c.PrivateRepos) },
		func() error { return setBoolFlag(flags, "prometheus", c.Prometheus) },
		func() error { return setBoolFlag(flags, "prometheus-no-auth", c.PrometheusNoAuth) },
		func() error { return setBoolFlag(flags, "group-accessible-repos", c.GroupAccessibleRepos) },
		func() error { return setBoolFlag(flags, "proxy-headers", c.ProxyHeaders) },
	}
	for _, set := range setters {
		if err := set(); err != nil {
			return err
		}
	}
	return nil
}

func (c *fileConfig) repoPolicies() (restserver.RepoPolicies, error) {
	if c.RepoPolicies == nil {
		return nil, nil
	}
	policies := make(restserver.RepoPolicies, len(c.RepoPolicies))
	for pattern, rule := range c.RepoPolicies {
		if rule.AppendOnly == nil {
			return nil, fmt.Errorf("repo-policies[%q]: append-only is required", pattern)
		}
		policies[pattern] = restserver.RepoPolicy{AppendOnly: *rule.AppendOnly}
	}
	if err := policies.Validate(); err != nil {
		return nil, err
	}
	return policies, nil
}

func (c *fileConfig) applyPolicies(srv *restserver.Server) error {
	policies, err := c.repoPolicies()
	if err != nil {
		return err
	}
	if policies != nil {
		srv.RepoPolicies = policies
	}
	return nil
}
