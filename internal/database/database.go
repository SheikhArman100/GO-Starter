package database

import (
	"fmt"
	"my-project/internal/config"
	"my-project/internal/logger"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger" // Renamed import to avoid conflict
)

// Service represents a service that interacts with a database.
type Service interface {
	// Health returns a map of health status information.
	Health() map[string]string

	// Close terminates the database connection.
	Close() error

	// DB returns the underlying GORM database instance.
	DB() *gorm.DB
}

// DB returns the underlying GORM database instance.
func (s *service) DB() *gorm.DB {
	return s.db
}

type service struct {
	db     *gorm.DB
	config config.DBConfig
}

var (
	dbInstance *service
)

func New(cfg config.DBConfig) Service {
	// Add startup logging
	logger.AppLogger.Info("Initializing database service",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("database", cfg.Database),
		zap.String("username", cfg.Username))

	// Reuse Connection
	if dbInstance != nil {
		logger.AppLogger.Info("Reusing existing database connection",
			zap.String("host", cfg.Host),
			zap.String("database", cfg.Database))
		return dbInstance
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	// Log connection attempt
	logger.AppLogger.Info("Attempting database connection",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port))

	// Create custom GORM logger
	customLogger := gormLogger.New( // Changed logger.New to gormLogger.New
		&GormWriter{config: cfg},
		gormLogger.Config{ // Changed logger.Config to gormLogger.Config
			SlowThreshold:             time.Second,
			LogLevel:                  gormLogger.Info, // Changed logger.Info to gormLogger.Info
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: customLogger,
	})
	if err != nil {
		logger.AppLogger.Fatal("Database connection failed",
			zap.Error(err),
			zap.String("host", cfg.Host),
			zap.String("port", cfg.Port),
			zap.String("database", cfg.Database))
	}

	// Log successful connection
	logger.AppLogger.Info("Database connection established",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("database", cfg.Database))

	// Log migration start
	logger.AppLogger.Info("Starting database migration")

	// Auto Migrate
	// Auto Migrate disabled in favor of manual migrations

	logger.AppLogger.Info("Database migration completed successfully",
		zap.String("database", cfg.Database))

	dbInstance = &service{
		db:     db,
		config: cfg,
	}
	return dbInstance
}

// Custom writer for GORM that uses our QueryLogger
type GormWriter struct {
	config config.DBConfig
}

func (w *GormWriter) Printf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	logger.QueryLogger.Info(msg,
		zap.String("timestamp", time.Now().Format(time.RFC3339)))
}

func (s *service) Health() map[string]string {
	stats := make(map[string]string)
	logger.AppLogger.Info("Performing database health check")

	sqlDB, err := s.db.DB()
	if err != nil {
		stats["status"] = "down"
		stats["error"] = fmt.Sprintf("db down: %v", err)
		logger.AppLogger.Error("Database health check failed - cannot get DB instance",
			zap.Error(err),
			zap.String("database", s.config.Database))
		return stats
	}

	if err := sqlDB.Ping(); err != nil {
		stats["status"] = "down"
		stats["error"] = fmt.Sprintf("db down: %v", err)
		logger.AppLogger.Error("Database health check failed - ping failed",
			zap.Error(err),
			zap.String("database", s.config.Database))
		return stats
	}

	stats["status"] = "up"
	stats["message"] = "Database connection is healthy"
	logger.AppLogger.Info("Database health check passed",
		zap.String("database", s.config.Database))
	return stats
}

func (s *service) Close() error {
	logger.AppLogger.Info("Initiating database connection closure")

	sqlDB, err := s.db.DB()
	if err != nil {
		logger.AppLogger.Error("Failed to get database instance for closure",
			zap.Error(err),
			zap.String("database", s.config.Database))
		return err
	}

	logger.AppLogger.Info("Attempting to close database connection",
		zap.String("database", s.config.Database))

	if err := sqlDB.Close(); err != nil {
		logger.AppLogger.Error("Failed to close database connection",
			zap.Error(err),
			zap.String("database", s.config.Database))
		return err
	}

	logger.AppLogger.Info("Database connection closed successfully",
		zap.String("database", s.config.Database))
	return nil
}
