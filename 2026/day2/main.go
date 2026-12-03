package main

import (
	"fmt"

	"github.com/matthewtrent/aoc/utils"
)

func main() {
	lines, err := utils.ReadFile()
	if err != nil {
		print(err)
		return
	}

	partOne(lines)
	partTwo(lines)
}

func partOne(lines []string) {
	rowOrder := "roygbv"
	valMap := make(map[rune]int)
	for i, j := range rowOrder {
		valMap[j] = i
	}

	currentVal := 0

	totalMove := 0

	for _, char := range lines[0] {
		distance := valMap[char] - currentVal

		if distance <= 0 {
			distance += 6
		}

		currentVal = valMap[char]
		totalMove += distance
	}

	fmt.Println("Part 1: ", totalMove)
}

func partTwo(lines []string) {
	rowOrder := "roygbv"
	rowMap := make(map[int]string)
	for i, j := range rowOrder {
		rowMap[i] = string(j)
	}

	// From Input the total number of each nodes possible to visit
	numberOfNodesMap := make(map[string]int)

	for _, char := range lines[0] {
		val, ok := numberOfNodesMap[string(char)]
		if !ok {
			numberOfNodesMap[string(char)] = 1
		} else {
			numberOfNodesMap[string(char)] = val + 1
		}
	}

	// Logic, starting on red, You want to visit each node in decreasing order,
	// r to r, then 0 - 5, repeat till you have visited all possible nodes
	currentPos := 0
	totalTraveled := 0
	for {
		totalNodesOfColor := numberOfNodesMap[rowMap[currentPos]]

		// Get the distance needed to travel to the remaining nodes in order
		totalTraveled += totalNodesOfColor * 6

		// Setting to make sure that it cant loop around again
		numberOfNodesMap[rowMap[currentPos]] = 0

		startingPos := currentPos

		checked := 0

		for numberOfNodesMap[rowMap[currentPos]] == 0 {
			currentPos = (currentPos + 5) % 6
			checked++
			if checked == 6 {
				break
			}
		}
		if checked == 6 {
			break
		}

		//
		numberOfNodesMap[rowMap[currentPos]] = numberOfNodesMap[rowMap[currentPos]] - 1

		distance := currentPos - startingPos

		if distance <= 0 {
			distance += 6
		}

		totalTraveled += distance

	}

	fmt.Println("Part 2: ", totalTraveled)
}
