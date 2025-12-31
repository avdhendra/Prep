package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// envelope type for success
type successEnvelope struct {
	Data any `json:"data"`
}

// envelope type for error
type errorEnvelope struct {
	Error string `json:"error"`
}

// Write a success JSON response with data
func(app application) Success(c *gin.Context, status int, data any) {
	c.JSON(status, successEnvelope{Data: data})
}

// Write a generic error JSON response
func Error(c *gin.Context, status int, msg string) {
	c.JSON(status, errorEnvelope{Error: msg})
	c.Abort()
}

// Specific helpers for common HTTP errors
func(app application) InternalError(c *gin.Context, err error) {
	// You may log here or externally
	c.Error(err) // optional: Gin logs it
	Error(c, http.StatusInternalServerError, "the server encountered a problem")
}

