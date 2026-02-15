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

// **Validates: Requirements 2.2**
// Property 4: Customer Search Returns Matching Results
// For any customer search query and any set of customers in the store,
// all returned customers should match the search criteria (name, email,
// or phone contains the query string, case-insensitive).
func TestProperty_CustomerSearchReturnsMatchingResults(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("all returned customers match search criteria", 
		prop.ForAll(
			func(query string) bool {
				// Skip empty queries as they return empty results by design
				if strings.TrimSpace(query) == "" {
					return true
				}

				// Create a fresh store with sample data
				store := store.NewStore()
				service := services.NewCustomerService(store)

				// Execute search
				results := service.SearchCustomers(query)

				// Verify all results match the query
				queryLower := strings.ToLower(query)
				for _, customer := range results {
					if !customerMatchesQuery(customer, queryLower) {
						t.Logf("Customer %s (%s) does not match query '%s'", 
							customer.ID, customer.Name, query)
						return false
					}
				}

				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// customerMatchesQuery checks if a customer matches the search query
// (case-insensitive match in name, email, or phone)
func customerMatchesQuery(customer *models.Customer, queryLower string) bool {
	return strings.Contains(strings.ToLower(customer.Name), queryLower) ||
		strings.Contains(strings.ToLower(customer.Email), queryLower) ||
		strings.Contains(strings.ToLower(customer.Phone), queryLower)
}

// **Validates: Requirements 2.4**
// Property 6: Invalid Customer ID Returns Error
// For any customer ID that does not exist in the store,
// attempting to retrieve it should return an error response.
func TestProperty_InvalidCustomerIDReturnsError(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("non-existent customer IDs return error", 
		prop.ForAll(
			func(invalidID string) bool {
				// Create a fresh store with sample data
				store := store.NewStore()
				service := services.NewCustomerService(store)

				// Get all valid customer IDs
				validCustomers := store.ListCustomers()
				validIDs := make(map[string]bool)
				for _, c := range validCustomers {
					validIDs[c.ID] = true
				}

				// Skip if the generated ID happens to be valid
				if validIDs[invalidID] {
					return true
				}

				// Skip empty IDs as they are handled separately
				if strings.TrimSpace(invalidID) == "" {
					return true
				}

				// Attempt to get the customer
				customer, err := service.GetCustomer(invalidID)

				// Should return an error and no customer
				if err == nil {
					t.Logf("Expected error for invalid customer ID '%s', but got none", invalidID)
					return false
				}

				if customer != nil {
					t.Logf("Expected nil customer for invalid ID '%s', but got customer: %+v", invalidID, customer)
					return false
				}

				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
