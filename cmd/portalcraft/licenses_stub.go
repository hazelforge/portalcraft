//go:build !embedlicenses

package main

import "embed"

// Empty when built without -tags embedlicenses (e.g. a plain `go build`).
var licensesFS embed.FS

const licensesEmbedded = false
