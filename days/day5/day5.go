package day5

import (
	"fmt"
	"strconv"
	"strings"
)

func Day5(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Microwave sum 3 presses: %d\n", calculate(inputFile, false))
	} else {
		fmt.Printf("Microwave sum all: %d\n", calculate(inputFile, true))
	}
}

func calculate(inputFile string, unlimited bool) int {
	microwave := parse(inputFile)
	
	seen := make(map[int]int)
	if !unlimited {
		for _, op := range microwave {
			for _, opp := range microwave {
				for _, oppp := range microwave {
					x := oppp(opp(op(0)))
					seen[x]++
				}
			}
		}
	} else {
		queue := &Queue{[]int{0}}
		seen[0] = 1
		for ele, ok := queue.pop(); ok; ele, ok = queue.pop() {
			for _, op := range microwave {
				x := op(ele)
				if x > 9999 {
					continue
				}
				seen[x]++
				if seen[x] == 1 {
					queue.push(x)
				}
			}
		}
	}
	

	sum := 0
	for k, _ := range seen {
		sum += k
	}

	return sum 
 }

 // Is this the best parser you've ever seen?
 func parse(inputFile string) map[string]func(a int) int {
	if strings.Contains(inputFile, "0.txt") {
		return map[string]func(a int) int {
			"[oct]": func(a int) int { x, _ := strconv.Atoi(strconv.FormatInt(int64(a), 8)); return x},
			"[1->9]": func(a int) int { s := strconv.Itoa(a); s = strings.ReplaceAll(s, "1", "9"); x, _ := strconv.Atoi(s); return x },
			"[bksp]": func(a int) int { x := strconv.Itoa(a); y, _ := strconv.Atoi(x[:len(x)-1]); return y},
			"[/2]": func(a int) int { return a/2 },
			"[9]": func(a int) int { x, _ := strconv.Atoi(strconv.Itoa(a) + "9"); return x },
			"[*9]": func(a int) int { return a*9 }}
	} else {
		return map[string]func(a int) int {
		"[oct]": func(a int) int { x, _ := strconv.Atoi(strconv.FormatInt(int64(a), 8)); return x},
		"[0->7]": func(a int) int { s := strconv.Itoa(a); s = strings.ReplaceAll(s, "0", "7"); x, _ := strconv.Atoi(s); return x },
		"[1->9]": func(a int) int { s := strconv.Itoa(a); s = strings.ReplaceAll(s, "1", "9"); x, _ := strconv.Atoi(s); return x },
		"[bksp]": func(a int) int { x := strconv.Itoa(a); y, _ := strconv.Atoi(x[:len(x)-1]); return y},
		"[*9]": func(a int) int { return a*9 },
		"[/2]": func(a int) int { return a/2 },
		"[4]": func(a int) int { x, _ := strconv.Atoi(strconv.Itoa(a) + "4"); return x },
		"[9]": func(a int) int { x, _ := strconv.Atoi(strconv.Itoa(a) + "9"); return x },
		"[*8]": func(a int) int { return a*8 }}
	}
 }

type Queue struct {
	list []int
}

func (q *Queue) push(a int) {
	q.list = append(q.list, a)
}

func (q *Queue) pop() (int, bool) {
	if len(q.list) == 0 {
		return -1, false
	}
	x := q.list[0]
	if len(q.list) == 1 {
		q.list = []int{}
	} else {
		q.list = q.list[1:]
	}
	return x, true
}