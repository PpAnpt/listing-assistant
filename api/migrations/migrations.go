// Package migrations ฝังไฟล์ SQL ของ migration ไว้ในตัวโปรแกรมด้วย go:embed
package migrations

import _ "embed"

//go:embed 001_init.sql
var Init string
