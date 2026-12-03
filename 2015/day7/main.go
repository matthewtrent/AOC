package main

import "github.com/matthewtrent/aoc/utils"

func main() {
	lines, err := utils.ReadFile()
	if err != nil {
		panic(err)
	}

	partOne(lines)
	partTwo(lines)
}

func partOne(lines []string) {
	circuit := make(map[string]int)
	key, val := processLine()
}

func and(x, y int) int {
	return x & y
}

func or(x, y int) int {
	return x | y
}

func lshift(x, z int) int {
	return x << z
}

func rshift(x, z int) int {
	return x >> z
}

func not(x int) int {
	return ^x
}

func partTwo(lines []string) {
	panic("unimplemented")
}
