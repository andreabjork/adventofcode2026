package day10

import (
	"fmt"
	"bufio"
	"adventofcode/m/v2/util"
	"container/heap"
)

func Day10(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Instructions: %d\n", findShelter(inputFile, false))
	} else {
		fmt.Printf("Instructions: %d\n", findShelter(inputFile, true))
	}
}

func findShelter(inputFile string, robotsMoveTogether bool) int {
	ls := util.LineScanner(inputFile)

	graphs := parse(ls)
	
	p := 1
	for _, g := range graphs {
		if robotsMoveTogether {
			g.BFS() // initial values for the heuristic
			start := g.get(&DNode{g.robots, nil})
			target := g.get(&DNode{g.shelters, nil})
			path := g.modifiedAstar(start, target)
			fmt.Println("MIN ", len(path)-1)
			p *= len(path)-1
		} else {
			s := 0
			for i, robot := range g.robots {
				path := g.Astar(robot, g.shelters[i])
				dist := len(path)-1 // we're not counting the start
				fmt.Printf("Distance %d: %d\n", i, dist)
				s += dist
			}

			p *= s
		}
	}
	return p
}

// Returns the shortest dimensional-path 
func (graph *Graph) modifiedAstar(start *DNode, target *DNode) []*DNode {
	// We modify A* to work over n nodes at a time (n = number of robots / shelters).
	// f(v1, ..., v_n) = g(v1, ..., v_n)+h(v1, ..., v_n) is the optimistic distance from v1, ..., v_n to target_1, ..., target_n
	// g(v1, ..., v_n) = is the actual distance from start_1, ..., start_n to v_1, ..., v_n
	// h(v1, ..., v_n) = is the heuristic distance from v_1, ..., v_n to target_1, ..., target_n
	//f := make(map[*DNode]int)
	//g := make(map[*DNode]int) // init value INFTY
	INFTY := 100000000
	g := make(map[*DNode]int)
	g[start] = 0
	open := &Heap{{start, graph.Dh(start, target), 0}}

	for open.Len() > 0 {
		it := heap.Pop(open).(HeapNode)
		curr := it.n
		if it.g > g[curr] {
			continue // already found a cheaper route
		}
		if curr == target {
			return reconstructedDPath(curr)
		}	

		for _, v := range graph.DNeighbours(curr) {
			g_v, ok := g[v]
			if !ok {
				g_v = INFTY 
			}
			if g[curr] + 1 < g_v {
				v.prev = curr
				g[v] = g[curr]+1

				heap.Push(open, HeapNode{v, g[v]+graph.Dh(v, target), g[v]})
			}
		}
	}
	return []*DNode{}
}

// Not a true A* because we are actually not using f to pick the next node
func (graph *Graph) Astar(start *Node, target *Node) []*Node {
	// Find a shortest path by defining
	// open = {}    remaining nodes
	// g = distance to Start
	// h = minimum possible distance to Target 
	//
	// Add the node with the lowest f = g + h (lowest h tiebreaker) to the closed set
	// Continue until open is empty

	// f(v) = g(v)+h(v) is the optimistic distance from v to target
	// g(v) = is the actual distance from start to v
	// h(v) = is the heuristic distance from v to target
	f := make(map[*Node]int)
	g := make(map[*Node]int) // init value INFTY
	
	INFTY := 100000000
	open := []*Node{start}
	g[start] = 0
	f[start] = h(start, target)

	for len(open) > 0 {
		curr := open[0] // Naive picking, should use f to make it faster but it's not necessary
		if curr == target {
			return reconstructedPath(curr)
		}	

		open = open[1:]
		for _, v := range graph.neighbours(curr) {
			g_v, ok := g[v]
			if !ok {
				g_v = INFTY 
			}
			if g[curr] + 1 < g_v {
				// This route is better, we go to v through curr
				v.prev = curr
				g[v] = g[curr]+1
				f[v] = g[v] + h(v, target)
				if notIn(open, v) {
					open = append(open, v)
				}
			}
		}
	}
	return []*Node{}
}

