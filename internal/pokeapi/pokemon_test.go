package pokeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

type rewriteTransport struct {
	target *url.URL
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = t.target.Scheme
	req.URL.Host = t.target.Host
	return http.DefaultTransport.RoundTrip(req)
}

func newTestClient(server *httptest.Server) Client {
	serverURL, err := url.Parse(server.URL)
	if err != nil {
		panic(err)
	}

	return Client{
		httpClient: &http.Client{
			Timeout:   5 * time.Second,
			Transport: &rewriteTransport{target: serverURL},
		},
		cache: NewCache(5 * time.Minute),
	}
}

func TestGetPokemon(t *testing.T) {
	pokemon := Pokemon{
		ID:             25,
		Name:           "pikachu",
		BaseExperience: 112,
		Height:         4,
		Weight:         60,
	}
	pokemon.Stats = []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	}{
		{
			BaseStat: 35,
			Effort:   0,
			Stat: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "hp", URL: "https://pokeapi.co/api/v2/stat/1/"},
		},
	}
	pokemon.Types = []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	}{
		{
			Slot: 1,
			Type: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "electric", URL: "https://pokeapi.co/api/v2/type/13/"},
		},
	}

	data, err := json.Marshal(pokemon)
	if err != nil {
		t.Fatalf("failed to marshal test data: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(data)
	}))
	defer server.Close()

	client := newTestClient(server)
	resp, err := client.GetPokemon("pikachu")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.ID != 25 {
		t.Errorf("expected ID 25, got %d", resp.ID)
	}
	if resp.Name != "pikachu" {
		t.Errorf("expected name pikachu, got %s", resp.Name)
	}
	if resp.BaseExperience != 112 {
		t.Errorf("expected base experience 112, got %d", resp.BaseExperience)
	}
	if len(resp.Stats) != 1 || resp.Stats[0].BaseStat != 35 || resp.Stats[0].Stat.Name != "hp" {
		t.Errorf("unexpected stats: %+v", resp.Stats)
	}
	if len(resp.Types) != 1 || resp.Types[0].Type.Name != "electric" {
		t.Errorf("unexpected types: %+v", resp.Types)
	}
}

func TestGetPokemonCached(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		data, _ := json.Marshal(Pokemon{ID: 1, Name: "bulbasaur"})
		w.Write(data)
	}))
	defer server.Close()

	client := newTestClient(server)
	client.GetPokemon("pikachu")
	client.GetPokemon("pikachu")

	if calls != 1 {
		t.Errorf("expected 1 HTTP call due to caching, got %d", calls)
	}
}

func TestGetPokemonNotFound(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := newTestClient(server)

	if _, err := client.GetPokemon("missingno"); err == nil {
		t.Fatalf("expected error for non-200 status, got nil")
	}

	if _, err := client.GetPokemon("missingno"); err == nil {
		t.Fatalf("expected error on second call, got nil")
	}

	if calls != 2 {
		t.Errorf("expected 2 HTTP calls since error responses should not be cached, got %d", calls)
	}
}
