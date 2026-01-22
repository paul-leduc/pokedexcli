package main

import (
	"strings"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "This is go",
			expected: []string{"this", "is", "go"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		// add more cases here
	}
	for _, c := range cases {
		actual := cleanInput(strings.ToLower(strings.TrimSpace(c.input)))
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(actual) != len(c.expected) {
			t.Errorf("actual result length does not match expected result length")
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("actual word does not match expected word")
			}
		}
	}
}
