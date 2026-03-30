package repository

import (
    "encoding/json"
    "fmt"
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
    return fmt.Sprintf(
        "ID: %d\nName: %s\nPrice: $%.2f\nRating: %s\nDescription: %s\nSpecifications: %s\nImage URL: %s",
        p.ID, p.Name, p.Price, p.Rating, p.Description, p.Specifications, p.ImageURL,
    )
}

// String returns a formatted string representation of the product
func (p Product) String() string {
    return fmt.Sprintf(
        "ID: %d\nName: %s\nPrice: $%.2f\nRating: %s\nDescription: %s\nSpecifications: %s\nImage URL: %s",
        p.ID, p.Name, p.Price, p.Rating, p.Description, p.Specifications, p.ImageURL,
    )
}