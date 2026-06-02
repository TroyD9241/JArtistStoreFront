package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jartiststore/backend/pkg/response"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func (h *HealthHandler) Health(c *gin.Context) {
	response.RespondOK(c, HealthResponse{
		Status:  "ok",
		Version: "1.0.0",
	})
}

func (h *HealthHandler) Ready(c *gin.Context) {
	// TODO: Add database connectivity check
	response.RespondOK(c, HealthResponse{
		Status:  "ready",
		Version: "1.0.0",
	})
}
