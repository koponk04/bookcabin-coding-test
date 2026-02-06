package data

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OrderStatus represents the status of an order.
type OrderStatus string

const (
	OrderPending    OrderStatus = "OrderPending"
	OrderProcessing OrderStatus = "OrderProcessing"
	OrderShipped    OrderStatus = "OrderShipped"
	OrderDelivered  OrderStatus = "OrderDelivered"
	OrderCancelled  OrderStatus = "OrderCancelled"
)

// Order represents the structure of an order.
type Order struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"orderId"`
	Version     int64              `json:"version" bson:"version"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	Products    []Product          `json:"products" bson:"products"`
	User        string             `json:"user" bson:"user"`
	TotalAmount float64            `json:"totalAmount" bson:"totalAmount"`
	Status      OrderStatus        `json:"status" bson:"status"`
	Updates     []OrderUpdate      `json:"updates" bson:"updates"`
}

// OrderUpdate represents the structure of an order update.
type OrderUpdate struct {
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
	Notes     string    `json:"notes" bson:"notes"`
	HandledBy string    `json:"handledBy" bson:"handledBy"`
}

// FlightSearchSource is the enum for which search source a flight came from.
type FlightSearchSource string

const (
	FlightSearchSourceAirAsia         FlightSearchSource = "AirAsia"
	FlightSearchSourceBatikAir        FlightSearchSource = "BatikAir"
	FlightSearchSourceGarudaIndonesia FlightSearchSource = "GarudaIndonesia"
	FlightSearchSourceLionAir         FlightSearchSource = "LionAir"
)

// AirAsiaStop is one stop on an AirAsia flight (for non-direct flights).
type AirAsiaStop struct {
	Airport         string `json:"airport"`
	WaitTimeMinutes int    `json:"wait_time_minutes"`
}

// AirAsiaFlight is the AirAsia-specific flight shape (dummy/search payload). No flightId.
// Each search source has its own type and JSON shape; add e.g. LionAirFlight with different fields.
type AirAsiaFlight struct {
	FlightCode    string        `json:"flight_code"`
	Airline       string        `json:"airline"`
	FromAirport   string        `json:"from_airport"`
	ToAirport     string        `json:"to_airport"`
	DepartTime    string        `json:"depart_time"`
	ArriveTime    string        `json:"arrive_time"`
	DurationHours float64       `json:"duration_hours"`
	DirectFlight  bool          `json:"direct_flight"`
	Stops         []AirAsiaStop `json:"stops"`
	PriceIDR      int           `json:"price_idr"`
	Seats         int           `json:"seats"`
	CabinClass    string        `json:"cabin_class"`
	BaggageNote   string        `json:"baggage_note"`
}

type BatikAirConnection struct {
	StopAirport  string `json:"stopAirport"`
	StopDuration string `json:"stopDuration"`
}

type BatikAirFare struct {
	BasePrice    int64  `json:"basePrice"`
	Taxes        int64  `json:"taxes"`
	TotalPrice   int64  `json:"totalPrice"`
	CurrencyCode string `json:"currencyCode"`
	Class        string `json:"class"`
}

// BatikAirFlight is the BatikAir-specific flight shape (dummy/search payload). No flightId.
// Each search source has its own type and JSON shape; add e.g. LionAirFlight with different fields.
type BatikAirFlight struct {
	FlightNumber      string               `json:"flightNumber"`
	AirlineName       string               `json:"airlineName"`
	AirlineIATA       string               `json:"airlineIATA"`
	Origin            string               `json:"origin"`
	Destination       string               `json:"destination"`
	DepartureDateTime string               `json:"departureDateTime"`
	ArrivalDateTime   string               `json:"arrivalDateTime"`
	TravelTime        string               `json:"travelTime"`
	NumberOfStops     int                  `json:"numberOfStops"`
	Connections       []BatikAirConnection `json:"connections,omitempty"`
	Fare              BatikAirFare         `json:"fare"`
	SeatsAvailable    int                  `json:"seatsAvailable"`
	AircraftModel     string               `json:"aircraftModel"`
	BaggageInfo       string               `json:"baggageInfo"`
	OnboardServices   []string             `json:"onboardServices"`
}

type GarudaIndonesiaDeparture struct {
	Airport  string `json:"airport"`
	City     string `json:"city"`
	Time     string `json:"time"`
	Terminal string `json:"terminal,omitempty"`
}

