package day2

import (
	"adventofcode/m/v2/util"
	"fmt"
)

func Day2(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Distance: %d\n", distance(inputFile))
	} else {
		fmt.Printf("Distance after rearranging program: %d\n", distanceRearranged(inputFile))
	}
}


func distanceRearranged(inputFile string) int {
	ls := util.LineScanner(inputFile)
	program, _ := util.Read(ls)

	// this time the order doesn't matter, 
	// we count all instructions remaining in the program
	instructions := make(map[rune]int)

	for _, p := range program {
		if _, ok := instructions[p]; !ok {
			instructions[p] = 1
		} else {
			instructions[p]++
		}
	}

	waypoints := &Waypoint{"roygbv", make(map[rune]map[rune]int)}

	total := 0
	current := 'r'
	for _, _ = range program {
		for i := 0; i < 6; i++ {
			// find highest value
			step := waypoints.idxOf(current) - i
			if step < 0 {
				step += 6
			}

			next := waypoints.atIdx(step)
			if instructions[next] > 0 {
				total += waypoints.dist(current, next)
				instructions[next]--
				current = next
				break
			}
		}
	}

	return total
}

func distance(inputFile string) int {
	ls := util.LineScanner(inputFile)
	program, _ := util.Read(ls)

	waypoints := &Waypoint{"roygbv", make(map[rune]map[rune]int)}

	total := 0
	current := 'r'
	for _, next := range program {
		total += waypoints.dist(current, next)

		current = next
	}

	return total
}

type Waypoint struct {
	rep string
	distt map[rune]map[rune]int
}

func (w *Waypoint) idxOf(r rune) int {
	for i, rr := range w.rep {
		if r == rr {
			return i
		}
	}
	return 0
}

func (w *Waypoint) atIdx(i int) rune {
	return rune(w.rep[i])
}

func (w *Waypoint) dist(a rune, b rune) int {
	from := w.idxOf(a)
	to := w.idxOf(b)

	var d int
	if to > from {
		d = to - from
	} else {
		d = len(w.rep) - from + to
	}	

	return d
}

