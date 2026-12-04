package main

import (
	"fmt"
	"os"

	"github.com/rawbits2010/AoC26/internal/inputhandler"
)

func main() {
	lines := inputhandler.ReadInput()

	resultP1 := countSquares(lines)

	partitioner := NewPartitioner(lines)
	resultP2 := countSquaresAllowRotation(lines, &partitioner)

	fmt.Printf("Result - Part 1: %d, Part 2: %d\n", resultP1, resultP2)
}

const (
	TREE   byte = '#'
	GROUND byte = '.'
)

func countSquares(field []string) int {

	var count int

	for yPos := 0; yPos < len(field)-1; yPos++ {
		row := field[yPos]

		for xPos := 0; xPos < len(row)-1; xPos++ {
			spot := row[xPos]

			// did we found a tree?
			if spot != TREE {
				continue
			}

			// check other corners of a square
			for currX := xPos + 1; currX < len(row); currX++ {

				// 2nd corner found
				if field[yPos][currX] != TREE {
					continue
				}

				diff := currX - xPos

				// out of field check - bottom
				if yPos+diff >= len(row) {
					continue
				}

				// 3rd corner tree check
				if field[yPos+diff][xPos] != TREE {
					continue
				}

				// last corner tree check
				if field[yPos+diff][currX] != TREE {
					continue
				}

				count++

				//fmt.Printf("square %d - c1: %d, %d; c2: %d, %d; c3: %d, %d; c4: %d, %d\n", count, xPos, yPos, currX, yPos, yPos+diff, xPos, currX, yPos+diff)
			}
		}
	}

	return count
}

func countSquaresAllowRotation(field []string, partitioner *Partitioner) int {

	file, _ := os.Create("out.txt")
	defer file.Close()

	var count int

	for yPos := 0; yPos < len(field)-1; yPos++ {
		row := field[yPos]

		for xPos := 0; xPos < len(row)-1; xPos++ {
			spot := row[xPos]

			// did we found a tree?
			if spot != TREE {
				continue
			}

			// check other corners of a square
			for currY := yPos; currY < len(field); currY++ {
				for currX := xPos + 1; currX < len(row); currX++ {

					// finding the next tree as a 2nd corner
					if field[currY][currX] != TREE {
						continue
					}

					distance := calcDistanceSquared(float64(xPos), float64(yPos), float64(currX), float64(currY))
					centerX, centerY := getCenter(float64(xPos), float64(yPos), float64(currX), float64(currY))
					centDistance := calcDistanceSquared(float64(xPos), float64(yPos), centerX, centerY)

					// center is out of the field, mirrored sides would fall outside
					if centerX < 0 || centerY > float64(len(field)) {
						continue
					}

					// mirror starting point
					var mirrorFirstX float64
					if float64(xPos) < centerX {
						mirrorFirstX = centerX + (centerX - float64(xPos))
					} else {
						mirrorFirstX = centerX - (float64(xPos) - centerX)
					}
					mirrorFirstY := centerY + (centerY - float64(yPos))

					if mirrorFirstX < 0 {
						continue // outside of field
					}

					mirrorFirstArea, firstIsOutside := partitioner.getAreaForPosition(mirrorFirstX, mirrorFirstY)
					if firstIsOutside {
						continue
					}
					firstArea, _ := partitioner.getAreaForPosition(float64(xPos), float64(yPos))

					var corner3X, corner3Y int
					if firstArea.isSame(&mirrorFirstArea) {

						if int(mirrorFirstY) >= len(field) {
							continue // out of field
						}

						if field[int(mirrorFirstY)][int(mirrorFirstX)] != TREE {
							continue
						}

						corner3X = int(mirrorFirstX)
						corner3Y = int(mirrorFirstY)

					} else {
						var found bool
						corner3X, corner3Y, found = findMatchInArea(float64(currX), float64(currY), distance, centerX, centerY, centDistance, &mirrorFirstArea, field)
						if !found {
							continue
						}
					}

					// mirror found point
					mirrorSecondX := centerX - (float64(currX) - centerX)
					var mirrorSecondY float64
					if float64(currY) < centerY {
						mirrorSecondY = centerY + (centerY - float64(currY))
					} else {
						mirrorSecondY = centerY - (float64(currY) - centerY)
					}

					if mirrorSecondX < 0 {
						continue // outside of field
					}

					mirrorSecondArea, secondIsOutside := partitioner.getAreaForPosition(mirrorSecondX, mirrorSecondY)
					if secondIsOutside {
						continue
					}
					secondArea, _ := partitioner.getAreaForPosition(float64(currX), float64(currY))

					var corner4X, corner4Y int
					if secondArea.isSame(&mirrorSecondArea) {

						if int(mirrorSecondY) >= len(field) {
							continue // out of field
						}

						if field[int(mirrorSecondY)][int(mirrorSecondX)] != TREE {
							continue
						}

						corner4X = int(mirrorSecondX)
						corner4Y = int(mirrorSecondY)

					} else {
						var found bool
						corner4X, corner4Y, found = findMatchInArea(float64(xPos), float64(yPos), distance, centerX, centerY, centDistance, &mirrorSecondArea, field)
						if !found {
							continue
						}
					}

					count++
					fmt.Fprintf(file, "square %d - c1: %d, %d; c2: %d, %d; c3: %d, %d; c4: %d, %d\n", count, xPos, yPos, currX, currY, corner3X, corner3Y, corner4X, corner4Y)
				}
			}
		}
	}

	return count
}

