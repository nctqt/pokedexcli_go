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
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello     ",
			expected: []string{"hello"},
		},
		{
			input:    "  hello  WORLD  ",
			expected: []string{"hello", "world"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("actual length does not match expected length")
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("word does not match expected word")
				t.Fail()
			}
		}
	}
}