package utils

import (
	"testing"
)

func TestSimplifyCronString(t *testing.T) {
	tests := []struct {
		description string
		input       string
		expected    string
	}{
		{
			description: "simple schedule",
			input:       "0 0 * * *",
			expected:    "0 0 * * *",
		},
		{
			description: "schedule with leading zeros",
			input:       "00 00 * * *",
			expected:    "0 0 * * *",
		},
		{
			description: "schedule with leading zeros 2",
			input:       "00 001 * * *",
			expected:    "0 1 * * *",
		},
		{
			description: "schedule with leading zeros 3",
			input:       "00 0010 * * *",
			expected:    "0 10 * * *",
		},
		{
			description: "simple schedule with slash",
			input:       "0 0/6 * * *",
			expected:    "0 0/6 * * *",
		},
		{
			description: "schedule with leading zeros and slash",
			input:       "00 00/6 * * *",
			expected:    "0 0/6 * * *",
		},
		{
			description: "schedule with leading zeros and slash 2",
			input:       "00 001/06 * * *",
			expected:    "0 1/6 * * *",
		},
		{
			description: "simple schedule with comma",
			input:       "0 10,15 * * *",
			expected:    "0 10,15 * * *",
		},
		{
			description: "schedule with leading zeros and comma",
			input:       "0 010,0015 * * *",
			expected:    "0 10,15 * * *",
		},
		{
			description: "simple schedule with comma and slash",
			input:       "0 0-11/10 * * *",
			expected:    "0 0-11/10 * * *",
		},
		{
			description: "schedule with leading zeros, comma, and slash",
			input:       "00 000-011/010 * * *",
			expected:    "0 0-11/10 * * *",
		},
		{
			description: "schedule with multiple spaces",
			input:       "00   01  * *  *",
			expected:    "0 1 * * *",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			output := SimplifyCronString(tt.input)
			if output != tt.expected {
				t.Fatalf("Data does not match: %s", output)
			}
		})
	}
}
