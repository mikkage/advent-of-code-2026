package main

import(
  "bufio"
  "flag"
  "fmt"
  "os"
  "strconv"
)

var testToggle = flag.Bool("test", false, "Enables using test file for input, defaults to false")

func main() {
  flag.Parse()

  inputFile := "input.txt"
  if *testToggle {
    inputFile = "test.txt"
  }

  idCounts, err := parseInput(inputFile)
  if err != nil {
    panic(err)
  }

  // Part 1 - Find the three most common IDs(keys) from the map, then multiply them together to get the result
  idCounts = getMostCommonIds(idCounts, 3)

  // Once the full loop has completed, we will have a map with three entries containing the data needed.
  // Multiply all three keys together to get the final result
  result := 1
  for k, _ := range idCounts {
    result *= k
  }

  fmt.Println("Part 1 - Result of most common IDs:", result)

  // Part 2 - Same as part 1 but getting the least common IDs.
  // Reread the input as part 1 modified the map. Note that in this case we're skipping error handling of reading the file as it
  //   already worked in part 1, and in this use case will never be modified between part 1 and 2.
  idCounts, _ = parseInput(inputFile)
  idCounts = getLeastCommonIds(idCounts, 3)

  result = 1
  for k, _ := range idCounts {
    result *= k
  }

  fmt.Println("Part 2 - Result of least common IDs:", result)
}

// Reads the given file, and parses the results.
// For this problem, it's being loaded in to a map[int]int where:
//   The key is the ID being read from the file
//   The value is number of times the ID has appeared in the file
func parseInput(filename string) (map[int]int, error) {
  file, err := os.Open(filename)
  if err != nil {
    panic(err)
  }
  defer file.Close()

  var idCounts = map[int]int{}

  scanner := bufio.NewScanner(file)
  for scanner.Scan() {
    line := scanner.Text()
    id, err := strconv.Atoi(line)
    if err != nil {
      return nil, err
    }
    idCounts[id] += 1
  }

  return idCounts, nil
}

// From the given map, finds the `count` most commonly found IDs.
// Removes all keys other than the `count` most common.
func getMostCommonIds(m map[int]int, count int) map[int]int {
  // Improvements - Find a better way to find the ID with the lowest count. This uses a nested loop to keep
  //   dropping the key with the lowest count until there are only three entries in the map.
  for {
    // Escape hatch - if there are `count` entries in the map then there's nothing else to do
    if len(m) == count {
      break
    }

    // Input in limited to three digit numbers, so setting lowest count/ID to a higher number
    //  is just to ensure a sane starting point for comparisons between ID counts
    lowestCount := 1000
    lowestId := 1000

    // Iterate through the map. If the current value(count of ID) is lower, update the lowestId
    //  and lowestCount to the current entry's key and value respectively
    for k, v := range m {
      if v < lowestCount {
        lowestId = k
        lowestCount = v
      }
    }

    // Once the above loop has completed, we know that lowestId is the key with the smallest value, and can be removed from the map
    delete(m, lowestId)
  }

  return m
}

// Almost the exact same thing as getMostCommonIds, just the opposite logic to find the `count` least common IDs
func getLeastCommonIds(m map[int]int, count int) map[int]int {
  for {
    if len(m) == count {
      break
    }

    highestCount := 0
    highestId := 0

    for k, v := range m {
      if v > highestCount {
        highestId = k
        highestCount = v
      }
    }

    delete(m, highestId)
  }

  return m
}
