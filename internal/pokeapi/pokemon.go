package pokeapi

import (
	"fmt"
	"math/rand"
)

func (c *Client) GetPokemon(pokemonName string) (Pokemon, error) {
	url := fmt.Sprintf("%s/pokemon/%s/", baseURL, pokemonName)

	var result Pokemon
	if err := c.fetchAndCache(url, &result); err != nil {
		return Pokemon{}, err
	}

	return result, nil
}

func (c *Client) CatchPokemon(pokemonName string) (Pokemon, bool, error) {
	pokemon, err := c.GetPokemon(pokemonName)
	if err != nil {
		return Pokemon{}, false, err
	}
	// simulate an attempt to catch weighted based on base experience
	catchChance := float64(pokemon.BaseExperience) / 255.0 // max base experience is 255
	if rand.Float64() < catchChance {
		return pokemon, true, nil
	}

	return Pokemon{}, false, nil
}
