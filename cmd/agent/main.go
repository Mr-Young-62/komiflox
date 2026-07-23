package main

import (
	"log"

	"github.com/kill/komiflox/internal/config"
	"github.com/kill/komiflox/internal/logger"
)

func main() {
	cfg, err := config.Load("configs/agent.yaml")
	if err != nil {
		log.Fatal(err)
	}

	logger.Init(cfg.Log.Level)

	logger.Info("Komiflox Agent Starting...")
}
