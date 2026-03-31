package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"project/model"
	"project/repository"
)

func useTestDBFile(t *testing.T) {
	t.Helper()
	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("controller_test_db_%d.json", time.Now().UnixNano()))
	oldDB := repository.DBFile
	repository.DBFile = tmpFile
	t.Cleanup(func() {
		repository.DBFile = oldDB
		os.Remove(tmpFile)
	})
}

type failingRepo struct{}

func (r *failingRepo) LoadProducts() (model.Products, error) {
	return nil, errors.New("repo failure")
}

func (r *failingRepo) GetProductByID(id int) (*model.Product, error) {
	return nil, errors.New("repo failure")
}

func (r *failingRepo) CreateProduct(product model.Product) (*model.Product, error) {
	return nil, errors.New("repo failure")
}

func (r *failingRepo) UpdateProduct(id int, product model.Product) (*model.Product, error) {
	return nil, errors.New("repo failure")
}

func (r *failingRepo) DeleteProduct(id int) error {
	return errors.New("repo failure")
}

func setupTestRouter(t *testing.T) *gin.Engine {
	useTestDBFile(t)
	repo := &repository.ProductRepositoryImpl{}
	SetProductRepository(repo)
	r := gin.Default()
	r.GET("/products", GetProducts)
	r.GET("/products/:id", GetProduct)
	r.POST("/products", CreateProduct)
	r.PUT("/products/:id", UpdateProduct)
	r.DELETE("/products/:id", DeleteProduct)
	return r
}

func TestGetProducts(t *testing.T) {
	// Test GET /products endpoint
	// Verifies that all products are returned with status 200
	r := setupTestRouter(t)

	repo := &repository.ProductRepositoryImpl{}
	_, err := repo.CreateProduct(model.Product{Name: "Seed Product", Price: 1.99})
	assert.NoError(t, err)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/products", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var products model.Products
	err = json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.Greater(t, len(products), 0)
}

func TestGetProduct(t *testing.T) {
	// Test GET /products/:id endpoint
	// Tests retrieving existing and non-existing products
	r := setupTestRouter(t)

	repo := &repository.ProductRepositoryImpl{}
	created, err := repo.CreateProduct(model.Product{Name: "Get Product", Price: 2.99})
	assert.NoError(t, err)

	// Test existing product
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", fmt.Sprintf("/products/%d", created.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var product model.Product
	err = json.Unmarshal(w.Body.Bytes(), &product)
	assert.NoError(t, err)
	assert.Equal(t, created.ID, product.ID)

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
	r := setupTestRouter(t)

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

func TestCreateProductInvalidJSON(t *testing.T) {
	r := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer([]byte(`{"name": "Test"`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateProductRepoError(t *testing.T) {
	useTestDBFile(t)
	SetProductRepository(&failingRepo{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/products", bytes.NewBuffer([]byte(`{"name":"Repo Test","price":9.99}`)))
	c.Request.Header.Set("Content-Type", "application/json")

	CreateProduct(c)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetProductsRepoError(t *testing.T) {
	useTestDBFile(t)
	SetProductRepository(&failingRepo{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/products", nil)

	GetProducts(c)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestUpdateProductInvalidJSON(t *testing.T) {
	r := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/products/1", bytes.NewBuffer([]byte(`{"name": "Test"`)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateProductRepoError(t *testing.T) {
	useTestDBFile(t)
	SetProductRepository(&failingRepo{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/products/1", bytes.NewBuffer([]byte(`{"name":"Repo Test","price":9.99}`)))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	UpdateProduct(c)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteProductRepoError(t *testing.T) {
	useTestDBFile(t)
	SetProductRepository(&failingRepo{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/products/1", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	DeleteProduct(c)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateProduct(t *testing.T) {
	// Test PUT /products/:id endpoint
	// Verifies that an existing product can be updated via HTTP request
	r := setupTestRouter(t)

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
	r := setupTestRouter(t)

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
