package pokeapi

import (
	"fmt"
)

const baseURL = "https://pokeapi.co/api/v2"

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
