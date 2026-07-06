package pokeapi

import (
	"fmt"
)

func (c *Client) GetPokemon(pokemonName string) (Pokemon, error) {
	url := fmt.Sprintf("%s/pokemon/%s/", baseURL, pokemonName)

	var result Pokemon
	if err := c.fetchAndCache(url, &result); err != nil {
		return Pokemon{}, err
	}

	return result, nil
}
