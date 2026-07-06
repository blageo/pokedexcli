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

func (c *Client) DisplayPokemonDetails(pokemonName string) error {
	pokemon, err := c.GetPokemon(pokemonName)
	if err != nil {
		return err
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, t := range pokemon.Types {
		fmt.Printf(" - %s\n", t.Type.Name)
	}
	return nil
}
