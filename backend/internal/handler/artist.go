package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jartiststore/backend/internal/service"
	"github.com/jartiststore/backend/pkg/response"
	"github.com/jartiststore/backend/pkg/validator"
)

// ArtistHandler handles artist endpoints
type ArtistHandler struct {
	artistService *service.ArtistService
	validator     *validator.Validator
}

// NewArtistHandler creates a new artist handler
func NewArtistHandler(artistService *service.ArtistService) *ArtistHandler {
	return &ArtistHandler{
		artistService: artistService,
		validator:     validator.New(),
	}
}

// GetProfile handles GET /api/v1/artists/me
func (h *ArtistHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Unauthorized(c, "Not authenticated")
		return
	}

	id, err := uuid.Parse(userID.(string))
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	a, err := h.artistService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.InternalError(c, "Failed to get profile")
		return
	}
	if a == nil {
		response.NotFound(c, "Artist not found")
		return
	}

	a.PasswordHash = ""
	response.RespondOK(c, a)
}

// UpdateProfile handles PUT /api/v1/artists/me
func (h *ArtistHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Unauthorized(c, "Not authenticated")
		return
	}

	id, err := uuid.Parse(userID.(string))
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidateError(c, validator.FormatErrors(err))
		return
	}

	a, err := h.artistService.UpdateProfile(c.Request.Context(), id, &req)
	if err != nil {
		response.InternalError(c, "Failed to update profile")
		return
	}

	a.PasswordHash = ""
	response.RespondOK(c, a)
}

// GetPublicProfile handles GET /api/v1/store/artists/:slug
func (h *ArtistHandler) GetPublicProfile(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		response.BadRequest(c, "Slug is required")
		return
	}

	a, err := h.artistService.GetBySlug(c.Request.Context(), slug)
	if err != nil {
		response.InternalError(c, "Failed to get artist")
		return
	}
	if a == nil {
		response.NotFound(c, "Artist not found")
		return
	}

	// Don't expose password or sensitive data
	a.PasswordHash = ""
	a.PayoutBankInfoEncrypted = nil

	response.RespondOK(c, a)
}

// ListArtists handles GET /api/v1/store/artists (public)
func (h *ArtistHandler) ListArtists(c *gin.Context) {
	artists, err := h.artistService.List(c.Request.Context(), 20, 0)
	if err != nil {
		response.InternalError(c, "Failed to list artists")
		return
	}

	// Strip sensitive data
	for _, a := range artists {
		a.PasswordHash = ""
		a.PayoutBankInfoEncrypted = nil
	}

	response.RespondOK(c, artists)
}