package assets

import "embed"

// FS embeds dungeon maps, game data JSON, sprites (future Aseprite exports), and audio files.
//
//go:embed maps/*.json data/*.json sprites/* audio/*
var FS embed.FS
