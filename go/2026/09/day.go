package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"errors"
	"fmt"
	"slices"
)

//go:embed input.txt
var inputFile embed.FS

var basePrintTimes = map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
var left = aocutils.Point{X: -1, Y: 0}
var right = aocutils.Point{X: 1, Y: 0}
var top = aocutils.Point{X: 0, Y: -1}
var bottom = aocutils.Point{X: 0, Y: 1}

var pipeConnections = map[byte][]aocutils.Point{
	'F': {bottom, right},
	'7': {bottom, left},
	'L': {top, right},
	'J': {top, left},
	'-': {left, right},
	'|': {top, bottom},
}

var opposites = map[aocutils.Point]aocutils.Point{
	top:    bottom,
	left:   right,
	bottom: top,
	right:  left,
}

type mainboard [][]byte

func (m mainboard) clone() mainboard {
	nm := make([][]byte, len(m))
	for y := range nm {
		nm[y] = slices.Clone(m[y])
	}
	return nm
}

func (m mainboard) debug() {
	for y := range m {
		fmt.Println(string(m[y]))
	}
}

type condition struct {
	needed bool
	chars  []byte
	delta  aocutils.Point
}

func (c condition) Match(grid mainboard, pos aocutils.Point) bool {
	n := pos.Add(c.delta)
	ok := !(n.X < 0 || n.X >= len(grid[0]) || n.Y < 0 || n.Y >= len(grid))
	if !ok {
		if c.needed {
			return false
		}
		return true
	}
	if !slices.Contains(c.chars, grid[n.Y][n.X]) {
		return false
	}
	return true
}

var patterns = map[byte][]condition{
	'F': {
		condition{needed: true, chars: []byte{'.', '-', '7', 'J'}, delta: right},
		condition{needed: true, chars: []byte{'.', '|', 'L', 'J'}, delta: bottom},
		condition{needed: false, chars: []byte{'.', '#', 'L', 'J', '-'}, delta: top},
		condition{needed: false, chars: []byte{'.', '#', 'J', '7', '|'}, delta: left},
	},
	'7': {
		condition{needed: true, chars: []byte{'.', '-', 'L', 'F'}, delta: left},
		condition{needed: true, chars: []byte{'.', '|', 'L', 'J'}, delta: bottom},
		condition{needed: false, chars: []byte{'.', '#', 'L', 'J', '-'}, delta: top},
		condition{needed: false, chars: []byte{'.', '#', 'L', 'F', '|'}, delta: right},
	},
	'L': {
		condition{needed: true, chars: []byte{'.', '-', '7', 'J'}, delta: right},
		condition{needed: true, chars: []byte{'.', '|', '7', 'F'}, delta: top},
		condition{needed: false, chars: []byte{'.', '#', 'J', '7', '|'}, delta: left},
		condition{needed: false, chars: []byte{'.', '#', 'F', '7', '-'}, delta: bottom},
	},
	'J': {
		condition{needed: true, chars: []byte{'.', '-', 'F', 'L'}, delta: left},
		condition{needed: true, chars: []byte{'.', '|', 'F', '7'}, delta: top},
		condition{needed: false, chars: []byte{'.', '#', 'L', 'F', '|'}, delta: right},
		condition{needed: false, chars: []byte{'.', '#', 'F', '7', '-'}, delta: bottom},
	},
	'-': {
		condition{needed: true, chars: []byte{'.', '-', 'F', 'L'}, delta: left},
		condition{needed: true, chars: []byte{'.', '-', '7', 'J'}, delta: right},
		condition{needed: false, chars: []byte{'#', 'L', 'J', '-', '.'}, delta: top},
		condition{needed: false, chars: []byte{'#', 'F', '7', '-', '.'}, delta: bottom},
	},
	'|': {
		condition{needed: true, chars: []byte{'.', '|', 'F', '7'}, delta: top},
		condition{needed: true, chars: []byte{'.', '|', 'L', 'J'}, delta: bottom},
		condition{needed: false, chars: []byte{'.', '#', '|', '7', 'J'}, delta: left},
		condition{needed: false, chars: []byte{'.', '#', '|', 'L', 'F'}, delta: right},
	},
}

