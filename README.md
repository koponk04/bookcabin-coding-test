# Search API

## Overview

This service exposes a single read-only HTTP endpoint for flight search.

The `/v1/flights` endpoint accepts validated search criteria (origin, destination, departure date, passengers, cabin class, providers, ordering, and limit), queries multiple airline providers, normalizes their responses into a unified flight model, aggregates and sorts the results, and returns them in a consistent JSON format.

The API is stateless. Each request is processed independently and does not rely on server-side sessions. To reduce repeated computation for identical searches, the API supports short-lived HTTP caching using `ETag` and `Cache-Control` headers.

The response always includes:

* The effective search criteria used for the request
* Metadata describing provider execution and performance
* A list of matching flights in a normalized structure

This API is designed for backend consumption and focuses on correctness, predictable behavior, and clear trade-offs rather than UI concerns or long-term persistence.

## Requirements

### Core Functionality

1. **Aggregate Flight Data from Multiple Sources**

   * Fetch flight data from multiple airline/provider APIs (mocked).
   * Normalize heterogeneous responses into a unified flight format.
   * Handle varying response structures and optional/missing fields.

2. **Search & Filter Capabilities**

   * Search by origin, destination, and departure date.
   * Optional filters:

     * Price range
     * Number of stops
     * Departure and arrival time
     * Airlines
     * Total duration
   * Sorting options:

     * Price (lowest/highest)
     * Duration (shortest/longest)
     * Departure time
     * Arrival time

3. **Price Comparison & Ranking**

   * Compare prices across providers for identical flights.
   * Calculate total trip duration including layovers.
   * Rank flights using “best value” combining price and convenience.

4. **Handle Data Inconsistencies**

   * Normalize time formats and time zones.
   * Validate flight data (e.g., arrival after departure).
   * Handle missing optional fields gracefully.

### Technical Requirements

* Clean, production-ready code with proper error handling.
* Clear separation of concerns (providers, aggregation, filtering, caching).
* Efficient performance and complexity-aware implementation.
* Documented setup, usage, and API behavior in a README.

### Mock Provider Behavior

* **Garuda Indonesia**: Fast response (50–100 ms).
* **Lion Air**: Medium response (100–200 ms).
* **Batik Air**: Slower response (200–400 ms).
* **AirAsia**: Fast but occasionally fails (90% success rate, 50–150 ms).

### Constraints

* Any libraries or packages are allowed.
* Backend-only implementation; no UI required.
* Provider APIs should be mocked; no actual HTTP calls.

### Optional / Bonus Features

* Implement “best value” scoring (price + convenience).
* Support round-trip searches.
* Proper timezone conversions (WIB, WITA, WIT).
* Rate limiting for provider APIs.
* Retry logic with exponential backoff for failed calls.
* Currency display formatting (IDR with thousands separator).
* Parallel provider queries with timeout handling.
* Multi-city search support.


## API Design

### Endpoint

* **Method:** GET
* **Path:** `/v1/flights`
* **Description:** Search for flights across multiple airline providers with filtering, sorting, and aggregation.

### Query Parameters

| Parameter      | Type    | Required | Description                                | Constraints / Validation                                                   |
| -------------- | ------- | -------- | ------------------------------------------ | -------------------------------------------------------------------------- |
| origin         | string  | yes      | IATA code of the departure airport         | 3 uppercase letters (`^[A-Z]{3}$`)                                         |
| destination    | string  | yes      | IATA code of the arrival airport           | 3 uppercase letters (`^[A-Z]{3}$`)                                         |
| departure_date | string  | yes      | Date of departure                          | ISO date format (`YYYY-MM-DD`)                                             |
| passengers     | integer | no       | Number of passengers                       | 1–1000, default 1                                                          |
| cabin_class    | string  | no       | Cabin class (economy, business, etc.)      | Optional                                                                   |
| providers      | array   | no       | List of airline providers to query         | Allowed values: `all`, `airasia`, `batikair`, `garudaindonesia`, `lionair` |
| order_by       | string  | no       | Sorting strategy                           | `default` or `best_value`                                                  |
| limit          | integer | no       | Maximum number of flight results to return | 1–100                                                                      |

### Request Example

```
GET /v1/flights?origin=CGK&destination=DPS&departure_date=2025-12-15&passengers=2&cabin_class=economy&providers=airasia,garudaindonesia&order_by=best_value&limit=10
```

### Response Schema

* **search_criteria**: Echoes the effective search parameters.
* **metadata**: Includes total results, provider success/failure, search time, and cache hit.
* **flights**: List of flights with normalized fields:

  * `id`, `provider`, `airline` (name + code), `flight_number`
  * `departure` and `arrival` (airport, city, datetime, timestamp)
  * `duration` (total minutes + formatted string)
  * `stops`, `price` (amount + currency), `available_seats`, `cabin_class`
  * Optional: `aircraft`, `amenities`, `baggage` (carry-on + checked)

### Response Example

