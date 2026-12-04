package main

import (
	"reflect"
	"testing"
)

func TestCreateForestMap(t *testing.T) {
	tests := []struct {
		name      string
		forestMap string
		want      [][]rune
	}{
		{
			name: "first example",
			forestMap: `#...#
.....
.....
.....
#...#`,
			want: [][]rune{
				[]rune("#...#"),
				[]rune("....."),
				[]rune("....."),
				[]rune("....."),
				[]rune("#...#"),
			},
		},
		{
			name: "second example",
			forestMap: `.#..#
.....
.....
.#..#
.....`,
			want: [][]rune{
				[]rune(".#..#"),
				[]rune("....."),
				[]rune("....."),
				[]rune(".#..#"),
				[]rune("....."),
			},
		},
		{
			name: "second example",
			forestMap: `.....
.....
.##..
.##..
.....`,
			want: [][]rune{
				[]rune("....."),
				[]rune("....."),
				[]rune(".##.."),
				[]rune(".##.."),
				[]rune("....."),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := createForestMap(tt.forestMap)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("createForestMap(%q) = %q, want %q", tt.forestMap, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name      string
		forestMap string
		want      int
	}{
		{
			name: "first example",
			forestMap: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "second example",
			forestMap: `.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		{
			name: "third example",
			forestMap: `.....
.....
.##..
.##..
.....`,
			want: 1,
		},
		{
			name: "fourth example",
			forestMap: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 1,
		},
		{
			name: "fifth example",
			forestMap: `#..#
.##.
.##.
#..#`,
			want: 2,
		},
		{
			name: "sixth example",
			forestMap: `#...#
.....
..#.#
.....
#.#.#`,
			want: 2,
		},
		{
			name: "seventh example",
			forestMap: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want: 2,
		},
		{
			name: "eigth example",
			forestMap: `.##..
.##.#
.....
#.##.
..##.`,
			want: 2,
		},
		{
			name: "ninth example",
			forestMap: `#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		{
			name: "last example",
			forestMap: `#####
#####
#####
#####
#####`,
			want: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.forestMap)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("part1(%q) = %d, want %d", tt.forestMap, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name      string
		forestMap string
		want      int
	}{
		{
			name: "first example",
			forestMap: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "second example",
			forestMap: `.#...
....#
.....
#....
...#.`,
			want: 1,
		},
		{
			name: "third example",
			forestMap: `..#..
.....
#...#
.....
..#..`,
			want: 1,
		},
		{
			name: "fourth example",
			forestMap: `....#..
.......
#......
.......
......#
.......
..#....`,
			want: 1,
		},
		{
			name: "fifth example",
			forestMap: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want: 6,
		},
		{
			name: "sixth example",
			forestMap: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want: 6,
		},
		{
			name: "seventh example",
			forestMap: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 5,
		},
		{
			name: "eigth example",
			forestMap: `#######
#######
#######
#######
#######
#######
#######`,
			want: 196,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.forestMap)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("part1(%q) = %d, want %d", tt.forestMap, got, tt.want)
			}
		})
	}
}
