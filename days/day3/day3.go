package day3

import (
	"adventofcode/m/v2/util"
	"fmt"
)

func Day3(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Squares in forest: %d\n", squares(inputFile, false))
	} else {
		fmt.Printf("Squares in forest: %d\n", squares(inputFile, true))
	}
}

func squares(inputFile string, rotation bool) int {
	ls := util.LineScanner(inputFile)
	line, ok := util.Read(ls)
	
	COLS := len(line)
	// Populate forest
	i := 0
	trees := make(map[int]map[int]*Tree) 
	forest := []*Tree{}
	for ok {
		for j, c := range line {
			if c == '#' {
				if _, ok := trees[i]; !ok {
					trees[i] = make(map[int]*Tree)
				}
				t := &Tree{i,j}
				trees[i][j] = &Tree{i,j}
				forest = append(forest, t)
			}
		}
		i++
		line, ok = util.Read(ls)
	}
	ROWS := i
	
	count := 0
	for _, t := range forest { // for every tree at top-left 
		 for i := t.i; i < ROWS; i++ {
			for j := t.j+1; j < COLS; j++ {
				if s, ok := trees[i][j]; ok && t != s {
					if !rotation && t.i != s.i { // top-left and top-right need to be in the same row
						continue
					}
					x := s.i - t.i 
					y := s.j - t.j

					// walk to  bottom right
					if _, bottomRight := trees[s.i + y][s.j - x]; !bottomRight {
						continue
					}
					// walk to bottom left
					if _, bottomLeft := trees[s.i + y - x][s.j - x - y]; !bottomLeft {
						continue
					}
					// if we could walk topLeft -> topRigth -> bottomRight -> bottomLeft, then we have a square
					count++
				}
			}
		}
	}
	
	
	return count 
}

type Tree struct {
	i int // row
	j int // column
}
