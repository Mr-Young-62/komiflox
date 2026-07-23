package main

import (
	"log"

	"github.com/kill/komiflox/internal/config"
	"github.com/kill/komiflox/internal/database"
	"github.com/kill/komiflox/internal/logger"
)

func main() {

	cfg, err := config.Load("configs/server.yaml")
	if err != nil {
		log.Fatal(err)
	}

	logger.Init(cfg.Log.Level)

	db, err := database.Connect(cfg.Database.Path)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	logger.Info("Database Connected")
}
