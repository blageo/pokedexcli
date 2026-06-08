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
	client          *pokeapi.Client
	nextLocationURL *string
	prevLocationURL *string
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
	callback    func(*config) error
}

var commands map[string]cliCommand

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config) error {
	client := cfg.client
	resp, err := client.GetLocations(cfg.nextLocationURL)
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

func commandMapb(cfg *config) error {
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
	}
}

var scanner = bufio.NewScanner(os.Stdin)

func main() {
	client := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		client: &client,
	}

	// REPL loop
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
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
		if err := cmd.callback(cfg); err != nil {
			fmt.Println("Error executing command:", err)
		}
	}
}