type GarudaIndonesiaArrival struct {
	Airport  string `json:"airport"`
	City     string `json:"city,omitempty"`
	Time     string `json:"time"`
	Terminal string `json:"terminal,omitempty"`
}

type GarudaIndonesiaPrice struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type GarudaIndonesiaBaggage struct {
	CarryOn int `json:"carry_on"`
	Checked int `json:"checked"`
}

type GarudaIndonesiaFlightSegment struct {
	FlightNumber    string                    `json:"flight_number"`
	Departure       GarudaIndonesiaSegmentDep `json:"departure"`
	Arrival         GarudaIndonesiaSegmentArr `json:"arrival"`
	DurationMinutes int                       `json:"duration_minutes,omitempty"`
	LayoverMinutes  int                       `json:"layover_minutes,omitempty"`
}

type GarudaIndonesiaSegmentDep struct {
	Airport string `json:"airport"`
	Time    string `json:"time"`
}

type GarudaIndonesiaSegmentArr struct {
	Airport string `json:"airport"`
	Time    string `json:"time"`
}

// GarudaIndonesiaFlight is the Garuda Indonesia-specific flight shape (dummy/search payload). No flightId.
// Each search source has its own type and JSON shape; add e.g. LionAirFlight with different fields.
type GarudaIndonesiaFlight struct {
	FlightID        string                         `json:"flightId"`
	Airline         string                         `json:"airline"`
	AirlineCode     string                         `json:"airline_code"`
	Departure       GarudaIndonesiaDeparture       `json:"departure"`
	Arrival         GarudaIndonesiaArrival         `json:"arrival"`
	DurationMinutes int                            `json:"duration_minutes"`
	Stops           int                            `json:"stops,omitempty"`
	Aircraft        string                         `json:"aircraft,omitempty"`
	Price           GarudaIndonesiaPrice           `json:"price"`
	AvailableSeats  int                            `json:"available_seats"`
	FareClass       string                         `json:"fare_class"`
	Baggage         GarudaIndonesiaBaggage         `json:"baggage"`
	Amenities       []string                       `json:"amenities,omitempty"`
	Segments        []GarudaIndonesiaFlightSegment `json:"segments,omitempty"`
}

type LionAirCarrier struct {
	Name string `json:"name"`
	Iata string `json:"iata"`
}

type LionAirAirport struct {
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}

type LionAirRoute struct {
	From LionAirAirport `json:"from"`
	To   LionAirAirport `json:"to"`
}

type LionAirSchedule struct {
	Departure         string `json:"departure"`
	DepartureTimezone string `json:"departure_timezone"`
	Arrival           string `json:"arrival"`
	ArrivalTimezone   string `json:"arrival_timezone"`
}

type LionAirPricing struct {
	Total    int    `json:"total"`
	Currency string `json:"currency"`
	FareType string `json:"fare_type"`
}

type LionAirBaggageAllowance struct {
	Cabin string `json:"cabin"`
	Hold  string `json:"hold"`
}

type LionAirServices struct {
	WifiAvailable    bool                    `json:"wifi_available"`
	MealsIncluded    bool                    `json:"meals_included"`
	BaggageAllowance LionAirBaggageAllowance `json:"baggage_allowance"`
}

type LionAirLayover struct {
	Airport         string `json:"airport"`
	DurationMinutes int    `json:"duration_minutes"`
}

// AirAsiaFlight is the AirAsia-specific flight shape (dummy/search payload). No flightId.
// Each search source has its own type and JSON shape; add e.g. LionAirFlight with different fields.
type LionAirFlight struct {
	FlightId   string           `json:"id"`
	Carrier    LionAirCarrier   `json:"carrier"`
	Route      LionAirRoute     `json:"route"`
	Schedule   LionAirSchedule  `json:"schedule"`
	FlightTime int              `json:"flight_time"`
	IsDirect   bool             `json:"is_direct"`
	Pricing    LionAirPricing   `json:"pricing"`
	SeatsLeft  int              `json:"seats_left"`
	PlaneType  string           `json:"plane_type"`
	Services   LionAirServices  `json:"services"`
	StopCount  int              `json:"stop_count"`
	Layovers   []LionAirLayover `json:"layovers"`
}

// Product represents the structure of a product.
type Product struct {
	Name      string    `json:"name" bson:"name"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
	Price     float64   `json:"price" bson:"price"`
	Status    string    `json:"status" bson:"status"`
	Remarks   string    `json:"remarks" bson:"remarks"`
	Quantity  uint64    `json:"quantity"`
}
