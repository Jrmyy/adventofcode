package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

var targets = map[string]aocutils.Point{
	"1": {X: 47, Y: 30},
	"2": {X: 29, Y: 59},
	"3": {X: 56, Y: 35},
}

func parseInput(lines []string) map[string]aocutils.Set[string] {
	lights := map[string]aocutils.Set[string]{}
	for _, line := range lines {
		from, toList, found := strings.Cut(line, "-")
		if !found {
			panic("Malformed line")
		}
		if _, ok := lights[from]; !ok {
			lights[from] = aocutils.Set[string]{}
		}
		for _, to := range strings.Split(toList, ",") {
			lights[from].Add(to)
			if _, ok := lights[to]; !ok {
				lights[to] = aocutils.Set[string]{}
			}
			lights[to].Add(from)
		}
	}
	return lights
}

func generateGrid(lights map[string]aocutils.Set[string]) map[aocutils.Point]string {
	grid := map[aocutils.Point]string{}
	offset := aocutils.Point{X: 0, Y: 0}
	seen := aocutils.Set[string]{}

	for len(seen) < len(lights)-1 {
		corners, borders := aocutils.Set[string]{}, aocutils.Set[string]{}
		for l, ns := range lights {
			if seen.Has(l) {
				continue
			}
			cnt := 0
			for n := range ns {
				if seen.Has(n) {
					continue
				}
				cnt++
			}
			if cnt == 2 {
				corners.Add(l)
			} else if cnt == 3 {
				borders.Add(l)
			}
		}

		curPos := aocutils.Point{X: 0, Y: 0}.Add(offset)
		var curLight string
		if offset == (aocutils.Point{}) {
			mi := math.MaxInt
			for c := range corners {
				if i := aocutils.MustStringToInt(c); i < mi {
					mi = i
				}
			}
			curLight = strconv.Itoa(mi)
		} else {
			for c := range corners {
				leftPos := curPos.Add(aocutils.Point{X: -1, Y: 0})
				topPos := curPos.Add(aocutils.Point{X: 0, Y: 1})
				foundLeft, foundTop := false, false
				for n := range lights[c] {
					if grid[leftPos] == n {
						foundLeft = true
					}
					if grid[topPos] == n {
						foundTop = true
					}
				}
				if foundLeft && foundTop {
					curLight = c
				}
			}
			if curLight == "" {
				panic("Did not find corner to start")
			}
		}

		seen.Add(curLight)
		grid[curPos] = curLight
		direction := aocutils.Point{X: 1, Y: 0}

		for len(corners) > 0 {
			corners.Delete(curLight)
			for !corners.Has(curLight) && len(borders) > 0 {
				nextPos := curPos.Add(direction)
				var nextLight string
				for l := range lights[curLight] {
					if corners.Has(l) {
						nextLight = l
					} else if borders.Has(l) {
						if offset == (aocutils.Point{}) {
							nextLight = l
							borders.Delete(l)
						} else {
							var outerDelta aocutils.Point
							switch direction {
							case aocutils.Point{X: 1, Y: 0}:
								outerDelta = aocutils.Point{X: 0, Y: 1}
							case aocutils.Point{X: 0, Y: -1}:
								outerDelta = aocutils.Point{X: 1, Y: 0}
							case aocutils.Point{X: -1, Y: 0}:
								outerDelta = aocutils.Point{X: 0, Y: -1}
							case aocutils.Point{X: 0, Y: 1}:
								outerDelta = aocutils.Point{X: -1, Y: 0}
							default:
								panic("Unexpected direction")
							}
							outerPos := nextPos.Add(outerDelta)
							//fmt.Println("Currently at", curPos, curLight)
							//fmt.Println("Checking if", l, "can be positioned at", nextPos)
							//fmt.Println("Checking therefore if neighbord of", l, "is present at", outerPos)
							//fmt.Println("Looking for", grid[outerPos], "in", lights[l])
							for ll := range lights[l] {
								if grid[outerPos] == ll {
									borders.Delete(l)
									nextLight = l
									break
								}
							}
						}
					}
					if nextLight != "" {
						break
					}
				}
				if nextLight == "" {
					panic("should have found next")
				}

				grid[nextPos] = nextLight
				curLight = nextLight
				curPos = nextPos
				seen.Add(nextLight)
			}
			direction = direction.TurnRight2D()
		}

		offset = offset.Add(aocutils.Point{X: 1, Y: -1})
	}

	for l := range lights {
		if seen.Has(l) {
			continue
		}
		grid[offset] = l
	}
	return grid
}

