package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"project/model"
)

func TestLoadProducts(t *testing.T) {
	// Test loading all products from database.json
	// Verifies that products can be loaded without error and returns a non-empty slice
	repo := &ProductRepositoryImpl{}
	products, err := repo.LoadProducts()
	assert.NoError(t, err)
	assert.NotNil(t, products)
	assert.Greater(t, len(products), 0)
}

func TestGetProductByID(t *testing.T) {
	// Test retrieving a product by ID
	// Tests both existing and non-existing product scenarios
	repo := &ProductRepositoryImpl{}
	// Test existing product
	product, err := repo.GetProductByID(1)
	assert.NoError(t, err)
	assert.NotNil(t, product)
	assert.Equal(t, 1, product.ID)

	// Test non-existing product
	product, err = repo.GetProductByID(999)
	assert.Error(t, err)
	assert.Nil(t, product)
}

func TestCreateProduct(t *testing.T) {
	// Test creating a new product
	// Verifies that a new product is assigned an ID and saved to the database
	repo := &ProductRepositoryImpl{}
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
	repo := &ProductRepositoryImpl{}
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
	repo := &ProductRepositoryImpl{}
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
	// Test saving products to database.json
	// Verifies that the save operation works and data can be reloaded
	repo := &ProductRepositoryImpl{}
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