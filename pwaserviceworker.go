// Package pwaserviceworker serves a service worker for Laravel for Go PWAs at /sw.js.
//
// The cache version tracks the Vite build manifest hash, so every asset rebuild busts the cache
// without editing the worker. Navigations are network-first with an offline fallback, hashed
// build assets cache-first, everything else stale-while-revalidate.
package pwaserviceworker

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Template is the worker. __NAME__ tokens are replaced with JSON values.
//
//go:embed resources/sw.js
var Template string

// Config holds the package settings.
type Config struct {
	Enabled bool   // PWA_SW_ENABLED, default true; false registers no route
	Path    string // PWA_SW_PATH, default "sw.js" (keep it at the root so the scope is /)
	// Vite build manifest; its hash seeds the cache version ("dev" when missing).
	BuildManifest string
	CachePrefix   string // PWA_SW_CACHE_PREFIX, default "pwa": the cache is {prefix}-v{version}
	// PWA_SW_OFFLINE_URL, default "/offline": served for a failed navigation with nothing
	// cached. Register that route yourself.
	OfflineURL          string
	PrecacheURLs        []string // seeded into the cache on install
	PassthroughPrefixes []string // path prefixes that always hit the network
	PassthroughExact    []string // exact paths that always hit the network
	AssetPrefix         string   // prefix of content-hashed build assets (cache-first); "" = off
	Template            string   // replaces Template to customise the strategies (same tokens)
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{
		Enabled:             true,
		Path:                "sw.js",
		BuildManifest:       "public/build/manifest.json",
		CachePrefix:         "pwa",
		OfflineURL:          "/offline",
		PrecacheURLs:        []string{"/offline", "/"},
		PassthroughPrefixes: []string{"/admin", "/livewire", "/api", "/horizon", "/telescope", "/pulse"},
		PassthroughExact:    []string{"/sw.js", "/manifest.json"},
		AssetPrefix:         "/build/",
	}
}

// Worker renders the service worker.
type Worker struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Worker {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Worker{configure: configure, config: cfg}
}

// WithConfig returns a worker with cfg as is, for use outside the framework's Register.
func WithConfig(cfg Config) *Worker { return &Worker{config: cfg} }

// Register reads PWA_SW_* and adds the worker route (named pwa.service-worker) without the web
// middleware stack: the worker needs no session or CSRF.
func (w *Worker) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Enabled = env.Bool("PWA_SW_ENABLED", cfg.Enabled)
	cfg.Path = env.String("PWA_SW_PATH", cfg.Path)
	cfg.CachePrefix = env.String("PWA_SW_CACHE_PREFIX", cfg.CachePrefix)
	cfg.OfflineURL = env.String("PWA_SW_OFFLINE_URL", cfg.OfflineURL)
	for _, c := range w.configure {
		c(&cfg)
	}
	w.config = cfg

	app.Services(w)
	if cfg.Enabled {
		app.Bare(func(route *routing.Router, _ *config.Config) {
			route.Get("/"+strings.TrimLeft(cfg.Path, "/"), w.Handle).Name("pwa.service-worker")
		})
	}
	return nil
}

// From resolves the registered worker.
func From(ctx context.Context) *Worker { return laravel.ServicesOf[*Worker](ctx) }

// Version is the first 12 hex chars of the build manifest's SHA-256, or "dev" when it's missing.
func (w *Worker) Version() string {
	// ponytail: hashed on every request (tiny file); cache it if /sw.js gets hot.
	bytes, err := os.ReadFile(w.config.BuildManifest)
	if err != nil {
		return "dev"
	}
	sum := sha256.Sum256(bytes)
	return hex.EncodeToString(sum[:])[:12]
}

// Render returns the worker JavaScript.
func (w *Worker) Render() string {
	c := w.config
	js := c.Template
	if js == "" {
		js = Template
	}
	for _, token := range []struct {
		name  string
		value any
	}{
		{"__VERSION__", w.Version()},
		{"__CACHE_PREFIX__", c.CachePrefix},
		{"__OFFLINE_URL__", c.OfflineURL},
		{"__PRECACHE_URLS__", nonNil(c.PrecacheURLs)},
		{"__PASSTHROUGH_PREFIXES__", nonNil(c.PassthroughPrefixes)},
		{"__PASSTHROUGH_EXACT__", nonNil(c.PassthroughExact)},
		{"__ASSET_PREFIX__", c.AssetPrefix},
	} {
		// JSON is valid JS; encoding/json escapes <, > and & so a value can't close a <script>.
		value, _ := json.Marshal(token.value)
		js = strings.ReplaceAll(js, token.name, string(value))
	}
	return js
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// Handle is the route handler. Use it on your own route when PWA_SW_ENABLED is false.
func (w *Worker) Handle(_ *web.Request) *web.Response {
	return &web.Response{Status: http.StatusOK, Body: []byte(w.Render()), Header: http.Header{
		"Content-Type": {"application/javascript; charset=utf-8"},
		// Lets the browser accept a registration scoped to the site root.
		"Service-Worker-Allowed": {"/"},
		// Re-validate the worker on every navigation so updates are deterministic.
		"Cache-Control": {"no-cache, max-age=0, must-revalidate"},
	}}
}
