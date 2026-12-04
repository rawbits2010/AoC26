package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"

	"github.com/rawbits2010/AoC26/internal/inputhandler"
)

func main() {

	lines := inputhandler.ReadInput()
	slices.Sort(lines)

	valuesP1 := getMostCommonIDs(lines, false)
	resultPart1 := valuesP1[0] * valuesP1[1] * valuesP1[2]

	valuesP2 := getMostCommonIDs(lines, true)
	resultPart2 := valuesP2[0] * valuesP2[1] * valuesP2[2]

	fmt.Printf("Result - Part 1: %d, Part 2: %d\n", resultPart1, resultPart2)
}

type IDCount struct {
	id    string
	count int
}

func getMostCommonIDs(lines []string, smallest bool) []int {

	selVals := make([]IDCount, 3)
	lastVal := lines[0]
	currIdx := 0
	currCount := 0
	for _, val := range lines {
		if lastVal != val {

			// is selVals inited
			if currIdx < len(selVals) {
				selVals[currIdx] = IDCount{lastVal, currCount}
				currIdx++
			} else {
				switchElement(selVals, lastVal, currCount, smallest)
			}

			lastVal = val
			currCount = 1
			fmt.Println(selVals)
			continue
		}

		currCount++
	}

	switchElement(selVals, lines[len(lines)-1], currCount, smallest)

	tmp := make([]int, len(selVals))
	for valId, val := range selVals {

		conv, err := strconv.Atoi(val.id)
		if err != nil {
			panic(0)
		}

		tmp[valId] = conv
	}

	return tmp
}

func switchElement(selVals []IDCount, lastVal string, currCount int, smallest bool) {

	sort.Slice(selVals, func(i, j int) bool {
		return selVals[i].count > selVals[j].count
	})

	if smallest {
		if selVals[0].count > currCount {
			selVals[0] = IDCount{lastVal, currCount}
		}
	} else {
		if selVals[len(selVals)-1].count < currCount {
			selVals[len(selVals)-1] = IDCount{lastVal, currCount}
		}
	}
}
