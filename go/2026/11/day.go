package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

type valueRange struct {
	start, length int
}

func (r valueRange) conditionSubrange(ins instruction, passing bool) (valueRange, bool) {
	start := r.start
	end := r.start + r.length // exclusive

	switch ins.condType {
	case condTypeGreater:
		threshold := ins.condVal + 1

		if passing {
			// acc > X
			if start < threshold {
				start = threshold
			}
		} else {
			// acc <= X
			if end > threshold {
				end = threshold
			}
		}

	case condTypeLower:
		if passing {
			// acc < X
			if end > ins.condVal {
				end = ins.condVal
			}
		} else {
			// acc >= X
			if start < ins.condVal {
				start = ins.condVal
			}
		}
	default:
		panic("unhandled default case")
	}

	if end <= start {
		return valueRange{}, false
	}

	return valueRange{
		start:  start,
		length: end - start,
	}, true
}

type condType int

const (
	condTypeNone condType = iota
	condTypeGreater
	condTypeLower
)

type opType int

const (
	opTypeAdd opType = iota
	opTypeSub
)

type instruction struct {
	opType   opType
	opVal    int
	condType condType
	condVal  int
}

func (ins instruction) cond(v int) bool {
	switch ins.condType {
	case condTypeNone:
		return true
	case condTypeGreater:
		return v > ins.condVal
	case condTypeLower:
		return v < ins.condVal
	default:
		panic("Should not happen")
	}
}

func (ins instruction) op(v int) int {
	if ins.opType == opTypeAdd {
		return v + ins.opVal
	}
	return ins.opVal - v
}

func (ins instruction) inverseRange(r valueRange) valueRange {
	// acc(before) = acc(after) + -K
	if ins.opType == opTypeAdd {
		return valueRange{
			start:  r.start - ins.opVal,
			length: r.length,
		}
	}

	// acc(before) = K - acc(after)
	return valueRange{
		start:  ins.opVal - r.start - r.length + 1,
		length: r.length,
	}
}

func mergeRanges(ranges []valueRange) []valueRange {
	if len(ranges) <= 1 {
		return ranges
	}

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].start < ranges[j].start
	})

	result := []valueRange{ranges[0]}

	for _, r := range ranges[1:] {
		last := &result[len(result)-1]

		lastEnd := last.start + last.length
		currentEnd := r.start + r.length

		if r.start <= lastEnd {
			if currentEnd > lastEnd {
				last.length = currentEnd - last.start
			}
		} else {
			result = append(result, r)
		}
	}

	return result
}

func parseInput(lines []string) []instruction {
	instructions := make([]instruction, len(lines))
	for i, l := range lines {
		ins := instruction{}
		after, found := strings.CutPrefix(l, "acc = ")
		if !found {
			panic("Malformed line")
		}

		opStr, condStr, found := strings.Cut(after, " if ")

		var opt opType
		var rawOpv string
		if strings.HasPrefix(opStr, "acc ") {
			rawOpv = strings.TrimPrefix(opStr, "acc + ")
			opt = opTypeAdd
		} else {
			opt = opTypeSub
			rawOpv = strings.TrimSuffix(opStr, " - acc")
		}

		ins.opType = opt
		ins.opVal = aocutils.MustStringToInt(rawOpv)

		if !found && condStr == "" {
			instructions[i] = ins
			continue
		}

		var condt condType
		var rawCondv string
		if condVal, found := strings.CutPrefix(condStr, "acc > "); found {
			rawCondv = condVal
			condt = condTypeGreater
		} else if condVal, found := strings.CutPrefix(condStr, "acc < "); found {
			rawCondv = condVal
			condt = condTypeLower
		} else {
			panic("Malformed cond")
		}

		ins.condType = condt
		ins.condVal = aocutils.MustStringToInt(rawCondv)

		instructions[i] = ins
	}
	return instructions
}

func runPartOne(instructions []instruction) int {
	acc := 2026
	for _, ins := range instructions {
		if ins.cond(acc) {
			acc = ins.op(acc)
		}
	}
	return acc
}

func runPartTwo(instructions []instruction) int {
	oldRanges := []valueRange{
		{start: 2026, length: 1},
	}

	for i := len(instructions) - 1; i >= 0; i-- {
		ins := instructions[i]
		newRanges := make([]valueRange, 0)

		for _, oldRange := range oldRanges {
			// Unconditional instruction.
			if ins.condType == condTypeNone {
				newRanges = append(
					newRanges,
					ins.inverseRange(oldRange),
				)
				continue
			}

			// Case 1: condition was false.
			// Operation was skipped, so values remain unchanged.
			if nonPassing, ok := oldRange.conditionSubrange(ins, false); ok {
				newRanges = append(newRanges, nonPassing)
			}

			// Case 2: condition was true.
			// Reverse the operation, then apply the condition
			// to the resulting predecessor values.
			reversed := ins.inverseRange(oldRange)
			if passing, ok := reversed.conditionSubrange(ins, true); ok {
				newRanges = append(newRanges, passing)
			}
		}

		oldRanges = mergeRanges(newRanges)
	}

	count := 0
	for _, r := range oldRanges {
		count += r.length
	}

	return count
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	instructions := parseInput(ipt)
	fmt.Println(runPartOne(instructions))
	fmt.Println(runPartTwo(instructions))
}
