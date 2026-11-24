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

// DisplayFont is Anybody (SIL Open Font License 1.1, fonts/Anybody-OFL.txt),
// its widest, blackest instance cut from the variable font and subset to
// Latin, Greek and Cyrillic: the brand's display face, for the setup
// window's title.
//
//go:embed fonts/anybody-black-wide.ttf
var DisplayFont []byte
