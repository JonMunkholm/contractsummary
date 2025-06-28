package main

import "testing"



func TestCleanInput(t *testing.T) {
    // ...
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:	" one thing ",
			expected: []string{"one", "thing"},
		},
		{
			input:	" two do ",
			expected: []string{"two", "do"},
		},
		{
			input:	" three words ",
			expected: []string{"three", "words"},
		},

	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord{
				t.Errorf("%v not equal %v", word, expectedWord)
			}

		}
	}
}
