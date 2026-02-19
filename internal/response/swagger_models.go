// Package response provides API response handling utilities
package response

// Response is a generic API response model for Swagger documentation
// @Description API response
type Response struct {
	StatusCode int         `json:"statusCode" example:"200"`
	Success    bool        `json:"success" example:"true"`
	Message    string      `json:"message,omitempty" example:"Operation successful"`
	Meta       *Meta       `json:"meta,omitempty"`
	Data       interface{} `json:"data,omitempty"`
}

// MessageResponse is a simple response with a message
// @Description Simple message response
type MessageResponse struct {
	Message string `json:"message" example:"Hello World"`
}

// HealthResponse is the status response for health check	
// @Description Health check status response
type HealthResponse struct {
	Message string `json:"message" example:"Welcome to GO Api"`
}

// NotFoundResponse is a response for non-existent routes
// @Description Not found message response
type NotFoundResponse struct {
	Message string `json:"message" example:"Api not found!!! Wrong url, there is no route in this url."`
}

// ErrorResponse is the error response model for Swagger documentation
// @Description API error response
type SwaggerErrorResponse struct {
	Success       bool        `json:"success" example:"false"`
	StatusCode    int         `json:"statusCode" example:"400"`
	Message       string      `json:"message" example:"Error message"`
	ErrorMessages interface{} `json:"errorMessages,omitempty"`
	Stack         string      `json:"stack,omitempty"`
}