// The length of the output path is the number of instructions,
// NOT the number of spaces moved within the grid. 
func reconstructedDPath(v *DNode) []*DNode {
	path := []*DNode{v}
	for v.prev != nil {
		path = append(path, v.prev)
		v = v.prev
	}
	
	return path
}

func reconstructedPath(v *Node) []*Node {
	path := []*Node{v}
	for v.prev != nil {
		path = append(path, v.prev)
		v = v.prev
	}
	return path
}

type Graph struct {
	grid map[int]map[int]*Node
	// A lookup map for DNodes. lookup[x] = DNode, where x = "i_1,j_2,i_2,j_2,...,i_n,j_n" 
	// and DNode contains those n nodes at those coordinates. 
	lookup map[string]*DNode 
	dist map[int]map[int]int // dist[x][y] is the BFS distance from (x,y) to the shelter. This was added to improve the heuristic
	nodes []*Node
	robots []*Node
	shelters []*Node
}

func (g *Graph) BFS() {
	seen := make(map[*Node]bool)
	for i := 0; i < len(g.robots); i++ {
		
		shelter := g.shelters[i]
		if _, ok := g.dist[shelter.i]; !ok {
			g.dist[shelter.i] = make(map[int]int)
		}
		g.dist[shelter.i][shelter.j] = 0

		// Process every shelter 
		toProcess := []*Node{shelter}
		seen[shelter] = true
		for len(toProcess) > 0 {
			u := toProcess[0]
			toProcess = toProcess[1:]

			for _, v := range g.neighbours(u) {
				if _, ok := seen[v]; !ok {
					if _, ok := g.dist[v.i]; !ok {
						g.dist[v.i] = make(map[int]int)
					}
					g.dist[v.i][v.j] = g.dist[u.i][u.j] + 1
					seen[v] = true
					toProcess = append(toProcess, v)
				}
			}
		}
	}
}

// A simple distance that ignores walls is correct but ends up extremely slow
// because we expand so many possibilities. Use instead this BFS distance 
// (proven to be a correct distance but perhaps not the very shortest).
// Take the max over all nodes in *DNode, because we need the heuristic <= actual cost.
func (g *Graph) Dh(from *DNode, to *DNode) int {
	max := 0
	for _, n := range from.nodes {
		if d := g.dist[n.i][n.j]; d > max { 
			max = d
		}
	}

	return max
}

func h(from *Node, to *Node) int {
	return util.Abs(from.i-to.i) + util.Abs(from.j-to.j)
}

// return every neighbour that is not '#' 
func (g *Graph) DNeighbours(dU *DNode) []*DNode {
	// If an instruction UP, DOWN, LEFT, RIGHT results 
	// in a different *DNode than the one we have, add it
	// as a neighbour
	moved := []bool{false, false, false, false} // up, down, left, right

	// UP
	neighbours := []*DNode{
		{[]*Node{}, dU},
		{[]*Node{}, dU},
		{[]*Node{}, dU},
		{[]*Node{}, dU},
	}
	for _, u := range dU.nodes {
		if u.i-1 >= 0 && g.grid[u.i-1][u.j].r != '#' {
			moved[0] = true
			neighbours[0].nodes = append(neighbours[0].nodes, g.grid[u.i-1][u.j])
		} else {
			// if we stay fixed then
			neighbours[0].nodes = append(neighbours[0].nodes, u)
		}
	}

	// DOWN
	for _, u := range dU.nodes {
		if u.i+1 < len(g.grid) && g.grid[u.i+1][u.j].r != '#' {
			moved[1] = true
			neighbours[1].nodes = append(neighbours[1].nodes, g.grid[u.i+1][u.j])
		} else {
			// if we stay fixed then
			neighbours[1].nodes = append(neighbours[1].nodes, u)
		}
	}

	// LEFT
	for _, u := range dU.nodes {
		if u.j-1 >= 0 && g.grid[u.i][u.j-1].r != '#' {
			moved[2] = true
			neighbours[2].nodes = append(neighbours[2].nodes, g.grid[u.i][u.j-1])
		} else {
			// if we stay fixed then
			neighbours[2].nodes = append(neighbours[2].nodes, u)
		}
	}

	// RIGHT
	for _, u := range dU.nodes {
		if u.j+1 < len(g.grid[0]) && g.grid[u.i][u.j+1].r != '#' {
			moved[3] = true
			neighbours[3].nodes = append(neighbours[3].nodes, g.grid[u.i][u.j+1])
		} else {
			// if we stay fixed then
			neighbours[3].nodes = append(neighbours[3].nodes, u)
		}
	}

	n := []*DNode{}
	for i := 0; i < len(moved); i++{
		if moved[i] {
			n = append(n, g.get(neighbours[i]))
		}
	}

	return n
}

