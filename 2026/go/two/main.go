package main

import (
	"fmt"
	"os"
	"strings"
)

var indexByStopId = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var period = len(indexByStopId)

var startingStopIndex = indexByStopId['r']

func main() {
	bytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	program := string(bytes)
	fmt.Println("Part 1:", solvePartOne(program)) // 3798
	fmt.Println("Part 2:", solvePartTwo(program)) // 6313
}

func solvePartOne(program string) int {
	return getTotalDistance(program)
}

func solvePartTwo(program string) int {
	maximizedProgram := maximizeProgram(program)
	return getTotalDistance(maximizedProgram)
}

func getTotalDistance(program string) int {
	totalDistance := 0
	currentStopIndex := startingStopIndex

	for _, stopId := range program {
		stopIndex, ok := indexByStopId[stopId]
		if !ok {
			continue
		}
		var distance int
		if stopIndex > currentStopIndex {
			distance = stopIndex - currentStopIndex
		} else if stopIndex <= currentStopIndex {
			distance = stopIndex - currentStopIndex + period
		}

		totalDistance += distance
		currentStopIndex = stopIndex
	}
	return totalDistance
}

func maximizeProgram(program string) string {
	countByStopId := map[rune]int{}
	for _, stopId := range program {
		countByStopId[stopId]++
	}

	maximizedProgram := ""

	// Start at 'r' and move backwards: the next farthest stop is the previous Id.
	for _, stopId := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		maximizedProgram += strings.Repeat(string(stopId), countByStopId[stopId])
	}

	return maximizedProgram
}
