package day9

import (
	"fmt"
	"sort"
	"bufio"
	"adventofcode/m/v2/util"
)

func Day9(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Printing cost: %d\n", traceboard(inputFile, false))
	} else {
		fmt.Printf("Full Printing Cost: %d\n", traceboard(inputFile, true))
	}
}

func traceboard(inputFile string, fullFix bool) int {
	ls := util.LineScanner(inputFile)
	line, ok := util.Read(ls)
	g := parseGrid(ok, line, ls)

	// Fix all traces which only have one option
	g.singleOptionCells()
	g.print()

	if fullFix {
		g.updateOptions(g.queue) 
		// Fix grid finds pools of broken cells and deals with them one by one.
		// If there is only one candidate solution for a pool, we use it, otherwise continue looking for a pool with only 1 candidate solution
		g.fixGrid()
	}

	g.print()
	return g.calculateCost()
}

func (g *Grid) fixGrid() bool {
	pools := g.poolBrokenCells() // We work on a single connected union of . at once
	sort.SliceStable(pools, func(i, j int) bool {
	  return len(pools[i].cells) < len(pools[j].cells)
	})

	i := 0
	for true {
		if len(pools) == 0 {
			break
		}
		
		// Prepare a matrix to persist the solution
		solution := make(map[int]map[int]rune)
		for _, cell := range pools[i].cells {
			if _, ok := solution[cell.row]; !ok {
				solution[cell.row] = make(map[int]rune)
			}

			solution[cell.row][cell.col] = '.'
		}

		solvable, singleSolution := g.fixSubGrid(pools[i], solution)

		if !solvable {
			fmt.Println("This is a problem")
			panic("ouch")
		}

		if singleSolution {
			// this pool has been solved, remove it
			g.commit(solution)
			pools = append(pools[:i], pools[i+1:]...)
			i--
		}

		// continue cycling
		i++ 
		if i >= len(pools) {
			i = 0 
		}
	}
	return true	
}

func (g *Grid) commit(solution map[int]map[int]rune) {
	for i, val := range solution {
		for j, r := range val {
			g.grid[i][j].r = r
		}
	}
}

func (g *Grid) poolBrokenCells() []*Queue {
	visits := make(map[int]map[int]int)
	for i := 0; i < len(g.grid); i++ {
		if _, ok := visits[i]; !ok {
			visits[i] = make(map[int]int)
		}
		for j := 0; j < len(g.grid[i]); j++ {
			visits[i][j] = 0

			if g.grid[i][j].r == '#' {
				visits[i][j] = 1
			}
		}
	}

	pools := []*Queue{}
	for c, ok := g.queue.pop(); ok; c, ok = g.queue.pop() {
		if visits[c.row][c.col] == 0 {
			zone := &Queue{[]*Cell{}}
			// Push every adjacent broken neighbour to this zone
			g.addRecursively(zone, c, visits)
			pools = append(pools, zone)
		}
	}
	
	
	return pools
}

func (g *Grid) addRecursively(zone *Queue, c *Cell, visits map[int]map[int]int) {
	visits[c.row][c.col]++
	zone.push(c)
	top, bottom, left, right := g.neighbours(c.row, c.col)

	if top == UNKNOWN && visits[c.row-1][c.col] == 0 {
		g.addRecursively(zone, g.grid[c.row-1][c.col], visits)
	}
	if bottom == UNKNOWN && visits[c.row+1][c.col] == 0 {
		g.addRecursively(zone, g.grid[c.row+1][c.col], visits)
	}
	if left == UNKNOWN && visits[c.row][c.col-1] == 0 {
		g.addRecursively(zone, g.grid[c.row][c.col-1], visits)
	}
	if right == UNKNOWN && visits[c.row][c.col+1] == 0 {
		g.addRecursively(zone, g.grid[c.row][c.col+1], visits)
	}
}

