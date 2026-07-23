package config

import "log"

func Validate(cfg *Config) {

	if cfg.Server.Host == "" {
		log.Fatal("server.host is required")
	}

	if cfg.Server.Port == 0 {
		log.Fatal("server.port is required")
	}

	if cfg.Database.Path == "" {
		log.Fatal("database.path is required")
	}
}