```json
{
  "search_criteria": {
    "origin": "CGK",
    "destination": "DPS",
    "departure_date": "2025-12-15",
    "passengers": 2,
    "cabin_class": "economy",
    "order_by": "best_value",
    "providers": "airasia,garudaindonesia",
    "limit": 10
  },
  "metadata": {
    "total_results": 5,
    "providers_queried": 2,
    "providers_succeeded": 2,
    "providers_failed": 0,
    "search_time_ms": 85,
    "cache_hit": false
  },
  "flights": [
    {
      "id": "QZ7250_AirAsia",
      "provider": "AirAsia",
      "airline": {"name": "AirAsia", "code": "QZ"},
      "flight_number": "QZ7250",
      "departure": {"airport": "CGK", "city": "Jakarta", "datetime": "2025-12-15T08:00:00+07:00", "timestamp": 1765785600},
      "arrival": {"airport": "DPS", "city": "Bali", "datetime": "2025-12-15T12:20:00+08:00", "timestamp": 1765798800},
      "duration": {"total_minutes": 260, "formatted": "4h 20m"},
      "stops": 1,
      "price": {"amount": 485000, "currency": "IDR"},
      "available_seats": 88,
      "cabin_class": "economy",
      "aircraft": null,
      "amenities": null,
      "baggage": {"carry_on": "Cabin baggage only", "checked": "Additional fee"}
    }
  ]
}
```

### Error Responses

| HTTP Status | Description           | Schema     |
| ----------- | --------------------- | ---------- |
| 400         | Invalid request       | `APIError` |
| 500         | Internal server error | `APIError` |

**APIError Schema**

* `httpStatusCode`: HTTP status code
* `debugId`: Optional internal ID for debugging
* `message`: Human-readable error message
* `errorCode`: Machine-readable error code

Example:

```json
{
  "httpStatusCode": 400,
  "debugId": "abc123",
  "message": "Invalid origin code",
  "errorCode": "INVALID_ORIGIN"
}
```

## Search Behavior

The search behavior in this code performs the following steps for each provider:

1. **Simulated Provider Query**
   Each provider function (`searchAirAsiaDummy`, `searchBatikAirDummy`, `searchGarudaIndonesiaDummy`, `searchLionAirDummy`) simulates API latency using `time.Sleep` and sometimes introduces a random failure.

2. **Filter by Search Parameters**

   * **Origin & Destination**: Flights are excluded if they do not match the requested `Origin` and `Destination`.
   * **Departure Date**: Flights are matched by date, taking into account the user's timezone.
   * **Cabin Class**: Flights are filtered if the requested cabin class does not match the flight’s class.
   * **Passenger Count**: Flights with fewer available seats than requested are excluded.

3. **Normalize Provider Data**
   Each provider’s native flight structure is mapped to a unified `external.FlightResult` structure, which includes:

   * Flight ID and Provider
   * Airline name and code
   * Flight number
   * Departure and arrival information (`Airport`, `City`, `DateTime`, `Timestamp`)
   * Duration (total minutes and formatted string)
   * Stops or connections count
   * Price and currency
   * Available seats
   * Cabin class
   * Aircraft and amenities
   * Baggage info (carry-on, checked)

4. **Parse & Convert Specific Fields**

   * Baggage weights are extracted from strings for Batik Air.
   * Flight durations are calculated by subtracting departure from arrival time.
   * Stops or layovers are counted from provider-specific fields.
   * Airline codes are extracted from flight numbers if needed.

5. **Return Consolidated Results**
   Each function returns a slice of normalized `external.FlightResult` matching the search criteria. This allows multiple provider results to be aggregated consistently.

6. **Caching & Concurrency** (mentioned in package comment, though not shown in these functions)

   * Results are likely cached for short-term reuse.
   * Queries can run concurrently for multiple providers to reduce search latency.

The overall behavior ensures a consistent, provider-agnostic search experience while respecting filters like origin, destination, date, passengers, and cabin class.

```mermaid
flowchart TD
    A[User Input: Origin, Destination, Date, Passengers, Cabin Class] --> B[Parallel Queries to Providers]
    B --> B1[AirAsia Search]
    B --> B2[Batik Air Search]
    B --> B3[Garuda Indonesia Search]
    B --> B4[Lion Air Search]
    
    B1 --> C[Filter: Origin, Destination, Date, Cabin Class, Seats]
    B2 --> C
    B3 --> C
    B4 --> C
    
    C --> D[Normalize Provider Data to FlightResult]
    D --> E[Aggregate All Provider Results]
    E --> F[Sort & Apply Limit]
    F --> G[Return Consolidated Search Results to User]
```

## 🚀 Getting Started

### Prerequisites

- Docker and [Docker Compose](https://docs.docker.com/compose/install/)
- Make
- Go

### Start the Application

```bash
git clone https://github.com/koponk04/bookcabin-coding-test.git
cd bookcabin-coding-test
make start
```

Your API is now running at `http://localhost:8080`

**Try it out:**

Visit the swagger UI : http://localhost:8080/swagger/index.html

## Notes

I didn’t have any prior Go projects, so I started learning Go from scratch using the template at https://github.com/rameshsunkara/go-rest-api-example. The full README is available here: https://github.com/rameshsunkara/go-rest-api-example/blob/main/README.md.

Reasons for choosing this template:

- **Production-Ready**: Includes graceful shutdown, health checks, and structured logging.  
- **Security-Focused**: OWASP-compliant, multi-tier authentication, and security headers.  
- **Observability**: Flight recorder tracing, Prometheus metrics, and pprof profiling.  
- **Test Coverage**: 70%+ coverage with parallel testing support.  
- **Docker-Ready**: Optimized multi-stage builds using BuildKit.