func parseInput(lines []string) mainboard {
	grid := make([][]byte, len(lines))
	for y, line := range lines {
		grid[y] = make([]byte, len(line))
		for x, c := range line {
			grid[y][x] = byte(c)
		}
	}
	return grid
}

func possibleChars(grid mainboard, p aocutils.Point) []byte {
	possibleChars := make([]byte, 0, 6)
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
	return possibleChars
}

func deduce(grid mainboard) (bool, error) {
	changed := false
	for y := range grid {
		for x, c := range grid[y] {
			if c != '.' {
				continue
			}

			p := aocutils.Point{X: x, Y: y}
			possibleChars := possibleChars(grid, p)

			// Cannot find how to change ., so it means the setup is currently incompatible
			if len(possibleChars) == 0 {
				return false, errors.New("inconsistent setup")
			}

			if len(possibleChars) == 1 {
				grid[y][x] = possibleChars[0]
				changed = true
				if hasPrematureLoop(grid, p) {
					return false, errors.New("premature loop")
				}
			}
		}
	}
	return changed, nil
}

func printTime(grid mainboard) int {
	totalTime := 0
	for y, l := range grid {
		for x, c := range l {
			bt, ok := basePrintTimes[c]
			if !ok {
				continue
			}
			totalTime += bt * (1 + y + 1000*x)
		}
	}
	return totalTime
}

func connects(c byte, d aocutils.Point) bool {
	for _, conn := range pipeConnections[c] {
		if conn == d {
			return true
		}
	}
	return false
}

func hasPrematureLoop(grid mainboard, start aocutils.Point) bool {
	total := countPipeCells(grid)
	visited := map[aocutils.Point]bool{}
	current := start
	var previous aocutils.Point

	for {
		if visited[current] {
			return current == start && len(visited) < total
		}

		visited[current] = true
		c := grid[current.Y][current.X]

		var next aocutils.Point
		found := false

		for _, d := range []aocutils.Point{left, right, top, bottom} {
			n := current.Add(d)
			ok := !(n.X < 0 || n.X >= len(grid[0]) || n.Y < 0 || n.Y >= len(grid))
			if !ok {
				continue
			}

			if !connects(c, d) {
				continue
			}

			if n == previous {
				continue
			}

			// The neighbor must connect back.
			if !connects(grid[n.Y][n.X], opposites[d]) {
				continue
			}

			next = n
			found = true
			break
		}

		if !found {
			return false
		}

		previous = current
		current = next
	}
}

func countPipeCells(grid mainboard) int {
	count := 0
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] != '#' {
				count++
			}
		}
	}
	return count
}

func solve(grid mainboard) (mainboard, bool) {
	for {
		changed, err := deduce(grid)
		if err != nil {
			return grid, false
		}

		if !changed {
			break
		}
	}

	// Find an unresolved position.
	var best aocutils.Point
	var candidates []byte

	for y := range grid {
		for x, c := range grid[y] {
			if c != '.' {
				continue
			}

			p := aocutils.Point{X: x, Y: y}
			chars := possibleChars(grid, p)
			if len(chars) == 0 {
				return grid, false
			}

			if len(candidates) == 0 || len(chars) < len(candidates) {
				best = p
				candidates = chars
			}
		}
	}

	// Everything is deduced!
	if len(candidates) == 0 {
		return grid, true
	}

	// Try each possibility.
	for _, c := range candidates {
		next := grid.clone()
		next[best.Y][best.X] = c

		if solved, ok := solve(next); ok {
			return solved, true
		}
	}

	return grid, false
}

func runPartOne(grid mainboard) int {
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

func runPartTwo(grid mainboard) int {
	solved, ok := solve(grid)
	if !ok {
		panic("no solution")
	}
	return printTime(solved)
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	grid := parseInput(ipt)
	fmt.Println(runPartOne(grid))
	grid = parseInput(ipt)
	fmt.Println(runPartTwo(grid))
}
