package handler

import (
	"fmt"
	"net/http"

	"my-project/internal/domain"
	"my-project/internal/response"
	"my-project/internal/service"
	"my-project/internal/validation"

	"errors"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// SignUp handles user registration
// @Summary Register a new user
// @Description Register a new user with email, password, name, phone number, and optional profile image
// @Tags auth
// @Accept multipart/form-data
// @Produce json
// @Param name formData string true "User's full name"
// @Param email formData string true "User's email address"
// @Param phone_number formData string true "User's phone number"
// @Param password formData string true "User's password (min 6 characters)"
// @Param image formData file false "User's profile image"
// @Success 201 {object} response.Response "User registered successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Validation error"
// @Failure 422 {object} response.SwaggerErrorResponse "Email or phone number already exists"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/signup [post]
func (h *AuthHandler) SignUp(c *gin.Context) {
	// Get validated schema from context
	validated, exists := c.Get("validated")
	if !exists {
		response.ApiError(c, http.StatusInternalServerError, "Validation data missing")
		return
	}
	req, ok := validated.(*validation.SignUpRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid validation data")
		return
	}

	user, err := h.authService.SignUp(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrEmailConflict) {
			response.ApiError(c, http.StatusUnprocessableEntity, "Email or phone number already exists")
			return
		}
		if errors.Is(err, domain.ErrInvalidFile) {
			response.ApiError(c, http.StatusBadRequest, "Invalid file format. Please upload an image.")
			return
		}
		response.ApiError(c, http.StatusInternalServerError, "Failed to register new user: "+err.Error())
		return
	}

	// Send success response
	response.SendResponse(c, http.StatusCreated, true, "User registered successfully", gin.H{
		"user_id": user.ID,
	}, nil)
}

// VerifyEmail handles email verification
// @Summary Verify user email
// @Description Verify a user's email address using the token sent to their email
// @Tags auth
// @Accept json
// @Produce json
// @Param token path string true "Email verification token"
// @Success 200 {object} response.Response "Email verified successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid or expired verification token"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/verify-email/{token} [put]
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Param("token")

	if token == "" {
		response.ApiError(c, http.StatusBadRequest, "Verification token is required")
		return
	}

	user, err := h.authService.VerifyEmail(c.Request.Context(), token)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Send success response
	response.SendResponse(c, http.StatusOK, true, "Email verified successfully", gin.H{
		"user_id": user.ID,
	}, nil)
}

// SignIn handles user authentication
// @Summary Authenticate a user
// @Description Authenticate a user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body validation.SignInRequest true "User credentials"
// @Success 200 {object} response.Response "Sign in successful"
// @Failure 400 {object} response.SwaggerErrorResponse "Validation error"
// @Failure 401 {object} response.SwaggerErrorResponse "Invalid email or password"
// @Failure 403 {object} response.SwaggerErrorResponse "Email not verified"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/signin [post]
func (h *AuthHandler) SignIn(c *gin.Context) {
	// Get validated schema from context
	validated, exists := c.Get("validated")
	if !exists {
		response.ApiError(c, http.StatusInternalServerError, "Validation data missing")
		return
	}
	req, ok := validated.(*validation.SignInRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid validation data")
		return
	}

	accessToken, refreshToken, refreshExpiresIn, err := h.authService.SignIn(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			response.ApiError(c, http.StatusUnauthorized, "Invalid email or password")
		case errors.Is(err, domain.ErrUnverifiedEmail):
			response.ApiError(c, http.StatusForbidden, "Please verify your email before signing in")
		default:
			response.ApiError(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	// Set refresh token in cookies
	c.SetCookie("GO_JWT", refreshToken, int(refreshExpiresIn), "/", "", false, true)

	// Send success response with tokens
	response.SendResponse(c, http.StatusOK, true, "Sign in successful", gin.H{
		"access_token": accessToken,
	}, nil)
}

// UpdateToken refreshes the access token using the refresh token
// @Summary Refresh access token
// @Description Get a new access token using the refresh token stored in cookies
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]string} "Token updated successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid or expired refresh token"
// @Failure 401 {object} response.SwaggerErrorResponse "Please sign in first"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/update-token [get]
func (h *AuthHandler) UpdateToken(c *gin.Context) {
	// Get refresh token from cookies
	refreshToken, err := c.Cookie("GO_JWT")
	if err != nil {
		response.ApiError(c, http.StatusUnauthorized, "Please sign in first")
		return
	}

	accessToken, newRefreshToken, _, refreshExpiresIn, err := h.authService.UpdateToken(c.Request.Context(), refreshToken)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Set new refresh token in cookies
	c.SetCookie("GO_JWT", newRefreshToken, int(refreshExpiresIn), "/", "", false, true)

	// Send success response with tokens
	response.SendResponse(c, http.StatusOK, true, "Token updated successfully", gin.H{
		"access_token": accessToken,
	}, nil)
}

