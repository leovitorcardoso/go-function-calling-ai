package services

import (
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/stretchr/testify/assert"
)

func TestProductService_GetProduct(t *testing.T) {
	s := store.NewStore()
	service := NewProductService(s)

	t.Run("valid product ID returns product", func(t *testing.T) {
		product, err := service.GetProduct("prod-1")
		assert.NoError(t, err)
		assert.NotNil(t, product)
		assert.Equal(t, "prod-1", product.ID)
		assert.Equal(t, "Laptop", product.Name)
	})

	t.Run("invalid product ID returns error", func(t *testing.T) {
		product, err := service.GetProduct("invalid-id")
		assert.Error(t, err)
		assert.Nil(t, product)
		assert.Equal(t, store.ErrProductNotFound, err)
	})

	t.Run("empty product ID returns validation error", func(t *testing.T) {
		product, err := service.GetProduct("")
		assert.Error(t, err)
		assert.Nil(t, product)
		assert.Equal(t, ErrInvalidProductID, err)
	})

	t.Run("whitespace-only product ID returns validation error", func(t *testing.T) {
		product, err := service.GetProduct("   ")
		assert.Error(t, err)
		assert.Nil(t, product)
		assert.Equal(t, ErrInvalidProductID, err)
	})
}

func TestProductService_ListProducts(t *testing.T) {
	s := store.NewStore()
	service := NewProductService(s)

	t.Run("returns all products", func(t *testing.T) {
		products := service.ListProducts()
		assert.NotNil(t, products)
		assert.GreaterOrEqual(t, len(products), 5, "should have at least 5 sample products")
	})

	t.Run("returns non-nil slice even if empty", func(t *testing.T) {
		// Create empty store
		emptyStore := &store.Store{}
		emptyService := NewProductService(emptyStore)
		products := emptyService.ListProducts()
		assert.NotNil(t, products)
	})
}

func TestProductService_SearchProducts(t *testing.T) {
	s := store.NewStore()
	service := NewProductService(s)

	t.Run("search by name returns matching products", func(t *testing.T) {
		products := service.SearchProducts("Laptop")
		assert.NotEmpty(t, products)
		assert.Equal(t, 1, len(products))
		assert.Equal(t, "Laptop", products[0].Name)
	})

	t.Run("search by category returns matching products", func(t *testing.T) {
		products := service.SearchProducts("Electronics")
		assert.NotEmpty(t, products)
		// Should find Laptop, Wireless Mouse, and USB-C Cable
		assert.GreaterOrEqual(t, len(products), 3)
	})

	t.Run("search by description returns matching products", func(t *testing.T) {
		products := service.SearchProducts("ergonomic")
		assert.NotEmpty(t, products)
		// Should find Wireless Mouse and Office Chair
		assert.GreaterOrEqual(t, len(products), 2)
	})

	t.Run("case-insensitive search", func(t *testing.T) {
		productsLower := service.SearchProducts("laptop")
		productsUpper := service.SearchProducts("LAPTOP")
		productsMixed := service.SearchProducts("LaPtOp")
		
		assert.Equal(t, len(productsLower), len(productsUpper))
		assert.Equal(t, len(productsLower), len(productsMixed))
		assert.NotEmpty(t, productsLower)
	})

	t.Run("empty query returns empty results", func(t *testing.T) {
		products := service.SearchProducts("")
		assert.NotNil(t, products)
		assert.Empty(t, products)
	})

	t.Run("whitespace-only query returns empty results", func(t *testing.T) {
		products := service.SearchProducts("   ")
		assert.NotNil(t, products)
		assert.Empty(t, products)
	})

	t.Run("no matches returns empty slice", func(t *testing.T) {
		products := service.SearchProducts("nonexistent-product-xyz")
		assert.NotNil(t, products)
		assert.Empty(t, products)
	})

	t.Run("partial match returns results", func(t *testing.T) {
		products := service.SearchProducts("USB")
		assert.NotEmpty(t, products)
		assert.Equal(t, 1, len(products))
		assert.Contains(t, products[0].Name, "USB")
	})
}
