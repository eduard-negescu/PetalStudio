package assets

import "embed"

// FS holds the static assets served under /static/.
//
//go:embed *.css *.js *.svg products/*.jpg
var FS embed.FS