// SignOut handles user sign out
// @Summary Sign out a user
// @Description Sign out a user by invalidating their refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "Sign out successful"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid or expired refresh token"
// @Failure 401 {object} response.SwaggerErrorResponse "Please sign in first"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/signout [post]
func (h *AuthHandler) SignOut(c *gin.Context) {
	// Get refresh token from cookies
	refreshToken, err := c.Cookie("GO_JWT")
	if err != nil {
		response.ApiError(c, http.StatusUnauthorized, "Please sign in first")
		return
	}

	if err := h.authService.SignOut(c.Request.Context(), refreshToken); err != nil {
		// Log error but generally consider sign out successful from client perspective
		// or return specific error if token invalid
		response.ApiError(c, http.StatusInternalServerError, "Failed to sign out: "+err.Error())
		return
	}

	// Clear the refresh token cookie
	c.SetCookie("GO_JWT", "", -1, "/", "", false, true)
	fmt.Println("Sign out successful")

	// Send success response
	response.SendResponse(c, http.StatusOK, true, "Sign out successful", map[string]interface{}(nil), nil)
}

// GoogleSignIn initiates the Google OAuth2 flow
// @Summary Initiate Google OAuth sign-in
// @Description Redirects the user to Google's OAuth consent page
// @Tags auth
// @Accept json
// @Produce json
// @Success 307 {string} string "Redirects to Google's consent page"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/google/signin [get]
func (h *AuthHandler) GoogleSignIn(c *gin.Context) {
	url, state := h.authService.GoogleSignInURL()

	// Store state in cookie
	c.SetCookie("oauth_state", state, 600, "/", "", false, true)

	fmt.Println("Redirecting to Google OAuth2 consent page...", url)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// GoogleCallback handles the callback from Google
// @Summary Handle Google OAuth callback
// @Description Process the callback from Google OAuth and authenticate the user
// @Tags auth
// @Accept json
// @Produce json
// @Param state query string true "OAuth state parameter"
// @Param code query string true "OAuth authorization code"
// @Success 200 {object} response.Response{data=map[string]interface{}} "Google sign in successful"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid state parameter or missing code"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/google/callback [get]
func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	// Get state from cookie
	cookieState, err := c.Cookie("oauth_state")
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, "State cookie not found")
		return
	}

	state := c.Query("state")
	code := c.Query("code")

	accessToken, refreshToken, _, refreshExpiresIn, user, err := h.authService.GoogleCallback(c.Request.Context(), state, code, cookieState)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Set refresh token in cookies
	c.SetCookie("GO_JWT", refreshToken, int(refreshExpiresIn), "/", "", false, true)

	// Send success response
	response.SendResponse(c, http.StatusOK, true, "Google sign in successful", gin.H{
		"access_token": accessToken,
		"user_id":      user.ID,
	}, nil)
}

// UserDetails retrieves user information from the refresh token
// @Summary Get user details
// @Description Retrieve user ID, role, and email from the refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]interface{}} "User details retrieved successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Invalid or expired refresh token"
// @Failure 401 {object} response.SwaggerErrorResponse "Please sign in first"
// @Router /api/v1/auth/user [get]
func (h *AuthHandler) UserDetails(c *gin.Context) {
	// Get refresh token from cookies
	refreshToken, err := c.Cookie("GO_JWT")
	if err != nil {
		response.ApiError(c, http.StatusUnauthorized, "Please sign in first")
		return
	}

	userID, role, email, err := h.authService.UserDetails(c.Request.Context(), refreshToken)
	if err != nil {
		response.ApiError(c, http.StatusBadRequest, err.Error())
		return
	}

	//send success response
	response.SendResponse(c, http.StatusOK, true, "User details retrieved successfully", gin.H{
		"user_id": userID,
		"role":    role,
		"email":   email,
	}, nil)
}

