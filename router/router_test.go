package router

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"project/auth"
	"project/controller"
	"project/model"
)

type fakeRepo struct{}

func (f *fakeRepo) LoadProducts() (model.Products, error) {
	return model.Products{{ID: 1, Name: "Fake Product"}}, nil
}

func (f *fakeRepo) GetProductByID(id int) (*model.Product, error) {
	if id == 1 {
		return &model.Product{ID: 1, Name: "Fake Product"}, nil
	}
	return nil, fmt.Errorf("product with ID %d not found", id)
}

func (f *fakeRepo) CreateProduct(product model.Product) (*model.Product, error) {
	product.ID = 1
	return &product, nil
}

func (f *fakeRepo) UpdateProduct(id int, product model.Product) (*model.Product, error) {
	product.ID = id
	return &product, nil
}

func (f *fakeRepo) DeleteProduct(id int) error {
	return nil
}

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

func TestLoginRouteReturnsToken(t *testing.T) {
	r := SetupRouter()
	loginBody := map[string]string{
		"username": "admin",
		"password": "password",
	}
	body, _ := json.Marshal(loginBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.NotEmpty(t, response["token"])

	token := response["token"]
	claims, err := auth.ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, "admin", claims.Username)
}

func TestRateLimitAppliesToPingEndpoint(t *testing.T) {
	r := SetupRouter()

	for i := 0; i < 5; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/ping", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.JSONEq(t, `{"error":"Too many requests"}`, w.Body.String())
}

func TestProductsRouteRequiresAuthentication(t *testing.T) {
	controller.SetProductRepository(&fakeRepo{})
	r := SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.JSONEq(t, `{"error":"Missing or invalid authorization header"}`, w.Body.String())
}

func TestProductsRouteAcceptsValidToken(t *testing.T) {
	controller.SetProductRepository(&fakeRepo{})
	okToken, err := auth.GenerateToken("admin")
	assert.NoError(t, err)

	r := SetupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products", nil)
	req.Header.Set("Authorization", "Bearer "+okToken)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `[
		{
			"id": 1,
			"name": "Fake Product",
			"image_url": "",
			"description": "",
			"price": 0,
			"rating": "",
			"specifications": ""
		}
	]`, w.Body.String())
}
