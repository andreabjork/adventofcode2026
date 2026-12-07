package day4

import (
	"adventofcode/m/v2/util"
	"fmt"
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
	nextBarcode := ""
	if cutWhitespace {
		for ok {
			nextBarcode, ok = util.Read(ls)
			barcode = barcode+nextBarcode
		}
		instructions = compute(barcode)
	} else {
		for ok {
			res := compute(barcode)
			instructions += res
			barcode, ok = util.Read(ls)
		}
	}
	
	return instructions
 }

 // checking whether a repeating pattern of length k generates the barcode 
 // doesn't require knowing or sliding the window itself
 // it only requires checking whether characters k steps apart agree
func compute(barcode string) int {

	// Take string A B C _ _ _ F and shift it k spaces
	//               A B C _ _ _ F	
	//
	// computing whether a clash occurs for shift k, 2*k, 3*k, ...
	
	// clash[k] = true if a shift of k, 2*k, 3*k,... produces a clash
	clash := make(map[int]bool)
	MIN := len(barcode)	
	// TODO FFT (NTT) to compute this shift faster
	// shift k
	for k := 1; k < len(barcode); k++ {
		clash[k] = false
		// multiples of k
		for n := 1; n*k < len(barcode); n++ {
			// iterate over the barcode
			for i := 0; i+n*k < len(barcode); i++ {
				if barcode[i] != barcode[i+n*k]	&& barcode[i] != '?' && barcode[i+n*k] != '?' {
					clash[k] = true
					break
				}
			} 
		}

		if clash[k] == false {
		 	MIN = k
			break
		}
	}

	return MIN
} 