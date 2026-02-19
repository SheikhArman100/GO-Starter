package handler

import (
	"errors"
	"my-project/internal/domain"
	"my-project/internal/response"
	"my-project/internal/service"
	"my-project/internal/types"
	"my-project/internal/validation"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetProfile handles fetching the authenticated user's profile
// @Summary Get user profile
// @Description Fetch the authenticated user's profile information
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=model.User} "Profile retrieved successfully"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 404 {object} response.SwaggerErrorResponse "User not found"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	// Get user claims from context (set by auth middleware)
	userData, exists := c.Get("user")
	if !exists {
		response.ApiError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	claims, ok := userData.(jwt.MapClaims)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid user data format")
		return
	}

	// Extract user ID from claims
	userID := uint(claims["id"].(float64))

	// Fetch user via service
	user, err := h.userService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.ApiError(c, http.StatusNotFound, "User not found")
		return
	}

	// Send success response
	response.SendResponse(c, http.StatusOK, true, "Profile retrieved successfully", user, nil)
}

// UpdateProfile handles updating the authenticated user's profile
// @Summary Update user profile
// @Description Update the authenticated user's profile information
// @Tags user
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param name formData string false "User's name"
// @Param address formData string false "User's address"
// @Param city formData string false "User's city"
// @Param road formData string false "User's road"
// @Param file formData file false "User's profile file"
// @Success 200 {object} response.Response{data=model.User} "Profile updated successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid request data"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid validation data or file format"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/user/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	//get userinfo from context (set by auth middleware)
	userInterface, exist := c.Get("user")
	if !exist {
		response.ApiError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	// Type assertion to jwt.MapClaims
	userInfo, ok := userInterface.(jwt.MapClaims)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid user data format")
		return
	}

	// Safely extract user ID
	idFloat, ok := userInfo["id"].(float64)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "User ID not found or invalid")
		return
	}

	userID := uint(idFloat) // Convert float64 to uint

	//get request body from context (set by validation middleware)
	validatedRequest, exist := c.Get("validated")
	if !exist {
		response.ApiError(c, http.StatusInternalServerError, "Invalid request data")
		return
	}

	// Type assertion to UpdateProfileRequest
	req, ok := validatedRequest.(*validation.UpdateProfileRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid request data format")
		return
	}

	uploadDir := filepath.Join(".", "upload", "user") // Relative to project root

	// Call service
	updatedUser, err := h.userService.UpdateProfile(c.Request.Context(), userID, req, uploadDir)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidFile) {
			response.ApiError(c, http.StatusBadRequest, "Invalid file format. Please upload an image.")
			return
		}
		response.ApiError(c, http.StatusInternalServerError, "Failed to update profile: "+err.Error())
		return
	}

	response.SendResponse(c, http.StatusOK, true, "Profile updated successfully", updatedUser, nil)
}

// ListUsers handles fetching all users (Admin only)
// @Summary List all users
// @Description Fetch a list of all registered users with pagination and filtering
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param role query string false "Filter by role"
// @Param isVerified query bool false "Filter by verification status"
// @Param searchTerm query string false "Search by name, email, or phone"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param sortBy query string false "Field to sort by"
// @Param sortOrder query string false "Sort order (asc/desc)"
// @Success 200 {object} response.Response{data=types.PagedResponse[model.User]} "Users retrieved successfully"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 403 {object} response.SwaggerErrorResponse "Forbidden access"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/user [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	var filters types.UserFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		response.ApiError(c, http.StatusBadRequest, "Invalid query parameters", err.Error())
		return
	}

	result, err := h.userService.GetAllUsers(c.Request.Context(), filters)
	if err != nil {
		response.ApiError(c, http.StatusInternalServerError, "Failed to fetch users: "+err.Error())
		return
	}

	response.SendResponse(c, http.StatusOK, true, "Users retrieved successfully", result.Data, &response.Meta{
		Page:  result.Meta.Page,
		Limit: result.Meta.Limit,
		Count: int(result.Meta.Count),
	})
}

// GetUser handles fetching a single user by ID (Admin only)
// @Summary Get a single user
// @Description Fetch a single user's information by their ID
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path uint true "User ID"
// @Success 200 {object} response.Response{data=model.User} "User retrieved successfully"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 403 {object} response.SwaggerErrorResponse "Forbidden access"
// @Failure 404 {object} response.SwaggerErrorResponse "User not found"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/user/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	user, err := h.userService.GetUserByID(c.Request.Context(), uint(id))
	if err != nil {
		response.ApiError(c, http.StatusNotFound, "User not found")
		return
	}

	response.SendResponse(c, http.StatusOK, true, "User retrieved successfully", user, nil)
}

// AdminUpdateUser handles updating a user's details (Admin only)
// @Summary Admin update user
// @Description Update a user's email, phone number, and role
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path uint true "User ID"
// @Param request body validation.AdminUpdateUserRequest true "User update data"
// @Success 200 {object} response.Response{data=model.User} "User updated successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid request"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 403 {object} response.SwaggerErrorResponse "Forbidden access"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/user/{id} [put]
func (h *UserHandler) AdminUpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Retrieve validated data from context (if using validation middleware)
	validated, exists := c.Get("validated")
	if !exists {
		response.ApiError(c, http.StatusInternalServerError, "Validation data missing")
		return
	}

	req, ok := validated.(*validation.AdminUpdateUserRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid validation data")
		return
	}

	user, err := h.userService.AdminUpdateUser(c.Request.Context(), uint(id), req)
	if err != nil {
		response.ApiError(c, http.StatusInternalServerError, "Failed to update user: "+err.Error())
		return
	}

	response.SendResponse(c, http.StatusOK, true, "User updated successfully", user, nil)
}

// DeleteUser handles deleting a user record (Admin only)
// @Summary Delete user
// @Description Permanently delete a user record by ID
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path uint true "User ID"
// @Success 200 {object} response.Response "User deleted successfully"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 403 {object} response.SwaggerErrorResponse "Forbidden access"
// @Failure 404 {object} response.SwaggerErrorResponse "User not found"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/user/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.userService.DeleteUser(c.Request.Context(), uint(id)); err != nil {
		response.ApiError(c, http.StatusInternalServerError, "Failed to delete user: "+err.Error())
		return
	}

	response.SendResponse[any](c, http.StatusOK, true, "User deleted successfully", nil, nil)
}
