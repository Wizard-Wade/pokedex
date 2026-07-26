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
			input:    "  ",
			expected: []string{},
		},
		{
			input:    "  hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  HellO  World  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("returned length does not match expected. actual = %s, expected = %s", actual, c.expected)
			t.Fail()
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("test failed: Expect %s, returned %s", actual[i], c.expected[i])
				t.Fail()
			}
		}
	}
}
