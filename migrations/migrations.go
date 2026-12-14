// Package migrations holds this service's SQL schema changes. They are
// embedded in the binary and applied in file-name order at startup (see
// repository.Migrate). Never edit an applied file: add the next number.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