func (g *Grid) fixSubGrid(q *Queue, solution map[int]map[int]rune) (bool, bool) {
	if !g.valid() {
		return false, false
	}

	c, ok := q.pop()
	if !ok {
		return true, true
	}

	defer q.push(c)

	count := 0
	for _, chc := range c.options.all {
		// STORE STATE
		savedR := g.grid[c.row][c.col].r
		savedOptions := g.grid[c.row][c.col].options

		g.grid[c.row][c.col].r = chc // A chage we can easily revert
		g.grid[c.row][c.col].options = nil // A change we can easily revert
		states, validOptions := g.updateOptions(q);
		if !validOptions {
			g.undo(states, c, savedR, savedOptions, q)
			continue
		}

		solvable, singleSolution := g.fixSubGrid(q, solution)
		if !solvable  {
			g.undo(states, c, savedR, savedOptions, q)	
		} else if solvable && !singleSolution {
			g.undo(states, c, savedR, savedOptions, q)	
			return true, false
		} else {
			count++
			if count > 1 {
				g.undo(states, c, savedR, savedOptions, q)	
				return true, false
			} else {
				solution[c.row][c.col] = g.grid[c.row][c.col].r
				for cell, state := range states {
					if state.mustBeRequeued { // mustBeRequeued means we fixed the value of this cell
						solution[cell.row][cell.col] = cell.r
					}
				}
				g.undo(states, c, savedR, savedOptions, q)	
			}
		}
	}
	 
	if count == 1 {
		return true, true
	}
	 
	return false, false 
}

func (g *Grid) undo(states map[*Cell]*State, c *Cell, savedR rune, savedOptions *Options, q *Queue) {
	for cell, st := range states {
		g.grid[cell.row][cell.col].r = '.'
		g.grid[cell.row][cell.col].options = &Options{st.options}
		if st.mustBeRequeued {
			q.push(g.grid[cell.row][cell.col])
		}
	}

	g.grid[c.row][c.col].r = savedR
	g.grid[c.row][c.col].options = savedOptions
}

func (g *Grid) valid() bool {
	visits := make(map[int]map[int]int)
	for i := 0; i < len(g.grid); i++ {
		if _, ok := visits[i]; !ok {
			visits[i] = make(map[int]int)
		}
		for j := 0; j < len(g.grid[i]); j++ {
			visits[i][j] = 0

			if g.grid[i][j].r == '#' {
				visits[i][j] = 1
			}
		}
	}

	for i := 0; i < len(g.grid); i++ {
		for j := 0; j < len(g.grid[i]); j++ {
			start := g.grid[i][j]
			if visits[i][j] < 1 && start.r != '.' && start.r != '#' {
				var end *Cell 
				var length int
				if start.r == '7' || start.r == 'F' || start.r == '|' {
					end, length = g.walk(start, BOTTOM, visits)
				} else if start.r == 'J' || start.r == 'L' {
					end, length = g.walk(start, TOP, visits)
				} else if start.r == '-' {
					end, length = g.walk(start, LEFT, visits)
				}

				if start == end && (length-1 != g.loopLength && length != 1) {
					return false
				}
			}
		}
	}

	return true
}
 
