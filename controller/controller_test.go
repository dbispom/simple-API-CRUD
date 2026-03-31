package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"project/controller"
	"project/model"
	"project/repository"
	"project/router"
)

func TestMain(m *testing.M) {
	// Setup repository for tests
	repo := &repository.ProductRepositoryImpl{}
	controller.SetProductRepository(repo)
	m.Run()
}

func TestGetProducts(t *testing.T) {
	// Test GET /products endpoint
	// Verifies that all products are returned with status 200
	r := router.SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var products model.Products
	err := json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.Greater(t, len(products), 0)
}

func TestGetProduct(t *testing.T) {
	// Test GET /products/:id endpoint
	// Tests retrieving existing and non-existing products
	r := router.SetupRouter()

	// Test existing product
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var product model.Product
	err := json.Unmarshal(w.Body.Bytes(), &product)
	assert.NoError(t, err)
	assert.Equal(t, 1, product.ID)

	// Test non-existing product
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/products/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	// Test invalid ID
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/products/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateProduct(t *testing.T) {
	// Test POST /products endpoint
	// Verifies that a new product can be created via HTTP request
	r := router.SetupRouter()

	newProduct := model.Product{
		Name:           "Test Create",
		ImageURL:       "http://example.com/create.jpg",
		Description:    "Create test",
		Price:          25.99,
		Rating:         "4.2",
		Specifications: "Create specs",
	}
	body, _ := json.Marshal(newProduct)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var created model.Product
	err := json.Unmarshal(w.Body.Bytes(), &created)
	assert.NoError(t, err)
	assert.Greater(t, created.ID, 0)
	assert.Equal(t, "Test Create", created.Name)

	// Clean up: delete the created product
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", "/products/"+strconv.Itoa(created.ID), nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test validation: empty name
	invalidProduct := model.Product{
		Name:  "",
		Price: 10.99,
	}
	body, _ = json.Marshal(invalidProduct)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Test validation: negative price
	invalidProduct2 := model.Product{
		Name:  "Test",
		Price: -5.99,
	}
	body, _ = json.Marshal(invalidProduct2)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Clean up
	// Note: In a real test, you might want to delete, but for simplicity, assume it's ok
}

func TestUpdateProduct(t *testing.T) {
	// Test PUT /products/:id endpoint
	// Verifies that an existing product can be updated via HTTP request
	r := router.SetupRouter()

	// First create a product
	newProduct := model.Product{
		Name:           "Test Update",
		ImageURL:       "http://example.com/update.jpg",
		Description:    "Update test",
		Price:          35.99,
		Rating:         "4.3",
		Specifications: "Update specs",
	}
	body, _ := json.Marshal(newProduct)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var created model.Product
	json.Unmarshal(w.Body.Bytes(), &created)

	// Now update it
	updatedProduct := model.Product{
		Name:           "Updated Name",
		ImageURL:       "http://example.com/updated.jpg",
		Description:    "Updated desc",
		Price:          45.99,
		Rating:         "4.4",
		Specifications: "Updated specs",
	}
	body, _ = json.Marshal(updatedProduct)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/products/"+strconv.Itoa(created.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var updated model.Product
	err := json.Unmarshal(w.Body.Bytes(), &updated)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)

	// Test updating non-existing
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/products/999", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	// Test invalid ID
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/products/abc", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Test validation: empty name
	invalidProduct := model.Product{
		Name:  "",
		Price: 10.99,
	}
	body, _ = json.Marshal(invalidProduct)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/products/"+strconv.Itoa(created.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Clean up: delete the created product
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", "/products/"+strconv.Itoa(created.ID), nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDeleteProduct(t *testing.T) {
	// Test DELETE /products/:id endpoint
	// Verifies that a product can be deleted via HTTP request
	r := router.SetupRouter()

	// Create a product to delete
	newProduct := model.Product{
		Name:           "Test Delete",
		ImageURL:       "http://example.com/delete.jpg",
		Description:    "Delete test",
		Price:          55.99,
		Rating:         "4.1",
		Specifications: "Delete specs",
	}
	body, _ := json.Marshal(newProduct)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	var created model.Product
	json.Unmarshal(w.Body.Bytes(), &created)

	// Delete it
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", "/products/"+strconv.Itoa(created.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Test deleting non-existing
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", "/products/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	// Test invalid ID
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", "/products/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}