package repository

import (
    "encoding/json"
    "fmt"
    "strings"
)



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