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
