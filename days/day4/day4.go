package day4

import (
	"fmt"
	"adventofcode/m/v2/util"
)

func Day4(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("Instructions: %d\n", instructions(inputFile, false))
	} else {
		fmt.Printf("Instructions: %d\n", instructions(inputFile, true))
	}
}

func instructions(inputFile string, cutWhitespace bool) int {
	ls := util.LineScanner(inputFile)
	
	instructions := 0
	barcode, ok := util.Read(ls)
	if cutWhitespace {
		for ok {
			nextBarcode, _ := util.Read(ls)
			barcode = barcode+nextBarcode
		}
		instructions = Print(barcode)
	} else {
		for ok {
			instructions += Print(barcode)
			barcode, ok = util.Read(ls)
		}
	}

	
	
	return instructions
 }

// Returns the minimum number of instructions required to print
func Print(barcode string) int {
	instr := &Instruction{string(barcode[0]), []rune{'r','o','y','g','b','v'}}

	i := 0
	for true {
		instr.code = barcode[i:i+instr.len()]
		// start with smallest possible instr and modify until we succeed
		if instr.canGenerate(barcode) {
			break
		}

		// add 1 to instr length and start from scratch
		instr.code = barcode[i:i+instr.len()+1]
		i = 0
	}

	fmt.Printf("INSTRUCTION: %s\n", instr.code)
	return instr.len()
}

type Instruction struct {
	code string
	colors []rune
}

func (instr *Instruction) canGenerate(barcode string) bool {
	// if instr contains any ?, they can be modified by this method
	endReached := false
	i := 0
	next := ""
	for true {
		fmt.Printf("TRY: %s\n", instr.code)

		if i+2*instr.len() >= len(barcode) {
			endReached = true
			next = barcode[i + instr.len():] 
		} else {
			next = barcode[i+instr.len():i+2*instr.len()]
		}

		fmt.Printf("\tNEXT: %s\n", next)
		if match, instr := instr.matches(next); match {
			i = i+instr.len()
			if endReached {
				break
			}
			fmt.Printf("So far so good, continue with i = %d\n", i)
			continue
		} else {
			return false
		}		
	}

	return true
}

// This function may alter instr if necessary
func (instr *Instruction) matches(s string) (bool, *Instruction) {
	for i, c := range instr.code {
		if i >= len(s) {
			// we reached the end
			return true, instr
		} else if c == rune(s[i]) {
			continue
		} else if c == '?' {
			instr.set(i, rune(s[i]))
		} else if s[i] == '?' {
			continue
		} else {
			return false, instr
		}
	}
	return true, instr
}

func (instr *Instruction) len() int {
	return len(instr.code)
}

func (instr *Instruction) set(i int, r rune) {
	instr.code = instr.code[0:i] + string(r) + instr.code[i+1:]
}