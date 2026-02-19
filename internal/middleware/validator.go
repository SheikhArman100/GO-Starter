package middleware

import (
	"net/http"

	"my-project/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// BindAndValidate creates a middleware to bind and validate the request body against a generic schema T.
// It ensures a new instance of T is created for every request, preventing concurrency issues.
func BindAndValidate[T any](validate *validator.Validate) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req T

		// Bind request to schema (handles JSON, Form, etc. based on Content-Type)
		if err := c.ShouldBind(&req); err != nil {
			response.ApiError(c, http.StatusBadRequest, "Invalid request payload", err.Error())
			return
		}

		// Validate schema
		if err := validate.Struct(req); err != nil {
			response.ApiError(c, http.StatusBadRequest, "Validation failed", err.Error())
			return
		}

		// Store pointer to validated schema in context for handler
		c.Set("validated", &req)
		c.Next()
	}
}
