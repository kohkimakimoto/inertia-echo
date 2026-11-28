package main

import (
	"path/filepath"

	inertia "github.com/kohkimakimoto/inertia-echo/v5"
	ssrbeastjs "github.com/kohkimakimoto/inertia-echo/v5/ssr/beastjs"
)

type beastjsEngine struct {
	root     string
	bundle   string
	poolSize int
	gateway  *ssrbeastjs.Gateway
}

func newBeastjsEngine(root, bundle string, poolSize int) *beastjsEngine {
	return &beastjsEngine{root: root, bundle: bundle, poolSize: poolSize}
}

func (e *beastjsEngine) Name() string { return "beastjs" }

func (e *beastjsEngine) Open() error {
	cfg := ssrbeastjs.Config{}
	if e.poolSize > 0 {
		cfg.PoolSize = e.poolSize
	}
	g, err := ssrbeastjs.New(e.bundle, cfg)
	if err != nil {
		return err
	}
	e.gateway = g
	return nil
}

func (e *beastjsEngine) Close() {
	if e.gateway != nil {
		e.gateway.Close()
		e.gateway = nil
	}
}

func (e *beastjsEngine) Render(page *inertia.Page) (*inertia.SsrResponse, error) {
	return e.gateway.Dispatch(&inertia.RenderContext{Page: page})
}

func (e *beastjsEngine) ExtraRSSBytes() uint64 { return 0 }

func defaultBeastjsBundle(root string) string {
	return filepath.Join(root, "..", "ssr-beastjs", ".build", "ssr", "ssr.js")
}
