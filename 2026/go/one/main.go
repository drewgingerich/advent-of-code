package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(file)
	run(scanner)
}

func run(scanner *bufio.Scanner) {
	countById := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()

		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		countById[id]++
	}

	type thing struct {
		Id    int
		Count int
	}

	var things []thing
	for id, count := range maps.All(countById) {
		things = append(things, thing{id, count})
	}

	sort.Slice(things, func(i, j int) bool {
		return things[i].Count > things[j].Count
	})

	output1 := things[0].Id * things[1].Id * things[2].Id

	fmt.Println(output1)

	length := len(things)

	output2 := things[length-1].Id * things[length-2].Id * things[length-3].Id

	fmt.Println(output2)
}