// adds to lookup if it doesn't exist
// and returns the DNode
func (g *Graph) get(dU *DNode) *DNode {
	id := ""
	for _, u := range dU.nodes {
		id += string(u.i)+","+string(u.j)+","
	}

	if _, exists := g.lookup[id]; !exists {
		g.lookup[id] = dU
	}

	return g.lookup[id]
}

// return every neighbour that is not '#' 
func (g *Graph) neighbours(u *Node) []*Node {
	n := []*Node{}
	// Above
	if u.i-1 >= 0 && g.grid[u.i-1][u.j].r != '#' {
		n = append(n, g.grid[u.i-1][u.j])
	} 

	// Below
	if u.i+1 < len(g.grid) && g.grid[u.i+1][u.j].r != '#' {
		n = append(n, g.grid[u.i+1][u.j])
	}

	// Left
	if u.j-1 >= 0 && g.grid[u.i][u.j-1].r != '#' {
		n = append(n, g.grid[u.i][u.j-1])
	}
	
	// Right
	if u.j+1 < len(g.grid[0]) && g.grid[u.i][u.j+1].r != '#' {
		n = append(n, g.grid[u.i][u.j+1])
	}

	return n
}

func notIn(nodes []*Node, v *Node) bool {
	for _, n := range nodes {
		if v == n {
			return false
		}
	} 

	return true
}
type Node struct {
	r rune
	i int
	j int
	prev *Node
}

// Dimensional node representing the state after an instruction that moves all robots
type DNode struct { 
	nodes [] *Node
	prev *DNode
}

func parse(ls *bufio.Scanner) []*Graph {
	graphs := []*Graph{}
	
	g := &Graph{make(map[int]map[int]*Node), make(map[string]*DNode), make(map[int]map[int]int), []*Node{}, []*Node{}, []*Node{}}

	line, ok := util.Read(ls)
	i := 0
	for ok {
		for j, c := range line {
			if _, ok := g.grid[i]; !ok {
				g.grid[i] = make(map[int]*Node)
			}
			n := &Node{c, i, j, nil}
			g.grid[i][j] = n
			g.nodes = append(g.nodes, n)
			if c == '@' {
				g.robots = append(g.robots, n)
			} else if c == 'S' {
				g.shelters = append(g.shelters, n)
			}
		}

		i++
		line, ok = util.Read(ls)
		if line == "" {
			graphs = append(graphs, g)			
			g = &Graph{make(map[int]map[int]*Node), make(map[string]*DNode), make(map[int]map[int]int), []*Node{},[]*Node{},[]*Node{}}
			i = 0
			line, ok = util.Read(ls)
		}
	}

	return graphs
}
// ============== HEAP helper stuff, implements the heap interface

type HeapNode struct {
        n    *DNode
        f, g int
}

type Heap []HeapNode

func (p Heap) Len() int { return len(p) }

func (p Heap) Less(a, b int) bool {
  // lowest f first; on ties prefer larger g (= smaller h)
  return p[a].f < p[b].f || (p[a].f == p[b].f && p[a].g > p[b].g)
}

func (p Heap) Swap(a, b int) { 
	p[a], p[b] = p[b], p[a] 
}

func (p *Heap) Push(x interface{}) { 
	*p = append(*p, x.(HeapNode)) 
}

func (p *Heap) Pop() interface{} {
        o := *p
        x := o[len(o)-1]
        *p = o[:len(o)-1]
        return x
}