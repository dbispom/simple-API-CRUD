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

func TestNewAppRegistersRoutes(t *testing.T) {
	// Test that main application initialization registers expected routes
	r := newApp()

	routes := r.Routes()
	havePing := false
	haveGetProducts := false
	havePostProducts := false
	for _, route := range routes {
		switch route.Path {
		case "/ping":
			if route.Method == "GET" {
				havePing = true
			}
		case "/products":
			if route.Method == "GET" {
				haveGetProducts = true
			}
			if route.Method == "POST" {
				havePostProducts = true
			}
		}
	}

	assert.True(t, havePing)
	assert.True(t, haveGetProducts)
	assert.True(t, havePostProducts)
}
