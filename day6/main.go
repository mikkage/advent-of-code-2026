package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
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

	connections, err := parseInput(inputFile)
	if err != nil {
		panic(err)
	}

	// Create the grid and populate it from the parsed input
	var g = Grid{
		grid: make(map[int][]int),
	}

	// Each entry in the parsed input is a list of ints where the first element
	// is the node ID and the rest of the list is the set of nodes the first is connected to.
	for i := range connections {
		connection := connections[i]
		g.AddConnection(connection[0], connection[1:])
	}

	// Until there is only one node left in the grid:
	//   1. If there are any nodes in the grid that are only connected to one other node, remove them
	//   2. If there are any nodes in the grid that are connected to two other nodes, remove them
	// Note that nodes with one connection are removed before nodes with two connections
	// to prevent orphaned nodes in the Grid.
	// Example:
	//   First iteration: No nodes with one connection. Nodes 2, 3, 4, and 7 have two connections are removed
	//   Second iteration: Nodes 1, 5, 8, and 9 only have one connection are removed. No nodes with two connections
	//   Third iteration: There is a single node remaining and so we exit from the loop
	// Start      After 1st   After 2nd
	// 4--9--2       9
	// |  |  |       |
	// 1--6--5 -> 1--6--5  ->    6
	// |  |  |       |
	// 3--8--7       8
	for {
		if g.Size() == 1 {
			break
		}

		nodesToRemove := g.GetNodesWithConnections(1)
		for i := range nodesToRemove {
			g.RemoveNode(nodesToRemove[i])
		}

		nodesToRemove = g.GetNodesWithConnections(2)
		for i := range nodesToRemove {
			g.RemoveNode(nodesToRemove[i])
		}
	}

	nodeId, err := g.GetLastNodeId()
	// There shouldn't be any way for an error to be thrown at this point, but just being safe
	if err != nil {
		panic(err)
	}

	fmt.Println("The ID of the last node is:", nodeId)
}

// Simple struct to represent the grid. The data type for the grid is unexported to
// avoid changes being made to it outside of specific functions.
type Grid struct {
	grid map[int][]int
}

// Updates the Grid to form a connection between a node and connected nodes
// Tracks the connection in both directions
func (g *Grid) AddConnection(node int, connections []int) {
	for i := range connections {
		g.grid[node] = append(g.grid[node], connections[i])
		g.grid[connections[i]] = append(g.grid[connections[i]], node)
	}
}

// Removes a node from the Grid
func (g *Grid) RemoveNode(node int) {
	// Delete the node itself
	delete(g.grid, node)

	// Find any nodes that were connected to the removed node and remove those connections
	for k, v := range g.grid {
		if slices.Contains(v, node) {
			g.grid[k] = slices.DeleteFunc(v, func(n int) bool {
				return n == node
			})
		}
	}
}

// Creates a list of all nodes that have the given number of connections to other nodes
func (g Grid) GetNodesWithConnections(count int) []int {
	nodes := []int{}
	for k, v := range g.grid {
		if len(v) == count {
			nodes = append(nodes, k)
		}
	}

	return nodes
}

// Returns the current number of nodes in the Grid
func (g Grid) Size() int {
	return len(g.grid)
}

// Returns the ID of the last node in the Grid if there is only one node left
func (g Grid) GetLastNodeId() (int, error) {
	if len(g.grid) != 1 {
		return -1, errors.New("Can't get last node ID when there is more than one node in the grid")
	}

	key := -1
	for k, _ := range g.grid {
		key = k
	}

	return key, nil
}

// Helper function to print the current state of the Grid
func (g Grid) Print() {
	fmt.Println(g.grid)
}

// Parses the input file and returns each line as a list of ints where:
// The first element is the base node ID
// All elements after are the nodes the base node is connected to
// Example:
// Input file line -> Parsed result
// 5-7,6,2            [5, 7, 6, 2]
func parseInput(filename string) ([][]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	connections := [][]int{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		connection := []int{}
		line := scanner.Text()

		lineSplit := strings.Split(line, "-")
		node, _ := strconv.Atoi(lineSplit[0])
		connection = append(connection, node)
		connected := strings.Split(lineSplit[1], ",")
		for i := range connected {
			v, _ := strconv.Atoi(connected[i])
			connection = append(connection, v)
		}

		connections = append(connections, connection)
	}

	return connections, nil
}
