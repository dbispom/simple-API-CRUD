package repository

import (
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "os"

    "project/model"
)

const dbFile = "database.json"

// ProductRepositoryImpl implements the ProductRepository interface
type ProductRepositoryImpl struct{}

// LoadProducts loads all products from the database file
func (r *ProductRepositoryImpl) LoadProducts() (model.Products, error) {
    log.Println("Repository: Loading products from database.json")
    file, err := os.Open(dbFile)
    if err != nil {
        if os.IsNotExist(err) {
            log.Println("Repository: Database file does not exist, initializing with empty products")
            return model.Products{}, nil
        }
        log.Printf("Repository: Error opening database file: %v", err)
        return nil, err
    }
    defer file.Close()

    var products model.Products
    decoder := json.NewDecoder(file)
    err = decoder.Decode(&products)
    if err != nil {
        log.Printf("Repository: Error decoding products: %v", err)
        return nil, err
    }
    log.Printf("Repository: Successfully loaded %d products", len(products))
    return products, err
}

// SaveProducts saves all products to the database file
func (r *ProductRepositoryImpl) SaveProducts(products model.Products) error {
    log.Printf("Repository: Saving %d products to database.json", len(products))
    data, err := json.MarshalIndent(products, "", "  ")
    if err != nil {
        log.Printf("Repository: Error marshaling products: %v", err)
        return err
    }
    err = ioutil.WriteFile(dbFile, data, 0644)
    if err != nil {
        log.Printf("Repository: Error writing to database file: %v", err)
        return err
    }
    log.Println("Repository: Products saved successfully")
    return nil
}

// GetProductByID retrieves a product by ID
func (r *ProductRepositoryImpl) GetProductByID(id int) (*model.Product, error) {
    log.Printf("Repository: Retrieving product with ID %d", id)
    products, err := r.LoadProducts()
    if err != nil {
        log.Printf("Repository: Error loading products: %v", err)
        return nil, err
    }
    for _, p := range products {
        if p.ID == id {
            log.Printf("Repository: Found product with ID %d", id)
            return &p, nil
        }
    }
    log.Printf("Repository: Product with ID %d not found", id)
    return nil, fmt.Errorf("product with ID %d not found", id)
}

// CreateProduct adds a new product
func (r *ProductRepositoryImpl) CreateProduct(product model.Product) (*model.Product, error) {
    log.Printf("Repository: Creating new product: %s", product.Name)
    products, err := r.LoadProducts()
    if err != nil {
        log.Printf("Repository: Error loading products: %v", err)
        return nil, err
    }
    // Find the next ID
    maxID := 0
    for _, p := range products {
        if p.ID > maxID {
            maxID = p.ID
        }
    }
    product.ID = maxID + 1
    products = append(products, product)
    err = r.SaveProducts(products)
    if err != nil {
        log.Printf("Repository: Error saving products: %v", err)
        return nil, err
    }
    log.Printf("Repository: Product created with ID %d", product.ID)
    return &product, nil
}

// UpdateProduct updates an existing product
func (r *ProductRepositoryImpl) UpdateProduct(id int, updatedProduct model.Product) (*model.Product, error) {
    log.Printf("Repository: Updating product with ID %d", id)
    products, err := r.LoadProducts()
    if err != nil {
        log.Printf("Repository: Error loading products: %v", err)
        return nil, err
    }
    for i, p := range products {
        if p.ID == id {
            updatedProduct.ID = id
            products[i] = updatedProduct
            err = r.SaveProducts(products)
            if err != nil {
                log.Printf("Repository: Error saving products: %v", err)
                return nil, err
            }
            log.Printf("Repository: Product with ID %d updated successfully", id)
            return &updatedProduct, nil
        }
    }
    log.Printf("Repository: Product with ID %d not found for update", id)
    return nil, fmt.Errorf("product with ID %d not found", id)
}

// DeleteProduct deletes a product by ID
func (r *ProductRepositoryImpl) DeleteProduct(id int) error {
    log.Printf("Repository: Deleting product with ID %d", id)
    products, err := r.LoadProducts()
    if err != nil {
        log.Printf("Repository: Error loading products: %v", err)
        return err
    }
    for i, p := range products {
        if p.ID == id {
            products = append(products[:i], products[i+1:]...)
            err = r.SaveProducts(products)
            if err != nil {
                log.Printf("Repository: Error saving products: %v", err)
                return err
            }
            log.Printf("Repository: Product with ID %d deleted successfully", id)
            return nil
        }
    }
    log.Printf("Repository: Product with ID %d not found for deletion", id)
    return fmt.Errorf("product with ID %d not found", id)
}