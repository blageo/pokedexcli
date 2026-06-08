package pokeapi

import (
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	cache      *Cache
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: &http.Client{Timeout: timeout},
		cache:      NewCache(5 * time.Minute),
	}
}
