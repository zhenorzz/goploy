// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package model

import (
	"database/sql"
	"os"
	"path/filepath"

	"github.com/zhenorzz/goploy/config"
)

type sqliteDriver struct{}

func (sqliteDriver) Name() string {
	return "sqlite"
}

func (sqliteDriver) Open(cfg config.DBConfig) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.Database), 0755); err != nil {
		return nil, err
	}
	dbConn := cfg.Database + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dbConn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func (sqliteDriver) CreateDB(*sql.DB, string) error {
	return nil
}

func (sqliteDriver) UseDB(*sql.DB, string) error {
	return nil
}

func (sqliteDriver) ImportSQL(db *sql.DB, sqlContent string) error {
	_, err := db.Exec(sqlContent)
	return err
}
