// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package model

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/pkg"
)

type mysqlDriver struct{}

func (mysqlDriver) Name() string {
	return "mysql"
}

func (mysqlDriver) Open(cfg config.DBConfig) (*sql.DB, error) {
	dbConn := fmt.Sprintf(
		"%s:%s@(%s:%s)/%s?charset=utf8mb4,utf8",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)

	// @see https://github.com/go-sql-driver/mysql/wiki/Examples#a-word-on-sqlopen
	db, err := sql.Open("mysql", dbConn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func (mysqlDriver) CreateDB(db *sql.DB, name string) error {
	query := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", name)
	_, err := db.Exec(query)
	return err
}

func (mysqlDriver) UseDB(db *sql.DB, name string) error {
	query := fmt.Sprintf("USE `%s`", name)
	_, err := db.Exec(query)
	return err
}

func (mysqlDriver) ImportSQL(db *sql.DB, sqlContent string) error {
	for _, query := range strings.Split(sqlContent, ";") {
		query = strings.TrimSpace(pkg.ClearNewline(query))
		if len(query) == 0 {
			continue
		}
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}
	return nil
}
