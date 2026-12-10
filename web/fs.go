package web

import "embed"

// Dist holds the browser UI served by Heimdall.
//
//go:embed index.html styles.css app.js
var Dist embed.FS
