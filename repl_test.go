package main

import (
	"testing"


)


func TestCleanInput(t *testing.T) {
    cases := []struct {
    	input    string
    	expected []string
    }{
    	{
    		input:    "  hello   world  ",
    		expected: []string{"hello", "world"},
    	},
		{
			input: " THREE new words ",
			expected: []string{"three", "new", "words"},
		},
		{
			input: "HeLLo worLD   ",
			expected: []string{"hello", "world"},
		},
    	// add more cases here
    }

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("output : %v , actual : %v. Differing lengths.", len(actual), len(c.expected))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("output : %v , actual : %v, words not equal", actual, c.expected)
				break
			}
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
		}
	}
}