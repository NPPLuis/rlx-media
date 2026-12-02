// Package migrations embeds the SQL migrations so the service binary can
// apply them at startup.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
