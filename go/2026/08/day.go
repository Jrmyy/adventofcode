package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"math"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

func parseInput(lines []string) (string, int, int) {
	vars := make([]string, len(lines))
	for i := range lines {
		_, v, found := strings.Cut(lines[i], ": ")
		if !found {
			panic(fmt.Sprintf("invalid input: %s", lines[i]))
		}
		vars[i] = v
	}
	return vars[0], aocutils.MustStringToInt(vars[1]), aocutils.MustStringToInt(vars[2])
}

func findChar(seed string, target int) string {
	l0 := len(seed)

	// find when it is generated, solved by n*(n+1)/2 >= target-l0
	n := int(math.Ceil((math.Sqrt(float64(1+8*(target-l0))) - 1) / 2))

	p := target
	for i := n; i > 0; i-- {
		prevn := i*(i-1)/2 + l0
		if p > prevn {
			// in the new appended block offset of char p is the diff with prev length
			j := p - prevn
			// its initial position is in the block [n,2n] but reversed so 2n-j
			p = 2*i - j
		}
	}

	return string(seed[p-1])
}

func generatePassword(seed string, startIdx, length int) string {
	pass := ""
	for i := range length {
		pass += findChar(seed, startIdx+i)
	}
	return pass
}

func runPartOne(seed string, startIdx, length int) string {
	return generatePassword(seed, startIdx, length)
}

func runPartTwo(seed string, startIdx, length int) string {
	return generatePassword(seed, startIdx+100000000000000, length)
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	seed, startIdx, length := parseInput(ipt)
	fmt.Println(runPartOne(seed, startIdx, length))
	fmt.Println(runPartTwo(seed, startIdx, length))
}
