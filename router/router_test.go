package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupRouterPingRoute(t *testing.T) {
	r := SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, `{"message":"pong"}`, w.Body.String())
}

func TestSetupRouterRecoveryMiddleware(t *testing.T) {
	r := SetupRouter()
	r.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/panic", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"error":"Internal server error"}`, w.Body.String())
}

func TestSetupRouterRegistersProductRoutes(t *testing.T) {
	r := SetupRouter()
	routes := r.Routes()

	haveGetProducts := false
	haveGetProduct := false
	havePostProducts := false
	havePutProduct := false
	haveDeleteProduct := false
	for _, route := range routes {
		switch route.Path {
		case "/products":
			if route.Method == "GET" {
				haveGetProducts = true
			}
			if route.Method == "POST" {
				havePostProducts = true
			}
		case "/products/:id":
			switch route.Method {
			case "GET":
				haveGetProduct = true
			case "PUT":
				havePutProduct = true
			case "DELETE":
				haveDeleteProduct = true
			}
		}
	}

	assert.True(t, haveGetProducts)
	assert.True(t, haveGetProduct)
	assert.True(t, havePostProducts)
	assert.True(t, havePutProduct)
	assert.True(t, haveDeleteProduct)
}
