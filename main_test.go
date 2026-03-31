package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"project/router"
)

func TestPingRoute(t *testing.T) {
	// Test the /ping endpoint
	// Verifies that the ping route returns status 200 and "pong" message
	r := router.SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, `{"message":"pong"}`, w.Body.String())
}

func TestRootRoute(t *testing.T) {
	// Test the root / endpoint
	// Verifies that the root route returns status 200 and welcome message
	r := router.SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, `{"message":"Hello from GO!"}`, w.Body.String())
}
