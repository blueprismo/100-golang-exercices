package main

import "testing"

func TestReverse(t *testing.T) {
	testcases := []struct {
		name string
		in   string
		want string
	}{
		{name: "ascii", in: "Hello, world", want: "dlrow ,olleH"},
		{name: "single space", in: " ", want: " "},
		{name: "punctuation and digits", in: "!12345", want: "54321!"},
		{name: "unicode", in: "Go 🚀", want: "🚀 oG"},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := Reverse(tc.in)
			if got != tc.want {
				t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
