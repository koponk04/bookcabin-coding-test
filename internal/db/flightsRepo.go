// Package db provides an in-memory, multi-provider flight search repository.
//
// This package aggregates flight search results from multiple airline data sources,
// normalizes them into a unified response model, applies filtering, sorting, and caching,
// and returns a consolidated search result.
//
// Notes:
// - All providers in this package are dummy/static implementations.
// - The structure is designed to be replaceable with real external provider adapters.
// - Concurrency is used to query providers in parallel.
// - Results are cached for a short TTL to reduce repeated computation.
package db

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/patrickmn/go-cache"
	"github.com/rameshsunkara/go-rest-api-example/internal/models/data"
	"github.com/rameshsunkara/go-rest-api-example/internal/models/external"
	"github.com/rameshsunkara/go-rest-api-example/pkg/logger"
)

// OrderBy defines supported sorting strategies for flight search results.
type OrderBy string

const (
	// FlightsSearchDefaultPageSize defines the default maximum number of results.
	FlightsSearchDefaultPageSize = 100

	// FlightsSearchOrderDefault sorts by lowest price (available flights first).
	FlightsSearchOrderDefault OrderBy = "default"

	// FlightsSearchOrderBestValue sorts by a weighted composite score
	// (price, duration, and number of stops).
	FlightsSearchOrderBestValue OrderBy = "best_value"
)

// ValidProviders is the whitelist of supported provider identifiers.
var ValidProviders = map[string]struct{}{
	"airasia":         {},
	"batikair":        {},
	"garudaindonesia": {},
	"lionair":         {},
}

// SearchParams represents normalized search input passed to provider search functions.
type SearchParams struct {
	Origin        string
	Destination   string
	DepartureDate string
	Timezone      string
	Passengers    int
	CabinClass    []string
}

// FlightsDataService defines the contract for flight search operations.
type FlightsDataService interface {
	Search(limit int64, order OrderBy, origin string, destination string, departure_date string, timezone string, passengers int, cabin_class string, providers []string) (external.FlightsSearchResponse, error)
}

// FlightsRepo is an in-memory flight search repository implementation.
//
// Responsibilities:
// - Aggregate results from multiple providers
// - Normalize provider-specific data
// - Apply sorting and limits
// - Cache results for short-lived reuse
type FlightsRepo struct {
	logger logger.Logger
	cache  *cache.Cache
}

// NewFlightsRepo creates a new FlightsRepo instance.
//
// Requirements:
// - logger must be non-nil
func NewFlightsRepo(lgr logger.Logger) (*FlightsRepo, error) {
	if lgr == nil {
		return nil, errors.New("missing required inputs to create FlightsRepo")
	}
	return &FlightsRepo{
		logger: lgr,
		cache:  cache.New(cache.NoExpiration, 0),
	}, nil
}

// GetStringPart extracts alphabetic characters from a string.
// Used to derive airline codes from flight numbers.
func GetStringPart(s string) string {
	var letters string
	for _, c := range s {
		if unicode.IsLetter(c) {
			letters += string(c)
		}
	}
	return letters
}

// ParseWeights extracts cabin and checked baggage weights from a baggage policy string.
func ParseWeights(policy string) (cabinKG, checkedKG *string) {
	re := regexp.MustCompile(`(\d+)kg\s*(cabin|carry-on?|hand)\b.*?,?\s*(\d+)kg\s*(checked|hold)\b`)
	matches := re.FindStringSubmatch(policy)
	if len(matches) == 5 {
		cabinStr := matches[1]
		checkedStr := matches[4]
		cabinKG = &cabinStr
		checkedKG = &checkedStr
	}
	return
}

