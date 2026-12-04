package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

var testToggle = flag.Bool("test", false, "Enables using test file for input, defaults to false")

func main() {
	flag.Parse()

	inputFile := "input.txt"
	if *testToggle {
		inputFile = "test.txt"
	}

	grid, err := parseInput(inputFile)
	if err != nil {
		panic(err)
	}

	// Iterate through the grid.
	totalSquares := 0
	for y := range grid {
		// Build a list of all indeces in the current row that are '#'
		treeLocations := []int{}
		for x := range grid[y] {
			if grid[y][x] == '#' {
				treeLocations = append(treeLocations, x)
			}
		}

		// Check each possible pair of locations in the current row for a square
		// For example, if treeLocations is [0, 2, 4], this will check for squares at (0, 2), (0, 4), and (2, 4)
		for x1 := range treeLocations {
			// If this is the last location in the list, no check is needed
			if x1 == len(treeLocations)-1 {
				continue
			}

			// Iterate through the remaining '#' locations in the list.
			// With each location, we know the starting x location(x1), and the final x location(x2)
			// Using x1 and x2, we can get the distance between the two points which gives us enough info to check for a square
			for x2 := x1+1; x2 < len(treeLocations); x2++ {
				distance := treeLocations[x2] - treeLocations[x1]

				if checkSquare(grid, treeLocations[x1], y, distance) {
					totalSquares += 1
				}
			}
		}
	}

	fmt.Println("Part 1 total:", totalSquares)
}

func parseInput(filename string) ([][]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var grid = [][]byte{}
	y := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		grid = append(grid, []byte{})
		line := scanner.Text()
		for i := range line {
			grid[y] = append(grid[y], line[i])
		}
		y += 1
	}

	return grid, nil
}

// Given the grid and the x and y coordinates, checks whether there is a square of `distance` size.
func checkSquare(grid [][]byte, x, y, distance int) bool {
	// If the size of the square would put us outside the dimensions of the grid, we can immediately return false
	if y+distance >= len(grid) {
		return false
	}

	// Otherwise, just check whether all four points are '#':
	//   1. [x, y]
	//   2. [x + distance, y]
	//   3. [x, y + distance]
	//   4. [x + distance, y + distance]
	return grid[y][x] == '#' && grid[y][x+distance] == '#' && grid[y+distance][x] == '#' && grid[y+distance][x+distance] == '#'
}
