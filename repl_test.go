package main

import (
	"testing"
)

var cases = []struct {
	name     string
	input    string
	expected []string
}{
	{
		name:     "trim",
		input:    "    hello world    ",
		expected: []string{"hello", "world"},
	},
	{
		name:     "mixed case",
		input:    "Charmander Bulbasaur PIKACHU",
		expected: []string{"charmander", "bulbasaur", "pikachu"},
	},
	{
		name:     "only whitespace",
		input:    "   ",
		expected: []string{},
	},
	{
		name:     "empty string",
		input:    "",
		expected: []string{},
	},
}

func TestCleanInput(t *testing.T) {
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Expected length %d, got %d", len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Expected word '%s', got '%s'", expectedWord, word)
			}
		}
	}
}
