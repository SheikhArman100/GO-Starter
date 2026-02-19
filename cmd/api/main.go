package main

// @title           My Project API
// @version         1.0
// @description     This is a sample server for My Project API.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT token.

import (
	"context"
	"log"
	"net/http"

	"os"
	"os/signal"
	"syscall"
	"time"

	_ "my-project/docs" // Import generated Swagger docs
	"my-project/internal/config"
	"my-project/internal/database"
	"my-project/internal/handler"
	"my-project/internal/logger"
	"my-project/internal/repository"
	"my-project/internal/server"
	"my-project/internal/service"

	"go.uber.org/zap"
)

func main() {
	// Initialize config
	cfg := config.Load()

	// Initialize logger
	if err := logger.InitLoggers(); err != nil {
		log.Fatalf("Failed to initialize loggers: %v", err)
	}

	// Initialize dependencies
	dbService := database.New(cfg.DB)
	gormDB := dbService.DB()

	// Repositories
	userRepo := repository.NewUserRepository(gormDB)
	authRepo := repository.NewAuthRepository(gormDB)

	// Services
	userService := service.NewUserService(userRepo, logger.AppLogger, gormDB)
	authService := service.NewAuthService(userRepo, authRepo, logger.AppLogger, gormDB, cfg)

	// Handlers
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)

	server := server.NewServer(cfg, dbService, userHandler, authHandler)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.AppLogger.Info("Server starting",
			zap.String("address", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.AppLogger.Fatal("Server failed to start",
				zap.Error(err))
		}
	}()

	<-quit
	logger.AppLogger.Info("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.AppLogger.Fatal("Server forced to shutdown",
			zap.Error(err))
	}

	logger.AppLogger.Info("Server exited properly")
}
