// Package migrations nhúng các file SQL tạo schema PostgreSQL vào binary.
package migrations

import "embed"

// FS chứa các file NNN_mô_tả.sql; NNN là phiên bản.
//
//go:embed *.sql
var FS embed.FS
