package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {

	inputFile := "input.txt"

	bytes, err := os.ReadFile(inputFile)

	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read file:", err)
		os.Exit(1)
	}

	inputMap := strings.TrimSpace(string(bytes))

	part1Count := part1(inputMap)
	part2Count := part2(inputMap)

	fmt.Println("Part 1 Squares: ", part1Count)
	fmt.Println("Part 2 Squares: ", part2Count)

}

func part1(inputMap string) int {
	forestMap := createForestMap(inputMap)

	squareCount := 0

	for i := 0; i < len(forestMap); i++ {
		// If the entire row is bare ground, skip it
		if !slices.Contains(forestMap[i], '#') {
			continue
		}

		for j := 0; j < len(forestMap[i]); j++ {
			if forestMap[i][j] == '#' {
				squareCount += countSquares(forestMap, i, j)
			}
		}
	}

	return squareCount
}

// Sadly, this one I used AI :/
func part2(inputMap string) int {
	forestMap := createForestMap(inputMap)

	// Avoid out of bounds
	tree := func(i, j int) bool {
		return i >= 0 && i < len(forestMap) &&
			j >= 0 && j < len(forestMap[i]) &&
			forestMap[i][j] == '#'
	}

	count := 0
	for i := range forestMap {
		for j := range forestMap[i] {
			if !tree(i, j) {
				continue
			}
			for down := 0; i+down < len(forestMap); down++ {
				for right := 1; j+right < len(forestMap[i]); right++ {
					if tree(i+down, j+right) && // B
						tree(i+down+right, j+right-down) && // C
						tree(i+right, j-down) { // D
						count++
					}
				}
			}
		}
	}
	return count
}

func countSquares(forestMap [][]rune, startingI int, startingJ int) int {
	count := 0

	for j := startingJ + 1; j < len(forestMap[startingI]); j++ {
		if forestMap[startingI][j] != '#' {
			continue
		}

		bottomI := startingI + (j - startingJ)
		if bottomI >= len(forestMap) {
			break // Larger squares are also outside the map
		}

		if forestMap[bottomI][startingJ] == '#' && forestMap[bottomI][j] == '#' {
			count++
		}
	}

	return count
}

func createForestMap(inputMap string) [][]rune {
	var forestMap [][]rune

	for _, line := range strings.Split(strings.TrimRight(inputMap, "\n"), "\n") {
		forestMap = append(forestMap, []rune(line))
	}

	return forestMap
}
