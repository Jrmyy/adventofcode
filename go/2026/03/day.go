package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
)

//go:embed input.txt
var inputFile embed.FS

func findSquares(forest []string, allowDiag bool) int {
	trees := map[aocutils.Point]bool{}
	for y, line := range forest {
		for x, s := range line {
			if s == '#' {
				trees[aocutils.Point{X: x, Y: y}] = true
			}
		}
	}

	squares := 0
	for t1 := range trees {
		for t2 := range trees {
			if t1 == t2 {
				continue
			}
			dx, dy := t2.X-t1.X, t2.Y-t1.Y
			if !allowDiag && dx != 0 && dy != 0 {
				continue
			}
			t3 := aocutils.Point{X: t2.X - dy, Y: t2.Y + dx}
			t4 := aocutils.Point{X: t1.X - dy, Y: t1.Y + dx}
			if trees[t3] && trees[t4] {
				squares++
			}
		}
	}
	return squares / 4
}

func runPartOne(forest []string) int {
	return findSquares(forest, false)
}

func runPartTwo(forest []string) int {
	return findSquares(forest, true)
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	fmt.Println(runPartOne(ipt))
	fmt.Println(runPartTwo(ipt))
}
