package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

const baseURL = "https://pokeapi.co/api/v2"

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

func (c *Client) GetLocations(pageURL *string) (LocationsResponse, error) {
	url := baseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	var result LocationsResponse
	if err := c.fetchAndCache(url, &result); err != nil {
		return LocationsResponse{}, err
	}

	return result, nil
}

func (c *Client) GetLocationEncounters(locationName string, pageURL *string) (LocationEncountersResponse, error) {
	url := fmt.Sprintf("%s/location-area/%s/", baseURL, locationName)
	if pageURL != nil {
		url = *pageURL
	}

	var result LocationEncountersResponse
	if err := c.fetchAndCache(url, &result); err != nil {
		return LocationEncountersResponse{}, err
	}

	return result, nil
}
