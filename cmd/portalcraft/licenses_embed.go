//go:build embedlicenses

package main

import "embed"

// Populated by `task licenses` (go-licenses save) before building with -tags embedlicenses.
//
//go:embed all:licenses
var licensesFS embed.FS

const licensesEmbedded = true
