package pwaserviceworker_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	sw "github.com/jeffersongoncalves/laravel-go-pwa-service-worker"
)

func TestRendersConfigAsJSValues(t *testing.T) {
	cfg := sw.DefaultConfig()
	cfg.BuildManifest = "missing/manifest.json"
	cfg.CachePrefix = "shop"
	cfg.PrecacheURLs = []string{"/offline", "/</script>"}
	js := sw.WithConfig(cfg).Render()
	for _, want := range []string{
		`const VERSION = "dev";`,
		`const CACHE_PREFIX = "shop";`,
		"const PRECACHE_URLS = [\"/offline\",\"/\\u003c/script\\u003e\"];",
		`const PASSTHROUGH_EXACT = ["/sw.js","/manifest.json"];`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(js, "__") {
		t.Error("a token was not replaced")
	}
}

func TestVersionTracksTheBuildManifest(t *testing.T) {
	manifest := filepath.Join(t.TempDir(), "manifest.json")
	worker := sw.New(func(cfg *sw.Config) { cfg.BuildManifest = manifest })

	os.WriteFile(manifest, []byte(`{"app.js":"app-1.js"}`), 0o644)
	first := worker.Version()
	os.WriteFile(manifest, []byte(`{"app.js":"app-2.js"}`), 0o644)
	second := worker.Version()

	if len(first) != 12 || first == second {
		t.Errorf("versions %q, %q: a rebuild must change the 12-char version", first, second)
	}
}

func TestServesTheWorkerWithItsHeaders(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{sw.New()}},
		laraveltest.Env(map[string]string{"PWA_SW_CACHE_PREFIX": "acme"}))
	res := client.Get("/sw.js").AssertOK().
		AssertHeader("Content-Type", "application/javascript; charset=utf-8").
		AssertHeader("Service-Worker-Allowed", "/").
		AssertHeader("Cache-Control", "no-cache, max-age=0, must-revalidate")
	if !strings.Contains(res.Body, `const CACHE_PREFIX = "acme";`) {
		t.Error("env cache prefix not rendered")
	}
}

func TestPathAndSwitchComeFromEnv(t *testing.T) {
	laraveltest.New(t, laravel.Options{Packages: []laravel.Package{sw.New()}},
		laraveltest.Env(map[string]string{"PWA_SW_PATH": "/service-worker.js"})).
		Get("/service-worker.js").AssertOK()
	laraveltest.New(t, laravel.Options{Packages: []laravel.Package{sw.New()}},
		laraveltest.Env(map[string]string{"PWA_SW_ENABLED": "false"})).
		Get("/sw.js").AssertStatus(404)
}
