package assets

import "embed"

// FS holds the static assets served under /static/.
//
//go:embed *.css *.js *.svg
var FS embed.FS
