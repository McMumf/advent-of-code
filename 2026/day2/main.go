package main

import (
	"fmt"
	"os"
	"strings"
)

const waypointPattern = "roygbv"

var waypointDict = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {

	inputFile := "input.txt"

	bytes, err := os.ReadFile(inputFile)

	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read file:", err)
		os.Exit(1)
	}

	program := strings.TrimSpace(string(bytes))

	part1TotalDistance := part1(program)
	part2TotalDistance := part2(program)

	fmt.Println("Part 1 distance: ", part1TotalDistance)
	fmt.Println("Part 2 distance: ", part2TotalDistance)
}

func part1(program string) int {

	totalDistance := 0

	// we start at R
	currentWaypoint := 'r'
	for _, char := range program {
		totalDistance += calculateDistance(currentWaypoint, char)
		currentWaypoint = char
	}

	return totalDistance
}

func part2(program string) int {
	var part2waypointCountDict = map[rune]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}

	countWaypoints(program, part2waypointCountDict)

	currentWaypoint := 'r'
	totalDistance := 0

	for i := 0; i < len(program); i++ {
		nextWaypoint, distance := getBestWaypoint(currentWaypoint, part2waypointCountDict)
		totalDistance += distance
		part2waypointCountDict[nextWaypoint] -= 1
		currentWaypoint = nextWaypoint
	}

	return totalDistance
}

func calculateDistance(currentWaypoint rune, targetWaypoint rune) int {
	waypointDistance := waypointDict[targetWaypoint] - waypointDict[currentWaypoint]

	if waypointDistance < 1 {
		return waypointDistance + 6
	} else {
		return waypointDistance
	}
}

func countWaypoints(program string, countDict map[rune]int) {
	for _, char := range program {
		countDict[char] += 1
	}
}

func getBestWaypoint(currentWaypoint rune, countDict map[rune]int) (rune, int) {
	bestDistance := 0
	var bestWaypoint rune

	tmpDistance := 0
	for k, v := range countDict {
		if v == 0 {
			continue
		}
		tmpDistance = calculateDistance(currentWaypoint, k)
		if tmpDistance > bestDistance {
			bestDistance = tmpDistance
			bestWaypoint = k
		}
	}

	return bestWaypoint, bestDistance
}
