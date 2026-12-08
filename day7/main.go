package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	// "math"
	"os"
	"regexp"
	"strconv"
	// "strings"
)

var testToggle = flag.Bool("test", false, "Enables using test file for input, defaults to false")

func main() {
	flag.Parse()

	inputFile := "input.txt"
	if *testToggle {
		inputFile = "test.txt"
	}

	instructions, err := parseInput(inputFile)
	if err != nil {
		panic(err)
	}

	// Create the grid and populate it from the parsed input
	var grid = Grid{
		grid: make(map[string]Coordinate),
	}

	// Execute all of the instuctions
	// To avoid having figure out any particular order to run them, we can simply keep
	// trying to apply all of them until complete.
	for {
		// Create a new list of instructions that will hold any that were not successfully executed
		temp := []Instruction{}

		// Run all instructions
		for i := range instructions {
			err := grid.RunInstruction(instructions[i])
			// On error(instruction could not be applied with current state of grid),
			// put the current instruction in the temporary list of failed instructions
			if err != nil {
				fmt.Println(err)
				temp = append(temp, instructions[i])
			}
		}

		// After trying to run all instructions, check to see if the original amount
		// of instructions is the same as the number that failed.
		// This would mean that there are no more that we can currently run and can exit the loop
		if len(instructions) == len(temp) {
			break
		}

		// If there are still more instructions that could be applied, start over with
		// only the list of instructions that failed in this current iteration
		instructions = temp
	}

	fmt.Println(grid.GetKeyCoordinates("SHOVEL"))
}

// Simple struct to represent the grid. The data type for the grid is unexported to
// avoid changes being made to it outside of specific functions.
type Grid struct {
	grid map[string]Coordinate
}

// Returns the Coordinate(if any) for the given key("A", "B", "SHOVEL", etc.)
func (g Grid) GetKeyCoordinates(key string) (Coordinate, error) {
	val, ok := g.grid[key]
	if !ok {
		return Coordinate{}, errors.New("The key " + key + " does not exist in the grid")
	}
	return val, nil
}

// Applies an instruction to the grid.
func (g *Grid) RunInstruction(i Instruction) error {
	switch i.Type {
	// For "A is at 0,0" type instructions, it's a simple process to add a new entry in the grid
	case "ABSOLUTE":
		g.grid[i.Subject] = i.Coordinate
	// "A is +1,-1 from B" type instructions
	case "RELATIVE":
		// Check if the target has an entry already. If not, we cannot apply the instruction and return an error
		_, ok := g.grid[i.Targets[0]]
		if !ok {
			fmt.Println(i)
			return errors.New("cannot add as target(s) do not exist")
		}

		// If the target exists, add the distances to the X and Y coordinates of the target
		// and create a new point there
		c := Coordinate{
			X: i.Coordinate.X + g.grid[i.Targets[0]].X,
			Y: i.Coordinate.Y + g.grid[i.Targets[0]].Y,
		}
		g.grid[i.Subject] = c
	// For "A if between B and C" type instructions
	case "BETWEEN":
		// Check whether all targets exist
		allOk := true
		for index := range i.Targets {
			_, ok := g.grid[i.Targets[index]]
			fmt.Println(i.Targets[index], ok)
			if !ok {
				allOk = false
			}
		}

		// If there are any that don't exist, we cannot perform the instruction and return an error
		if !allOk {
			return errors.New("cannot add as target(s) do not exist")
		}

		// If all target points exist, we just need to find the midpoint between the
		// two coordinates and create a new point there
		point1 := g.grid[i.Targets[0]]
		point2 := g.grid[i.Targets[1]]

		// xDiff := (point1.X + point2.X) / 2
		// yDiff := (point1.Y + point2.Y) / 2
		c := Coordinate{
			X: (point1.X + point2.X) / 2,
			Y: (point1.Y + point2.Y) / 2,
		}

		g.grid[i.Subject] = c
	}

	return nil
}

type Coordinate struct {
	X int
	Y int
}

// is at -> A, coordinates
// is from -> A, B, coordinates
// is between A, B, C
type Instruction struct {
	Subject    string
	Targets    []string
	Type       string
	Coordinate Coordinate
}

// Helper function to print the current state of the Grid
func (g Grid) Print() {
	fmt.Println(g.grid)
}

func parseInput(filename string) ([]Instruction, error) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	instructions := []Instruction{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		instruction := Instruction{}
		line := scanner.Text()

		// Regexes for finding which type of instruction, along with capturing required
		// fields for each instruction type.
		absoluteRegex := regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
		relativeRegex := regexp.MustCompile(`^(\w+) is ([\+\-]{1}\d+),([\+\-]{1}\d+) from (\w+)$`)
		betweenRegex := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

		switch {
		case absoluteRegex.MatchString(line):
			captureGroups := absoluteRegex.FindStringSubmatch(line)
			instruction.Type = "ABSOLUTE"
			instruction.Subject = captureGroups[1]
			instruction.Coordinate = parseCoordinate(captureGroups[2], captureGroups[3])
		case relativeRegex.MatchString(line):
			captureGroups := relativeRegex.FindStringSubmatch(line)
			instruction.Type = "RELATIVE"
			instruction.Subject = captureGroups[1]
			instruction.Targets = []string{captureGroups[4]}
			instruction.Coordinate = parseCoordinate(captureGroups[2], captureGroups[3])
		case betweenRegex.MatchString(line):
			captureGroups := betweenRegex.FindStringSubmatch(line)
			instruction.Type = "BETWEEN"
			instruction.Subject = captureGroups[1]
			instruction.Targets = []string{captureGroups[2], captureGroups[3]}
		}

		instructions = append(instructions, instruction)
	}

	return instructions, nil
}

func parseCoordinate(x, y string) Coordinate {
	x1, _ := strconv.Atoi(x)
	y1, _ := strconv.Atoi(y)
	return Coordinate{X: x1, Y: y1}
}
