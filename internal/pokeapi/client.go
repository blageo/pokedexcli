package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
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

func (c *Client) fetchAndCache(url string, out any) error {
	if cached, ok := c.cache.Get(url); ok {
		return json.Unmarshal(cached, out)
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return fmt.Errorf("bad status: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	c.cache.Add(url, body)

	return json.Unmarshal(body, out)
}
