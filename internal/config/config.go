package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Cfg struct {
	ID   int
	Hash string
	Addr string
}

func Load() *Cfg {
	_ = godotenv.Load()

	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	return &Cfg{
		ID:   parser(os.Getenv("TG_APP_ID")),
		Hash: os.Getenv("TG_APP_HASH"),
		Addr: addr,
	}
}
