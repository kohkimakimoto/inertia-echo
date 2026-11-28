// Package beastjs provides an in-process Inertia SSR gateway backed by
// [liustack/beastjs].
//
// The gateway expects a self-contained IIFE that exposes
// globalThis.renderPage(page) -> { head, body }. See the package README and
// examples/ssr-beastjs for the Vite build shape.
package beastjs
