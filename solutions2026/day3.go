package solutions2026

import (
	"fmt"
)

func Day3Part1(lines []string) {
	// when we find a #, we start traversing on the row in a second loop
	// when we find another # we can check the bottom two vertices assuming they are within bounds
	// square size = 141 = n, effective checks n^2
	n := len(lines)
	squares := 0

	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {

				for k := j + 1; k < n; k++ {
					if lines[i][k] == '#' {
						squareSize := k - j

						if i+squareSize < n && lines[i+squareSize][j] == '#' && lines[i+squareSize][k] == '#' {
							squares++
						}
					}
				}
			}
		}
	}

	fmt.Println(squares)
}

func Day3Part2(lines []string) {
	// idea: with an input bound of 141, can we add all points to a map [i][j]bool, and for each point iterate over all 141 dists that might exist and all rotations that could exist for a given dist?
	// even better: for every 2 points, if point 2 is (1 down +, 3 right +), point 3 must be (3 down +, 1 left -) and point 4 (1 up -, 3 left -).
	// O(n^2) n = num points runtime if we prefill a map

	//n := len(lines)
	squares := 0
	m := make(map[[2]int]bool)

	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {
				m[[2]int{i, j}] = true
			}
		}
	}

	for p1, _ := range m {
		for p2, _ := range m {
			if p1 != p2 {
				deltaY := p2[0] - p1[0]
				deltaX := p2[1] - p1[1]

				p3 := [2]int{p2[0] + deltaX, p2[1] - deltaY}
				if m[p3] && m[[2]int{p3[0] - deltaY, p3[1] - deltaX}] {
					squares++
				}
			}
		}
	}

	// we are quadruple counting sqaures above since we get an increment for a valid square on each unique vertex for that square
	fmt.Println(squares / 4)
}