func (g *Grid) walk(start *Cell, enteredFrom int, visits map[int]map[int]int) (*Cell, int) {
	length := 1
	curr := start

	for true { // walk from Start until we've visited all cells and are back at start
		visits[curr.row][curr.col]++

		// start is the only node we can visit twice
		if visits[curr.row][curr.col] > 1 && curr != start {
			return curr, length
		} else if visits[curr.row][curr.col] == 2 && curr == start {
			break // we still need to verify all nodes have been visited
		}

		if curr.r == '-'  && enteredFrom == LEFT {
			curr = g.grid[curr.row][curr.col+1]
			enteredFrom = LEFT
		} else if curr.r == '-'  && enteredFrom == RIGHT {
			curr = g.grid[curr.row][curr.col-1]
			enteredFrom = RIGHT
		} else if curr.r == '|' && enteredFrom == TOP {
			curr = g.grid[curr.row+1][curr.col]
			enteredFrom = TOP
		} else if curr.r == '|' && enteredFrom == BOTTOM {
			curr = g.grid[curr.row-1][curr.col]
			enteredFrom = BOTTOM
		} else if curr.r == 'F' && enteredFrom == RIGHT {
			curr = g.grid[curr.row+1][curr.col]
			enteredFrom = TOP
		} else if curr.r == 'F' && enteredFrom == BOTTOM {
			curr = g.grid[curr.row][curr.col+1]
			enteredFrom = LEFT
		} else if curr.r == 'L' && enteredFrom == TOP {
			curr = g.grid[curr.row][curr.col+1]
			enteredFrom = LEFT
		} else if curr.r == 'L' && enteredFrom == RIGHT {
			curr = g.grid[curr.row-1][curr.col]
			enteredFrom = BOTTOM
		} else if curr.r == 'J' && enteredFrom == TOP {
			curr = g.grid[curr.row][curr.col-1]
			enteredFrom = RIGHT
		} else if curr.r == 'J' && enteredFrom == LEFT {
			curr = g.grid[curr.row-1][curr.col]
			enteredFrom = BOTTOM
		} else if curr.r == '7' && enteredFrom == BOTTOM {
			curr = g.grid[curr.row][curr.col-1]
			enteredFrom = RIGHT
		} else if curr.r == '7' && enteredFrom == LEFT {
			curr = g.grid[curr.row+1][curr.col]
			enteredFrom = TOP
		}

		if curr.r == '.' {
			return curr, length
		} else {
			length++
		}
	}

	return curr, length
} 

func (g *Grid) singleOptionCells() {
	N := len(g.queue.cells)
	i := 0
	for true {
		if c, ok := g.queue.pop(); ok {
			if !g.fix(c) {
				g.queue.push(c)
			}
		}

		if i == N && N == len(g.queue.cells) {
			break
		} else if i == N {
			i = 0
			N = len(g.queue.cells)
		}
		i++
	}
}

// Alters the state as follows:
// M, ok := updateOptions()
//   every cell in M can have been removed from g.queue
//   every cell in M originally had .r == '.'
//   every cell in M likely had options updated
func (g *Grid) updateOptions(q *Queue) (map[*Cell]*State, bool) {
	orgState := make(map[*Cell]*State)

	N := len(q.cells)
	i := 0
	for true {
		if c, ok := q.pop(); ok {
			if _, seen := orgState[c]; !seen {
				orgState[c] = &State{[]rune{}, false}
				if c.options != nil {
					orgState[c].options = append([]rune{}, c.options.all...)
				}
			}

			if !g.updateCellOptions(c) { // no update
				q.push(c) 
			} else { // options updated, check length
				if len(c.options.all) == 1 { // only 1 option, update and don't push to queue
				 	orgState[c].mustBeRequeued = true
					c.r = c.options.all[0]
					c.options = nil
				} else if len(c.options.all) == 0 {
				 	orgState[c].mustBeRequeued = true
					return orgState, false // if any cell has 0 options, the grid has become invalid
				} else {
				  q.push(c)
				}
			}
		}

		if len(q.cells) == 0 || (i == N && N == len(q.cells))  {
			break
		} else if i == N {
			i = 0
			N = len(q.cells)
		}
		i++
	}

	return orgState, true
}
type State struct {
	options []rune
	mustBeRequeued bool
}

type Grid struct {
	grid map[int]map[int]*Cell
	queue *Queue
	loopLength int 
}

