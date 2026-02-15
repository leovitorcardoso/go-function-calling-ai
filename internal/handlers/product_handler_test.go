package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leovitorcardoso/go-function-calling-ai/internal/models"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/services"
	"github.com/leovitorcardoso/go-function-calling-ai/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupProductHandler() (*ProductHandler, *store.Store) {
	gin.SetMode(gin.TestMode)
	store := store.NewStore()
	service := services.NewProductService(store)
	handler := NewProductHandler(service)
	return handler, store
}

func TestListProducts_Success(t *testing.T) {
	handler, _ := setupProductHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/products", nil)

	handler.ListProducts(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var products []*models.Product
	err := json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(products), 5, "Should have at least 5 products")
}

func TestGetProduct_ValidID(t *testing.T) {
	handler, store := setupProductHandler()

	// Get a valid product ID from the store
	products := store.ListProducts()
	assert.NotEmpty(t, products, "Store should have products")
	validID := products[0].ID

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: validID}}
	c.Request = httptest.NewRequest("GET", "/api/products/"+validID, nil)

	handler.GetProduct(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var product models.Product
	err := json.Unmarshal(w.Body.Bytes(), &product)
	assert.NoError(t, err)
	assert.Equal(t, validID, product.ID)
}

func TestGetProduct_InvalidID(t *testing.T) {
	handler, _ := setupProductHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "nonexistent-id"}}
	c.Request = httptest.NewRequest("GET", "/api/products/nonexistent-id", nil)

	handler.GetProduct(c)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.NotEmpty(t, errResp.Error)
}

func TestGetProduct_EmptyID(t *testing.T) {
	handler, _ := setupProductHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	c.Request = httptest.NewRequest("GET", "/api/products/", nil)

	handler.GetProduct(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Contains(t, errResp.Error, "Invalid product ID")
}

func TestSearchProducts_ValidQuery(t *testing.T) {
	handler, _ := setupProductHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/products/search?q=laptop", nil)

	handler.SearchProducts(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var products []*models.Product
	err := json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	// Should find at least one product matching "laptop"
	assert.NotEmpty(t, products)
}

func TestSearchProducts_NoResults(t *testing.T) {
	handler, _ := setupProductHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/products/search?q=nonexistentproduct12345", nil)

	handler.SearchProducts(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var products []*models.Product
	err := json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	assert.Empty(t, products, "Should return empty array for no matches")
}

func TestSearchProducts_MissingQuery(t *testing.T) {
	handler, _ := setupProductHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/products/search", nil)

	handler.SearchProducts(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Contains(t, errResp.Error, "Missing search query")
}

func TestSearchProducts_CaseInsensitive(t *testing.T) {
	handler, _ := setupProductHandler()

	// Test with uppercase query
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/products/search?q=LAPTOP", nil)

	handler.SearchProducts(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var products []*models.Product
	err := json.Unmarshal(w.Body.Bytes(), &products)
	assert.NoError(t, err)
	// Should find products regardless of case
	assert.NotEmpty(t, products)
}
