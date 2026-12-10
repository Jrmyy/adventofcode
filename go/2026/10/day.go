package main

import (
	"adventofcode/pkg/aocutils"
	"embed"
	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed input.txt
var inputFile embed.FS

var directions = []aocutils.Point{
	{X: 0, Y: -1},
	{X: 0, Y: 1},
	{X: 1, Y: 0},
	{X: -1, Y: 0},
}

type region struct {
	topology aocutils.Graph[aocutils.Point]
	robots   aocutils.Set[aocutils.Point]
	shelters aocutils.Set[aocutils.Point]
}

func (r region) postProcess() {
	for p := range r.topology {
		for _, n := range p.Neighbours2D(false) {
			if _, ok := r.topology[n]; ok {
				r.topology[p][n] = 1
			}
		}
	}
}

func (r region) heuristic(
	state state,
	shelterDistances map[aocutils.Point]map[aocutils.Point]int,
) int {
	maxDistance := 0

	for _, robot := range state.robots {
		minDistance := math.MaxInt

		for shelter := range r.shelters {
			distance := shelterDistances[shelter][robot]

			if distance < minDistance {
				minDistance = distance
			}
		}

		if minDistance > maxDistance {
			maxDistance = minDistance
		}
	}

	return maxDistance
}

type queueItem struct {
	key  string
	cost int
}

type state struct {
	robots []aocutils.Point
}

func (s state) dump() string {
	slices.SortFunc(s.robots, func(a, b aocutils.Point) int {
		dx := a.X - b.X
		if dx != 0 {
			return dx
		}
		return a.Y - b.Y
	})

	b := strings.Builder{}
	for _, r := range s.robots {
		_, _ = fmt.Fprintf(&b, "%d,%d;", r.X, r.Y)
	}
	return b.String()
}

func (r region) isGoal(s state) bool {
	for _, rb := range s.robots {
		if !r.shelters.Has(rb) {
			return false
		}
	}
	return true
}

func (r region) move(s state, d aocutils.Point) (state, bool) {
	occupied := aocutils.Set[aocutils.Point]{}
	next := state{robots: make([]aocutils.Point, len(s.robots))}
	for i, rb := range s.robots {
		dst := rb.Add(d)
		if _, ok := r.topology[dst]; !ok {
			dst = rb
		}
		if occupied.Has(dst) {
			return state{}, false
		}
		occupied.Add(dst)
		next.robots[i] = dst
	}
	return next, true
}

func (r region) moveToSafetyBroadcast() int {
	startRobots := make([]aocutils.Point, 0, len(r.robots))
	for rb := range r.robots {
		startRobots = append(startRobots, rb)
	}

	shelterDistances := map[aocutils.Point]map[aocutils.Point]int{}
	for shelter := range r.shelters {
		distances, _ := r.topology.Dijkstra(shelter)
		shelterDistances[shelter] = distances
	}

	start := state{robots: startRobots}
	startStr := start.dump()

	// Best known cost to reach each state.
	best := map[string]int{startStr: 0}
	states := map[string]state{startStr: start}

	q := aocutils.NewPriorityQueue[queueItem]()
	q.AddWithPriority(queueItem{key: startStr, cost: 0}, r.heuristic(start, shelterDistances))

	for q.IsNotEmpty() {
		item := q.ExtractMin()

		// Ignore outdated entries.
		if best[item.key] != item.cost {
			continue
		}

		current := states[item.key]

		if r.isGoal(current) {
			return item.cost
		}

		for _, direction := range directions {
			next, valid := r.move(current, direction)
			if !valid {
				continue
			}

			key := next.dump()
			newCost := item.cost + 1

			oldCost, visited := best[key]
			if visited && oldCost <= newCost {
				continue
			}

			best[key] = newCost
			states[key] = next

			q.AddWithPriority(queueItem{key: key, cost: newCost}, newCost+r.heuristic(next, shelterDistances))
		}
	}

	panic("not found")
}

func (r region) moveToSafety() int {
	total := 0
	for rb := range r.robots {
		dists, _ := r.topology.Dijkstra(rb)

		reachedShelters := make([]aocutils.Point, 0, len(r.shelters))
		for dest, dist := range dists {
			if dist == math.MaxInt {
				continue
			}
			if r.shelters.Has(dest) {
				reachedShelters = append(reachedShelters, dest)
			}
		}

		if len(reachedShelters) != 1 {
			panic(fmt.Sprintf("Cannot put robot %d,%d in safety", rb.X, rb.Y))
		}

		total += dists[reachedShelters[0]]
	}
	return total
}

func newEmptyRegion() region {
	return region{
		robots:   aocutils.Set[aocutils.Point]{},
		shelters: aocutils.Set[aocutils.Point]{},
		topology: aocutils.Graph[aocutils.Point]{},
	}
}

func parseInput(lines []string) []region {
	var regions []region

	current := newEmptyRegion()
	y := 0
	for _, l := range lines {
		if l == "" {
			current.postProcess()
			regions = append(regions, current)
			current = newEmptyRegion()
			y = 0
			continue
		}
		for x, c := range l {
			if c == '#' {
				continue
			}
			p := aocutils.Point{X: x, Y: y}
			current.topology[p] = aocutils.Edges[aocutils.Point]{}
			if c == '@' {
				current.robots.Add(p)
			} else if c == 'S' {
				current.shelters.Add(p)
			}
		}
		y++
	}

	current.postProcess()
	regions = append(regions, current)
	return regions
}

func runPartOne(regions []region) int {
	total := 1
	for _, r := range regions {
		total *= r.moveToSafety()
	}
	return total
}

func runPartTwo(regions []region) int {
	total := 1
	for _, r := range regions {
		total *= r.moveToSafetyBroadcast()
	}
	return total
}

func main() {
	ipt := aocutils.MustGetDayInput(inputFile)
	regions := parseInput(ipt)
	fmt.Println(runPartOne(regions))
	regions = parseInput(ipt)
	fmt.Println(runPartTwo(regions))
}
