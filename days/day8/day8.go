package day8

import (
	"adventofcode/m/v2/util"
	"fmt"
	"strconv"
	"strings"
)

func Day8(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Password: %s\n", password(inputFile, 0))
	} else {
		fmt.Printf("Password at offset: %s\n", password(inputFile, 100000000000000))
	}
}

func password(inputFile string, OFFSET int) string {
	ls := util.LineScanner(inputFile)
	seedInput, _ := util.Read(ls)
	startInput, _ := util.Read(ls)
	lengthInput, _ := util.Read(ls)
	seed := strings.Split(seedInput, ": ")[1]
	start, _ := strconv.Atoi(strings.Split(startInput, ": ")[1])
	length, _ := strconv.Atoi(strings.Split(lengthInput, ": ")[1])
	
	p := createPassword(seed, start-1+OFFSET, length)
	return p.compute()
}

type Password struct {
	seed string
	start int
	length int
	SUMS []int
}

func createPassword(seed string, start int, length int) *Password {
	p := &Password{seed, start, length, []int{0}}

	// Construct sums to be > p.start+length
	k := 1
	for true {
		p.SUMS = append(p.SUMS, p.SUMS[k-1]+k)
		
		if p.SUMS[k] > p.start+p.length {
			break
		}
		
		k++
	}
	return p
}

func (p *Password) compute() string {
	pw := ""
	for n := p.start; n < p.start+p.length; n++{
		pw = pw + p.M(n)
	}

	return pw
}

// Returns the rune at index i
func (p *Password) M(n int) string {
	// 0 <= n < len(p.seed) returns directly from the seed
	if n < len(p.seed) {
		return string(p.seed[n])
	}

	/**
	for any k, n 
	where n = len(seed) + sum_up_to(k) - 1 - c
	and 0 <= c < 6
	then
		M(n) = M(k-1+c)
	**/
	for k, sum := range p.SUMS { // Find k
		if n <= len(p.seed) + sum - 1 && n > len(p.seed) + p.SUMS[k-1] - 1 {
			for c := 0; c < k; c++ { // Find c
				if n == len(p.seed) + sum - 1 - c {
					return p.M(k-1+c)
				}
			}	
		}
	}

	return "ERR"
}

/**
seed = abcde
M(0) = a, M(1) = b, ...

k = 1                  5+1 = 6 (-1) = 5
M(5) = M(0) (k-1)

k = 2                  5+1+2 = 8 (-1) = y 
M(7) = M(1) (k-1)
M(6) = M(2) 

k = 3  								 5+1+2+3 = 11 (-1) = 10
M(10) = M(2)
M(9) = M(3)
M(8) = M(4)

k = 4									 5+1+2+3+4 = 15 (-1) = 14
M(14) = M(3)
M(13) = M(4)
M(12) = M(5)
M(11) = M(6)

k = 5  								 5+1+2+3+4+5 = 20 (-1) = 19
M(19) = M(4)
M(18) = M(5)
M(17) = M(6)
M(16) = M(7)
M(15) = M(8)

k = 6                  5+1+2+3+4+5+6 = 26 (-1) = 25
M(25) = M(5)
M(24) = M(6)
M(23) = M(7)
M(22) = M(8)
M(21) = M(9)
M(20) = M(10)

for any k, n 
where n = len(seed) + sum_up_to(k) -1 - c
and 0 < c < 6
then
	M(n) = M(k-1+c)
*/