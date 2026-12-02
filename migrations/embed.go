// Package migrations embeds the database migration SQL.
// migrations 包内嵌数据库迁移 SQL。
package migrations

import _ "embed"

//go:embed schema.sql
var Schema string
