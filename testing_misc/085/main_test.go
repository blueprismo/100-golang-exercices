package main

import "testing"

func TestReverse(t *testing.T) {
	testcases := []struct {
		name string
		in   string
		want string
	}{
		// TODO: Add at least 3 test cases (including ASCII, spaces, and Unicode).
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
