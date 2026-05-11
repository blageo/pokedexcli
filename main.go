package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// helper functions
func cleanInput(input string) []string {
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)
	if input == "" {
		return []string{}
	}
	words := strings.Fields(input)
	return words
}

// CLI command structure
type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var commands map[string]cliCommand

// command implementations
func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

// initialize commands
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
	}
}

var scanner = bufio.NewScanner(os.Stdin)

func main() {
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		cmd, ok := commands[words[0]]
		if !ok {
			fmt.Println("Unknown command:", words[0])
			continue
		}
		if err := cmd.callback(); err != nil {
			fmt.Println("Error executing command:", err)
		}
	}
}
