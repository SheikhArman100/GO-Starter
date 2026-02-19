package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App   AppConfig
	DB    DBConfig
	SMTP  SMTPConfig
	JWT   JWTConfig
	OAuth OAuthConfig
}

type AppConfig struct {
	Env            string
	Port           int
	AppEnv         string
	AdminClientURL string
	AIURL          string
}

type DBConfig struct {
	Host         string
	Port         string
	Database     string
	Username     string
	Password     string
	RootPassword string
}

type SMTPConfig struct {
	From     string
	Password string
	Host     string
	Port     int
}

type JWTConfig struct {
	EmailVerifySecret       string
	EmailVerifyExpiresIn    int
	AccessTokenSecret       string
	AccessTokenExpiresIn    int
	RefreshTokenSecret      string
	RefreshTokenExpiresIn   int
	ForgetPasswordSecret    string
	ForgetPasswordExpiresIn int
}

type OAuthConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		App: AppConfig{
			Env:            getEnvOrFatal("ENV"),
			Port:           getEnvIntOrFatal("PORT"),
			AppEnv:         getEnvOrFatal("APP_ENV"),
			AdminClientURL: getEnvOrFatal("ADMIN_CLIENT_URL"),
			AIURL:          getEnvOrFatal("AI_URL"),
		},
		DB: DBConfig{
			Host:         getEnvOrFatal("DB_HOST"),
			Port:         getEnvOrFatal("DB_PORT"),
			Database:     getEnvOrFatal("DB_DATABASE"),
			Username:     getEnvOrFatal("DB_USERNAME"),
			Password:     getEnvOrFatal("DB_PASSWORD"),
			RootPassword: getEnvOrFatal("DB_ROOT_PASSWORD"),
		},
		SMTP: SMTPConfig{
			From:     getEnvOrFatal("SMTP_FROM"),
			Password: getEnvOrFatal("SMTP_PASSWORD"),
			Host:     getEnvOrFatal("SMTP_HOST"),
			Port:     getEnvIntOrFatal("SMTP_PORT"),
		},
		JWT: JWTConfig{
			EmailVerifySecret:       getEnvOrFatal("JWT_EMAIL_VERIFY_SECRET"),
			EmailVerifyExpiresIn:    getEnvIntOrFatal("JWT_EMAIL_VERIFY_EXPIRES_IN"),
			AccessTokenSecret:       getEnvOrFatal("JWT_ACCESS_TOKEN_SECRET"),
			AccessTokenExpiresIn:    getEnvIntOrFatal("JWT_ACCESS_TOKEN_EXPIRES_IN"),
			RefreshTokenSecret:      getEnvOrFatal("JWT_REFRESH_TOKEN_SECRET"),
			RefreshTokenExpiresIn:   getEnvIntOrFatal("JWT_REFRESH_TOKEN_EXPIRES_IN"),
			ForgetPasswordSecret:    getEnvOrFatal("JWT_FORGET_PASSWORD_SECRET"),
			ForgetPasswordExpiresIn: getEnvIntOrFatal("JWT_FORGET_PASSWORD_EXPIRES_IN"),
		},
		OAuth: OAuthConfig{
			GoogleClientID:     getEnvOrFatal("GOOGLE_CLIENT_ID"),
			GoogleClientSecret: getEnvOrFatal("GOOGLE_CLIENT_SECRET"),
			GoogleRedirectURL:  getEnvOrFatal("GOOGLE_REDIRECT_URL"),
		},
	}
}

func getEnvOrFatal(key string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		log.Fatalf("Fatal: Environment variable %s is required but missing from .env or environment", key)
	}
	return value
}

func getEnvIntOrFatal(key string) int {
	valueStr := getEnvOrFatal(key)
	if valueStr == "" {
		return 0
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Fatalf("Fatal: Environment variable %s must be an integer, got: %s", key, valueStr)
	}
	return value
}
