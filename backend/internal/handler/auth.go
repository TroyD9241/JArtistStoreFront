package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jartiststore/backend/internal/service"
	"github.com/jartiststore/backend/pkg/response"
	"github.com/jartiststore/backend/pkg/validator"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *service.AuthService
	validator   *validator.Validator
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   validator.New(),
	}
}

// Register handles POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidateError(c, validator.FormatErrors(err))
		return
	}

	result, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "email already registered" {
			response.Conflict(c, "Email already registered")
			return
		}
		response.InternalError(c, "Failed to register")
		return
	}

	// Don't return password hash
	result.User.PasswordHash = ""

	response.RespondCreated(c, result)
}

// Login handles POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidateError(c, validator.FormatErrors(err))
		return
	}

	result, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		response.Unauthorized(c, "Invalid email or password")
		return
	}

	// Don't return password hash
	result.User.PasswordHash = ""

	response.RespondOK(c, result)
}

// Refresh handles POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		response.Unauthorized(c, "Not authenticated")
		return
	}

	result, err := h.authService.RefreshToken(c.Request.Context(), userID.(string))
	if err != nil {
		response.InternalError(c, "Failed to refresh token")
		return
	}

	response.RespondOK(c, result)
}

// Me handles GET /api/v1/artists/me (getting current user)
func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Unauthorized(c, "Not authenticated")
		return
	}

	// Get artist from service
	// Note: This will be implemented in the artist handler
	// For now, just return the user info from token
	response.RespondOK(c, gin.H{
		"userId": userID,
	})
}