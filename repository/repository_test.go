package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"project/model"
)

func newTestRepo(t *testing.T) *ProductRepositoryImpl {
	t.Helper()
	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("repo_test_db_%d.json", time.Now().UnixNano()))
	oldDB := DBFile
	DBFile = tmpFile
	t.Cleanup(func() {
		DBFile = oldDB
		os.Remove(tmpFile)
	})
	return &ProductRepositoryImpl{}
}

func TestLoadProducts(t *testing.T) {
	// Test loading all products from a fresh temporary database file
	// Verifies that products can be loaded without error and returns an initialized slice
	repo := newTestRepo(t)
	products, err := repo.LoadProducts()
	assert.NoError(t, err)
	assert.NotNil(t, products)
	assert.Empty(t, products)
}

func TestLoadProductsInvalidJSON(t *testing.T) {
	// Test loading invalid JSON data returns a parse error
	repo := newTestRepo(t)
	err := os.WriteFile(DBFile, []byte("{invalid-json}"), 0644)
	assert.NoError(t, err)

	products, err := repo.LoadProducts()
	assert.Error(t, err)
	assert.Nil(t, products)
}

func TestLoadProductsInvalidPath(t *testing.T) {
	// Test loading data from an invalid path returns an open error
	oldDB := DBFile
	DBFile = os.TempDir()
	defer func() { DBFile = oldDB }()

	repo := &ProductRepositoryImpl{}
	products, err := repo.LoadProducts()
	assert.Error(t, err)
	assert.Nil(t, products)
}

func TestCreateProductLoadError(t *testing.T) {
	// Test CreateProduct error path when the repository file is invalid
	repo := newTestRepo(t)
	assert.NoError(t, os.WriteFile(DBFile, []byte("{invalid-json}"), 0644))

	created, err := repo.CreateProduct(model.Product{Name: "Bad Create", Price: 10.0})
	assert.Error(t, err)
	assert.Nil(t, created)
}

func TestCreateProductSaveError(t *testing.T) {
	repo := newTestRepo(t)
	oldWrite := writeFile
	writeFile = func(name string, data []byte, perm os.FileMode) error {
		return fmt.Errorf("save failure")
	}
	defer func() { writeFile = oldWrite }()

	created, err := repo.CreateProduct(model.Product{Name: "Bad Save", Price: 10.0})
	assert.Error(t, err)
	assert.Nil(t, created)
}

func TestUpdateProductNotFound(t *testing.T) {
	// Test updating a non-existing product returns an error
	repo := newTestRepo(t)
	updated, err := repo.UpdateProduct(999, model.Product{Name: "Missing", Price: 0})
	assert.Error(t, err)
	assert.Nil(t, updated)
}

func TestDeleteProductNotFound(t *testing.T) {
	// Test deleting a non-existing product returns an error
	repo := newTestRepo(t)
	err := repo.DeleteProduct(999)
	assert.Error(t, err)
}

func TestSaveProductsInvalidPath(t *testing.T) {
	// Test save error path when the target path is invalid
	oldDB := DBFile
	DBFile = os.TempDir()
	defer func() { DBFile = oldDB }()

	repo := &ProductRepositoryImpl{}
	err := repo.SaveProducts(model.Products{{ID: 1, Name: "Test"}})
	assert.Error(t, err)
}

func TestCreateProductWithExistingProducts(t *testing.T) {
	repo := newTestRepo(t)
	created1, err := repo.CreateProduct(model.Product{Name: "Product 1", Price: 10.0})
	assert.NoError(t, err)
	assert.Equal(t, 1, created1.ID)

	created2, err := repo.CreateProduct(model.Product{Name: "Product 2", Price: 20.0})
	assert.NoError(t, err)
	assert.Equal(t, 2, created2.ID)
}

func TestGetProductByID(t *testing.T) {
	// Test retrieving a product by ID
	// Tests both existing and non-existing product scenarios
	repo := newTestRepo(t)
	created, err := repo.CreateProduct(model.Product{Name: "GetByID Test", Price: 9.99})
	assert.NoError(t, err)
	assert.NotNil(t, created)

	product, err := repo.GetProductByID(created.ID)
	assert.NoError(t, err)
	assert.NotNil(t, product)
	assert.Equal(t, created.ID, product.ID)

	// Test non-existing product
	product, err = repo.GetProductByID(999)
	assert.Error(t, err)
	assert.Nil(t, product)
}

