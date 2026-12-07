package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var testToggle = flag.Bool("test", false, "Enables using test file for input, defaults to false")

func main() {
	flag.Parse()

	inputFile := "input.txt"
	if *testToggle {
		inputFile = "test.txt"
	}

	operations, err := parseInput(inputFile)
	if err != nil {
		panic(err)
	}

	results := []int{}

	// Part 1
	// Brute force running every combination of three operations
	// At each level, add the current result into the list, duplicates will be removed later
	// NOTE - This could likely be improved by doing something similar to part 2
	for i := range operations {
		res1 := operations[i].Apply(0)
		results = append(results, res1)
		for j := range operations {
			res2 := operations[j].Apply(res1)
			results = append(results, res2)
			for k := range operations {
				res3 := operations[k].Apply(res2)
				results = append(results, res3)
			}
		}
	}

	// Remove duplicate entries in the list, sum up the results to get the answer
	results = unique(results)

	sum := 0
	for i := range results {
		sum += results[i]
	}
	fmt.Println("Part 1 sum:", sum)

	// Part 2
	// The approach from part 1 will not work here because we have to work with an unknown number of inputs.
	// Instead, we can take a different approach with how we apply operations to find the answer:
	//   1. For each value in the results list, apply every operation to it.
	//   2. If the result from any operation is not in the list, add it
	//   3. Once we get to an iteration where all operations are applied and no new
	//      values were added to the result, then we know that we've hit a dead end where
	//      every button sequence of button presses that have different results have been found

	// Reset the results, starting with only a 0
	results = []int{0}

	// This loop repeats forever until the inner condition where no new results were found
	for {
		// Track the length of the results list before any operations are performed
		startingResultsLength := len(results)

		// For every value in results, apply every operation to it
		for i := range results {
			for j := range operations {
				result := operations[j].Apply(results[i])
				// If the new result is not in the existing list, add it
				if !slices.Contains(results, result) {
					results = append(results, result)
				}
			}
		}

		// If the length of the list before and after the above loop is the same,
		// we know that no new results were added in the iteration and we've found the exit point
		if len(results) == startingResultsLength {
			break
		}
	}

	sum = 0
	for i := range results {
		sum += results[i]
	}

	fmt.Println("Part 2 sum:", sum)
}

func parseInput(filename string) ([]Operation, error) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var operations = []Operation{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		captureGroups := regexp.MustCompile(`\[(.*?)\]`).FindAllStringSubmatch(line, -1)

		for i := range captureGroups {
			opType := ""
			opValue := ""
			rewriteValue := "0"

			switch {
			case strings.Contains(captureGroups[i][1], "/"):
				opType = "div"
				opValue = strings.Split(captureGroups[i][1], "/")[1]
			case strings.Contains(captureGroups[i][1], "*"):
				opType = "mult"
				opValue = strings.Split(captureGroups[i][1], "*")[1]
			case strings.Contains(captureGroups[i][1], "->"):
				opType = "rewrite"
				opValue = strings.Split(captureGroups[i][1], "->")[0]
				rewriteValue = strings.Split(captureGroups[i][1], "->")[1]
			case strings.Contains(captureGroups[i][1], "oct"):
				opType = "octal"
			case strings.Contains(captureGroups[i][1], "bksp"):
				opType = "backspace"
			default:
				opType = "append"
				opValue = captureGroups[i][1]
			}
			// Assuming there won't be problems with the input
			value, _ := strconv.Atoi(opValue)
			rValue, _ := strconv.Atoi(rewriteValue)
			operation := Operation{Value: value, Type: opType, RewriteToValue: rValue}
			operations = append(operations, operation)
		}
	}

	return operations, nil
}

type Operation struct {
	Value          int
	RewriteToValue int
	Type           string
}

// Given the current result(accumulator), applies the action from the current Operation and returns the result
func (o Operation) Apply(accumulator int) int {
	// Part 2 - Save the original input value in case applying this operation would cause the
	// result to go over four digits and we would need to return the original value.
	originalAccumulator := accumulator

	switch {
	case o.Type == "append":
		// To append, convert both numbers to a string and concatenate, then convery back to int
		accumulatorString := strconv.Itoa(accumulator)
		valString := strconv.Itoa(o.Value)
		accumulatorString += valString
		accumulator, _ = strconv.Atoi(accumulatorString)
	case o.Type == "backspace":
		// Set the result to 0 if backspacing a number less than 10
		if accumulator < 10 {
			return 0
		}
		// Convery to a string and remove the last character, then convert back to int
		accumulatorString := strconv.Itoa(accumulator)
		accumulatorString = accumulatorString[:len(accumulatorString)-1]
		accumulator, _ = strconv.Atoi(accumulatorString)
	case o.Type == "div":
		accumulator = accumulator / o.Value
	case o.Type == "mult":
		accumulator = accumulator * o.Value
	case o.Type == "octal":
		// Convert to string representation of number in octal, then that back to an int
		oct := strconv.FormatInt(int64(accumulator), 8)
		accumulator, _ = strconv.Atoi(oct)
	case o.Type == "rewrite":
		// To rewrite, convert to a string, replace all of values in the string, then back to int
		accumulatorString := strconv.Itoa(accumulator)
		accumulatorString = strings.ReplaceAll(accumulatorString, strconv.Itoa(o.Value), strconv.Itoa(o.RewriteToValue))
		accumulator, _ = strconv.Atoi(accumulatorString)
	}

	// Special rule for part 2 - Does not break part 1
	// If applying this operation would cause the result to go over four digits,
	// no action is to be taken, so we can return the value that was passed in.
	if accumulator > 9999 {
		return originalAccumulator
	}

	return accumulator
}

// Takes in a list and returns a new list with only unique values from the input
func unique(input []int) []int {
	u := []int{}
	for i := range input {
		if !slices.Contains(u, input[i]) {
			u = append(u, input[i])
		}
	}

	return u
}
