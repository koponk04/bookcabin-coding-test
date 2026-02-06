// Package external - contains externally exposed models
package external

import (
	"time"

	"github.com/rameshsunkara/go-rest-api-example/internal/models/data"
)

// APIError represents the structure of an API error response.
type APIError struct {
	HTTPStatusCode int    `json:"httpStatusCode"`
	Message        string `json:"message"`
	DebugID        string `json:"debugId,omitempty"`
	ErrorCode      string `json:"errorCode"`
}

// OrderInput represents the structure of input for creating or updating an order.
type OrderInput struct {
	Products []ProductInput `json:"products" binding:"required"`
}

// ProductInput represents the structure of input for creating or updating a product.
type ProductInput struct {
	Name     string  `json:"name" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
	Quantity uint64  `json:"quantity" binding:"required"`
}

// Order represents the structure of an order.
type Order struct {
	ID          string             `json:"orderId"`
	Version     int64              `json:"version"`
	CreatedAt   string             `json:"createdAt"`
	UpdatedAt   string             `json:"updatedAt"`
	Products    []data.Product     `json:"products"`
	User        string             `json:"user"`
	TotalAmount float64            `json:"totalAmount"`
	Status      data.OrderStatus   `json:"status"`
	Updates     []data.OrderUpdate `json:"updates"`
}

type FlightAirline struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type FlightAirportInfo struct {
	Airport   string    `json:"airport"`
	City      string    `json:"city"`
	DateTime  time.Time `json:"datetime"`
	Timestamp int64     `json:"timestamp"`
}

type FlightDuration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

type FlightPrice struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type FlightBaggage struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}

// FlightResult is one aggregated result from Search();
type FlightResult struct {
	FlightID       string            `json:"id"`
	Provider       string            `json:"provider"`
	Airline        FlightAirline     `json:"airline"`
	FlightNumber   string            `json:"flight_number"`
	Departure      FlightAirportInfo `json:"departure"`
	Arrival        FlightAirportInfo `json:"arrival"`
	Duration       FlightDuration    `json:"duration"`
	Stops          int               `json:"stops"`
	Price          FlightPrice       `json:"price"`
	AvailableSeats int               `json:"available_seats"`
	CabinClass     string            `json:"cabin_class"`
	Aircraft       *string           `json:"aircraft"`
	Amenities      []string          `json:"amenities"`
	Baggage        FlightBaggage     `json:"baggage"`
}

type FlightsSearchCriteria struct {
	Origin        string `json:"origin"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
	Passengers    int    `json:"passengers"`
	CabinClass    string `json:"cabin_class"`
	Providers     string `json:"providers"`
	OrderBy       string `json:"order_by"`
	Limit         int64  `json:"limit"`
}

type FlightsMetadata struct {
	TotalResults       int   `json:"total_results"`
	ProvidersQueried   int   `json:"providers_queried"`
	ProvidersSucceeded int   `json:"providers_succeeded"`
	ProvidersFailed    int   `json:"providers_failed"`
	SearchTimeMS       int64 `json:"search_time_ms"`
	CacheHit           bool  `json:"cache_hit"`
}

type FlightsSearchResponse struct {
	SearchCriteria FlightsSearchCriteria `json:"search_criteria"`
	Metadata       FlightsMetadata       `json:"metadata"`
	Flights        []FlightResult        `json:"flights"`
}
