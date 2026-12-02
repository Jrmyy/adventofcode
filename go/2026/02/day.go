package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

var chars = []string{"r", "o", "y", "g", "b", "v"}

func dist(s string) int {
	total := 0
	cur := "r"
	for i := range s {
		next := string(s[i])
		curIdx := slices.Index(chars, cur)
		nextIdx := slices.Index(chars, next)
		diff := (nextIdx - curIdx + len(chars)) % len(chars)
		if diff == 0 {
			diff = len(chars)
		}
		total += diff
		cur = next
	}
	return total
}

func runPartOne(s string) int {
	return dist(s)
}

func runPartTwo(s string) int {
	items := map[string]int{}
	for i := range s {
		items[string(s[i])]++
	}

	cur := "r"
	ns := ""
	for {
		ns += strings.Repeat(cur, items[cur])
		delete(items, cur)

		if len(items) == 0 {
			return dist(ns)
		}

		curIdx := slices.Index(chars, cur)
		for i := len(chars) - 1; i > 0; i-- {
			nextIdx := (curIdx + i) % len(chars)
			next := chars[nextIdx]
			if _, ok := items[next]; ok {
				cur = next
				break
			}
		}
	}
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	fmt.Println(runPartOne(ipt[0]))
	fmt.Println(runPartTwo(ipt[0]))
}
