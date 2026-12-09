package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"errors"
	"fmt"
	"maps"
	"slices"
)

//go:embed input.txt
var inputFile embed.FS

var basePrintTimes = map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
var left = aocutils.Point{X: -1, Y: 0}
var right = aocutils.Point{X: 1, Y: 0}
var top = aocutils.Point{X: 0, Y: -1}
var bottom = aocutils.Point{X: 0, Y: 1}

type condition struct {
	needed bool
	chars  []rune
	delta  aocutils.Point
}

func (c condition) Match(grid map[aocutils.Point]rune, pos aocutils.Point) bool {
	ch, ok := grid[pos.Add(c.delta)]
	if !ok {
		if c.needed {
			return false
		}
		return true
	}
	if !slices.Contains(c.chars, ch) {
		return false
	}
	return true
}

var patterns = map[rune][]condition{
	'F': {
		condition{needed: true, chars: []rune{'.', '-', '7', 'J'}, delta: right},
		condition{needed: true, chars: []rune{'.', '|', 'L', 'J'}, delta: bottom},
		condition{needed: false, chars: []rune{'.', '#', 'L', 'J', '-'}, delta: top},
		condition{needed: false, chars: []rune{'.', '#', 'J', '7', '|'}, delta: left},
	},
	'7': {
		condition{needed: true, chars: []rune{'.', '-', 'L', 'F'}, delta: left},
		condition{needed: true, chars: []rune{'.', '|', 'L', 'J'}, delta: bottom},
		condition{needed: false, chars: []rune{'.', '#', 'L', 'J', '-'}, delta: top},
		condition{needed: false, chars: []rune{'.', '#', 'L', 'F', '|'}, delta: right},
	},
	'L': {
		condition{needed: true, chars: []rune{'.', '-', '7', 'J'}, delta: right},
		condition{needed: true, chars: []rune{'.', '|', '7', 'F'}, delta: top},
		condition{needed: false, chars: []rune{'.', '#', 'J', '7', '|'}, delta: left},
		condition{needed: false, chars: []rune{'.', '#', 'F', '7', '-'}, delta: bottom},
	},
	'J': {
		condition{needed: true, chars: []rune{'.', '-', 'F', 'L'}, delta: left},
		condition{needed: true, chars: []rune{'.', '|', 'F', '7'}, delta: top},
		condition{needed: false, chars: []rune{'.', '#', 'L', 'F', '|'}, delta: right},
		condition{needed: false, chars: []rune{'.', '#', 'F', '7', '-'}, delta: bottom},
	},
	'-': {
		condition{needed: true, chars: []rune{'.', '-', 'F', 'L'}, delta: left},
		condition{needed: true, chars: []rune{'.', '-', '7', 'J'}, delta: right},
		condition{needed: false, chars: []rune{'#', 'L', 'J', '-', '.'}, delta: top},
		condition{needed: false, chars: []rune{'#', 'F', '7', '-', '.'}, delta: bottom},
	},
	'|': {
		condition{needed: true, chars: []rune{'.', '|', 'F', '7'}, delta: top},
		condition{needed: true, chars: []rune{'.', '|', 'L', 'J'}, delta: bottom},
		condition{needed: false, chars: []rune{'.', '#', '|', '7', 'J'}, delta: left},
		condition{needed: false, chars: []rune{'.', '#', '|', 'L', 'F'}, delta: right},
	},
}

func parseInput(lines []string) map[aocutils.Point]rune {
	grid := make(map[aocutils.Point]rune, len(lines)*len(lines[0]))
	for y, line := range lines {
		for x, c := range line {
			grid[aocutils.Point{X: x, Y: y}] = c
		}
	}
	return grid
}

func deduce(grid map[aocutils.Point]rune) (bool, error) {
	changed := false
	for p := range grid {
		c := grid[p]
		if c != '.' {
			continue
		}

		possibleChars := make([]rune, 0, 4)
		for target, conditions := range patterns {
			ok := true
			for _, cond := range conditions {
				if !cond.Match(grid, p) {
					ok = false
					break
				}
			}
			if ok {
				possibleChars = append(possibleChars, target)
			}
		}

		// Cannot find how to change ., so it means the setup is currently incompatible
		if len(possibleChars) == 0 {
			return false, errors.New("inconsistent setup")
		}

		if len(possibleChars) == 1 {
			grid[p] = possibleChars[0]
			changed = true
		}
	}
	return changed, nil
}

func printTime(grid map[aocutils.Point]rune) int {
	totalTime := 0
	for pos, c := range grid {
		bt, ok := basePrintTimes[c]
		if !ok {
			continue
		}
		totalTime += bt * (1 + pos.Y + 1000*pos.X)
	}
	return totalTime
}

func runPartOne(grid map[aocutils.Point]rune) int {
	changed := true
	var err error
	for changed {
		changed, err = deduce(grid)
		if err != nil {
			panic(err)
		}
	}
	return printTime(grid)
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	grid := parseInput(ipt)
	fmt.Println(runPartOne(maps.Clone(grid)))
}
