package day1

import (
	"adventofcode/m/v2/util"
	"fmt"
	"strconv"
	"sort"
)

func Day1(inputFile string, part int) {
	if part == 0 {
		fmt.Printf("ID multiple: %d\n", mostCommon(inputFile))
	} else {
		fmt.Printf("Password: %d\n", leastCommon(inputFile))
	}
}

type KV struct {
  Key   int
  Value int
}

func mostCommon(inputFile string) int {
	ss := getSupplies(inputFile)
	return ss[0].Key*ss[1].Key*ss[2].Key
}

func leastCommon(inputFile string) int {
	ss := getSupplies(inputFile)
	n := len(ss)
	return ss[n-1].Key*ss[n-2].Key*ss[n-3].Key
}

func getSupplies(inputFile string) []KV {
	ls := util.LineScanner(inputFile)
	line, ok := util.Read(ls)

	count := make(map[int]int)
	for ok {
		x, _ := strconv.Atoi(line)
		if _, ok := count[x]; ok {
			count[x]++
		} else {
			count[x] = 1
		}

		line, ok = util.Read(ls)
	}
	
  var supplies []KV
  for k, v := range count {
    supplies = append(supplies, KV{k, v})
  }

  sort.Slice(supplies, func(i, j int) bool {
    return supplies[i].Value > supplies[j].Value
  })

	return supplies
}


