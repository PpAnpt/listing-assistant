// Package migrations embeds the migration SQL files into the binary via go:embed
package migrations

import _ "embed"

//go:embed 001_init.sql
var Init string

//go:embed 002_users.sql
var Users string

//go:embed 003_sell_listing.sql
var SellListing string
