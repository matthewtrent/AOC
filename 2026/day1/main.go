package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/matthewtrent/aoc/utils"
)

type kv struct {
	Key   string
	value int
}

func main() {
	lines, err := utils.ReadFile()
	if err != nil {
		print(err)
		return
	}

	idMap := make(map[string]int)

	for _, key := range lines {
		val, ok := idMap[key]
		if !ok {
			idMap[key] = 1
		} else {
			idMap[key] = val + 1
		}
	}

	entries := make([]kv, 0)
	for k, v := range idMap {
		entries = append(entries, kv{Key: k, value: v})
	}

	partOne(entries)
	partTwo(entries)
}

func partOne(entries []kv) {
	slices.SortFunc(entries, func(a, b kv) int { return cmp.Compare(b.value, a.value) })

	numOne, _ := strconv.Atoi(entries[0].Key)
	numTwo, _ := strconv.Atoi(entries[1].Key)
	numThree, _ := strconv.Atoi(entries[2].Key)

	sol := numOne * numTwo * numThree

	fmt.Println("Part 1: ", sol)
}

func partTwo(entries []kv) {
	slices.SortFunc(entries, func(a, b kv) int { return cmp.Compare(a.value, b.value) })

	numOne, _ := strconv.Atoi(entries[0].Key)
	numTwo, _ := strconv.Atoi(entries[1].Key)
	numThree, _ := strconv.Atoi(entries[2].Key)

	sol := numOne * numTwo * numThree

	fmt.Println("Part 2: ", sol)
}
