package docs

import "embed"

// FS embeds the English and German user guides (and screenshots) for in-app Help.
//
//go:embed README.md en/*.md de/*.md images/*
var FS embed.FS
