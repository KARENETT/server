// Package assets embeds the static self-steal website templates shipped in
// scripts/assets/selfsteal so the Go setup CLI can install them without
// reading the legacy shell tree at runtime.
package assets

import "embed"

// Selfsteal holds every self-steal site template:
// selfsteal/index.html, selfsteal/speedtest/index.html, and so on.
//
//go:embed all:selfsteal
var Selfsteal embed.FS
