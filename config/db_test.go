package config

import (
	"path/filepath"
	"testing"
)

func TestDBConfigSetDefault(t *testing.T) {
	prevAssetDir := AssetDir
	AssetDir = t.TempDir()
	t.Cleanup(func() {
		AssetDir = prevAssetDir
	})

	t.Run("empty defaults to sqlite", func(t *testing.T) {
		cfg := DBConfig{}
		cfg.SetDefault()
		if cfg.Type != "sqlite" {
			t.Fatalf("expected type sqlite, got %q", cfg.Type)
		}
		wantPath := filepath.Join(AssetDir, "goploy.db")
		if cfg.Database != wantPath {
			t.Fatalf("expected database %q, got %q", wantPath, cfg.Database)
		}
	})

	t.Run("explicit sqlite preserves custom database path", func(t *testing.T) {
		cfg := DBConfig{Type: "SQLite", Database: "/tmp/custom.db"}
		cfg.SetDefault()
		if cfg.Type != "sqlite" || cfg.Database != "/tmp/custom.db" {
			t.Fatalf("unexpected cfg: %+v", cfg)
		}
	})

	t.Run("legacy mysql without type keeps mysql", func(t *testing.T) {
		cfg := DBConfig{Host: "10.0.0.2", User: "root"}
		cfg.SetDefault()
		if cfg.Type != "mysql" || cfg.Port != "3306" || cfg.Database != "goploy" {
			t.Fatalf("unexpected legacy mysql cfg: %+v", cfg)
		}
	})

	t.Run("explicit mysql fills mysql defaults", func(t *testing.T) {
		cfg := DBConfig{Type: "mysql"}
		cfg.SetDefault()
		if cfg.Type != "mysql" || cfg.Host != "127.0.0.1" || cfg.Port != "3306" || cfg.Database != "goploy" {
			t.Fatalf("unexpected explicit mysql cfg: %+v", cfg)
		}
	})
}
