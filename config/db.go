package config

import (
	"path/filepath"
	"strings"
)

type DBConfig struct {
	Type     string `toml:"type"`
	User     string `toml:"user"`
	Password string `toml:"password"`
	Host     string `toml:"host"`
	Port     string `toml:"port"`
	Database string `toml:"database"`
}

func (d *DBConfig) OnChange() error {
	d.SetDefault()
	return nil
}

func (d *DBConfig) NormalizeType() {
	d.Type = strings.ToLower(strings.TrimSpace(d.Type))
	if d.Type == "" {
		if d.Host != "" || d.User != "" {
			d.Type = "mysql"
		} else {
			d.Type = "sqlite"
		}
	}
}

func (d *DBConfig) SetDefault() {
	d.NormalizeType()
	if d.Type == "sqlite" {
		if d.Database == "" {
			d.Database = filepath.Join(GetAssetDir(), "goploy.db")
		}
		return
	}
	if d.Host == "" {
		d.Host = "127.0.0.1"
	}
	if d.Port == "" {
		d.Port = "3306"
	}
	if d.Database == "" {
		d.Database = "goploy"
	}
}
