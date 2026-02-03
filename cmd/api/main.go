package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/AshrafAaref21/go-shop/internal/config"
	"github.com/AshrafAaref21/go-shop/internal/database"
	"github.com/AshrafAaref21/go-shop/internal/events"
	"github.com/AshrafAaref21/go-shop/internal/interfaces"
	"github.com/AshrafAaref21/go-shop/internal/logger"
	"github.com/AshrafAaref21/go-shop/internal/providers"
	"github.com/AshrafAaref21/go-shop/internal/server"
	"github.com/AshrafAaref21/go-shop/internal/services"
)

// @title E-Commerce API
// @version 1.0
// @description A modern e-commerce API built with Go, Gin, and GORM
// @termsOfService http://swagger.io/terms/

// @contact.name   Joseph Abah
// @contact.url    http://linkedin.com/in/abahjoseph
// @contact.email  no-email@no-email

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @schemas http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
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

	ctx := context.Background()

	eventPublisher, err := events.NewEventPublisher(ctx, &cfg.AWS)
	if err != nil {
		log.Error().Err(err).Msg("failed to create event publisher")
		return
	}

	db.Logger.Info(context.Background(), "testing")
	gin.SetMode(cfg.Server.GinMode)

	log.Info().Msg("Starting Server")

	// Services Init

	authService := services.NewAuthService(db, cfg, eventPublisher)
	userService := services.NewUserService(db)
	productService := services.NewProductService(db)
	cartService := services.NewCartService(db)
	orderService := services.NewOrderService(db)

	var uploadProvider interfaces.UploadProvider
	switch cfg.Upload.UploadProvider {
	case "local":
		uploadProvider = providers.NewLocalUploadProvider(cfg.Upload.Path)
	case "s3":
		uploadProvider = providers.NewS3Provider(cfg)
	default:
		panic("upload provider not supported")
	}
	uploadService := services.NewUploadService(uploadProvider)

	server := server.New(cfg, db, &log, authService, userService, productService, uploadService, cartService, orderService)

	router := server.SetupRoutes()

	httpserver := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	quit := make(chan os.Signal, 1)

	go func() {
		log.Info().Str("port", cfg.Server.Port).Msg("Starting Http Server.")
		if err := httpserver.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("Failed to start the server.")
		}
	}()

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting the Server Down...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

	defer cancel()

	if err := httpserver.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown the server.")
		return
	}

}
