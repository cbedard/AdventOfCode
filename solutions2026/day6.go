package solutions2026

import (
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	y, x int
}

// the light in the middle of the grid must have 4 connections
// a diagonal node has 2, edge nodes have 3
// an edge node should be able to DFS to all 4 edges in exaclty the same time (grid is square)
// keep track of which nodes are corners, DFS should walk the all 4 corners in the same amount of steps from the middle
func Day6(lines []string) {
	// square has 1600 nodes
	adj := make(map[int][]int)
	for i := range lines {
		line := strings.Split(lines[i], "-")
		src, _ := strconv.Atoi(line[0])

		dests := strings.Split(line[1], ",")
		for _, destStr := range dests {
			dest, _ := strconv.Atoi(destStr)

			adj[src] = append(adj[src], dest)
			adj[dest] = append(adj[dest], src)
		}
	}

	// find the 4 diagonal nodes
	diags := []int{}
	for node, edge := range adj {
		if len(edge) == 2 {
			diags = append(diags, node)
		}
	}

	// Part 1
	// since there are 1600 nodes we expect the dfs to take 20 steps (manhattan) to all corners
	// Part 2: give the nodes arbitaray coords based on the first 2 diags, we rotate later
	coords := map[int]Point{}

	for src := range adj {
		visited := BFS(src, adj)

		d1 := visited[diags[0]]
		d2 := visited[diags[1]]
		d3 := visited[diags[2]]
		d4 := visited[diags[3]]

		coords[src] = Point{(d1 - d2 + 39) / 2, (d1 + d2 - 39) / 2}

		if d1 == d2 && d2 == d3 && d3 == d4 {
			fmt.Println(src, d1)
		}
	}

	// Part 2
	// we have coordinates using 2 arbitrary corners, could be rotated 90,180,270 or flipped + all of that
	// real coords of the anchors, and their local (arbitrary orientation) coords
	g1, g2 := Point{x: 47, y: 30}, Point{x: 29, y: 59}
	l1, l2, l3, l := coords[1], coords[2], coords[3], coords[2026]

	// light 1 -> light 2 is (-18, +29) in real coords. since 18 != 29, the same step in
	// local coords tells us the orientation directly
	if Abs(l2.x-l1.x) != Abs(g2.x-g1.x) {
		l1.x, l1.y = l1.y, l1.x
		l2.x, l2.y = l2.y, l2.x
		l3.x, l3.y = l3.y, l3.x
		l.x, l.y = l.y, l.x
	}

	// if an axis's step points the opposite way in local coords, that axis is flipped
	sx, sy := 1, 1
	if l2.x-l1.x != g2.x-g1.x {
		sx = -1
	}
	if l2.y-l1.y != g2.y-g1.y {
		sy = -1
	}

	fmt.Println("2026:", g1.x+sx*(l.x-l1.x), g1.y+sy*(l.y-l1.y))
}

func BFS(src int, adj map[int][]int) map[int]int {
	visited := map[int]int{src: 0}
	queue := []int{src}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range adj[curr] {
			if _, seen := visited[next]; !seen {
				visited[next] = visited[curr] + 1
				queue = append(queue, next)
			}
		}
	}
	return visited
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
