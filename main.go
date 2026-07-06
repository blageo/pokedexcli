package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/blageo/pokedexcli/internal/pokeapi"
)

type config struct {
	client           *pokeapi.Client
	nextLocationURL  *string
	prevLocationURL  *string
	hasStartedPaging bool
}

func cleanInput(input string) []string {
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)
	if input == "" {
		return []string{}
	}
	words := strings.Fields(input)
	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
	params      []string
}

var commands map[string]cliCommand

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config, args ...string) error {
	if cfg.hasStartedPaging && cfg.nextLocationURL == nil {
		fmt.Println("you're on the last page")
		return nil
	}
	client := cfg.client
	resp, err := client.GetLocations(cfg.nextLocationURL)
	if err != nil {
		return err
	}
	cfg.hasStartedPaging = true
	cfg.nextLocationURL = resp.Next
	cfg.prevLocationURL = resp.Previous
	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocationURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	client := cfg.client
	resp, err := client.GetLocations(cfg.prevLocationURL)
	if err != nil {
		return err
	}
	cfg.nextLocationURL = resp.Next
	cfg.prevLocationURL = resp.Previous
	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("usage: explore <location-area-name>")
		return nil
	}
	locationArea := args[0]
	client := cfg.client
	fmt.Printf("Exploring %s\n", locationArea)
	resp, err := client.GetLocationEncounters(locationArea, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Location: %s\n", resp.Name)
	fmt.Println("Found Pokemon:")
	for _, encounter := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("usage: catch <pokemon-name>")
		return nil
	}
	pokemonName := args[0]
	client := cfg.client
	pokemon, err := client.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	caughtPokemon, caught, err := client.CatchPokemon(pokemonName)
	if err != nil {
		return err
	}
	if !caught {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}
	pokedex[caughtPokemon.Name] = caughtPokemon
	fmt.Printf("You caught %s!\nYou may now inspect it with the 'inspect' command.\n", caughtPokemon.Name)
	return nil
}

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("usage: inspect <pokemon-name>")
		return nil
	}
	pokemonName := args[0]
	client := cfg.client
	_, ok := pokedex[pokemonName]
	if !ok {
		fmt.Printf("%s is not in your Pokedex. Try catching it first.\n", pokemonName)
		return nil
	}
	client.DisplayPokemonDetails(pokemonName)
	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	if len(pokedex) == 0 {
		fmt.Println("Your Pokedex is empty. Try catching some Pokemon first.")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for name := range pokedex {
		fmt.Printf(" - %s\n", name)
	}
	return nil
}

func init() {
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex application",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 Pokemon locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 Pokemon locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a specific location area to see Pokemon encounters",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a specific Pokemon by name",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a specific Pokemon in your Pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all Pokemon in your Pokedex",
			callback:    commandPokedex,
		},
	}
}

var pokedex = make(map[string]pokeapi.Pokemon)
var scanner = bufio.NewScanner(os.Stdin)

func main() {
	client := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		client: &client,
	}

	// REPL loop
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}
		cmd, ok := commands[words[0]]
		if !ok {
			fmt.Println("Unknown command:", words[0])
			continue
		}
		if err := cmd.callback(cfg, words[1:]...); err != nil {
			fmt.Println("Error executing command:", err)
		}
	}
}
