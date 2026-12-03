package main

import (
	"testing"
)

func TestPartOneExamples(t *testing.T) {
	tests := []struct {
		program  string
		expected int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, test := range tests {
		t.Run(test.program, func(t *testing.T) {
			t.Parallel()

			answer := solvePartOne(test.program)

			if answer != test.expected {
				t.Errorf("got %d, want %d", answer, test.expected)
			}
		})
	}
}

func TestPartTwoExamples(t *testing.T) {
	tests := []struct {
		program  string
		expected int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, test := range tests {
		t.Run(test.program, func(t *testing.T) {
			t.Parallel()

			answer := solvePartTwo(test.program)

			if answer != test.expected {
				t.Errorf("got %d, want %d", answer, test.expected)
			}
		})
	}
}

