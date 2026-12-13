package solutions2026

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// trivial
func Day8Part1(lines []string) {
	seed := strings.Split(lines[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])

	password := []byte(seed)
	startCut, cutLength := 0, 1
	for len(password) < start+length {

		for i := startCut + cutLength - 1; i >= startCut; i-- {
			password = append(password, password[i])
		}

		startCut++
		cutLength++
	}

	fmt.Println(string(password[start-1 : start+length-1]))
}

func Day8Part2(lines []string) {
	seed := strings.Split(lines[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	start += 100000000000000                                    // 100 Trillion
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1]) // 16

	ans := ""
	for i := start; i < start+length; i++ {
		ans += string(seed[origin(i-1, len(seed))])
	}
	fmt.Println(ans)
}

func blockStart(n int) int {
	return n * (n + 1) / 2
}

// traces a position in the password back to the seed index it was copied from
// block n = password[n..2n] reversed
func origin(position, seedLen int) int {
	for position >= seedLen {
		offset := position - seedLen // position within the generated part

		block := int(math.Floor((math.Sqrt(float64(8*offset+1)) - 1) / 2))
		offsetInBlock := offset - blockStart(block)

		// first letter = index 2*block, second = 2*block-1...
		position = 2*block - offsetInBlock
	}
	return position
}
