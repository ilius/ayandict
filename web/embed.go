package web

import "embed"

//go:embed web/*.html web/*.css web/*.js web/*.png
var FS embed.FS
