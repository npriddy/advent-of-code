package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func parseFile(filePath string) []int {
	items := []int{}

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return items
	}
	defer file.Close() // Ensure the file is closed when the function exits

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text() // Get the current line as a string

		// Attempt to convert the line to an integer
		num, err := strconv.Atoi(line) // Atoi is a shorthand for ParseInt(s, 10, 0)
		if err != nil {
			fmt.Printf("Error parsing integer on line %d: %v (Line content: \"%s\")\n", lineNum, err, line)
			continue // Skip to the next line if parsing fails
		}

		fmt.Printf("Parsed integer from line %d: %d\n", lineNum, num)
		items = append(items, num)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
	}

	return items
}

func main() {
	firstListName := os.Args[1]
	firstList := parseFile(firstListName)
	sort.Ints(firstList)

	secondListName := os.Args[2]
	secondList := parseFile(secondListName)
	sort.Ints(secondList)

	total := 0

	completeLength := len(firstList)

	for i := range completeLength {
		value := firstList[i]
		secondValue := secondList[i]
		calc := secondValue - value
		total += max(calc, -calc)
		fmt.Printf("%d First value %d Second Value %d total: %d\n", i, value, secondValue, secondValue-value)
	}

	fmt.Printf("Result found %d\n", total)
}
