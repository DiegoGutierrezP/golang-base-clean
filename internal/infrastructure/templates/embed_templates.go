package templates

import "embed"

//go:embed mail/*.html
var TemplatesFS embed.FS
