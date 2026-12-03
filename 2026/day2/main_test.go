package main

import (
	"reflect"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    int
	}{
		{"first example", "obbvb", 16},
		{"second example", "roygbv", 11},
		{"third example", "vbgyor", 30},
		{"fourth example", "vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.program)
			if got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    int
	}{
		{"first example", "rybryb", 32},
		{"second example", "vrvbvg", 33},
		{"third example", "groovyyoyo", 55},
		{"fourth example", "roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.program)
			if got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestCountColors(t *testing.T) {
	tests := []struct {
		name    string
		program string
		start   map[rune]int
		want    map[rune]int
	}{
		{"first example", "rybryb", map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}, map[rune]int{'r': 2, 'o': 0, 'y': 2, 'g': 0, 'b': 2, 'v': 0}},
		{"second example", "vrvbvg", map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}, map[rune]int{'r': 1, 'o': 0, 'y': 0, 'g': 1, 'b': 1, 'v': 3}},
		{"third example", "groovyyoyo", map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}, map[rune]int{'r': 1, 'o': 4, 'y': 3, 'g': 1, 'b': 0, 'v': 1}},
		{"fourth example", "roygbvroygbvroygbv", map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}, map[rune]int{'r': 3, 'o': 3, 'y': 3, 'g': 3, 'b': 3, 'v': 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			countWaypoints(tt.program, tt.start)
			if !reflect.DeepEqual(tt.start, tt.want) {
				t.Errorf("countColors(%q) = %c, want %c", tt.program, tt.start, tt.want)
			}
		})
	}
}
