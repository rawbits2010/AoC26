package main

import (
	"fmt"

	"github.com/rawbits2010/AoC26/internal/inputhandler"
)

func main() {

	lines := inputhandler.ReadInput()

	resultP1 := doDaRobot(lines[0])
	resultP2 := doDaRobotFar(lines[0])

	fmt.Printf("Result - Part 1: %d, Part 2: %d\n", resultP1, resultP2)
}

var checkpoints = [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}

func getPosition(checkpoint byte) int {
	for i, v := range checkpoints {
		if v == checkpoint {
			return i + 1
		}
	}
	panic(0)
}

func getDistance(startPos int, end byte) (int, int) {
	endPos := getPosition(end)
	if startPos > endPos {
		return 6 - (startPos - endPos), endPos
	}
	return endPos - startPos, endPos
}

func doDaRobot(path string) int {

	sumDistance := 0

	var start byte = 'r'
	startPos := 1
	for i := 0; i < len(path); i++ {
		end := path[i]

		if start == end {

			sumDistance += 6

			start = end
			startPos = 0
			continue
		}

		if startPos == 0 {
			startPos = getPosition(start)
		}

		dist, endPos := getDistance(startPos, end)
		sumDistance += dist

		start = end
		startPos = endPos
	}

	return sumDistance
}

func doDaRobotFar(path string) int {

	sumDistance := 0

	counts := make([]int, len(checkpoints))

	for _, checkpoint := range path {
		pos := getPosition(byte(checkpoint))
		counts[pos-1]++
	}

	for _, count := range counts {
		if count == 0 {
			continue
		}
		sumDistance += (count - 1) * 6
	}

	startIdx := 0 // 'r' is robot start pos
	currIdx := startIdx
	lastPos := getPosition(checkpoints[currIdx])
	for {
		foundIdx, ok := getNext(currIdx, startIdx, counts)
		if !ok {
			break
		}

		var dist int
		if startIdx == foundIdx {
			dist = 6
		} else {
			dist, _ = getDistance(lastPos, checkpoints[foundIdx])
		}
		sumDistance += dist

		lastPos = getPosition(checkpoints[foundIdx])
		currIdx = ((6 + foundIdx) - 1) % 6
		if currIdx == startIdx {
			break
		}
	}

	return sumDistance
}

func getNext(currIdx int, startIdx int, counts []int) (int, bool) {

	for i := 6; i > 0; i-- {

		idx := (6 + i + currIdx) % 6
		if currIdx != startIdx && idx == startIdx {
			break
		}

		if counts[idx] == 0 {
			continue
		}

		return idx, true
	}

	return 0, false
}
