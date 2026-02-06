package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	errors2 "errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rameshsunkara/go-rest-api-example/internal/db"
	"github.com/rameshsunkara/go-rest-api-example/internal/errors"
	"github.com/rameshsunkara/go-rest-api-example/internal/models/external"
	"github.com/rameshsunkara/go-rest-api-example/pkg/logger"
)

const (
	// FlightsSearchMaxPageSize defines the maximum allowed value
	// for the `limit` query parameter.
	FlightsSearchMaxPageSize = 100
)

// FlightsHandler exposes HTTP endpoints for flight search.
//
// Responsibilities:
// - Parse and validate query parameters
// - Normalize request inputs
// - Enforce request constraints (limit, providers, formats)
// - Delegate search execution to FlightsDataService
// - Attach HTTP caching headers (ETag, Cache-Control)
// - Return standardized API errors
//
// This handler does not contain business logic related to
// aggregation, scoring, or provider-specific behavior.
type FlightsHandler struct {
	oDataSvc db.FlightsDataService
	logger   logger.Logger
}

// NewFlightsHandler constructs a FlightsHandler.
//
// Requirements:
// - logger must be non-nil
// - FlightsDataService must be non-nil
//
// Returns an error if required dependencies are missing.
func NewFlightsHandler(lgr logger.Logger, dSvc db.FlightsDataService) (*FlightsHandler, error) {
	if lgr == nil || dSvc == nil {
		return nil, errors2.New("missing required parameters to create flights search handler")
	}
	return &FlightsHandler{oDataSvc: dSvc, logger: lgr}, nil
}

// Search handles GET /v1/flights.
//
// Query parameters:
// - origin (required, IATA code)
// - destination (required, IATA code)
// - departure_date (required, YYYY-MM-DD)
// - timezone (optional, IANA timezone name)
// - passengers (optional, default: 1)
// - cabin_class (optional, comma-separated)
// - providers (optional, comma-separated)
// - order_by (optional)
// - limit (optional)
//
// Execution flow:
// 1. Parse and validate query parameters
// 2. Normalize provider list and ordering
// 3. Call FlightsDataService.Search
// 4. Generate ETag from full response payload
// 5. Set Cache-Control and ETag headers
// 6. Return HTTP 200 with JSON response
//
// Caching:
// - ETag is SHA-256 hash of the JSON response body
// - Cache-Control: public, max-age=10
func (o *FlightsHandler) Search(c *gin.Context) {
	lgr, requestID := o.logger.WithReqID(c)

	limit, order, origin, destination, departure_date, timezone, passengers, cabin_class, providers, apiErr := o.parseQueryParam(c)
	if apiErr != nil {
		c.AbortWithStatusJSON(apiErr.HTTPStatusCode, apiErr)
		return
	}

	results, err := o.oDataSvc.Search(limit, order, origin, destination, departure_date, timezone, passengers, cabin_class, providers)
	if err != nil {
		o.abortWithAPIError(c, lgr, http.StatusInternalServerError, errors.GetServerError,
			errors.UnexpectedErrorMessage, requestID, err)
		return
	}

	data, _ := json.Marshal(results)
	hash := sha256.Sum256(data)
	etag := hex.EncodeToString(hash[:])
	c.Header("ETag", etag)
	c.Header("Cache-Control", "public, max-age=10")
	c.JSON(http.StatusOK, results)
}

