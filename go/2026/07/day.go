package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

type instruction interface {
	SetCoordinates(coordinates map[string]aocutils.Point) error
}

type setInstruction struct {
	point aocutils.Point
	name  string
}

func (s setInstruction) SetCoordinates(coordinates map[string]aocutils.Point) error {
	coordinates[s.name] = s.point
	return nil
}

type betweenInstruction struct {
	name          string
	first, second string
}

func (b betweenInstruction) SetCoordinates(coordinates map[string]aocutils.Point) error {
	cf, okf := coordinates[b.first]
	cs, oks := coordinates[b.second]
	if !okf || !oks {
		return errors.New("coordinates not found")
	}
	coordinates[b.name] = aocutils.Point{X: (cf.X + cs.X) / 2, Y: (cf.Y + cs.Y) / 2}
	return nil
}

type deltaInstruction struct {
	name   string
	source string
	delta  aocutils.Point
}

func (d deltaInstruction) SetCoordinates(coordinates map[string]aocutils.Point) error {
	cs, oks := coordinates[d.source]
	if !oks {
		return errors.New("coordinates not found")
	}
	coordinates[d.name] = cs.Add(d.delta)
	return nil
}

func parseInput(lines []string) []instruction {
	instructions := make([]instruction, len(lines))
	for i, ins := range lines {
		switch {
		case strings.Contains(ins, " is at "):
			e, rcs, found := strings.Cut(ins, " is at ")
			if !found {
				panic(fmt.Sprintf("malformed line: %s", ins))
			}
			rc := strings.Split(rcs, ",")
			instructions[i] = setInstruction{
				name: e,
				point: aocutils.Point{
					X: aocutils.MustStringToInt(rc[0]),
					Y: aocutils.MustStringToInt(rc[1]),
				},
			}
		case strings.Contains(ins, " is between "):
			e, es, found := strings.Cut(ins, " is between ")
			if !found {
				panic(fmt.Sprintf("malformed line: %s", ins))
			}
			f, s, found := strings.Cut(es, " and ")
			if !found {
				panic(fmt.Sprintf("malformed line: %s", ins))
			}
			borders := []string{f, s}
			slices.Sort(borders)
			instructions[i] = betweenInstruction{name: e, first: borders[0], second: borders[1]}
		default:
			e, r, found := strings.Cut(ins, " is ")
			if !found {
				panic(fmt.Sprintf("malformed line: %s", ins))
			}
			rcs, s, found := strings.Cut(r, " from ")
			rc := strings.Split(rcs, ",")
			instructions[i] = deltaInstruction{
				name:   e,
				source: s,
				delta: aocutils.Point{
					X: aocutils.MustStringToInt(rc[0]),
					Y: aocutils.MustStringToInt(rc[1]),
				},
			}
		}
	}
	return instructions
}

func findCoordinates(coordinates map[string]aocutils.Point, instructions []instruction) (remaining []instruction) {
	remaining = slices.Clone(instructions)
	for {
		newInstructions := make([]instruction, 0, len(remaining))
		for _, ins := range remaining {
			err := ins.SetCoordinates(coordinates)
			if err != nil {
				newInstructions = append(newInstructions, ins)
			}
		}
		if reflect.DeepEqual(remaining, newInstructions) {
			break
		}
		remaining = newInstructions
	}

	return remaining
}

func runPartOne(instructions []instruction) string {
	coordinates := map[string]aocutils.Point{}
	findCoordinates(coordinates, instructions)
	return fmt.Sprintf("%d,%d", coordinates["SHOVEL"].X, coordinates["SHOVEL"].Y)
}

func runPartTwo(instructions []instruction) string {
	coordinates := map[string]aocutils.Point{}
	remaining := findCoordinates(coordinates, instructions)

	equationsX := make([]aocutils.Equation, len(remaining))
	equationsY := make([]aocutils.Equation, len(remaining))
	for i, ins := range remaining {
		switch inst := ins.(type) {
		case betweenInstruction:
			terms := []aocutils.Term{
				{Name: inst.name, Coefficient: 2},
				{Name: inst.first, Coefficient: -1},
				{Name: inst.second, Coefficient: -1},
			}
			equationsX[i] = aocutils.Equation{Terms: terms, Constant: 0}
			equationsY[i] = aocutils.Equation{Terms: terms, Constant: 0}
		case deltaInstruction:
			terms := []aocutils.Term{
				{Name: inst.name, Coefficient: 1},
				{Name: inst.source, Coefficient: -1},
			}
			equationsX[i] = aocutils.Equation{Terms: terms, Constant: float64(inst.delta.X)}
			equationsY[i] = aocutils.Equation{Terms: terms, Constant: float64(inst.delta.Y)}
		}
	}

	coordinatesX, coordinatesY := make(map[string]float64, len(coordinates)), make(map[string]float64, len(coordinates))
	for n, p := range coordinates {
		coordinatesX[n] = float64(p.X)
		coordinatesY[n] = float64(p.Y)
	}

	resX := aocutils.LinearSolve(equationsX, coordinatesX)
	resY := aocutils.LinearSolve(equationsY, coordinatesY)
	return fmt.Sprintf("%0.f,%0.f", resX["X"], resY["X"])
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	instructions := parseInput(ipt)
	fmt.Println(runPartOne(instructions))
	fmt.Println(runPartTwo(instructions))
}
