# SSR with beastjs

Inertia SSR inside the Go process via [`ssr/beastjs`](../../ssr/beastjs) ([liustack/beastjs](https://github.com/liustack/beastjs)). No Node SSR HTTP server.

```go
import ssrbeastjs "github.com/kohkimakimoto/inertia-echo/v5/ssr/beastjs"

gateway, err := ssrbeastjs.New(".build/ssr/ssr.js") // PoolSize defaults to GOMAXPROCS
// gateway, err := ssrbeastjs.New(path, ssrbeastjs.Config{PoolSize: 1})
renderer.SsrGateway = gateway
defer gateway.Close()
```

See [`ssr/beastjs/README.md`](../../ssr/beastjs/README.md) for the VM pool and Vite IIFE setup.

## How it differs from `examples/ssr-node`

| | `examples/ssr-node` | `examples/ssr-beastjs` |
|---|---|---|
| SSR runtime | Node (`@inertiajs/react` + Vite SSR) | beastjs (Pure Go, in-process) |
| Go package | `ssr/nodejs` | `ssr/beastjs` |
| Transport | HTTP to SSR server | `renderPage(page)` in-process |
| Entry | Vite `--ssr` | thin `resources/js/ssr.tsx` IIFE (`vite build --mode ssr`) |

## Run

```sh
make dev
# open http://localhost:8080
```

```sh
make run          # production-style binary
make ssr-bundle   # rebuild SSR IIFE after page changes
```