func TestGetProductByIDLoadError(t *testing.T) {
	repo := newTestRepo(t)
	assert.NoError(t, os.WriteFile(DBFile, []byte("{invalid-json}"), 0644))

	product, err := repo.GetProductByID(1)
	assert.Error(t, err)
	assert.Nil(t, product)
}

func TestUpdateProductLoadError(t *testing.T) {
	repo := newTestRepo(t)
	assert.NoError(t, os.WriteFile(DBFile, []byte("{invalid-json}"), 0644))

	updated, err := repo.UpdateProduct(1, model.Product{Name: "Bad", Price: 1.0})
	assert.Error(t, err)
	assert.Nil(t, updated)
}

func TestDeleteProductLoadError(t *testing.T) {
	repo := newTestRepo(t)
	assert.NoError(t, os.WriteFile(DBFile, []byte("{invalid-json}"), 0644))

	err := repo.DeleteProduct(1)
	assert.Error(t, err)
}

func TestCreateProduct(t *testing.T) {
	// Test creating a new product
	// Verifies that a new product is assigned an ID and saved to the database
	repo := newTestRepo(t)
	originalProducts, _ := repo.LoadProducts()
	newProduct := model.Product{
		Name:           "Test Product",
		ImageURL:       "http://example.com/test.jpg",
		Description:    "Test description",
		Price:          10.99,
		Rating:         "5.0",
		Specifications: "Test specs",
	}
	created, err := repo.CreateProduct(newProduct)
	assert.NoError(t, err)
	assert.NotNil(t, created)
	assert.Greater(t, created.ID, 0)

	// Verify it was added
	products, _ := repo.LoadProducts()
	assert.Equal(t, len(originalProducts)+1, len(products))

	// Clean up: remove the test product
	repo.DeleteProduct(created.ID)
}

func TestUpdateProduct(t *testing.T) {
	// Test updating an existing product
	// Verifies that product details can be updated and persisted
	repo := newTestRepo(t)
	// First create a product
	newProduct := model.Product{
		Name:           "Update Test",
		ImageURL:       "http://example.com/update.jpg",
		Description:    "Update description",
		Price:          20.99,
		Rating:         "4.0",
		Specifications: "Update specs",
	}
	created, _ := repo.CreateProduct(newProduct)

	// Update it
	updatedProduct := model.Product{
		Name:           "Updated Product",
		ImageURL:       "http://example.com/updated.jpg",
		Description:    "Updated description",
		Price:          30.99,
		Rating:         "4.5",
		Specifications: "Updated specs",
	}
	updated, err := repo.UpdateProduct(created.ID, updatedProduct)
	assert.NoError(t, err)
	assert.NotNil(t, updated)
	assert.Equal(t, "Updated Product", updated.Name)

	// Test updating non-existing
	_, err = repo.UpdateProduct(999, updatedProduct)
	assert.Error(t, err)

	// Clean up
	repo.DeleteProduct(created.ID)
}

func TestDeleteProduct(t *testing.T) {
	// Test deleting a product by ID
	// Verifies that products can be removed from the database
	repo := newTestRepo(t)
	// Create a product to delete
	newProduct := model.Product{
		Name:           "Delete Test",
		ImageURL:       "http://example.com/delete.jpg",
		Description:    "Delete description",
		Price:          15.99,
		Rating:         "3.5",
		Specifications: "Delete specs",
	}
	created, _ := repo.CreateProduct(newProduct)

	originalProducts, _ := repo.LoadProducts()

	// Delete it
	err := repo.DeleteProduct(created.ID)
	assert.NoError(t, err)

	// Verify it was deleted
	products, _ := repo.LoadProducts()
	assert.Equal(t, len(originalProducts)-1, len(products))

	// Test deleting non-existing
	err = repo.DeleteProduct(999)
	assert.Error(t, err)
}

func TestSaveProducts(t *testing.T) {
	// Test saving products to a temporary database file
	// Verifies that the save operation works and data can be reloaded
	repo := newTestRepo(t)
	originalProducts, _ := repo.LoadProducts()
	testProducts := model.Products{
		{ID: 1, Name: "Test1"},
		{ID: 2, Name: "Test2"},
	}
	err := repo.SaveProducts(testProducts)
	assert.NoError(t, err)

	// Verify
	loaded, _ := repo.LoadProducts()
	assert.Equal(t, len(testProducts), len(loaded))

	// Restore original
	repo.SaveProducts(originalProducts)
}
