package main

import (
	"AOC/solutions2026"
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {
	file, err := os.Open("/Users/cbedard/Documents/AoCInput/day5.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := make([]string, 0)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	start := time.Now()
	solutions2026.Day5Part2(lines)
	fmt.Println("Wall time:", time.Since(start))
}
