package day7

import (
	"adventofcode/m/v2/util"
	"fmt"
	"regexp"
	"strconv"
)

func Day7(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("SHOVEL: %s\n", findItem(inputFile, "SHOVEL"))
	} else {
		fmt.Printf("X: %d\n", findItem(inputFile, "X"))
	}
}

func findItem(inputFile string, item string) string {
	ls := util.LineScanner(inputFile)
	line, ok := util.Read(ls)
	
	// Parse instructions
	ins := &Instruction{make(map[string]func() (int, int, bool)),make(map[string][]func() (int, int, bool)),&Queue{[]string{}}}
	for ok {
		ins.parse(line)
		line, ok = util.Read(ls)
	}
	
	fmt.Println("LENGTH OF QUEUE", len(ins.queue.keys))
	known := make(map[string]*Point)
	length := len(ins.queue.keys)
	stalled := 0
	for A, ok := ins.queue.pop(); ok; A, ok = ins.queue.pop() {
		if _, yes := known[A]; !yes {
			if x, y, okk := ins.get(A); okk {
				known[A] = &Point{x, y}
			} else {
				ins.queue.push(A)
			}
		} 
		if len(ins.queue.keys) == length {
			stalled++
		} else {
			length = len(ins.queue.keys)
			stalled = 0
		}
		
		if stalled > 500 {
			break
		}
	}

	return fmt.Sprintf("%d,%d\n", known[item].x, known[item].y)
 }


// ================= PARSING & HELPER FUNCTIONS ====================
func (ins *Instruction) parse(line string) {
	location := `^([A-Z]+) is at (\d+),(\d+)$`
	relativeLocation := `^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`
	between := `^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`

	regs := map[int]*regexp.Regexp{
		0: regexp.MustCompile(location),
		1: regexp.MustCompile(relativeLocation),
		2: regexp.MustCompile(between),
	}

	for key, re := range regs {
		matches := re.FindStringSubmatch(line)
		if matches == nil || len(matches) == 0 {
			continue
		}

		if key == 0 { // exact location
			letter := matches[1]
			x, _ := strconv.Atoi(matches[2])
			y, _ := strconv.Atoi(matches[3])
			ins.direct[letter] = ins.at(x, y)
			
			ins.queue.push(letter)
		} else if key == 1 { // A is x,y from B
			A := matches[1]
			x, _ := strconv.Atoi(matches[2])
			y, _ := strconv.Atoi(matches[3])
			B := matches[4]
			ins.direct[A] = ins.from(x, y, B)
			// inferred: B is -x,-y from A
			ins.inferred[B] = append(ins.inferred[B], ins.from(-x,-y, A))
			ins.queue.push(A)
			ins.queue.push(B)
		} else if key == 2 { // A is between B and C
			A := matches[1]
			B := matches[2]
			C := matches[3]
			
			// B -> A -> C
			ins.direct[A] = ins.between(B, C)
			ins.queue.push(A)
			ins.queue.push(B)
			ins.queue.push(C)

			ins.inferred[B] = append(ins.inferred[B], ins.through(C, A))
			ins.inferred[C] = append(ins.inferred[C], ins.through(B, A))
		}
	}
	return
} 

type Instruction struct {
	direct map[string]func() (int, int, bool)// loc[X] = an expression for the location of X
	inferred map[string][]func() (int, int, bool)// loc[X] = an expression for the location of X
	queue *Queue
}


func (ins *Instruction) get(X string) (int, int, bool) {
	if op, ok := ins.direct[X]; ok {
		return op()
	} 

	for len(ins.inferred[X]) > 0 {
		x, y, ok := ins.inferred[X][0]()
		
		if len(ins.inferred[X]) == 1 {
			ins.inferred[X] = []func() (int, int, bool){}
		} else {
			ins.inferred[X] = ins.inferred[X][1:]
		}
		if ok {
			return x, y, ok
		}	
	}

	return 0, 0, false
}

func (ins *Instruction) at(x int, y int) func() (int, int, bool) {
	return func() (int, int, bool) { 
		//fmt.Println("At ", x, y)
		return	x, y, true 
	}
}

func (ins *Instruction) from(x int, y int, from string) func() (int, int, bool) {
	return func() (int, int, bool) {
		//fmt.Println("From ", from)
		X, Y, ok := ins.get(from)
		return X+x, Y+y, ok
	}
}

func (ins *Instruction) between(from string, to string) func() (int, int, bool) {
	return func() (int, int, bool) {
		A, B, ok := ins.get(from)
		C, D, okk := ins.get(to)
		return (A+C)/2, (B+D)/2, ok && okk
	}
}

func (ins *Instruction) through(from string, to string) func() (int, int, bool) {
	return func() (int, int, bool) {
		A, B, ok := ins.get(from)
		C, D, okk := ins.get(to)
		// we go through from->to and then equal distance from->to->next
		return C+(C-A), D+(D-B), ok && okk
	}
}

// FOR PART 2 
type Point struct {
	x int 
	y int	
}

type Queue struct {
	keys []string // list of Keys in the queue
}

func (q *Queue) push(a string) {
	q.keys = append(q.keys, a)
}

func (q *Queue) pop() (string, bool) {
	if len(q.keys) == 0 {
		return "-", false
	}
	x := q.keys[0]
	if len(q.keys) == 1 {
		q.keys = []string{}
	} else {
		q.keys = q.keys[1:]
	}
	return x, true
}