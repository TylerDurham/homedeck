// Package migrations embeds the goose SQL migrations into the binary.
//
// Files must be named NNNNN_description.sql: goose skips files that have no
// underscore after the version number.
package migrations

import "embed"

// FS holds every SQL migration in this directory.
//
//go:embed *.sql
var FS embed.FS
