package config

import (
	"flag"
	"os"
	"path/filepath"
)

type Config struct {
	Addr   string
	DBPath string
}

func Parse() Config {
	executable, err := os.Executable()
	if err != nil {
		executable = "."
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err == nil {
		executable = resolved
	}
	defaultDBPath := filepath.Join(filepath.Dir(executable), "financial-control.db")

	cfg := Config{}
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:8080", "endereço HTTP local")
	flag.StringVar(&cfg.DBPath, "db", defaultDBPath, "caminho do arquivo SQLite")
	flag.Parse()
	return cfg
}
