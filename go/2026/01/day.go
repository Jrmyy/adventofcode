package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"slices"
)

//go:embed input.txt
var inputFile embed.FS

type entry struct {
	val int
	cnt int
}

func findTopThree(ids []int, order int) int {
	occ := map[int]int{}
	for _, id := range ids {
		occ[id]++
	}

	entries := make([]entry, 0, len(occ))
	for val, cnt := range occ {
		entries = append(entries, entry{val, cnt})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return (a.cnt - b.cnt) * order
	})

	return entries[0].val * entries[1].val * entries[2].val
}

func runPartOne(ids []int) int {
	return findTopThree(ids, -1)
}

func runPartTwo(ids []int) int {
	return findTopThree(ids, 1)
}

func parseInput(lines []string) []int {
	ids := make([]int, len(lines))
	for i := range lines {
		ids[i] = aocutils.MustStringToInt(lines[i])
	}
	return ids
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	instructions := parseInput(ipt)
	fmt.Println(runPartOne(instructions))
	fmt.Println(runPartTwo(instructions))
}