func findMatchInArea(refPointX, refPointY, refDistance, centPointX, centPointY, centDistance float64, area *Area, field []string) (int, int, bool) {

	for aY := area.y1; aY < area.y2 && aY < len(field); aY++ {
		for aX := area.x1; aX < area.x2 && aX < len(field[0]); aX++ {

			// find a tree
			if field[aY][aX] != TREE {
				continue
			}

			// check distance
			calcDist := calcDistanceSquared(refPointX, refPointY, float64(aX), float64(aY))
			if calcDist != refDistance {
				continue
			}

			calcDist = calcDistanceSquared(centPointX, centPointY, float64(aX), float64(aY))
			if calcDist != centDistance {
				continue
			}

			return aX, aY, true
		}
	}

	return 0, 0, false
}

type Partitioner struct {
	xSize, ySize int // area sizes
	maxX, maxY   int // filed limits
}

func NewPartitioner(field []string) Partitioner {

	// probs debug input
	if len(field) < 10 {
		return Partitioner{len(field[0]), len(field), 1, 1}
	}

	// tailored to my specific input
	return Partitioner{30, 30, len(field[0]), len(field)}
}

func (p Partitioner) getAreaForPosition(x, y float64) (Area, bool) {

	areaXIdx := int(x / float64(p.xSize))
	startX := areaXIdx * p.xSize
	endX := startX + p.xSize

	areaYIdx := int(y / float64(p.ySize))
	startY := areaYIdx * p.ySize
	endY := startY + p.ySize

	isOutside := startX > p.maxX || endX < 0 ||
		startY > p.maxY || endY < 0

	return Area{startX, startY, endX, endY}, isOutside
}

type Area struct {
	x1, y1, x2, y2 int
}

func (a Area) isSame(other *Area) bool {
	return a.x1 == other.x1 && a.x2 == other.x2 &&
		a.y1 == other.y1 && a.y2 == other.y2
}

func calcDistanceSquared(firstX, firstY, secondX, secondY float64) float64 {
	return (secondX-firstX)*(secondX-firstX) +
		(secondY-firstY)*(secondY-firstY)
}

func getCenter(x1, y1, x2, y2 float64) (float64, float64) {
	dx := x2 - x1
	dy := y2 - y1

	mx := (x1 + x2) / 2
	my := (y1 + y2) / 2

	return mx - dy/2, my + dx/2
}
