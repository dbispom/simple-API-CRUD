package model

import (
    "encoding/json"
    "fmt"
    "log"
    "strings"
)
// Product represents a product with its details
type Product struct {
    ID             int     `json:"id"`
    Name           string  `json:"name"`
    ImageURL       string  `json:"image_url"`
    Description    string  `json:"description"`
    Price          float64 `json:"price"`
    Rating         string  `json:"rating"`
    Specifications string  `json:"specifications"`
}

type Products []Product

// String returns a formatted string representation of the product
func (p Product) String() string {
    log.Printf("Model: Generating string representation for product ID %d", p.ID)
    result := fmt.Sprintf(
        "ID: %d\nName: %s\nPrice: $%.2f\nRating: %s\nDescription: %s\nSpecifications: %s\nImage URL: %s",
        p.ID, p.Name, p.Price, p.Rating, p.Description, p.Specifications, p.ImageURL,
    )
    log.Printf("Model: String representation generated for product ID %d", p.ID)
    return result
}