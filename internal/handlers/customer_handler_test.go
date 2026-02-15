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

func setupCustomerHandler() (*CustomerHandler, *store.Store) {
	gin.SetMode(gin.TestMode)
	store := store.NewStore()
	service := services.NewCustomerService(store)
	handler := NewCustomerHandler(service)
	return handler, store
}

func TestListCustomers_Success(t *testing.T) {
	handler, _ := setupCustomerHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/customers", nil)

	handler.ListCustomers(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var customers []*models.Customer
	err := json.Unmarshal(w.Body.Bytes(), &customers)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(customers), 5, "Should have at least 5 customers")
}

func TestGetCustomer_ValidID(t *testing.T) {
	handler, store := setupCustomerHandler()

	// Get a valid customer ID from the store
	customers := store.ListCustomers()
	assert.NotEmpty(t, customers, "Store should have customers")
	validID := customers[0].ID

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: validID}}
	c.Request = httptest.NewRequest("GET", "/api/customers/"+validID, nil)

	handler.GetCustomer(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var customer models.Customer
	err := json.Unmarshal(w.Body.Bytes(), &customer)
	assert.NoError(t, err)
	assert.Equal(t, validID, customer.ID)
}

func TestGetCustomer_InvalidID(t *testing.T) {
	handler, _ := setupCustomerHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "nonexistent-id"}}
	c.Request = httptest.NewRequest("GET", "/api/customers/nonexistent-id", nil)

	handler.GetCustomer(c)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.NotEmpty(t, errResp.Error)
}

func TestGetCustomer_EmptyID(t *testing.T) {
	handler, _ := setupCustomerHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: ""}}
	c.Request = httptest.NewRequest("GET", "/api/customers/", nil)

	handler.GetCustomer(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Contains(t, errResp.Error, "Invalid customer ID")
}

func TestSearchCustomers_ValidQuery(t *testing.T) {
	handler, _ := setupCustomerHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/customers/search?q=john", nil)

	handler.SearchCustomers(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var customers []*models.Customer
	err := json.Unmarshal(w.Body.Bytes(), &customers)
	assert.NoError(t, err)
	// Should find at least one customer matching "john"
	assert.NotEmpty(t, customers)
}

func TestSearchCustomers_NoResults(t *testing.T) {
	handler, _ := setupCustomerHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/customers/search?q=nonexistentcustomer12345", nil)

	handler.SearchCustomers(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var customers []*models.Customer
	err := json.Unmarshal(w.Body.Bytes(), &customers)
	assert.NoError(t, err)
	assert.Empty(t, customers, "Should return empty array for no matches")
}

func TestSearchCustomers_MissingQuery(t *testing.T) {
	handler, _ := setupCustomerHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/customers/search", nil)

	handler.SearchCustomers(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp models.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errResp)
	assert.NoError(t, err)
	assert.Contains(t, errResp.Error, "Missing search query")
}

func TestSearchCustomers_CaseInsensitive(t *testing.T) {
	handler, _ := setupCustomerHandler()

	// Test with uppercase query
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/customers/search?q=JOHN", nil)

	handler.SearchCustomers(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var customers []*models.Customer
	err := json.Unmarshal(w.Body.Bytes(), &customers)
	assert.NoError(t, err)
	// Should find customers regardless of case
	assert.NotEmpty(t, customers)
}
