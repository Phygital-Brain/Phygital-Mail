// Package assets embeds Phygital Mail's brand assets.
package assets

import _ "embed"

// Logo is the Phygital Mail mark as a single-colour SVG (fill="currentColor").
//
//go:embed logo.svg
var Logo []byte

// Icon is the app icon, 1024px PNG.
//
//go:embed icon.png
var Icon []byte
