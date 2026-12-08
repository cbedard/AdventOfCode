package solutions2026

import (
	"fmt"
)

func Day2Part1(lines []string) {
	// roygbv
	steps := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	input := lines[0]
	dist := 0

	for i := range input {
		next := input[i]
		dist++

		for steps[dist%6] != next {
			dist++
		}
	}

	fmt.Println(dist)
}

func Day2Part2(lines []string) {
	input := lines[0]
	m := make(map[byte]int)

	for i := range input {
		m[input[i]]++
	}

	dist := 0
	for _, v := range m {
		dist += 6 * v
	}
	fmt.Println(dist - 5)
}
