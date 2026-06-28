package trellocli

import "embed"

// Skills holds the bundled Claude skills, installed via `trello skill install`.
//
//go:embed all:skills
var Skills embed.FS
