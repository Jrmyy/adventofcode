package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

type button func(int) int

func parseInput(line string) map[string]button {
	rawButtons := strings.Split(line, " ")
	buttons := map[string]button{}
	for _, initial := range rawButtons {
		raw := strings.TrimSuffix(strings.TrimPrefix(initial, "["), "]")
		var btn button
		switch {
		case raw == "bksp":
			btn = func(i int) int {
				if i <= 9 {
					return 0
				}
				s := strconv.Itoa(i)
				s = s[:len(s)-1]
				return aocutils.MustStringToInt(s)
			}
		case raw == "oct":
			btn = func(i int) int {
				var parts []string
				j := i
				for j != 0 {
					parts = append(parts, strconv.Itoa(j%8))
					j /= 8
				}
				if len(parts) == 0 {
					return 0
				}
				slices.Reverse(parts)
				return aocutils.MustStringToInt(strings.Join(parts, ""))
			}
		case strings.Contains(raw, "->"):
			parts := strings.Split(raw, "->")
			btn = func(i int) int {
				s := strconv.Itoa(i)
				s = strings.ReplaceAll(s, parts[0], parts[1])
				return aocutils.MustStringToInt(s)
			}
		case strings.HasPrefix(raw, "/"):
			div := aocutils.MustStringToInt(strings.TrimPrefix(raw, "/"))
			btn = func(i int) int {
				return i / div
			}
		case strings.HasPrefix(raw, "*"):
			mul := aocutils.MustStringToInt(strings.TrimPrefix(raw, "*"))
			btn = func(i int) int {
				return i * mul
			}
		default:
			btn = func(i int) int {
				s := strconv.Itoa(i)
				s += raw
				return aocutils.MustStringToInt(s)
			}
		}
		buttons[initial] = btn
	}
	return buttons
}

func generateCombinations(arr []string, n int) [][]string {
	var res [][]string
	if n == 1 {
		for _, v := range arr {
			res = append(res, []string{v})
		}
		return res
	}

	allSubs := generateCombinations(arr, n-1)
	for _, v := range arr {
		for _, sub := range allSubs {
			res = append(res, append([]string{v}, sub...))
		}
	}

	return res
}

func allReachableNumbers(buttons map[string]button, start int) map[int]bool {
	buttonReprs := make([]string, 0, len(buttons))
	for k := range buttons {
		buttonReprs = append(buttonReprs, k)
	}
	combinations := generateCombinations(buttonReprs, 3)

	numbers := map[int]bool{}
	for _, comb := range combinations {
		res := start
		for i := range comb {
			res = min(buttons[comb[i]](res), 9999)
		}
		numbers[res] = true
	}

	return numbers
}

func runPartOne(buttons map[string]button) int {
	numbers := allReachableNumbers(buttons, 0)
	total := 0
	for num := range numbers {
		total += num
	}
	return total
}

func runPartTwo(buttons map[string]button) int {
	numbers := map[int]bool{}
	seen := map[int]bool{}

	starts := []int{0}
	for len(starts) > 0 {
		start := starts[0]
		starts = starts[1:]

		if _, ok := seen[start]; ok {
			continue
		}
		seen[start] = true

		fromStartNumbers := allReachableNumbers(buttons, start)
		for newStart := range fromStartNumbers {
			starts = append(starts, newStart)
			numbers[newStart] = true
		}
	}

	total := 0
	for num := range numbers {
		total += num
	}
	return total
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	buttons := parseInput(ipt[0])
	fmt.Println(runPartOne(buttons))
	fmt.Println(runPartTwo(buttons))
}
