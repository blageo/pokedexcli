package main

import (
	"strings"
)

func cleanInput(input string) []string {
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)
	if input == "" {
		return []string{}
	}
	words := strings.Fields(input)
	return words
}
