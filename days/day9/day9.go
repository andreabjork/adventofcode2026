package day9

import (
	"fmt"
	"adventofcode/m/v2/util"
)

func Day9(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Printing cost: %d\n", traceboard(inputFile))
	} else {
		fmt.Printf("Placeholder: %d\n", traceboard(inputFile))
	}
}

func traceboard(inputFile string) int {
	ls := util.LineScanner(inputFile)
	line, ok := util.Read(ls)
	
	g := &Grid{make(map[int]map[int]*Cell)}
	// Queue of broken cells
	queue := &Queue{[]*Cell{}}

	// Parse into grid
	row := 0
	for ok {
		for col, r := range line {
			c := &Cell{r, row, col}
			
			if _, ok := g.grid[row]; !ok {
				g.grid[row] = make(map[int]*Cell)
			}

			g.grid[row][col] = c

			if c.r == '.' {
				queue.push(c)
			}
		}

		row++
		line, ok = util.Read(ls)
	}
	
	g.print()

	N := len(queue.cells)
	i := 0
	for true {
		if c, ok := queue.pop(); ok {
			if !g.fix(c) { // attempt to fix or push back to the queue 
				queue.push(c)
			}
		}

		if i == N && N == len(queue.cells) {
			// if we went through the entire queue and pushed every element back,
			// we have stalled
			break
		} else if i == N {
			i = 0
			N = len(queue.cells)
		}
		i++
	}
	
	g.print()

	return g.calculateCost()
}

type Grid struct {
	grid map[int]map[int]*Cell
}

func (g *Grid) calculateCost() int {
	cost := 0
	for i := 0; i < len(g.grid); i++ {
		for j := 0; j < len(g.grid[i]); j++ {
			cost += g.grid[i][j].cost()
		}
	}

	return cost
}

func (g *Grid) print() {
	for i := 0; i < len(g.grid); i++ {
		for j := 0; j < len(g.grid[i]); j++ {
			fmt.Printf("%s", string(g.grid[i][j].r))
		}
		fmt.Printf("\n")
	}

	fmt.Println()

	return
}

type Connector int

const (
	UNKNOWN Connector = iota
  YES
	NO	
)	

func toString(c Connector) string {
	if c == UNKNOWN {
		return "UNKNOWN"
	} else if c == YES {
		return "YES"
	} else if c == NO {
		return "NO"
	}
	return "ERR"
}

func (g *Grid) isOneOf(row int, col int, r... rune) bool {
	for _, t := range r {
		if g.grid[row][col].r == t {
			return true
		}	
	}

	return false
}

func (g *Grid) fix(c *Cell) bool {
	row := c.row
	col := c.col 
	var top, bottom, left, right Connector

	//top: row-1, col 
	if row-1 >= 0 && g.isOneOf(row-1, col, 'F', '|', '7') {
		top = YES
	} else if row-1 < 0 || g.isOneOf(row-1, col, '#', '-', 'L', 'J') {
		top = NO
	} else {
		top = UNKNOWN
	}

	//bottom: row+1, col 
	if row+1 < len(g.grid) && g.isOneOf(row+1, col, 'L', '|', 'J') {
		bottom = YES
	} else if row+1 >= len(g.grid) || g.isOneOf(row+1, col, '#', '-', 'F', '7') {
		bottom = NO
	} else {
		bottom = UNKNOWN
	}

	//left: row, col-1
	if col-1 >= 0 && g.isOneOf(row, col-1, '-', 'F', 'L') {
		left = YES
	} else if col-1 < 0 || g.isOneOf(row, col-1, '#', '|', '7', 'J') {
		left = NO
	} else {
		left = UNKNOWN
	}

	//right: row, col+1
	if col+1 < len(g.grid[0]) && g.isOneOf(row, col+1, 'J', '-', '7') {
		right = YES
	} else if col+1 >= len(g.grid[0]) || g.isOneOf(row, col+1, '#', '|', 'F', 'L') {
		right = NO
	} else {
		right = UNKNOWN
	}

	// We can determine the position of a cell if and only if there are 
	// two clear NOs or two clear YES
	if (top == YES && bottom == YES) || (left == NO && right == NO) {
		c.r = '|'
	}	else if (left == YES && right == YES) || (top == NO && bottom == NO) {
		c.r = '-'	
	}	else if (left == YES && bottom == YES) || (top == NO && right == NO) {
		c.r = '7'
	}	else if (left == YES && top == YES) || (right == NO && bottom == NO) {
		c.r = 'J'
	}	else if (right == YES && bottom == YES) || (left == NO && top == NO) {
		c.r = 'F'
	} else if (top == YES && right == YES) || (bottom == NO && left == NO) {
		c.r = 'L'
	} else {
		return false // cannot fix this cell right now
	}

	return true
}

type Cell struct {
	r rune // #, ., |, -, F, 7, L, J
	row int 
	col int
}


func (c *Cell) cost() int {
	base := 0
	if c.r == '|' {
		base = 2
	} else if c.r == '-' {
		base = 3
	} else if c.r == 'F' {
		base = 5
	} else if c.r == '7' {
		base = 7
	} else if c.r == 'L' {
		base = 11
	} else if c.r == 'J' {
		base = 13
	}

	return base*(1+c.row+c.col*1000)
}

type Queue struct {
	cells []*Cell// list of Keys in the queue
}

func (q *Queue) push(c *Cell) {
	q.cells = append(q.cells, c)
}

func (q *Queue) pop() (*Cell, bool) {
	if len(q.cells) == 0 {
		return nil, false
	}
	x := q.cells[0]
	if len(q.cells) == 1 {
		q.cells = []*Cell{}
	} else {
		q.cells = q.cells[1:]
	}
	return x, true
}

