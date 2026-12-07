package main

import "testing"

func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want string
	}{
		{"um", 1, "1"},
		{"dois", 2, "2"},
		{"multiplo de 3", 3, "Fizz"},
		{"multiplo de 5", 5, "Buzz"},
		{"outro multiplo de 3", 9, "Fizz"},
		{"outro multiplo de 5", 10, "Buzz"},
		{"multiplo de 3 e 5", 15, "FizzBuzz"},
		{"numero comum", 98, "98"},
		{"grande multiplo de 3 e 5", 300, "FizzBuzz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FizzBuzz(tt.in)
			if got != tt.want {
				t.Errorf("FizzBuzz(%d) = %q, quero %q", tt.in, got, tt.want)
			}
		})
	}
}
