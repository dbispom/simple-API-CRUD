package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProductString(t *testing.T) {
	// Test the String method of Product struct
	// Verifies that the product details are formatted correctly as a string
	product := Product{
		ID:             1,
		Name:           "Test Product",
		ImageURL:       "http://example.com/test.jpg",
		Description:    "Test description",
		Price:          10.99,
		Rating:         "5.0",
		Specifications: "Test specs",
	}

	expected := "ID: 1\nName: Test Product\nPrice: $10.99\nRating: 5.0\nDescription: Test description\nSpecifications: Test specs\nImage URL: http://example.com/test.jpg"
	actual := product.String()

	assert.Equal(t, expected, actual)
}

func TestProductsType(t *testing.T) {
	// Test the Products type (slice of Product)
	// Verifies that Products can be instantiated and accessed like a slice
	products := Products{
		{ID: 1, Name: "Product 1"},
		{ID: 2, Name: "Product 2"},
	}

	assert.Equal(t, 2, len(products))
	assert.Equal(t, "Product 1", products[0].Name)
}