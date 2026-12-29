package assets

import "embed"

// FS embeds dungeon maps, sprites (future Aseprite exports), and audio files.
//
//go:embed maps/*.json sprites/* audio/*
var FS embed.FS
