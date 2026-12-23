// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package model

import (
	"database/sql"
	"fmt"

	"github.com/zhenorzz/goploy/config"
)

type DBDriver interface {
	Name() string
	Open(cfg config.DBConfig) (*sql.DB, error)
	CreateDB(db *sql.DB, name string) error
	UseDB(db *sql.DB, name string) error
	ImportSQL(db *sql.DB, sqlContent string) error
}

func newDriver(dbType string) (DBDriver, error) {
	switch dbType {
	case "mysql":
		return mysqlDriver{}, nil
	case "sqlite":
		return sqliteDriver{}, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}
