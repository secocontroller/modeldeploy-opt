package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	ListenAddr string
	DBPath     string
	WebDir     string
}

func Load() Config {
	addr := os.Getenv("MODBASELIB_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	dbPath := os.Getenv("MODBASELIB_DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "modbaselib.db")
	}
	webDir := os.Getenv("MODBASELIB_WEB_DIR")
	if webDir == "" {
		webDir = "web"
	}
	return Config{
		ListenAddr: addr,
		DBPath:     dbPath,
		WebDir:     webDir,
	}
}