// isValidIATACode validates a 3-letter uppercase IATA airport code.
func isValidIATACode(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// parseQueryParam parses, validates, and normalizes all query parameters.
//
// Validation failures return a populated APIError.
// Providers are normalized, filtered against db.ValidProviders,
// sorted, and defaulted to all providers if none are specified.
//
// Timezone defaults to local time if invalid or missing.
//
// TODO: Replace multiple return values with db.SearchParams.
func (o *FlightsHandler) parseQueryParam(c *gin.Context) (int64, db.OrderBy, string, string, string, string, int, string, []string, *external.APIError) {
	lgr, _ := o.logger.WithReqID(c)

	// get all raw inputs
	rawOrder := c.Query("order_by")
	rawLimit := c.Query("limit")
	origin := c.Query("origin")
	destination := c.Query("destination")
	departureDate := c.Query("departure_date")
	timezoneRaw := c.Query("timezone")
	rawPassengers := c.Query("passengers")
	cabinClass := c.Query("cabin_class")
	providersRaw := c.Query("providers")

	loc, err := time.LoadLocation(timezoneRaw)
	if err != nil || timezoneRaw == "" {
		loc = time.Local
	}

	timezone := loc.String()

	providers := []string{}
	for _, p := range strings.Split(providersRaw, ",") {
		s := strings.ToLower(strings.TrimSpace(p))
		if _, ok := db.ValidProviders[s]; ok {
			providers = append(providers, s)
		}
	}
	if len(providers) < 1 {
		providers = make([]string, 0, len(db.ValidProviders))
		for k := range db.ValidProviders {
			providers = append(providers, k)
		}
	}
	sort.Strings(providers)

	// order
	order := db.FlightsSearchOrderDefault
	if rawOrder == string(db.FlightsSearchOrderBestValue) {
		order = db.FlightsSearchOrderBestValue
	}

	// limit
	limit := int64(db.FlightsSearchDefaultPageSize)
	if rawLimit != "" {
		val, err := strconv.Atoi(rawLimit)
		if err != nil || val < 1 || val > FlightsSearchMaxPageSize {
			apiErr := &external.APIError{
				HTTPStatusCode: http.StatusBadRequest,
				Message:        fmt.Sprintf("invalid limit: %q, expected integer between 1 and %d", rawLimit, FlightsSearchMaxPageSize),
				ErrorCode:      "invalid_param",
			}
			lgr.Error().Msg(apiErr.Message)
			return 0, order, "", "", "", "", 0, "", []string{}, apiErr
		}
		limit = int64(val)
	}

	// origin
	if origin == "" || !isValidIATACode(origin) {
		apiErr := &external.APIError{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        "origin is invalid",
			ErrorCode:      "invalid_param",
		}
		lgr.Error().Msg(apiErr.Message)
		return limit, order, "", "", "", "", 0, "", []string{}, apiErr
	}

	// destination
	if destination == "" || !isValidIATACode(destination) {
		apiErr := &external.APIError{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        "destination is invalid",
			ErrorCode:      "invalid_param",
		}
		lgr.Error().Msg(apiErr.Message)
		return limit, order, origin, "", "", "", 0, "", []string{}, apiErr
	}

	// departure_date
	if departureDate == "" {
		apiErr := &external.APIError{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        "departure_date cannot be empty",
			ErrorCode:      "invalid_param",
		}
		lgr.Error().Msg(apiErr.Message)
		return limit, order, origin, destination, "", "", 0, "", []string{}, apiErr
	}
	if _, err := time.Parse("2006-01-02", departureDate); err != nil {
		apiErr := &external.APIError{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        fmt.Sprintf("invalid departure_date: %q, expected YYYY-MM-DD", departureDate),
			ErrorCode:      "invalid_param",
		}
		lgr.Error().Msg(apiErr.Message)
		return limit, order, origin, destination, "", "", 0, "", []string{}, apiErr
	}

	// passengers
	passengers := 1
	if rawPassengers != "" {
		val, err := strconv.Atoi(rawPassengers)
		if err != nil || val < 1 || val > 1000 {
			apiErr := &external.APIError{
				HTTPStatusCode: http.StatusBadRequest,
				Message:        fmt.Sprintf("invalid passengers: %q, expected integer between 1 and 1000", rawPassengers),
				ErrorCode:      "invalid_param",
			}
			lgr.Error().Msg(apiErr.Message)
			return limit, order, origin, destination, departureDate, timezone, 0, "", []string{}, apiErr
		}
		passengers = val
	}

	return limit, order, origin, destination, departureDate, timezone, passengers, cabinClass, providers, nil
}

// abortWithAPIError logs and aborts the request with a standardized API error response.
//
// TODO: Deduplicate with ordersHandler.go.
func (o *FlightsHandler) abortWithAPIError(
	c *gin.Context,
	lgr logger.Logger,
	status int,
	errorCode, message, debugID string,
	err error,
) {
	apiErr := &external.APIError{
		HTTPStatusCode: status,
		ErrorCode:      errorCode,
		Message:        message,
		DebugID:        debugID,
	}
	event := lgr.Error().Int("HttpStatusCode", status).Str("ErrorCode", errorCode)
	if err != nil {
		event = event.Err(err)
	}
	event.Msg(message)
	c.AbortWithStatusJSON(status, apiErr)
}