func rotate90Clockwise(grid map[aocutils.Point]string) (map[aocutils.Point]string, map[string]aocutils.Point) {
	newGrid, newPos := map[aocutils.Point]string{}, map[string]aocutils.Point{}
	for pos, l := range grid {
		np := aocutils.Point{X: pos.Y, Y: 41 - pos.X}
		newGrid[np] = l
		if l == "1" || l == "2" || l == "3" {
			newPos[l] = np
		}
	}
	return newGrid, newPos
}

func flip(grid map[aocutils.Point]string, direction rune) (map[aocutils.Point]string, map[string]aocutils.Point) {
	newGrid, newPos := map[aocutils.Point]string{}, map[string]aocutils.Point{}
	for pos, l := range grid {
		var np aocutils.Point
		if direction == 'v' {
			np = aocutils.Point{X: pos.X, Y: -(pos.Y - 41)}
		} else if direction == 'h' {
			np = aocutils.Point{X: 41 - pos.X, Y: pos.Y}
		} else {
			panic("unable to flip")
		}
		newGrid[np] = l
		if l == "1" || l == "2" || l == "3" {
			newPos[l] = np
		}
	}
	return newGrid, newPos
}

func translate(grid map[aocutils.Point]string, delta aocutils.Point) (map[aocutils.Point]string, map[string]aocutils.Point) {
	newGrid, newPos := map[aocutils.Point]string{}, map[string]aocutils.Point{}
	for pos, l := range grid {
		np := pos.Add(delta)
		newGrid[np] = l
		if l == "1" || l == "2" || l == "3" {
			newPos[l] = np
		}
	}
	return newGrid, newPos
}

func debug(grid map[aocutils.Point]string) {
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	for pos := range grid {
		minX = min(minX, pos.X)
		maxX = max(maxX, pos.X)
		minY = min(minY, pos.Y)
		maxY = max(maxY, pos.Y)
	}
	for y := maxY; y >= minY; y-- {
		line := ""
		for x := minX; x <= maxX; x++ {
			switch grid[aocutils.Point{X: x, Y: y}] {
			case "1":
				line += "1"
			case "2":
				line += "2"
			case "3":
				line += "3"
			case "2026":
				line += "T"
			case "":
				line += " "
			default:
				line += "*"
			}
		}
		fmt.Println(line)
	}
}

func runPartOne(lights map[string]aocutils.Set[string]) string {
	grid := generateGrid(lights)
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	for pos := range grid {
		minX = min(minX, pos.X)
		maxX = max(maxX, pos.X)
		minY = min(minY, pos.Y)
		maxY = max(maxY, pos.Y)
	}
	return grid[aocutils.Point{X: (minX + maxX) / 2, Y: (minY + maxY) / 2}]
}

func runPartTwo(lights map[string]aocutils.Set[string]) string {
	grid := generateGrid(lights)
	curPos := map[string]aocutils.Point{}

	t := targets["1"].Sub(targets["3"])

	var afterRotateDelta aocutils.Point
	for range 4 {
		grid, curPos = rotate90Clockwise(grid)
		if c := curPos["1"].Sub(curPos["3"]); (c.X == t.X && c.Y == -t.Y) || (c.X == -t.X && c.Y == t.Y) || c == t {
			afterRotateDelta = c
			break
		}
	}

	if afterRotateDelta == (aocutils.Point{}) {
		panic("No suitable setup after 4 rotations")
	}

	if afterRotateDelta == t {
	} else if t.X == afterRotateDelta.X {
		grid, curPos = flip(grid, 'v')
	} else {
		grid, curPos = flip(grid, 'h')
	}

	grid, curPos = translate(grid, targets["1"].Sub(curPos["1"]))
	for lt, post := range targets {
		if grid[post] != lt {
			panic("No match")
		}
	}
	for pos, l := range grid {
		if l == "2026" {
			return fmt.Sprintf("%d,%d", pos.X, pos.Y)
		}
	}

	panic("Not found")
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	lights := parseInput(ipt)
	fmt.Println(runPartOne(lights))
	lights = parseInput(ipt)
	fmt.Println(runPartTwo(lights))
}
