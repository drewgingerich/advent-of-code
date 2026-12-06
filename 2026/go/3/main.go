package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	bytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	matrix := parseMatrix(strings.TrimSpace(string(bytes)))
	fmt.Println("Part 1:", solvePartOne(matrix)) // 290
	// fmt.Println("Part 2:", solvePartTwo(program)) // 6313
}

type Coord struct {
	x int
	y int
}

func solvePartOne(matrix []string) int {
	count := 0
	for y := 0; y < len(matrix[0])-1; y++ {
		for x := 0; x < len(matrix[y])-1; x++ {
			pt := matrix[y][x]
			if pt == '#' {
				corner := Coord{x, y}
				for x2 := x + 1; x2 < len(matrix[y]); x2++ {
					length := x2 - x
					if isSquare(matrix, corner, length) {
						count++
					}
				}
			}
		}
	}
	return count
}

func solvePartTwo(matrix []string) int {
	count := 0
	for y := 0; y < len(matrix[0])-1; y++ {
		for x := 0; x < len(matrix[y])-1; x++ {
			pt := matrix[y][x]
			if pt == '#' {
				corner := Coord{x, y}
				for x2 := x + 1; x2 < len(matrix[y]); x2++ {
					length := x2 - x
					if isSquare(matrix, corner, length) {
						count++
					}
				}
			}
		}
	}
	return count
}

func parseMatrix(input string) []string {
	rows := strings.Split(input, "\n")
	matrix := make([]string, len(rows))
	for i, row := range rows {
		matrix[i] = row
	}
	return matrix
}

func isSquare(matrix []string, corner Coord, length int) bool {
	if corner.y+length >= len(matrix) {
		return false
	}

	if corner.x+length >= len(matrix[0]) {
		return false
	}

	if matrix[corner.y][corner.x+length] != '#' {
		return false
	}

	if matrix[corner.y+length][corner.x] != '#' {
		return false
	}

	if matrix[corner.y+length][corner.x+length] != '#' {
		return false
	}

	return true
}
