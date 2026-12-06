package main

import (
	"fmt"
	"testing"
)

func TestPartOneExamples(t *testing.T) {
	tests := []struct {
		forestMap []string
		expected  int
	}{
		{
			[]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			1,
		},
		{
			[]string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			},
			1,
		},
		{
			[]string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			},
			1,
		},
		{
			[]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			1,
		},
		{
			[]string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			},
			2,
		},
		{
			[]string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			2,
		},
		{
			[]string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			2,
		},
		{
			[]string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			},
			2,
		},
		{
			[]string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			5,
		},
		{
			[]string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			},
			30,
		},
	}
	for i, test := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			t.Parallel()

			answer := solvePartOne(test.forestMap)

			if answer != test.expected {
				t.Errorf("got %d, want %d", answer, test.expected)
			}
		})
	}
}

func TestPartTwoExamples(t *testing.T) {
	tests := []struct {
		forestMap []string
		expected  int
	}{
		{
			[]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			1,
		},
		{
			[]string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			},
			1,
		},
		{
			[]string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			},
			1,
		},
		{
			[]string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#....",
			},
			1,
		},
		{
			[]string{
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#",
			},
			6,
		},
		{
			[]string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#..",
			},
			6,
		},
		{
			[]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			5,
		},
		{
			[]string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
			},
			196,
		},
	}
	for i, test := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			t.Parallel()

			answer := solvePartTwo(test.forestMap)

			if answer != test.expected {
				t.Errorf("got %d, want %d", answer, test.expected)
			}
		})
	}
}
