package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	inputFile := "input.txt"

	file, err := os.Open(inputFile)

	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot open file:", err)
		os.Exit(1)
	}
	defer file.Close()

	// Count how many times each ID occurs.
	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad ID:", line)
			os.Exit(1)
		}
		counts[id]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "read error:", err)
		os.Exit(1)
	}

	// Sort the IDs by count, highest first.
	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return counts[ids[i]] > counts[ids[j]]
	})

	// Multiply the three most common IDs.
	part1Product := 1
	for _, id := range ids[:3] {
		part1Product *= id
	}

	part2Product := 1
	for _, id := range ids[len(ids)-3:] {
		part2Product *= id
	}

	fmt.Println("Part 1:", part1Product)
	fmt.Println("Part 2:", part2Product)
}
