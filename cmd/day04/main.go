package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/rawbits2010/AoC26/internal/inputhandler"
)

func main() {

	lines := inputhandler.ReadInput()

	resultP1 := getPrinterInstructionCount(lines)

	resultP2 := findSmallestPrinterInput(strings.Join(lines, ""))

	fmt.Printf("Result - Part 1: %d, Part 2: %d\n", resultP1, resultP2)
}

func getPrinterInstructionCount(barcodes []string) int {
	sumCount := 0
	for _, barcode := range barcodes {
		count := findSmallestPrinterInput(barcode)
		sumCount += count
	}
	return sumCount
}

func findSmallestPrinterInput(barcode string) int {

	var pattern string
patternProgress:
	for patternSize := 1; patternSize <= len(barcode); patternSize++ {

		parts := SplitString(barcode, patternSize)
		if len(parts) == 1 {
			pattern = barcode
			break
		}

		pattern = parts[0]
		for i := 1; i < len(parts); i++ {
			var ok bool
			if pattern, ok = ifItFitsItSits(pattern, parts[i]); !ok {
				continue patternProgress
			}
		}

		break
	}

	verifyPattern(pattern, barcode)

	return len(pattern)
}

func verifyPattern(pattern string, barcode string) bool {

	repeatCount := int(math.Ceil(float64(len(barcode)) / float64(len(pattern))))
	newBarcode := slices.Repeat([]byte(pattern), repeatCount)[:len(barcode)]

	for chIdx, ch := range newBarcode {
		if barcode[chIdx] != '?' && barcode[chIdx] != ch {
			fmt.Printf("Wrong pattern! barcode: %s, pattern: %s, result: %s\n", barcode, pattern, string(newBarcode))
			return false
		}
	}

	return true
}

func SplitString(s string, size int) []string {
	if size <= 0 {
		return nil
	}

	result := make([]string, 0, (len(s)+size-1)/size)

	for i := 0; i < len(s); i += size {
		end := min(i+size, len(s))
		result = append(result, s[i:end])
	}

	return result
}

const JOKER byte = '?'

func ifItFitsItSits(ref, test string) (string, bool) {

	newString := make([]byte, len(ref))
	i := 0
	for ; i < len(ref) && i < len(test); i++ {
		currRefChar := ref[i]
		currTestChar := test[i]

		if currRefChar == JOKER {
			newString[i] = currTestChar
			continue
		}

		if currTestChar == JOKER {
			newString[i] = currRefChar
			continue
		}

		if currRefChar == currTestChar {
			newString[i] = currTestChar
			continue
		}

		return "", false
	}

	newString = append(newString[:i], ref[i:]...)

	return string(newString), true
}
