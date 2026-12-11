package web

import "embed"

// Dist holds the browser UI served by Heimdall.
//
//go:embed index.html styles.css app.js i18n.js assets/*
var Dist embed.FS
