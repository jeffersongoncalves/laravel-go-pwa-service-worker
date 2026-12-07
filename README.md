![Laravel Go PWA Service Worker](banners/laravel-go-pwa-service-worker.png)

# Laravel Go PWA Service Worker

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-pwa-service-worker?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pwa-service-worker/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-pwa-service-worker/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pwa-service-worker/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-pwa-service-worker?style=flat-square)](LICENSE.md)

A service worker for [Laravel for Go](https://go.laravel.com) PWAs, served at `/sw.js`:

- the cache version follows the Vite build manifest hash, so each asset rebuild busts the cache without editing the worker;
- navigations are network-first, with the cached page and then an offline page as fallback;
- hashed build assets are cache-first; everything else is stale-while-revalidate;
- admin, Livewire and API paths, the worker and the manifest always hit the network;
- on activate, old caches are deleted and every open page gets a `{ type: 'pwa-updated', version }` message.

Go port of [jeffersongoncalves/laravel-pwa-service-worker](https://github.com/jeffersongoncalves/laravel-pwa-service-worker).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-pwa-service-worker
```

```go
import sw "github.com/jeffersongoncalves/laravel-go-pwa-service-worker"

laravel.Options{
	Packages: []laravel.Package{sw.New()},
}
```

Register it from your page:

```html
<script>
    if ('serviceWorker' in navigator) navigator.serviceWorker.register('/sw.js');
</script>
```

The offline page (`/offline` by default) is yours to route. It's precached on install, so add it before shipping.

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `PWA_SW_ENABLED` | `true` | `false` registers no route |
| `PWA_SW_PATH` | `sw.js` | Route path. Keep it at the root so the scope is `/` |
| `PWA_SW_CACHE_PREFIX` | `pwa` | Cache name is `{prefix}-v{version}` |
| `PWA_SW_OFFLINE_URL` | `/offline` | Fallback for failed navigations |

The rest goes in `New` (it runs after the env vars):

```go
sw.New(func(cfg *sw.Config) {
	cfg.BuildManifest = "public/build/manifest.json" // default
	cfg.PrecacheURLs = append(cfg.PrecacheURLs, "/pricing")
	cfg.PassthroughPrefixes = append(cfg.PassthroughPrefixes, "/billing")
	cfg.AssetPrefix = "/build/" // "" turns cache-first off
	// cfg.Template = myTemplate  // custom strategies
})
```

A custom `Template` uses the same tokens as the built-in one (`__VERSION__`, `__CACHE_PREFIX__`, `__OFFLINE_URL__`, `__PRECACHE_URLS__`, `__PASSTHROUGH_PREFIXES__`, `__PASSTHROUGH_EXACT__`, `__ASSET_PREFIX__`). Each is replaced with a JSON value. The response carries `Service-Worker-Allowed: /` and `Cache-Control: no-cache, max-age=0, must-revalidate`. The route has no web middleware stack (no session or CSRF).

To mount the worker yourself (behind your own middleware, say), set `PWA_SW_ENABLED=false` and route `sw.From(ctx).Handle`, or build one with `sw.WithConfig(cfg)`.

Differences from the PHP package: the version is the first 12 hex characters of the manifest's SHA-256 (PHP used MD5), and the `middleware` option is replaced by mounting the handler yourself.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
