package web

import "embed"

//go:embed templates/index.html
var Index string

//go:embed static
var Static embed.FS
