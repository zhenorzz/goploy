package database

import "embed"

//go:embed mysql/*.sql sqlite/*.sql
var File embed.FS

const FileExt = ".sql"
const GoploySQL = "goploy.sql"
