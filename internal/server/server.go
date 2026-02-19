package server

import (
	"fmt"
	"net/http"
	"time"

	"my-project/internal/config"
	"my-project/internal/database"
	"my-project/internal/handler"
)

type Server struct {
	config      *config.Config
	db          database.Service
	userHandler *handler.UserHandler
	authHandler *handler.AuthHandler
}

func NewServer(
	cfg *config.Config,
	db database.Service,
	userHandler *handler.UserHandler,
	authHandler *handler.AuthHandler,
) *http.Server {
	s := &Server{
		config:      cfg,
		db:          db,
		userHandler: userHandler,
		authHandler: authHandler,
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.App.Port),
		Handler:      s.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
