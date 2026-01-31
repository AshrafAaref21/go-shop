package main

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/AshrafAaref21/go-shop/internal/config"
	"github.com/AshrafAaref21/go-shop/internal/database"
	"github.com/AshrafAaref21/go-shop/internal/logger"
)

func main() {
	log := logger.New()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load Configurations.")
	}
	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to stablish database connection.")
	}

	db.Logger.Info(context.Background(), "testing")
	gin.SetMode(cfg.Server.GinMode)

	log.Info().Msg("Starting Server")

}
