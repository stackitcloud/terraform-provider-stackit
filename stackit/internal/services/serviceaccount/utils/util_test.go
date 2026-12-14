package utils

import (
	"testing"
)

func TestParseNameFromEmail(t *testing.T) {
	testCases := []struct {
		email       string
		expected    string
		shouldError bool
	}{
		// Standard SA domain (Positive: 7 to 10 random characters)
		{email: "foo-vshp191@sa.stackit.cloud", expected: "foo", shouldError: false},           // 7 chars
		{email: "bar-8565oq12@sa.stackit.cloud", expected: "bar", shouldError: false},          // 8 chars
		{email: "foo-bar-acfj2s123@sa.stackit.cloud", expected: "foo-bar", shouldError: false}, // 9 chars
		{email: "baz-abcdefghij@sa.stackit.cloud", expected: "baz", shouldError: false},        // 10 chars

		// Standard SA domain (Negative: 6 and 11 random characters)
		{email: "foo-vshp19@sa.stackit.cloud", expected: "", shouldError: true},      // 6 chars (Too short)
		{email: "bar-8565oq12345@sa.stackit.cloud", expected: "", shouldError: true}, // 11 chars (Too long)

		// SKE SA domain (Positive: 7 to 10 random characters)
		{email: "foo-qnmbwo1@ske.sa.stackit.cloud", expected: "foo", shouldError: false},           // 7 chars
		{email: "bar-qnmbwo12@ske.sa.stackit.cloud", expected: "bar", shouldError: false},          // 8 chars
		{email: "foo-bar-qnmbwo123@ske.sa.stackit.cloud", expected: "foo-bar", shouldError: false}, // 9 chars
		{email: "baz-abcdefghij@ske.sa.stackit.cloud", expected: "baz", shouldError: false},        // 10 chars

		// SKE SA domain (Negative: 6 and 11 random characters)
		{email: "foo-qnmbwo@ske.sa.stackit.cloud", expected: "", shouldError: true},      // 6 chars (Too short)
		{email: "bar-qnmbwo12345@ske.sa.stackit.cloud", expected: "", shouldError: true}, // 11 chars (Too long)

		// Invalid cases (Formatting & Unknown Domains)
		{email: "invalid-email@sa.stackit.cloud", expected: "", shouldError: true},
		{email: "missingcode-@sa.stackit.cloud", expected: "", shouldError: true},
		{email: "nohyphen8565oq1@sa.stackit.cloud", expected: "", shouldError: true},
		{email: "eu01-qnmbwo1@unknown.stackit.cloud", expected: "", shouldError: true},
		{email: "eu01-qnmbwo1@ske.stackit.com", expected: "", shouldError: true}, // Missing .sa. and ends in .com
		{email: "someotherformat@sa.stackit.cloud", expected: "", shouldError: true},
		{email: "invalid-format@ske.sa.stackit.cloud", expected: "", shouldError: true}, // SKE domain but missing the character suffix completely
	}

	for _, tc := range testCases {
		t.Run(tc.email, func(t *testing.T) {
			name, err := ParseNameFromEmail(tc.email)
			if tc.shouldError {
				if err == nil {
					t.Errorf("expected an error for email: %s, but got none", tc.email)
				}
			} else {
				if err != nil {
					t.Errorf("did not expect an error for email: %s, but got: %v", tc.email, err)
				}

				if name != tc.expected {
					t.Errorf("expected name: %s, got: %s for email: %s", tc.expected, name, tc.email)
				}
			}
		})
	}
}
