package db_test

import (
	"strings"
	"testing"

	"github.com/rameshsunkara/go-rest-api-example/internal/db"
	"github.com/rameshsunkara/go-rest-api-example/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testFlightsLogger = logger.New("debug", nil)

func TestNewFlightsRepo(t *testing.T) {
	t.Parallel()
	repo, err := db.NewFlightsRepo(testFlightsLogger)
	require.NoError(t, err)
	assert.NotNil(t, repo)

	repoNil, err := db.NewFlightsRepo(nil)
	assert.Error(t, err)
	assert.Nil(t, repoNil)
}

func TestGetStringPart(t *testing.T) {
	tests := []struct {
		input  string
		output string
	}{
		{"QZ520", "QZ"},
		{"ID6514", "ID"},
		{"AB123CD", "ABCD"},
		{"123456", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			res := db.GetStringPart(tt.input)
			assert.Equal(t, tt.output, res)
		})
	}
}

func TestNormalizeCabinClasses(t *testing.T) {
	tests := []struct {
		input  string
		output []string
	}{
		{"economy", []string{"economy"}},
		{"economy,business", []string{"economy", "business"}},
		{"economy, ,business", []string{"economy", "business"}},
		{"", []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			res := db.NormalizeCabinClasses(tt.input)
			assert.Equal(t, tt.output, res)
		})
	}
}

func TestSearchAirAsiaDummy(t *testing.T) {
	repo, _ := db.NewFlightsRepo(testFlightsLogger)
	params := db.SearchParams{
		Origin:        "CGK",
		Destination:   "DPS",
		DepartureDate: "2025-12-15",
		Timezone:      "Asia/Jakarta",
		Passengers:    1,
		CabinClass:    []string{"economy"},
	}

	results := repo.SearchAirAsiaDummy(params)
	require.NotNil(t, results)
	require.Greater(t, len(results), 0)

	for _, f := range results {
		assert.Equal(t, "AirAsia", f.Provider)
		assert.Equal(t, params.Origin, f.Departure.Airport)
		assert.Equal(t, params.Destination, f.Arrival.Airport)
		assert.GreaterOrEqual(t, f.AvailableSeats, params.Passengers)
	}
}

func TestSearchBatikAirDummy(t *testing.T) {
	repo, _ := db.NewFlightsRepo(testFlightsLogger)
	params := db.SearchParams{
		Origin:        "CGK",
		Destination:   "DPS",
		DepartureDate: "2025-12-15",
		Timezone:      "Asia/Jakarta",
		Passengers:    1,
		CabinClass:    []string{"Y"},
	}

	results := repo.SearchBatikAirDummy(params)
	require.NotNil(t, results)
	require.Greater(t, len(results), 0)

	for _, f := range results {
		assert.True(t, strings.HasPrefix(f.FlightNumber, "ID"))
		assert.Equal(t, params.Origin, f.Departure.Airport)
		assert.Equal(t, params.Destination, f.Arrival.Airport)
		assert.GreaterOrEqual(t, f.AvailableSeats, params.Passengers)
	}
}

func TestParseWeights(t *testing.T) {
	cabin, checked := db.ParseWeights("7kg cabin, 20kg checked")
	require.NotNil(t, cabin)
	require.NotNil(t, checked)
	assert.Equal(t, "7", *cabin)
	assert.Equal(t, "checked", *checked)

	cabin, checked = db.ParseWeights("invalid string")
	assert.Nil(t, cabin)
	assert.Nil(t, checked)
}
