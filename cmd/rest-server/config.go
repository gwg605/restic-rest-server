package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	restserver "github.com/restic/rest-server"
)

// fileConfig is the format-independent representation of a configuration file.
// Pointer fields distinguish an omitted value from a zero value.
type fileConfig struct {
	CPUProfile *string `json:"cpu-profile"`

	Debug                *bool   `json:"debug"`
	Listen               *string `json:"listen"`
	Log                  *string `json:"log"`
	MaxRepoSize          *int64  `json:"max-size"`
	Path                 *string `json:"path"`
	TLS                  *bool   `json:"tls"`
	TLSCert              *string `json:"tls-cert"`
	TLSKey               *string `json:"tls-key"`
	TLSMinVer            *string `json:"tls-min-ver"`
	NoAuth               *bool   `json:"no-auth"`
	HtpasswdPath         *string `json:"htpasswd-file"`
	ProxyAuthUsername    *string `json:"proxy-auth-username"`
	NoVerifyUpload       *bool   `json:"no-verify-upload"`
	AppendOnly           *bool   `json:"append-only"`
	PrivateRepos         *bool   `json:"private-repos"`
	Prometheus           *bool   `json:"prometheus"`
	PrometheusNoAuth     *bool   `json:"prometheus-no-auth"`
	GroupAccessibleRepos *bool   `json:"group-accessible-repos"`
	ProxyHeaders         *bool   `json:"proxy-headers"`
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
	return nil
}

func applyIfSet[T any](dst *T, src *T) {
	if src != nil {
		*dst = *src
	}
}

func (c *fileConfig) applyTo(srv *restserver.Server, cpuProfile *string) {
	applyIfSet(cpuProfile, c.CPUProfile)
	applyIfSet(&srv.Debug, c.Debug)
	applyIfSet(&srv.Listen, c.Listen)
	applyIfSet(&srv.Log, c.Log)
	applyIfSet(&srv.MaxRepoSize, c.MaxRepoSize)
	applyIfSet(&srv.Path, c.Path)
	applyIfSet(&srv.TLS, c.TLS)
	applyIfSet(&srv.TLSCert, c.TLSCert)
	applyIfSet(&srv.TLSKey, c.TLSKey)
	applyIfSet(&srv.TLSMinVer, c.TLSMinVer)
	applyIfSet(&srv.NoAuth, c.NoAuth)
	applyIfSet(&srv.HtpasswdPath, c.HtpasswdPath)
	applyIfSet(&srv.ProxyAuthUsername, c.ProxyAuthUsername)
	applyIfSet(&srv.NoVerifyUpload, c.NoVerifyUpload)
	applyIfSet(&srv.AppendOnly, c.AppendOnly)
	applyIfSet(&srv.PrivateRepos, c.PrivateRepos)
	applyIfSet(&srv.Prometheus, c.Prometheus)
	applyIfSet(&srv.PrometheusNoAuth, c.PrometheusNoAuth)
	applyIfSet(&srv.GroupAccessibleRepos, c.GroupAccessibleRepos)
	applyIfSet(&srv.ProxyHeaders, c.ProxyHeaders)
}
