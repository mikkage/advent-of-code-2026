package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

var testToggle = flag.Bool("test", false, "Enables using test file for input, defaults to false")

// Brute force mapping of distances
// There is probably a more clean pattern that could be used, but this is quick to access
// the distance between any two points using distances[current][next]
var distances = map[byte]map[byte]int{
	'r': {
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	},
	'o': {
		'r': 5,
		'o': 6,
		'y': 1,
		'g': 2,
		'b': 3,
		'v': 4,
	},
	'y': {
		'r': 4,
		'o': 5,
		'y': 6,
		'g': 1,
		'b': 2,
		'v': 3,
	},
	'g': {
		'r': 3,
		'o': 4,
		'y': 5,
		'g': 6,
		'b': 1,
		'v': 2,
	},
	'b': {
		'r': 2,
		'o': 3,
		'y': 4,
		'g': 5,
		'b': 6,
		'v': 1,
	},
	'v': {
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	},
}

func main() {
	flag.Parse()

	inputFile := "input.txt"
	if *testToggle {
		inputFile = "test.txt"
	}

	content, err := os.ReadFile(inputFile) // just pass the file name
	if err != nil {
		panic(err)
	}
	input := strings.TrimSpace(string(content))

	// Part 1 - Find the total travel distance for the given instructions
	distance := getDistance(input)
	fmt.Println("Part 1 total distance:", distance)

	// Part 2
	counts := map[byte]int{}
	for i := range input {
		counts[input[i]] += 1
	}

	// Build up the new optimized sequence
	// Another brute force solution using the following rules:
	//   1. Traveling to the same color as the current waypoint is always the farthest
	//   2. We always start on red, so reds come first
	//   3. Once there are no longer any repeats, use the waypoint with the longest distance(5 units)
	//      r -> v -> b -> g -> y -> o
	//      You can reference to the distances map to see this pattern as well

	// Using the above rules, it becomes simple. Since we know how many times each color
	// appears in the sequence, we just append all of the same colors grouped up in the correct order
	// Ex: royboy -> rbbyyoo
	rebuilt := ""
	for i := 0; i < counts['r']; i++ {
		rebuilt += "r"
	}

	for i := 0; i < counts['v']; i++ {
		rebuilt += "v"
	}

	for i := 0; i < counts['b']; i++ {
		rebuilt += "b"
	}

	for i := 0; i < counts['g']; i++ {
		rebuilt += "g"
	}

	for i := 0; i < counts['y']; i++ {
		rebuilt += "y"
	}

	for i := 0; i < counts['o']; i++ {
		rebuilt += "o"
	}
	fmt.Println("New distance maximized sequence:", rebuilt)

	// Get the total distance for the new sequence
	distance = getDistance(rebuilt)
	fmt.Println("Part 2 maximized distance:", distance)
}

// getDistance - Given a valid sequence of waypoints, returns the total distance traveled.
func getDistance(sequence string) int {
	distance := 0
	// We always start on a red waypoint
	var currentLocation byte = 'r'

	// For every character in the sequence, add the distance from the current waypoint to the next one to the sum
	for i := range sequence {
		// Helpful for debugging
		// fmt.Println(string(currentLocation), "->", string(sequence[i]), "=", distances[currentLocation][sequence[i]])
		distance += distances[currentLocation][sequence[i]]

		// Advance to next position
		currentLocation = sequence[i]
	}

	return distance
}
