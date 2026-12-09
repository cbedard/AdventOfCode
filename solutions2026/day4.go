package solutions2026

import (
	"fmt"
)

var ans int

func Day4Part1(lines []string) {
	n := len(lines)
	total := 0
	chars := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	for i := range n {
		ans = 999

		permute("", lines[i], chars)
		total += max(ans, 1)
	}

	fmt.Println(total)
}

func permute(curr, target string, ops []byte) {
	if len(curr) == len(target) || len(curr) == ans {
		return
	}

	for i := range ops {
		newCurr := curr + string(ops[i])

		if barcodeEquals(newCurr, target) {
			ans = min(ans, len(newCurr))
		} else {
			permute(newCurr, target, ops)
		}
	}
}

func barcodeEquals(candidate, target string) bool {
	candI := 0
	for i := range target {
		if target[i] != '?' && target[i] != candidate[candI%len(candidate)] {
			return false
		}
		candI++
	}
	return true
}

// can we use the fact theres an answer to our advantage and remove brute force?
// like if we take increasingly large partition of index 0->N and try it as the candiate solution, can we hit a match?
// a look at input shows most patterns will fail quickly
func Day4Part2(lines []string) {
	str := ""
	for i := range len(lines) {
		str += lines[i]
	}

	for window := 2; window < len(str)/2; window++ {
		candidate := str[0:window]
		valid := true

		for i := window; i < len(str)-window; i += window {
			chunk := str[i : i+window]

			if !barcodeEquals2(chunk, candidate) {
				valid = false
				break
			}
		}

		if valid {
			fmt.Println(window)
			break
		}
	}
}

func barcodeEquals2(candidate, chunk string) bool {
	for i := range candidate {
		if candidate[i] != '?' && chunk[i] != '?' && candidate[i] != chunk[i] {
			return false
		}
	}
	return true
}
