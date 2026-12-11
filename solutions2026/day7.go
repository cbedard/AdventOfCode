package solutions2026

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// input formats
// WDWN is between FBSD and BTJJ
// RNQ is +128,-118 from NPS
// TGDC is at 10285,15041
// topological sort is an idea... could we get away with just doing 3 passes "at", "from", "between"?
// well we could have from XYZ where XYZ wasnt at but declared as between 2 points
// we could keep on iterating until 0 nodes missed or SHOVEL was processed. 800 lines squared not bad, easier to implement than topo sort.
func Day7Part1(lines []string) {
	coords := map[string]Point{}

loop1:
	for range 100000 { // 800^2 is 640k so 1M should always be enough
		for i := range lines {
			line := strings.Split(lines[i], " ")

			src := line[0]
			if _, ok := coords[src]; ok {
				continue
			}

			if line[2] == "at" {
				coordStr := strings.Split(line[3], ",")
				y, _ := strconv.Atoi(coordStr[0])
				x, _ := strconv.Atoi(coordStr[1])
				coords[src] = Point{y, x}

			} else if line[2] == "between" {
				// only process if prereq have been processed
				node1, ok1 := coords[line[3]]
				node2, ok2 := coords[line[5]]

				if ok1 && ok2 {
					coords[src] = Point{mid(node1.y, node2.y), mid(node1.x, node2.x)}

					if src == "SHOVEL" {
						break loop1
					}
				}
			} else {
				// FROM, only process if we have prereq
				from, ok := coords[line[4]]

				if ok {
					coordStr := strings.Split(line[2], ",")
					dy, _ := strconv.Atoi(coordStr[0])
					dx, _ := strconv.Atoi(coordStr[1])

					coords[src] = Point{from.y + dy, from.x + dx}
				}
			}
		}
	}
	fmt.Println("SHOVEL:", coords["SHOVEL"])
}

func mid(a, b int) int {
	return a + (b-a)/2
}

func Day7Part2(lines []string) {
	rows := []map[string]float64{}
	for _, line := range lines {
		words := strings.Fields(line)
		row := map[string]float64{}

		// at: S = p    between: 2S - A - B = 0    from: S - F = d
		switch words[2] {
		case "at":
			row[words[0]] = 1
			row["x"], row["y"] = parsePair(words[3])
		case "between":
			row[words[0]], row[words[3]], row[words[5]] = 2, -1, -1
		default:
			row[words[0]], row[words[4]] = 1, -1
			row["x"], row["y"] = parsePair(words[2])
		}
		rows = append(rows, row)
	}

	// Gauss-Jordan: each row claims one pivot name and eliminates it from every other row
	for i, pivotRow := range rows {
		pivot := ""
		for name, coef := range pivotRow {
			if coef != 0 && name != "x" && name != "y" {
				pivot = name
				break
			}
		}
		if pivot == "" {
			continue
		}

		for j, row := range rows {
			if factor := row[pivot] / pivotRow[pivot]; j != i && factor != 0 {
				for name, coef := range pivotRow {
					row[name] -= factor * coef
				}
			}
		}
	}

	solve := func(name string) [2]int {
		for _, row := range rows {
			if coef := row[name]; coef != 0 {
				return [2]int{int(math.Round(row["x"] / coef)), int(math.Round(row["y"] / coef))}
			}
		}
		return [2]int{}
	}

	fmt.Println("X:", solve("X"))
}

func parsePair(s string) (float64, float64) {
	a, b, _ := strings.Cut(s, ",")
	x, _ := strconv.ParseFloat(a, 64)
	y, _ := strconv.ParseFloat(b, 64)
	return x, y
}
