package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
)

var testToggle = flag.Bool("test", false, "Enables using test file for input, defaults to false")

func main() {
	flag.Parse()

	inputFile := "input.txt"
	if *testToggle {
		inputFile = "test.txt"
	}

	barcodes, err := parseInput(inputFile)
	if err != nil {
		panic(err)
	}

	totalInstructions := 0

	// Part 1
	for i := range barcodes {
		if strings.Contains(barcodes[i], "?") {
			totalInstructions += len(getShortestBarcodeWithWildcard(barcodes[i]))
		} else {
			totalInstructions += len(getShortestBarcode(barcodes[i]))
		}
	}

	fmt.Println("Part 1 total instuctions:", totalInstructions)

	// Part 2
	// Everything was redone for part 2 as the brute force recursion would have taken way too long
	// New approach is:
	//   Since we're looking for a pattern that can match the rest of the barcode,
	//   start at a length of 1, we want to see if the first N characters of the barcode
	//   can be used as a repeating pattern that matches the rest of the barcode.
	//   To do this, we would want to compare the first set of N characters to all subsequent sets
	//   of N characters.
	//     Given a barcode of "123456789" and a length of 3, we would be comparing "123" to "456" and "789".
	//     To make this easier, and do fewer comparisons, we can arrange the barcode digits grouped by their position:
	//     Given the same barcode as above, we would create the following strings:
	//       "147",
	//       "258",
	//       "369"
	//     All first digits of the pattern are grouped together, along with the second, third and so on.
	//
	//   Finally, we can check the uniqueness of each array above. If there is a single unique
	//   character or two unique characters where one is '?', then that character matches the full barcode.
	//   So if all characters match, then the barcode from 0 to the current size is the shortest solution

	solution := ""
	barcode := strings.Join(barcodes, "")
	for i := range barcode {
		if i == 0 {
			continue
		}

		aligned := splitString(barcode, i)
		allMatch := true

		// Check for uniqueness, stop iterating if it's not matching at any point
		for j := range aligned {
			uniq := unique(aligned[j])
			if len(uniq) > 2 {
				allMatch = false
				break
			}
			if len(uniq) == 2 && !strings.Contains(uniq, "?") {
				allMatch = false
				break
			}
		}

		// On leaving the previous loop, we'll know whether a successful match was found.
		// Go to the next iteration if no solution was found. Break from the loop if it was found.
		if allMatch == false {
			continue
		} else {
			solution = barcode[0:i]
			break
		}
	}

	fmt.Println("Part 2 total instructions:", len(solution))
}

func parseInput(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var barcodes = []string{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		barcodes = append(barcodes, scanner.Text())
	}

	return barcodes, nil
}

// Finds the shortest repeating sequence that will match the input and returns it.
// Assumes there are no wildcards('?') in the input.
func getShortestBarcode(input string) string {
	substring := ""
	for i := range input {
		substring += string(input[i])
		// Kinda gross, but mostly just converting number types.
		// By dividing the length of the input string by the current length of substring,
		// we can get the number of times to repeat the substring to roughly match the length of input.
		// Note that Ceil is used to make sure it always rounds up, otherwise the repeated string can be too short.
		repeatTimes := int(math.Ceil(float64(len(input)) / float64(len(substring))))
		// fmt.Println(input, strings.Repeat(substring, int(math.Ceil(float64(len(input))/float64(len(substring)))))[0:len(input)])
		// Make sure to truncate the repeated string to the length of the input when comparing
		if input == strings.Repeat(substring, repeatTimes)[0:len(input)] {
			return substring
		}
	}

	// If above loop ended without returning, then the full input is the shortest sequence
	return input
}

// Finds the shortest repeating sequence that will match the input and returns it.
// Call when the input contains a wildcard('?')
func getShortestBarcodeWithWildcard(input string) string {
	// Short circuit - if there are no more wildcards, use the basic getShortestBarcode()
	// to get the shortest sequence.
	if !strings.Contains(input, "?") {
		return getShortestBarcode(input)
	}

	// Otherwise, we need to start looking at replacing wildcard values with the real thing
	wildcardValues := []string{"r", "o", "y", "g", "b", "v"}
	shortest := "dummy"

	// This is slow and brute force and could definitely be improved:
	// For every possible value, replace the first wildcard instance with that value and recurse.
	// When a result is returned, track which result is the shortest and return it.
	for i := range wildcardValues {
		result := getShortestBarcodeWithWildcard(strings.Replace(input, "?", wildcardValues[i], 1))
		if shortest == "dummy" || len(result) < len(shortest) {
			shortest = result
		}
	}

	return shortest
}

// Splits a string into multiple strings, collecting every 1..size elements into its own string
func splitString(input string, size int) []string {
	result := []string{}

	// If the current length of the input is not divisible by the size, append wildcards until it is
	for {
		if len(input)%size == 0 {
			break
		}
		input += "?"
	}

	for i := range input {
		index := i % size
		if index >= len(result)-1 {
			result = append(result, "")
		}
		result[index] += string(input[i])
	}

	return result[0:size]
}

// Returns the unique characters in a string
func unique(input string) string {
	uniqStr := ""
	for i := range input {
		if !strings.Contains(uniqStr, string(input[i])) {
			uniqStr += string(input[i])
		}
	}
	return uniqStr
}
