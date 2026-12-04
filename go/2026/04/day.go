package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"slices"
)

//go:embed input.txt
var inputFile embed.FS

var chars = []string{"r", "o", "y", "g", "b", "v"}

func matchPrefix(expected, prefix string) (int, bool) {
	for i := range expected {
		if expected[i] == '?' {
			continue
		}
		if expected[i] != prefix[i%len(prefix)] {
			return i, false
		}
	}

	return -1, true
}

func matchPattern(a, b string) bool {
	for i := range b {
		if a[i] == '?' || b[i] == '?' {
			continue
		}
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func findShortestCommon(barcode string) int {
	queue := slices.Clone(chars)

	for len(queue) > 0 {
		prefix := queue[0]
		queue = queue[1:]

		if len(prefix) > len(barcode) {
			continue
		}

		errAt, match := matchPrefix(barcode, prefix)
		if match {
			return len(prefix)
		}

		if errAt >= len(prefix) {
			for _, c := range chars {
				queue = append(queue, prefix+c)
			}
		}
	}

	panic("Solution not found")
}

func runPartOne(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += findShortestCommon(barcode)
	}
	return total
}

func runPartTwo(parts []string) int {
	barcode := ""
	for _, part := range parts {
		barcode += part
	}

	instructions := 6
	for instructions < len(barcode) {
		i := 0
		found := true
		for i <= len(barcode)-instructions {
			a, b := barcode[i:i+instructions], barcode[i+instructions:min(i+2*instructions, len(barcode))]
			if !matchPattern(a, b) {
				found = false
				break
			}
			i += instructions
		}
		if found {
			return instructions
		}
		instructions++
	}

	panic("not found")
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	fmt.Println(runPartOne(ipt))
	fmt.Println(runPartTwo(ipt))
}
