package site

import "embed"

//go:embed assets/* templates/*
var embeddedFS embed.FS