// = True if value for c could be determined
func (g *Grid) fix(c *Cell) bool {
	row := c.row
	col := c.col 
	top, bottom, left, right := g.neighbours(row, col)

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

// top, bottom, left, right = neighbours()
// where top, bottom, left, right = YES, NO, UNKOWN depending on if they
// connect to this cell, don't connect to this cell, or it's unknown whether
// they might connect
func (g *Grid) neighbours(row int, col int) (Connector, Connector, Connector, Connector) {
	var top, bottom, left, right Connector
	if row-1 >= 0 && g.isOneOf(row-1, col, 'F', '|', '7') {
		top = YES
	} else if row-1 < 0 || g.isOneOf(row-1, col, '#', '-', 'L', 'J') {
		top = NO
	} else {
		top = UNKNOWN
	}

	if row+1 < len(g.grid) && g.isOneOf(row+1, col, 'L', '|', 'J') {
		bottom = YES
	} else if row+1 >= len(g.grid) || g.isOneOf(row+1, col, '#', '-', 'F', '7') {
		bottom = NO
	} else {
		bottom = UNKNOWN
	}

	if col-1 >= 0 && g.isOneOf(row, col-1, '-', 'F', 'L') {
		left = YES
	} else if col-1 < 0 || g.isOneOf(row, col-1, '#', '|', '7', 'J') {
		left = NO
	} else {
		left = UNKNOWN
	}

	if col+1 < len(g.grid[0]) && g.isOneOf(row, col+1, 'J', '-', '7') {
		right = YES
	} else if col+1 >= len(g.grid[0]) || g.isOneOf(row, col+1, '#', '|', 'F', 'L') {
		right = NO
	} else {
		right = UNKNOWN
	}
	return top, bottom, left, right
}

const TOP = 0
const BOTTOM = 1 
const LEFT = 2 
const RIGHT = 3 

func (g *Grid) updateCellOptions(c *Cell) bool {
	row := c.row
	col := c.col 
	top, bottom, left, right := g.neighbours(row, col)

	if c.options == nil {
		c.options = &Options{[]rune{'|', '-', 'F', 'J', 'L', '7'}}
	}

	before := len(c.options.all)
	if top == YES { // excludes all that don't connect top
		c.options.exclude('-')
		c.options.exclude('F')
		c.options.exclude('7')
	} else if top == NO {
		c.options.exclude('|')
		c.options.exclude('J')
		c.options.exclude('L')
	}

	if bottom == YES { // excludes all that don't connect bottom 
		c.options.exclude('-')
		c.options.exclude('J')
		c.options.exclude('L')
	} else if bottom == NO {
		c.options.exclude('|')
		c.options.exclude('7')
		c.options.exclude('F')
	}

	if left == YES {  // excludes all that don't connect left
		c.options.exclude('|')
		c.options.exclude('F')
		c.options.exclude('L')
	} else if left == NO { // exclude all that would connect left
		c.options.exclude('-')
		c.options.exclude('7')
		c.options.exclude('J')
	}

	if right == YES { // excludes all that don't connect right
		c.options.exclude('|')
		c.options.exclude('J')
		c.options.exclude('7')
	} else if right == NO {
		c.options.exclude('-')
		c.options.exclude('F')
		c.options.exclude('L')
	}

	after := len(c.options.all)
	return before != after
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

func (g *Grid) isOneOf(row int, col int, r... rune) bool {
	for _, t := range r {
		if g.grid[row][col].r == t {
			return true
		}	
	}

	return false
}

func parseGrid(ok bool, line string, ls *bufio.Scanner) *Grid {
	g := &Grid{make(map[int]map[int]*Cell), &Queue{[]*Cell{}}, 0}

	row := 0
	for ok {
		for col, r := range line {
			c := &Cell{r, row, col, nil}

			if _, ok := g.grid[row]; !ok {
				g.grid[row] = make(map[int]*Cell)
			}

			g.grid[row][col] = c

			if c.r != '#' {
				g.loopLength++
			}

			if c.r == '.' {
				g.queue.push(c)
			}
		}

		row++
		line, ok = util.Read(ls)
	}
	return g
}

// ================= CONNECTOR ENUM =================
type Connector int

const (
	UNKNOWN Connector = iota
  YES
	NO	
)	

// ================ CELL ==================
type Cell struct {
	r rune // #, ., |, -, F, 7, L, J
	row int 
	col int
	options *Options // potential values for r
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

// ============= CELL OPTIONS =======================
type Options struct {
	all []rune
}

func (o *Options) exclude(r rune) {
	new := []rune{}

	for i := 0; i < len(o.all); i++ {
		if o.all[i] != r {
			new = append(new, o.all[i])
		} 
	}

	o.all = new
}

// =============== QUEUE ==================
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

