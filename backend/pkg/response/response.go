package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents a standard API response
type Response struct {
	Data interface{}      `json:"data,omitempty"`
	Meta interface{}      `json:"meta,omitempty"`
	Error *ErrorResponse  `json:"error,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// RespondOK sends a successful response with data
func RespondOK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Data: data,
	})
}

// RespondOKWithMeta sends a successful response with data and metadata
func RespondOKWithMeta(c *gin.Context, data interface{}, meta interface{}) {
	c.JSON(http.StatusOK, Response{
		Data: data,
		Meta: meta,
	})
}

// RespondCreated sends a 201 response
func RespondCreated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Data: data,
	})
}

// RespondNoContent sends a 204 response
func RespondNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// RespondError sends an error response
func RespondError(c *gin.Context, code string, message string, status int) {
	c.JSON(status, Response{
		Error: &ErrorResponse{
			Code:    code,
			Message: message,
		},
	})
}

// BadRequest sends a 400 error
func BadRequest(c *gin.Context, message string) {
	RespondError(c, "BAD_REQUEST", message, http.StatusBadRequest)
}

// Unauthorized sends a 401 error
func Unauthorized(c *gin.Context, message string) {
	RespondError(c, "UNAUTHORIZED", message, http.StatusUnauthorized)
}

// Forbidden sends a 403 error
func Forbidden(c *gin.Context, message string) {
	RespondError(c, "FORBIDDEN", message, http.StatusForbidden)
}

// NotFound sends a 404 error
func NotFound(c *gin.Context, message string) {
	RespondError(c, "NOT_FOUND", message, http.StatusNotFound)
}

// Conflict sends a 409 error
func Conflict(c *gin.Context, message string) {
	RespondError(c, "CONFLICT", message, http.StatusConflict)
}

// InternalError sends a 500 error
func InternalError(c *gin.Context, message string) {
	RespondError(c, "INTERNAL_ERROR", message, http.StatusInternalServerError)
}

// ValidateError sends a 422 error for validation failures
func ValidateError(c *gin.Context, message string) {
	RespondError(c, "VALIDATION_ERROR", message, http.StatusUnprocessableEntity)
}