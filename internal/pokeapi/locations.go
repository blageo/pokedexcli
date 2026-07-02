package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

const baseURL = "https://pokeapi.co/api/v2"

func (c *Client) GetLocations(pageURL *string) (LocationsResponse, error) {
	url := baseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	if cached, ok := c.cache.Get(url); ok {
		var result LocationsResponse
		if err := json.Unmarshal(cached, &result); err != nil {
			return LocationsResponse{}, err
		}
		return result, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return LocationsResponse{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return LocationsResponse{}, fmt.Errorf("bad status: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationsResponse{}, err
	}

	c.cache.Add(url, body)

	var result LocationsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return LocationsResponse{}, err
	}

	return result, nil
}

func (c *Client) GetLocationEncounters(locationName string, pageURL *string) (LocationEncountersResponse, error) {
	url := fmt.Sprintf("%s/location-area/%s/", baseURL, locationName)
	if pageURL != nil {
		url = *pageURL
	}

	if cached, ok := c.cache.Get(url); ok {
		var result LocationEncountersResponse
		if err := json.Unmarshal(cached, &result); err != nil {
			return LocationEncountersResponse{}, err
		}
		return result, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return LocationEncountersResponse{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return LocationEncountersResponse{}, fmt.Errorf("bad status: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationEncountersResponse{}, err
	}

	c.cache.Add(url, body)

	var result LocationEncountersResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return LocationEncountersResponse{}, err
	}

	return result, nil

}
