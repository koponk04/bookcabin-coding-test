package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Dummy handler function to test
func DummyFlightsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"flights": []map[string]interface{}{
			{"airline": "AirAsia", "flight_number": "AA123", "price": 100},
		},
	})
}

func TestDummyFlightsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/flights", DummyFlightsHandler)

	req := httptest.NewRequest(http.MethodGet, "/flights", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "AA123")
	assert.Contains(t, w.Body.String(), "AirAsia")
	assert.Contains(t, w.Body.String(), "100")
}
