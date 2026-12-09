package solutions2026

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Day5Part1(lines []string) {
	buttons := strings.Split(lines[0], " ")
	for i := range buttons {
		buttons[i] = strings.Trim(buttons[i], "[]")
	}

	combinations = make([][]string, 0)
	buttonMash(buttons, make([]string, 0))

	m := make(map[int]bool)
	for i := range combinations {
		m[parseCombination(combinations[i])] = true
	}

	total := 0
	for num, _ := range m {
		total += num
	}

	fmt.Println(total)
}

func Day5Part2(lines []string) {
	buttons := strings.Split(lines[0], " ")
	for i := range buttons {
		buttons[i] = strings.Trim(buttons[i], "[]")
	}

	combinations = make([][]string, 0)
	seen = make(map[int]bool)
	buttonMash2(buttons, make([]string, 0))

	total := 0
	for num, _ := range seen {
		total += num
	}

	fmt.Println(total)
}

var combinations [][]string
var seen map[int]bool

// permute all length 3 button presses
func buttonMash(buttons []string, curr []string) {
	if len(curr) >= 3 {
		return
	}

	for i := range buttons {
		newCurr := slices.Clone(curr)
		newCurr = append(curr, buttons[i])

		combinations = append(combinations, newCurr)
		buttonMash(buttons, newCurr)
	}
}

func parseCombination(combination []string) int {
	curr := ""

	for _, button := range combination {
		switch {
		case strings.Contains(button, "->"): // replace
			if curr == "" {
				curr = "0"
			}
			from, to, _ := strings.Cut(button, "->")
			curr = strings.ReplaceAll(curr, from, to)

		case strings.Contains(button, "*"): // multiply
			num, err := strconv.Atoi(curr)
			multiplier, _ := strconv.Atoi(button[1:])
			if err == nil {
				num *= multiplier
			}
			curr = strconv.Itoa(num)

		case strings.Contains(button, "/"): // divide
			num, err := strconv.Atoi(curr)
			divider, _ := strconv.Atoi(button[1:])
			if err == nil {
				num /= divider
			}
			curr = strconv.Itoa(num)

		case button == "oct": // octal
			if num, err := strconv.Atoi(curr); err == nil {
				curr = fmt.Sprintf("%o", num)
			}

		case button == "bksp": // backspace
			if len(curr) > 0 {
				curr = curr[:len(curr)-1]
			}

		default:
			curr += button
		}
	}

	result, _ := strconv.Atoi(curr)
	return result
}

// permute all button presses under 4 digits, keep track of seen values to avoid cycles
func buttonMash2(buttons []string, curr []string) {
	for i := range buttons {
		newCurr := slices.Clone(curr)
		newCurr = append(curr, buttons[i])

		// check if this number has been seen or too large, only recurse if not
		num := parseCombination(newCurr)

		if !seen[num] && num < 10000 {
			seen[num] = true
			buttonMash2(buttons, newCurr)
		}
	}
}
