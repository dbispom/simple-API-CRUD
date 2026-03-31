package controller

import (
    "log"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

    "project/model"
)

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
    LoadProducts() (model.Products, error)
    GetProductByID(id int) (*model.Product, error)
    CreateProduct(product model.Product) (*model.Product, error)
    UpdateProduct(id int, product model.Product) (*model.Product, error)
    DeleteProduct(id int) error
}

// SetProductRepository sets the repository implementation
var productRepo ProductRepository

func SetProductRepository(repo ProductRepository) {
    productRepo = repo
}

// GetProducts handles GET /products
func GetProducts(c *gin.Context) {
    log.Println("Controller: Handling GET /products")
    products, err := productRepo.LoadProducts()
    if err != nil {
        log.Printf("Controller: Error loading products: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load products"})
        return
    }
    log.Printf("Controller: Returning %d products", len(products))
    c.JSON(http.StatusOK, products)
}

// GetProduct handles GET /products/:id
func GetProduct(c *gin.Context) {
    idStr := c.Param("id")
    log.Printf("Controller: Handling GET /products/%s", idStr)
    id, err := strconv.Atoi(idStr)
    if err != nil {
        log.Printf("Controller: Invalid ID format: %s", idStr)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
        return
    }
    product, err := productRepo.GetProductByID(id)
    if err != nil {
        log.Printf("Controller: Product with ID %d not found: %v", id, err)
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }
    log.Printf("Controller: Returning product with ID %d", id)
    c.JSON(http.StatusOK, product)
}

// CreateProduct handles POST /products
func CreateProduct(c *gin.Context) {
    log.Println("Controller: Handling POST /products")
    var product model.Product
    if err := c.ShouldBindJSON(&product); err != nil {
        log.Printf("Controller: Error binding JSON: %v", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
        return
    }

    // Validate required fields
    if product.Name == "" {
        log.Println("Controller: Product name is required")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Product name is required"})
        return
    }
    if product.Price < 0 {
        log.Println("Controller: Product price must be non-negative")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Product price must be non-negative"})
        return
    }

    createdProduct, err := productRepo.CreateProduct(product)
    if err != nil {
        log.Printf("Controller: Error creating product: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
        return
    }
    log.Printf("Controller: Product created with ID %d", createdProduct.ID)
    c.JSON(http.StatusCreated, createdProduct)
}

// UpdateProduct handles PUT /products/:id
func UpdateProduct(c *gin.Context) {
    idStr := c.Param("id")
    log.Printf("Controller: Handling PUT /products/%s", idStr)
    id, err := strconv.Atoi(idStr)
    if err != nil {
        log.Printf("Controller: Invalid ID format: %s", idStr)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
        return
    }
    var product model.Product
    if err := c.ShouldBindJSON(&product); err != nil {
        log.Printf("Controller: Error binding JSON: %v", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
        return
    }

    // Validate required fields
    if product.Name == "" {
        log.Println("Controller: Product name is required")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Product name is required"})
        return
    }
    if product.Price < 0 {
        log.Println("Controller: Product price must be non-negative")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Product price must be non-negative"})
        return
    }

    updatedProduct, err := productRepo.UpdateProduct(id, product)
    if err != nil {
        log.Printf("Controller: Error updating product with ID %d: %v", id, err)
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found or update failed"})
        return
    }
    log.Printf("Controller: Product with ID %d updated", id)
    c.JSON(http.StatusOK, updatedProduct)
}

// DeleteProduct handles DELETE /products/:id
func DeleteProduct(c *gin.Context) {
    idStr := c.Param("id")
    log.Printf("Controller: Handling DELETE /products/%s", idStr)
    id, err := strconv.Atoi(idStr)
    if err != nil {
        log.Printf("Controller: Invalid ID format: %s", idStr)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
        return
    }
    err = productRepo.DeleteProduct(id)
    if err != nil {
        log.Printf("Controller: Error deleting product with ID %d: %v", id, err)
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }
    log.Printf("Controller: Product with ID %d deleted", id)
    c.JSON(http.StatusOK, gin.H{"message": "Product deleted"})
}