package server

import (
	"my-project/internal/middleware"
	"my-project/internal/model"
	"my-project/internal/validation"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.New()

	// Global middleware
	r.Use(middleware.RequestID())
	r.Use(middleware.RealIP())
	r.Use(middleware.Recoverer())
	r.Use(middleware.LoggerMiddleware())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Add your frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true, // Enable cookies/auth
	}))

	// Add database middleware
	r.Use(middleware.DatabaseMiddleware(s.db))

	// Add config middleware
	r.Use(middleware.ConfigMiddleware(s.config))

	r.GET("/", s.Hello)

	r.GET("/health", s.Health)

	//all routes for v1
	v1 := r.Group("/api/v1")
	{
		// Initialize handlers
		authHandler := s.authHandler
		userHandler := s.userHandler

		// Auth routes
		auth := v1.Group("/auth")
		{
			//sign up route
			auth.POST("/signup", middleware.BindAndValidate[validation.SignUpRequest](validator.New()), authHandler.SignUp)
			//verify email route
			auth.PUT("/verify-email/:token", authHandler.VerifyEmail)
			//sign in route
			auth.POST("/signin", middleware.BindAndValidate[validation.SignInRequest](validator.New()), authHandler.SignIn)
			//update token route
			auth.GET("/update-token", authHandler.UpdateToken)
			//sign out route
			auth.POST("/signout", authHandler.SignOut)
			//user details from token
			auth.GET("/user", authHandler.UserDetails)
			//Google OAuth routes
			auth.GET("/google/signin", authHandler.GoogleSignIn)
			auth.GET("/google/callback", authHandler.GoogleCallback)
			//password management routes
			auth.POST("/forget-password", middleware.BindAndValidate[validation.ForgetPasswordRequest](validator.New()), authHandler.ForgetPassword)
			auth.POST("/reset-password", middleware.BindAndValidate[validation.ResetPasswordRequest](validator.New()), authHandler.ResetPassword)
			auth.POST("/change-password", middleware.AuthMiddleware(), middleware.BindAndValidate[validation.ChangePasswordRequest](validator.New()), authHandler.ChangePassword)
		}

		// User routes
		user := v1.Group("/user")
		{
			// Protected profile route
			user.GET("/profile", middleware.AuthMiddleware(), userHandler.GetProfile)
			// Protected update profile route
			user.PUT("/profile", middleware.AuthMiddleware(), middleware.BindAndValidate[validation.UpdateProfileRequest](validator.New()), userHandler.UpdateProfile)

			// Admin user management routes
			user.GET("/", middleware.AuthMiddleware(string(model.RoleAdmin)), userHandler.ListUsers)
			user.GET("/:id", middleware.AuthMiddleware(string(model.RoleAdmin)), userHandler.GetUser)
			user.PUT("/:id", middleware.AuthMiddleware(string(model.RoleAdmin)), middleware.BindAndValidate[validation.AdminUpdateUserRequest](validator.New()), userHandler.AdminUpdateUser)
			user.DELETE("/:id", middleware.AuthMiddleware(string(model.RoleAdmin)), userHandler.DeleteUser)
		}

	}

	// Swagger documentation endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	//This route will catch the error if user hits a route that does not exist in our api.
	r.NoRoute(s.NoRoute)

	return r
}

// Hello handles the GET request for root endpoint
// @Summary Root endpoint
// @Description Returns a simple hello world message
// @Tags global
// @Produce json
// @Success 200 {object} response.MessageResponse
// @Router / [get]
func (s *Server) Hello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Hello World"})
}

// Health handles the GET request for health endpoint
// @Summary Health check endpoint
// @Description Returns the status of the API
// @Tags global
// @Produce json
// @Success 200 {object} response.HealthResponse
// @Router /health [get]
func (s *Server) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Welcome to GO Api"})
}

// NoRoute handles the request when no route matches
// @Summary No route found
// @Description Returns a 404 error message for non-existent routes
// @Tags global
// @Produce json
// @Success 404 {object} response.NotFoundResponse
// @Router /any-non-existent-path [get]
func (s *Server) NoRoute(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"message": "Api not found!!! Wrong url, there is no route in this url."})
}
