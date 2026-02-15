package handlers

import (
	"strings"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Validates: Requirements 1.2**
// Property 1: Product Search Returns Matching Results
// For any product search query and any set of products in the store,
// all returned products should match the search criteria (name, description,
// or category contains the query string, case-insensitive).
func TestProperty_ProductSearchReturnsMatchingResults(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("all returned products match search criteria", 
		prop.ForAll(
			func(query string) bool {
				// Skip empty queries as they return empty results by design
				if strings.TrimSpace(query) == "" {
					return true
				}

				// Create a fresh store with sample data
				store := store.NewStore()
				service := services.NewProductService(store)

				// Execute search
				results := service.SearchProducts(query)

				// Verify all results match the query
				queryLower := strings.ToLower(query)
				for _, product := range results {
					if !productMatchesQuery(product, queryLower) {
						t.Logf("Product %s (%s) does not match query '%s'", 
							product.ID, product.Name, query)
						return false
					}
				}

				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// productMatchesQuery checks if a product matches the search query
// (case-insensitive match in name, description, or category)
func productMatchesQuery(product *models.Product, queryLower string) bool {
	return strings.Contains(strings.ToLower(product.Name), queryLower) ||
		strings.Contains(strings.ToLower(product.Description), queryLower) ||
		strings.Contains(strings.ToLower(product.Category), queryLower)
}

// **Validates: Requirements 1.4**
// Property 3: Invalid Product ID Returns Error
// For any product ID that does not exist in the store,
// attempting to retrieve it should return an error response.
func TestProperty_InvalidProductIDReturnsError(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("non-existent product IDs return error", 
		prop.ForAll(
			func(invalidID string) bool {
				// Create a fresh store with sample data
				store := store.NewStore()
				service := services.NewProductService(store)

				// Get all valid product IDs
				validProducts := store.ListProducts()
				validIDs := make(map[string]bool)
				for _, p := range validProducts {
					validIDs[p.ID] = true
				}

				// Skip if the generated ID happens to be valid
				if validIDs[invalidID] {
					return true
				}

				// Skip empty IDs as they are handled separately
				if strings.TrimSpace(invalidID) == "" {
					return true
				}

				// Attempt to get the product
				product, err := service.GetProduct(invalidID)

				// Should return an error and no product
				if err == nil {
					t.Logf("Expected error for invalid product ID '%s', but got none", invalidID)
					return false
				}

				if product != nil {
					t.Logf("Expected nil product for invalid ID '%s', but got product: %+v", invalidID, product)
					return false
				}

				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
