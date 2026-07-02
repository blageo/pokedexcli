package pokeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetLocations(t *testing.T) {
	nextURL := "https://pokeapi.co/api/v2/location-area/?offset=20&limit=20"
	body := LocationsResponse{
		Count: 1000,
		Next:  &nextURL,
		Results: []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}{
			{Name: "canalave-city-area", URL: "https://pokeapi.co/api/v2/location-area/1/"},
			{Name: "eterna-city-area", URL: "https://pokeapi.co/api/v2/location-area/2/"},
		},
	}
	data, _ := json.Marshal(body)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(data)
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	url := server.URL
	resp, err := client.GetLocations(&url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(resp.Results))
	}
	if resp.Results[0].Name != "canalave-city-area" {
		t.Errorf("unexpected first result: %s", resp.Results[0].Name)
	}
	if resp.Next == nil || *resp.Next != nextURL {
		t.Errorf("unexpected Next URL: %v", resp.Next)
	}
}

func TestGetLocationsCached(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		data, _ := json.Marshal(LocationsResponse{Count: 1})
		w.Write(data)
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	url := server.URL
	client.GetLocations(&url)
	client.GetLocations(&url)

	if calls != 1 {
		t.Errorf("expected 1 HTTP call due to caching, got %d", calls)
	}
}

func TestGetLocationEncounters(t *testing.T) {
	body := LocationEncountersResponse{
		ID:   1,
		Name: "canalave-city-area",
		PokemonEncounters: []struct {
			Pokemon struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"pokemon"`
			VersionDetails []struct {
				Version struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"version"`
				MaxChance        int `json:"max_chance"`
				EncounterDetails []struct {
					MinLevel        int   `json:"min_level"`
					MaxLevel        int   `json:"max_level"`
					ConditionValues []any `json:"condition_values"`
					Chance          int   `json:"chance"`
					Method          struct {
						Name string `json:"name"`
						URL  string `json:"url"`
					} `json:"method"`
				} `json:"encounter_details"`
			} `json:"version_details"`
		}{
			{
				Pokemon: struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				}{Name: "pidgey", URL: "https://pokeapi.co/api/v2/pokemon/16/"},
			},
			{
				Pokemon: struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				}{Name: "starly", URL: "https://pokeapi.co/api/v2/pokemon/396/"},
			},
		},
	}
	data, _ := json.Marshal(body)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(data)
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	locationName := "canalave-city-area"
	url := server.URL
	resp, err := client.GetLocationEncounters(locationName, &url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Name != "canalave-city-area" {
		t.Errorf("unexpected location name: %s", resp.Name)
	}
	if len(resp.PokemonEncounters) != 2 {
		t.Errorf("expected 2 Pokemon encounters, got %d", len(resp.PokemonEncounters))
	}
	if resp.PokemonEncounters[0].Pokemon.Name != "pidgey" {
		t.Errorf("unexpected Pokemon name: %s", resp.PokemonEncounters[0].Pokemon.Name)
	}
	if resp.PokemonEncounters[1].Pokemon.Name != "starly" {
		t.Errorf("unexpected Pokemon name: %s", resp.PokemonEncounters[1].Pokemon.Name)
	}
}

func TestGetLocationEncountersCached(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		data, _ := json.Marshal(LocationEncountersResponse{ID: 1, Name: "canalave-city-area"})
		w.Write(data)
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	locationName := "canalave-city-area"
	url := server.URL
	client.GetLocationEncounters(locationName, &url)
	client.GetLocationEncounters(locationName, &url)

	if calls != 1 {
		t.Errorf("expected 1 HTTP call due to caching, got %d", calls)
	}
}
