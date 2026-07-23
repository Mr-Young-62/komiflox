package main

import (
	"log"

	"github.com/kill/komiflox/internal/config"
	"github.com/kill/komiflox/internal/logger"
)

func main() {
	cfg, err := config.Load("configs/cli.yaml")
	if err != nil {
		log.Fatal(err)
	}

	logger.Init("info")

	logger.Info("Komiflox CLI")
}