// NormalizeCabinClasses normalizes comma-separated cabin class input into a slice.
func NormalizeCabinClasses(cabin_class string) []string {
	in := strings.Split(cabin_class, ",")
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// --- Provider dummy search implementations ---
// Each function simulates a provider API, applies filtering, and
// normalizes results into external.FlightResult.

// SearchAirAsiaDummy simulates AirAsia flight search.
func (o *FlightsRepo) SearchAirAsiaDummy(p SearchParams) []external.FlightResult {
	for i := 0; i < 3; i++ {
		time.Sleep(time.Duration(50+rng.Intn(101)) * time.Millisecond)
		if rand.Intn(100) > 90 {
			return nil
		}
	}
	dummyResults := []data.AirAsiaFlight{
		{
			FlightCode:    "QZ520",
			Airline:       "AirAsia",
			FromAirport:   "CGK",
			ToAirport:     "DPS",
			DepartTime:    "2025-12-15T04:45:00+07:00",
			ArriveTime:    "2025-12-15T07:25:00+08:00",
			DurationHours: 1.67,
			DirectFlight:  true,
			PriceIDR:      650000,
			Seats:         67,
			CabinClass:    "economy",
			BaggageNote:   "Cabin baggage only, checked bags additional fee",
		},
		{
			FlightCode:    "QZ524",
			Airline:       "AirAsia",
			FromAirport:   "CGK",
			ToAirport:     "DPS",
			DepartTime:    "2025-12-15T10:00:00+07:00",
			ArriveTime:    "2025-12-15T12:45:00+08:00",
			DurationHours: 1.75,
			DirectFlight:  true,
			PriceIDR:      720000,
			Seats:         54,
			CabinClass:    "economy",
			BaggageNote:   "Cabin baggage only, checked bags additional fee",
		},
		{
			FlightCode:    "QZ532",
			Airline:       "AirAsia",
			FromAirport:   "CGK",
			ToAirport:     "DPS",
			DepartTime:    "2025-12-15T19:30:00+07:00",
			ArriveTime:    "2025-12-15T22:10:00+08:00",
			DurationHours: 1.67,
			DirectFlight:  true,
			PriceIDR:      595000,
			Seats:         72,
			CabinClass:    "economy",
			BaggageNote:   "Cabin baggage only, checked bags additional fee",
		},
		{
			FlightCode:    "QZ7250",
			Airline:       "AirAsia",
			FromAirport:   "CGK",
			ToAirport:     "DPS",
			DepartTime:    "2025-12-15T15:15:00+07:00",
			ArriveTime:    "2025-12-15T20:35:00+08:00",
			DurationHours: 4.33,
			DirectFlight:  false,
			Stops: []data.AirAsiaStop{
				{Airport: "SOC", WaitTimeMinutes: 95},
			},
			PriceIDR:    485000,
			Seats:       88,
			CabinClass:  "economy",
			BaggageNote: "Cabin baggage only, checked bags additional fee",
		},
	}

	filteredResults := make([]data.AirAsiaFlight, 0)
	for _, f := range dummyResults {
		// origin and destination
		if f.FromAirport != p.Origin || f.ToAirport != p.Destination {
			continue
		}

		// departure date (YYYY-MM-DD) using timezone
		userLoc, err := time.LoadLocation(p.Timezone)
		if err != nil {
			userLoc = time.Local
		}

		depTime, err := time.Parse(
			time.RFC3339,
			f.DepartTime,
		)
		if err != nil {
			continue
		}

		if depTime.In(userLoc).Format("2006-01-02") != p.DepartureDate {
			continue
		}

		// cabin class
		if len(p.CabinClass) > 0 {
			match := false
			fare := strings.ToUpper(f.CabinClass)

			for _, c := range p.CabinClass {
				if fare == strings.ToUpper(c) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		// passengers vs seats
		if f.Seats < p.Passengers {
			continue
		}

		filteredResults = append(filteredResults, f)
	}

	var results []external.FlightResult
	for _, f := range filteredResults {
		flightID := f.FlightCode + "_" + string(data.FlightSearchSourceAirAsia)
		departTime, err := time.Parse(time.RFC3339, f.DepartTime)
		if err != nil {
			departTime = time.Time{}
		}
		arrivalTime, err := time.Parse(time.RFC3339, f.ArriveTime)
		if err != nil {
			arrivalTime = time.Time{}
		}
		duration := arrivalTime.Sub(departTime)
		baggageNote := strings.ToLower(f.BaggageNote)
		isCabinOnly := strings.Contains(baggageNote, "cabin baggage only")
		isAdditionalFee := strings.Contains(baggageNote, "checked bags additional fee")
		results = append(results, external.FlightResult{
			FlightID: flightID,
			Provider: f.Airline,
			Airline: external.FlightAirline{
				Name: f.Airline,
				Code: GetStringPart(f.FlightCode),
			},
			FlightNumber: f.FlightCode,
			Departure: external.FlightAirportInfo{
				Airport:   f.FromAirport,
				City:      f.FromAirport,
				DateTime:  departTime,
				Timestamp: departTime.Unix(),
			},
			Arrival: external.FlightAirportInfo{
				Airport:   f.ToAirport,
				City:      f.ToAirport,
				DateTime:  arrivalTime,
				Timestamp: arrivalTime.Unix(),
			},
			Duration: external.FlightDuration{
				TotalMinutes: int(duration.Minutes()),
				Formatted:    fmt.Sprintf("%dh %dm", int(duration.Hours()), int(duration.Minutes())%60),
			},
			Stops: len(f.Stops),
			Price: external.FlightPrice{
				Amount:   int64(f.PriceIDR),
				Currency: "IDR",
			},
			AvailableSeats: f.Seats,
			CabinClass:     f.CabinClass,
			Baggage: external.FlightBaggage{
				CarryOn: func() string {
					if isCabinOnly {
						return "Cabin baggage only"
					}
					return ""
				}(),
				Checked: func() string {
					if isAdditionalFee {
						return "Additional fee"
					}
					return ""
				}(),
			},
		})
	}

	return results
}

// SearchBatikAirDummy simulates Batik Air flight search.
func (o *FlightsRepo) SearchBatikAirDummy(p SearchParams) []external.FlightResult {
	time.Sleep(time.Duration(200+rng.Intn(201)) * time.Millisecond)
	dummyResults := []data.BatikAirFlight{
		{
			FlightNumber:      "ID6514",
			AirlineName:       "Batik Air",
			AirlineIATA:       "ID",
			Origin:            "CGK",
			Destination:       "DPS",
			DepartureDateTime: "2025-12-15T07:15:00+0700",
			ArrivalDateTime:   "2025-12-15T10:00:00+0800",
			TravelTime:        "1h 45m",
			NumberOfStops:     0,
			Fare: data.BatikAirFare{
				BasePrice:    980000,
				Taxes:        120000,
				TotalPrice:   1100000,
				CurrencyCode: "IDR",
				Class:        "Y",
			},
			SeatsAvailable:  32,
			AircraftModel:   "Airbus A320",
			BaggageInfo:     "7kg cabin, 20kg checked",
			OnboardServices: []string{"Snack", "Beverage"},
		},
		{
			FlightNumber:      "ID6520",
			AirlineName:       "Batik Air",
			AirlineIATA:       "ID",
			Origin:            "CGK",
			Destination:       "DPS",
			DepartureDateTime: "2025-12-15T13:30:00+0700",
			ArrivalDateTime:   "2025-12-15T16:20:00+0800",
			TravelTime:        "1h 50m",
			NumberOfStops:     0,
			Fare: data.BatikAirFare{
				BasePrice:    1050000,
				Taxes:        130000,
				TotalPrice:   1180000,
				CurrencyCode: "IDR",
				Class:        "Y",
			},
			SeatsAvailable:  18,
			AircraftModel:   "Boeing 737-800",
			BaggageInfo:     "7kg cabin, 20kg checked",
			OnboardServices: []string{"Meal", "Beverage", "Entertainment"},
		},
		{
			FlightNumber:      "ID7042",
			AirlineName:       "Batik Air",
			AirlineIATA:       "ID",
			Origin:            "CGK",
			Destination:       "DPS",
			DepartureDateTime: "2025-12-15T18:45:00+0700",
			ArrivalDateTime:   "2025-12-15T23:50:00+0800",
			TravelTime:        "3h 5m",
			NumberOfStops:     1,
			Connections: []data.BatikAirConnection{
				{
					StopAirport:  "UPG",
					StopDuration: "55m",
				},
			},
			Fare: data.BatikAirFare{
				BasePrice:    850000,
				Taxes:        100000,
				TotalPrice:   950000,
				CurrencyCode: "IDR",
				Class:        "Y",
			},
			SeatsAvailable:  41,
			AircraftModel:   "Airbus A320",
			BaggageInfo:     "7kg cabin, 20kg checked",
			OnboardServices: []string{"Snack"},
		},
	}

	filteredResults := make([]data.BatikAirFlight, 0)
	for _, f := range dummyResults {
		// origin and destination
		if f.Origin != p.Origin || f.Destination != p.Destination {
			continue
		}

		// user timezone
		userLoc, err := time.LoadLocation(p.Timezone)
		if err != nil {
			userLoc = time.Local
		}

		// parse departure with numeric offset
		depTime, err := time.Parse("2006-01-02T15:04:05-0700", f.DepartureDateTime)
		if err != nil {
			continue
		}

		if depTime.In(userLoc).Format("2006-01-02") != p.DepartureDate {
			continue
		}

		// cabin class
		if len(p.CabinClass) > 0 {
			match := false
			fare := strings.ToUpper(f.Fare.Class)

			for _, c := range p.CabinClass {
				if fare == strings.ToUpper(c) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		// passengers vs seats
		if f.SeatsAvailable < p.Passengers {
			continue
		}

		filteredResults = append(filteredResults, f)
	}

	var results []external.FlightResult
	for _, f := range filteredResults {
		flightID := f.FlightNumber + "_" + string(data.FlightSearchSourceBatikAir)
		departTime, err := time.Parse("2006-01-02T15:04:05-0700", f.DepartureDateTime)
		if err != nil {
			departTime = time.Time{}
		}
		arrivalTime, err := time.Parse("2006-01-02T15:04:05-0700", f.ArrivalDateTime)
		if err != nil {
			arrivalTime = time.Time{}
		}
		duration := arrivalTime.Sub(departTime)
		cabin, checked := ParseWeights(f.BaggageInfo)
		results = append(results, external.FlightResult{
			FlightID: flightID,
			Provider: f.AirlineName,
			Airline: external.FlightAirline{
				Name: f.AirlineName,
				Code: f.AirlineIATA,
			},
			FlightNumber: f.FlightNumber,
			Departure: external.FlightAirportInfo{
				Airport:   f.Origin,
				City:      f.Origin,
				DateTime:  departTime,
				Timestamp: departTime.Unix(),
			},
			Arrival: external.FlightAirportInfo{
				Airport:   f.Destination,
				City:      f.Destination,
				DateTime:  arrivalTime,
				Timestamp: arrivalTime.Unix(),
			},
			Duration: external.FlightDuration{
				TotalMinutes: int(duration.Minutes()),
				Formatted:    fmt.Sprintf("%dh %dm", int(duration.Hours()), int(duration.Minutes())%60),
			},
			Stops: f.NumberOfStops,
			Price: external.FlightPrice{
				Amount:   f.Fare.TotalPrice,
				Currency: f.Fare.CurrencyCode,
			},
			AvailableSeats: f.SeatsAvailable,
			CabinClass:     f.Fare.Class,
			Aircraft:       &f.AircraftModel,
			Amenities:      f.OnboardServices,
			Baggage: external.FlightBaggage{
				CarryOn: *cabin,
				Checked: *checked,
			},
		})

	}
	return results
}

// SearchGarudaIndonesiaDummy simulates Garuda Indonesia flight search.
func (o *FlightsRepo) SearchGarudaIndonesiaDummy(p SearchParams) []external.FlightResult {
	time.Sleep(time.Duration(50+rng.Intn(51)) * time.Millisecond)
	dummyResults := []data.GarudaIndonesiaFlight{
		{
			FlightID:    "GA400",
			Airline:     "Garuda Indonesia",
			AirlineCode: "GA",
			Departure: data.GarudaIndonesiaDeparture{
				Airport:  "CGK",
				City:     "Jakarta",
				Time:     "2025-12-15T06:00:00+07:00",
				Terminal: "3",
			},
			Arrival: data.GarudaIndonesiaArrival{
				Airport:  "DPS",
				City:     "Denpasar",
				Time:     "2025-12-15T08:50:00+08:00",
				Terminal: "I",
			},
			DurationMinutes: 110,
			Stops:           0,
			Aircraft:        "Boeing 737-800",
			Price: data.GarudaIndonesiaPrice{
				Amount:   1250000,
				Currency: "IDR",
			},
			AvailableSeats: 28,
			FareClass:      "economy",
			Baggage: data.GarudaIndonesiaBaggage{
				CarryOn: 1,
				Checked: 2,
			},
			Amenities: []string{
				"wifi",
				"meal",
				"entertainment",
			},
		},
		{
			FlightID:    "GA410",
			Airline:     "Garuda Indonesia",
			AirlineCode: "GA",
			Departure: data.GarudaIndonesiaDeparture{
				Airport:  "CGK",
				City:     "Jakarta",
				Time:     "2025-12-15T09:30:00+07:00",
				Terminal: "3",
			},
			Arrival: data.GarudaIndonesiaArrival{
				Airport:  "DPS",
				City:     "Denpasar",
				Time:     "2025-12-15T12:25:00+08:00",
				Terminal: "I",
			},
			DurationMinutes: 115,
			Stops:           0,
			Aircraft:        "Airbus A330-300",
			Price: data.GarudaIndonesiaPrice{
				Amount:   1450000,
				Currency: "IDR",
			},
			AvailableSeats: 15,
			FareClass:      "economy",
			Baggage: data.GarudaIndonesiaBaggage{
				CarryOn: 1,
				Checked: 2,
			},
			Amenities: []string{
				"wifi",
				"power_outlet",
				"meal",
				"entertainment",
			},
		},
		{
			FlightID:    "GA315",
			Airline:     "Garuda Indonesia",
			AirlineCode: "GA",
			Departure: data.GarudaIndonesiaDeparture{
				Airport:  "CGK",
				City:     "Jakarta",
				Time:     "2025-12-15T14:00:00+07:00",
				Terminal: "3",
			},
			Arrival: data.GarudaIndonesiaArrival{
				Airport:  "SUB",
				City:     "Surabaya",
				Time:     "2025-12-15T15:30:00+07:00",
				Terminal: "2",
			},
			DurationMinutes: 90,
			Stops:           0,
			Aircraft:        "Boeing 737",
			Price: data.GarudaIndonesiaPrice{
				Amount:   1850000,
				Currency: "IDR",
			},
			Segments: []data.GarudaIndonesiaFlightSegment{
				{
					FlightNumber: "GA315",
					Departure: data.GarudaIndonesiaSegmentDep{
						Airport: "CGK",
						Time:    "2025-12-15T14:00:00+07:00",
					},
					Arrival: data.GarudaIndonesiaSegmentArr{
						Airport: "SUB",
						Time:    "2025-12-15T15:30:00+07:00",
					},
					DurationMinutes: 90,
				},
				{
					FlightNumber: "GA332",
					Departure: data.GarudaIndonesiaSegmentDep{
						Airport: "SUB",
						Time:    "2025-12-15T17:15:00+07:00",
					},
					Arrival: data.GarudaIndonesiaSegmentArr{
						Airport: "DPS",
						Time:    "2025-12-15T18:45:00+08:00",
					},
					DurationMinutes: 90,
					LayoverMinutes:  105,
				},
			},
			AvailableSeats: 22,
			FareClass:      "economy",
			Baggage: data.GarudaIndonesiaBaggage{
				CarryOn: 1,
				Checked: 2,
			},
		},
	}

	filteredResults := make([]data.GarudaIndonesiaFlight, 0)
	for _, f := range dummyResults {
		// origin and destination
		if f.Departure.Airport != p.Origin || f.Arrival.Airport != p.Destination {
			continue
		}

		// departure date (YYYY-MM-DD) using timezone
		userLoc, err := time.LoadLocation(p.Timezone)
		if err != nil {
			userLoc = time.Local
		}

		depTime, err := time.Parse(
			time.RFC3339,
			f.Departure.Time,
		)
		if err != nil {
			continue
		}

		if depTime.In(userLoc).Format("2006-01-02") != p.DepartureDate {
			continue
		}

		// cabin class
		if len(p.CabinClass) > 0 {
			match := false
			fare := strings.ToUpper(f.FareClass)

			for _, c := range p.CabinClass {
				if fare == strings.ToUpper(c) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		// passengers vs seats
		if f.AvailableSeats < p.Passengers {
			continue
		}

		filteredResults = append(filteredResults, f)
	}

	var results []external.FlightResult
	for _, f := range filteredResults {
		flightID := f.FlightID + "_" + string(data.FlightSearchSourceGarudaIndonesia)
		departTime, err := time.Parse(time.RFC3339, f.Departure.Time)
		if err != nil {
			departTime = time.Time{}
		}
		arrivalTime, err := time.Parse(time.RFC3339, f.Arrival.Time)
		if err != nil {
			arrivalTime = time.Time{}
		}
		duration := arrivalTime.Sub(departTime)
		results = append(results, external.FlightResult{
			FlightID: flightID,
			Provider: f.Airline,
			Airline: external.FlightAirline{
				Name: f.Airline,
				Code: f.AirlineCode,
			},
			FlightNumber: f.FlightID,
			Departure: external.FlightAirportInfo{
				Airport:   f.Departure.Airport,
				City:      f.Departure.City,
				DateTime:  departTime,
				Timestamp: departTime.Unix(),
			},
			Arrival: external.FlightAirportInfo{
				Airport:   f.Arrival.Airport,
				City:      f.Arrival.City,
				DateTime:  arrivalTime,
				Timestamp: arrivalTime.Unix(),
			},
			Duration: external.FlightDuration{
				TotalMinutes: int(duration.Minutes()),
				Formatted:    fmt.Sprintf("%dh %dm", int(duration.Hours()), int(duration.Minutes())%60),
			},
			Stops: f.Stops,
			Price: external.FlightPrice{
				Amount:   f.Price.Amount,
				Currency: f.Price.Currency,
			},
			AvailableSeats: f.AvailableSeats,
			Aircraft:       &f.Aircraft,
			Amenities:      f.Amenities,
			CabinClass:     f.FareClass,
			Baggage: external.FlightBaggage{
				CarryOn: strconv.Itoa(f.Baggage.CarryOn),
				Checked: strconv.Itoa(f.Baggage.Checked),
			},
		})

	}
	return results
}

// SearchLionAirDummy simulates Lion Air flight search.
func (o *FlightsRepo) SearchLionAirDummy(p SearchParams) []external.FlightResult {
	time.Sleep(time.Duration(100+rng.Intn(101)) * time.Millisecond)
	dummyResults := []data.LionAirFlight{
		{
			FlightId: "JT740",
			Carrier: data.LionAirCarrier{
				Name: "Lion Air",
				Iata: "JT",
			},
			Route: data.LionAirRoute{
				From: data.LionAirAirport{
					Code: "CGK",
					Name: "Soekarno-Hatta International",
					City: "Jakarta",
				},
				To: data.LionAirAirport{
					Code: "DPS",
					Name: "Ngurah Rai International",
					City: "Denpasar",
				},
			},
			Schedule: data.LionAirSchedule{
				Departure:         "2025-12-15T05:30:00",
				DepartureTimezone: "Asia/Jakarta",
				Arrival:           "2025-12-15T08:15:00",
				ArrivalTimezone:   "Asia/Makassar",
			},
			FlightTime: 105,
			IsDirect:   true,
			Pricing: data.LionAirPricing{
				Total:    950000,
				Currency: "IDR",
				FareType: "ECONOMY",
			},
			SeatsLeft: 45,
			PlaneType: "Boeing 737-900ER",
			Services: data.LionAirServices{
				WifiAvailable: false,
				MealsIncluded: false,
				BaggageAllowance: data.LionAirBaggageAllowance{
					Cabin: "7 kg",
					Hold:  "20 kg",
				},
			},
		},
		{
			FlightId: "JT742",
			Carrier: data.LionAirCarrier{
				Name: "Lion Air",
				Iata: "JT",
			},
			Route: data.LionAirRoute{
				From: data.LionAirAirport{
					Code: "CGK",
					Name: "Soekarno-Hatta International",
					City: "Jakarta",
				},
				To: data.LionAirAirport{
					Code: "DPS",
					Name: "Ngurah Rai International",
					City: "Denpasar",
				},
			},
			Schedule: data.LionAirSchedule{
				Departure:         "2025-12-15T11:45:00",
				DepartureTimezone: "Asia/Jakarta",
				Arrival:           "2025-12-15T14:35:00",
				ArrivalTimezone:   "Asia/Makassar",
			},
			FlightTime: 110,
			IsDirect:   true,
			Pricing: data.LionAirPricing{
				Total:    890000,
				Currency: "IDR",
				FareType: "ECONOMY",
			},
			SeatsLeft: 38,
			PlaneType: "Boeing 737-800",
			Services: data.LionAirServices{
				WifiAvailable: false,
				MealsIncluded: false,
				BaggageAllowance: data.LionAirBaggageAllowance{
					Cabin: "7 kg",
					Hold:  "20 kg",
				},
			},
		},
		{
			FlightId: "JT650",
			Carrier: data.LionAirCarrier{
				Name: "Lion Air",
				Iata: "JT",
			},
			Route: data.LionAirRoute{
				From: data.LionAirAirport{
					Code: "CGK",
					Name: "Soekarno-Hatta International",
					City: "Jakarta",
				},
				To: data.LionAirAirport{
					Code: "DPS",
					Name: "Ngurah Rai International",
					City: "Denpasar",
				},
			},
			Schedule: data.LionAirSchedule{
				Departure:         "2025-12-15T16:20:00",
				DepartureTimezone: "Asia/Jakarta",
				Arrival:           "2025-12-15T21:10:00",
				ArrivalTimezone:   "Asia/Makassar",
			},
			FlightTime: 230,
			IsDirect:   false,
			StopCount:  1,
			Layovers: []data.LionAirLayover{
				{
					Airport:         "SUB",
					DurationMinutes: 75,
				},
			},
			Pricing: data.LionAirPricing{
				Total:    780000,
				Currency: "IDR",
				FareType: "ECONOMY",
			},
			SeatsLeft: 52,
			PlaneType: "Boeing 737-800",
			Services: data.LionAirServices{
				WifiAvailable: false,
				MealsIncluded: false,
				BaggageAllowance: data.LionAirBaggageAllowance{
					Cabin: "7 kg",
					Hold:  "20 kg",
				},
			},
		},
	}

	filteredResults := make([]data.LionAirFlight, 0)
	for _, f := range dummyResults {
		// origin and destination
		if f.Route.From.Code != p.Origin || f.Route.To.Code != p.Destination {
			continue
		}

		// departure date (YYYY-MM-DD) using timezone
		depLoc, err := time.LoadLocation(f.Schedule.DepartureTimezone)
		if err != nil {
			continue
		}

		userLoc, err := time.LoadLocation(p.Timezone)

		depTime, err := time.ParseInLocation(
			"2006-01-02T15:04:05",
			f.Schedule.Departure,
			depLoc,
		)
		if err != nil {
			continue
		}

		if depTime.In(userLoc).Format("2006-01-02") != p.DepartureDate {
			continue
		}

		// cabin class
		if len(p.CabinClass) > 0 {
			match := false
			fare := strings.ToUpper(f.Pricing.FareType)

			for _, c := range p.CabinClass {
				if fare == strings.ToUpper(c) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		// passengers vs seats
		if f.SeatsLeft < p.Passengers {
			continue
		}

		filteredResults = append(filteredResults, f)
	}

	var results []external.FlightResult
	for _, f := range filteredResults {
		flightID := f.FlightId + "_" + string(data.FlightSearchSourceLionAir)
		loc, err := time.LoadLocation(f.Schedule.DepartureTimezone)
		if err != nil {
			loc = time.Local
		}
		departTime, err := time.ParseInLocation("2006-01-02T15:04:05", f.Schedule.Departure, loc)
		if err != nil {
			departTime = time.Time{}
		}
		loc, err = time.LoadLocation(f.Schedule.ArrivalTimezone)
		if err != nil {
			loc = time.Local
		}
		arrivalTime, err := time.ParseInLocation("2006-01-02T15:04:05", f.Schedule.Arrival, loc)
		if err != nil {
			arrivalTime = time.Time{}
		}
		duration := arrivalTime.Sub(departTime)
		results = append(results, external.FlightResult{
			FlightID: flightID,
			Provider: f.Carrier.Name,
			Airline: external.FlightAirline{
				Name: f.Carrier.Name,
				Code: f.Carrier.Iata,
			},
			FlightNumber: f.FlightId,
			Departure: external.FlightAirportInfo{
				Airport:   f.Route.From.Name,
				City:      f.Route.From.City,
				DateTime:  departTime,
				Timestamp: departTime.Unix(),
			},
			Arrival: external.FlightAirportInfo{
				Airport:   f.Route.To.Name,
				City:      f.Route.To.City,
				DateTime:  arrivalTime,
				Timestamp: arrivalTime.Unix(),
			},
			Duration: external.FlightDuration{
				TotalMinutes: int(duration.Minutes()),
				Formatted:    fmt.Sprintf("%dh %dm", int(duration.Hours()), int(duration.Minutes())%60),
			},
			Stops: int(f.StopCount),
			Price: external.FlightPrice{
				Amount:   int64(f.Pricing.Total),
				Currency: f.Pricing.Currency,
			},
			AvailableSeats: f.SeatsLeft,
			Aircraft:       &f.PlaneType,
			Amenities: func() []string {
				var amenities []string
				if f.Services.MealsIncluded {
					amenities = append(amenities, "Meal")
				}
				if f.Services.WifiAvailable {
					amenities = append(amenities, "Wifi")
				}
				return amenities
			}(),
			CabinClass: f.Pricing.FareType,
			Baggage: external.FlightBaggage{
				CarryOn: f.Services.BaggageAllowance.Cabin,
				Checked: f.Services.BaggageAllowance.Hold,
			},
		})
	}

	return results
}

// Search aggregates results from all enabled providers and returns
// a unified flight search response.
//
// Execution flow:
// 1. Build cache key from all inputs
// 2. Return cached response if present
// 3. Normalize search parameters
// 4. Execute provider searches concurrently
// 5. Aggregate results
// 6. Apply sorting strategy
// 7. Apply result limit
// 8. Build metadata and response
// 9. Cache response for short TTL
//
// Sorting rules:
// - Flights with available seats always come first
// - Default order: lowest price
// - Best value: weighted score (price 60%, duration 30%, stops 10%)
//
// TODO: Pagination. Because its from multiple source, try k-way sort for pagination.
func (o *FlightsRepo) Search(
	limit int64,
	order OrderBy,
	origin string,
	destination string,
	departure_date string,
	timezone string,
	passengers int,
	cabin_class string,
	providers []string) (external.FlightsSearchResponse, error) {
	cacheKey := fmt.Sprintf("flights:%d-%s-%s-%s-%s-%d-%s-%s", limit, order, origin, destination, departure_date, passengers, cabin_class, strings.Join(providers, ","))
	if cachedResp, found := o.cache.Get(cacheKey); found {
		if resp, ok := cachedResp.(external.FlightsSearchResponse); ok {
			resp.Metadata.CacheHit = true
			o.logger.Info().Str("cache_key", cacheKey).Msg("Cache hit on flights search")
			return resp, nil
		}
	}

	o.logger.Info().Interface("limit", limit).Str("cache_key", cacheKey).Msg("Cache miss - executing flights search")
	startTime := time.Now()

	params := SearchParams{
		Origin:        origin,
		Destination:   destination,
		DepartureDate: departure_date,
		Timezone:      timezone,
		Passengers:    passengers,
		CabinClass:    NormalizeCabinClasses(cabin_class),
	}
	type searchFn func(SearchParams) []external.FlightResult

	searchers := map[string]searchFn{
		"airasia":         o.SearchAirAsiaDummy,
		"batikair":        o.SearchBatikAirDummy,
		"garudaindonesia": o.SearchGarudaIndonesiaDummy,
		"lionair":         o.SearchLionAirDummy,
	}

	resultsCh := make(chan []external.FlightResult)
	var wg sync.WaitGroup

	timeout := 200 * time.Millisecond
	providersQueried := 0
	for _, p := range providers {
		fn, ok := searchers[strings.ToLower(p)]
		if !ok {
			continue
		}

		wg.Add(1)
		go func(f searchFn) {
			defer wg.Done()

			// per-provider timeout
			resCh := make(chan []external.FlightResult, 1)
			go func() {
				resCh <- f(params)
			}()

			select {
			case r := <-resCh:
				resultsCh <- r
			case <-time.After(timeout):
				resultsCh <- nil // mark provider as failed
			}
		}(fn)

		providersQueried++
	}

	// close resultsCh when all done
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	// collect results
	results := []external.FlightResult{}
	providersFailed := 0
	for r := range resultsCh {
		if r == nil {
			providersFailed++
			continue
		}
		results = append(results, r...)
	}

	// Apply sorting based on order parameter
	sort.Slice(results, func(i, j int) bool {
		// ALWAYS: available first (AvailableSeats > 0)
		availableI := results[i].AvailableSeats > 0
		availableJ := results[j].AvailableSeats > 0
		if availableI != availableJ {
			return availableI // Available before unavailable
		}

		// DEFAULT sorting: lowest price first (within available/unavailable groups)
		if order == FlightsSearchOrderDefault {
			return results[i].Price.Amount < results[j].Price.Amount
		}

		// BEST_VALUE: weighted composite score (within available group only)
		var maxPrice, maxDuration, maxStops float64
		// Dynamic max from current results (only available flights for best_value)
		if order == FlightsSearchOrderBestValue {
			for _, f := range results {
				if f.AvailableSeats > 0 {
					if float64(f.Price.Amount) > maxPrice {
						maxPrice = float64(f.Price.Amount)
					}
					if float64(f.Duration.TotalMinutes) > maxDuration {
						maxDuration = float64(f.Duration.TotalMinutes)
					}
					if float64(f.Stops) > maxStops {
						maxStops = float64(f.Stops)
					}
				}
			}
			if maxPrice == 0 {
				maxPrice = 2000000
			}
			if maxDuration == 0 {
				maxDuration = 300
			}
			if maxStops == 0 {
				maxStops = 2
			}

			priceNormI := float64(results[i].Price.Amount) / maxPrice
			durationNormI := float64(results[i].Duration.TotalMinutes) / maxDuration
			stopsNormI := float64(results[i].Stops) / maxStops
			scoreI := (0.6 * priceNormI) + (0.30 * durationNormI) + (0.10 * stopsNormI)

			priceNormJ := float64(results[j].Price.Amount) / maxPrice
			durationNormJ := float64(results[j].Duration.TotalMinutes) / maxDuration
			stopsNormJ := float64(results[j].Stops) / maxStops
			scoreJ := (0.6 * priceNormJ) + (0.30 * durationNormJ) + (0.10 * stopsNormJ)

			return scoreI < scoreJ
		}

		// Fallback: preserve collection order
		return false
	})

	totalResult := len(results)
	if limit > 0 && limit < int64(len(results)) {
		results = results[:limit]
	}

	duration := time.Since(startTime).Milliseconds()
	// TODO: Change to DepartureStartDate and DepartureEndDate
	// TODO: Add price filter
	// TODO: Add More Filter
	// TODO: Add More Order
	providersInput := strings.Join(providers, ",")
	if len(providers) == len(ValidProviders) {
		providersInput = "all"
	}
	response := external.FlightsSearchResponse{
		SearchCriteria: external.FlightsSearchCriteria{
			Origin:        origin,
			Destination:   destination,
			DepartureDate: departure_date,
			Passengers:    passengers,
			CabinClass:    cabin_class,
			OrderBy:       string(order),
			Providers:     providersInput,
			Limit:         limit,
		},
		Metadata: external.FlightsMetadata{
			TotalResults:       totalResult,
			ProvidersQueried:   providersQueried,
			ProvidersSucceeded: providersQueried - providersFailed,
			ProvidersFailed:    providersFailed,
			SearchTimeMS:       int64(duration),
			CacheHit:           false,
		},
		Flights: results,
	}

	o.cache.Set(cacheKey, response, 10*time.Second)

	return response, nil
}
