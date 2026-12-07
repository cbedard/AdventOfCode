package solutions2026

import (
	"fmt"
	"slices"
	"strconv"
)

type Record struct {
	id, value int
}

func Day1Part1(lines []string) {
	m := make(map[int]int)

	for i := range lines {
		num, _ := strconv.Atoi(lines[i])
		m[num]++
	}

	arr := make([]Record, 0)
	for k, v := range m {
		arr = append(arr, Record{k, v})
	}

	slices.SortFunc(arr, func(a, b Record) int {
		return b.value - a.value // descending
	})

	fmt.Println(arr[0].id * arr[1].id * arr[2].id)
	// part 2
	n := len(arr) - 1
	fmt.Println(arr[n].id * arr[n-1].id * arr[n-2].id)
}