// ForgetPassword handles password reset request
// @Summary Request password reset
// @Description Send a password reset email with a token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body validation.ForgetPasswordRequest true "Email address"
// @Success 200 {object} response.MessageResponse "Password reset email sent successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Validation error"
// @Failure 404 {object} response.SwaggerErrorResponse "User not found"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/forget-password [post]
func (h *AuthHandler) ForgetPassword(c *gin.Context) {
	// Get validated schema from context
	validated, exists := c.Get("validated")
	if !exists {
		response.ApiError(c, http.StatusInternalServerError, "Validation data missing")
		return
	}
	req, ok := validated.(*validation.ForgetPasswordRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid validation data")
		return
	}

	// Call service
	if err := h.authService.ForgetPassword(c.Request.Context(), req); err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			response.ApiError(c, http.StatusNotFound, "User not found")
			return
		}
		response.ApiError(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SendResponse(c, http.StatusOK, true, "Password reset email sent successfully", struct{}{}, nil)
}

// ResetPassword handles password reset with token
// @Summary Reset password
// @Description Reset user password using the token from email
// @Tags auth
// @Accept json
// @Produce json
// @Param request body validation.ResetPasswordRequest true "Reset password data"
// @Success 200 {object} response.MessageResponse "Password reset successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Validation error"
// @Failure 401 {object} response.SwaggerErrorResponse "Invalid or expired token"
// @Failure 404 {object} response.SwaggerErrorResponse "User not found"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	// Get validated schema from context
	validated, exists := c.Get("validated")
	if !exists {
		response.ApiError(c, http.StatusInternalServerError, "Validation data missing")
		return
	}
	req, ok := validated.(*validation.ResetPasswordRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid validation data")
		return
	}

	// Call service
	if err := h.authService.ResetPassword(c.Request.Context(), req); err != nil {
		if errors.Is(err, domain.ErrInvalidToken) {
			response.ApiError(c, http.StatusUnauthorized, "Invalid or expired token")
			return
		}
		if errors.Is(err, domain.ErrUserNotFound) {
			response.ApiError(c, http.StatusNotFound, "User not found")
			return
		}
		response.ApiError(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SendResponse(c, http.StatusOK, true, "Password reset successfully", struct{}{}, nil)
}

// ChangePassword handles password change for authenticated users
// @Summary Change password
// @Description Change password for the authenticated user
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body validation.ChangePasswordRequest true "Password change data"
// @Success 200 {object} response.MessageResponse "Password changed successfully"
// @Failure 400 {object} response.SwaggerErrorResponse "Validation error"
// @Failure 401 {object} response.SwaggerErrorResponse "Unauthorized access"
// @Failure 403 {object} response.SwaggerErrorResponse "Incorrect old password"
// @Failure 404 {object} response.SwaggerErrorResponse "User not found"
// @Failure 500 {object} response.SwaggerErrorResponse "Internal server error"
// @Router /api/v1/auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	// Get user claims from context (set by auth middleware)
	userData, exists := c.Get("user")
	if !exists {
		response.ApiError(c, http.StatusUnauthorized, "Unauthorized access")
		return
	}

	claims, ok := userData.(jwt.MapClaims)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid session data")
		return
	}

	userID := uint(claims["id"].(float64))

	// Get validated schema from context
	validated, exists := c.Get("validated")
	if !exists {
		response.ApiError(c, http.StatusInternalServerError, "Validation data missing")
		return
	}
	req, ok := validated.(*validation.ChangePasswordRequest)
	if !ok {
		response.ApiError(c, http.StatusInternalServerError, "Invalid validation data")
		return
	}

	// Call service
	if err := h.authService.ChangePassword(c.Request.Context(), userID, req); err != nil {
		if errors.Is(err, domain.ErrIncorrectPassword) {
			response.ApiError(c, http.StatusForbidden, "Incorrect old password")
			return
		}
		if errors.Is(err, domain.ErrUserNotFound) {
			response.ApiError(c, http.StatusNotFound, "User not found")
			return
		}
		response.ApiError(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SendResponse(c, http.StatusOK, true, "Password changed successfully", struct{}{}, nil)
}
