package migrations

import "embed"

//go:embed *.sql
var MigrationsEmbed embed.FS
