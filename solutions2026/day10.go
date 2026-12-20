package solutions2026

import (
	"fmt"
)

// input is a series of rectangles with empty lines sperating them, bounded by ### so we dont need to check bounds
// init idea can just do a multi-start BFS (leetcode "walls and gates") style, but looking at input it looks like each robot has its
// own completly partiotioned wall, so we can just run BFS from each "S"! there is one very large grid at the end...
func Day10Part1(lines []string) {
	gridLower := 0
	ans := 1

	for i, line := range lines {
		if line == "" {
			ans *= getAllBFS(lines[gridLower:i])
			gridLower = i + 1 // skip line
		}
	}
	//last grid
	ans *= getAllBFS(lines[gridLower:])

	fmt.Println(ans)
}

// part 2 will have us broadcast commands to all robots simultaneously within one group
// one unique property the input is every path looks like a 1-square qide tunnel/path, this elimnates multiple paths thaking the same dist
// what does a brute force look like here? well for each square in the input there at most 2 "next" nodes because of the non-open grid layout
// if we take every valid path from S -> @, can we
func getAllBFS(grid []string) int {
	gridTotal := 0 // region cost is the SUM of each robot's moves

	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 'S' {
				gridTotal += Day10BFS(grid, Point{i, j})
			}
		}
	}

	return gridTotal
}

func Day10BFS(grid []string, start Point) int {
	visited := map[Point]int{}
	visited[start] = 0
	queue := []Point{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, dir := range []Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			next := Point{curr.y + dir.y, curr.x + dir.x}
			if grid[next.y][next.x] == '.' && visited[next] == 0 {
				queue = append(queue, next)
				visited[next] = visited[curr] + 1
			}

			// check for finish
			if grid[next.y][next.x] == '@' {
				return visited[curr] + 1
			}
		}
	}

	return -1
}

// part 2 will have us broadcast commands to all robots simultaneously within one group
// brute force too long also its hard to terminate search, we can use A* where hueristic is max dist to S on any sub-grid
// state is a list of all points we have currently + num steps it took to get there.
func Day10Part2(lines []string) {
	gridLower := 0
	ans := 1

	for i, line := range lines {
		if line == "" {
			ans *= solve(lines[gridLower:i])
			gridLower = i + 1 // skip line
		}
	}
	//last grid
	ans *= solve(lines[gridLower:])

	fmt.Println(ans)
}

func solve(grid []string) int {
	bots, distToFinish := prefill(grid)
	n := len(bots)
	start := botsToState(bots)

	var pq BucketQueue[State]
	best := map[State]int{} // best known g (steps taken) for each state
	best[start] = 0

	//push init
	pq.Push(start, getHueristic(distToFinish, start, n)) // priority is f = steps + hueristic

	for pq.Len() > 0 {
		//pop
		curr, f, _ := pq.Pop()
		steps := best[curr]

		// stale entry
		if f != steps+getHueristic(distToFinish, curr, n) {
			continue
		}

		//check if complete
		if finished(n, curr, grid) {
			fmt.Println("group", n, "steps:", steps)
			return steps
		}

		// for all robots in group get all 4 LRUD sets of state
		nextStates := getNextStates(n, curr, grid)

		// add them to pq only if we havent beat steps (per state) before
		for _, next := range nextStates {
			bestInState, ok := best[next]
			if !ok || steps+1 < bestInState {
				best[next] = steps + 1
				pq.Push(next, steps+1+getHueristic(distToFinish, next, n))
			}
		}
	}

	return -1
}

type State [12]Point // location of all bots; slots n..11 stay {0,0}

var dirs = [4]Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func getNextStates(n int, state State, grid []string) [4]State {
	var next [4]State
	for d, dir := range dirs {
		ns := state
		for i := 0; i < n; i++ {
			p := Point{state[i].y + dir.y, state[i].x + dir.x}
			if grid[p.y][p.x] != '#' {
				ns[i] = p // otherwise the bot stays put
			}
		}
		next[d] = ns
	}
	return next
}

func botsToState(bots []Point) State {
	state := [12]Point{}
	for i := range bots {
		state[i] = bots[i]
	}
	return state
}

func getHueristic(dists map[Point]int, state State, n int) int {
	ans := 0
	for i := 0; i < n; i++ {
		ans = max(ans, dists[state[i]])
	}
	return ans
}

func prefill(grid []string) ([]Point, map[Point]int) {
	gridTotal := 0 // region cost is the SUM of each robot's moves
	visited := map[Point]int{}
	startingPoints := []Point{}

	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 'S' { // we're going backwards so for each valid square we know dist to shelter
				gridTotal += PrefillBFS(grid, Point{i, j}, visited)
			}

			if grid[i][j] == '@' { // @ is the robot, woops
				startingPoints = append(startingPoints, Point{i, j})
			}
		}
	}

	return startingPoints, visited
}

func PrefillBFS(grid []string, start Point, visited map[Point]int) int {
	visited[start] = 0
	queue := []Point{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, dir := range []Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			next := Point{curr.y + dir.y, curr.x + dir.x}
			_, seen := visited[next]
			if (grid[next.y][next.x] == '.' || grid[next.y][next.x] == '@') && !seen {
				queue = append(queue, next)
				visited[next] = visited[curr] + 1
			}
		}
	}

	return -1
}

func finished(n int, bots State, grid []string) bool {
	done := true
	for i := range n {
		if grid[bots[i].y][bots[i].x] != 'S' {
			done = false
		}
	}
	return done
}

type BucketQueue[T any] struct {
	buckets [][]T
	cur     int // lowest bucket that may be non-empty
	size    int
}

func (q *BucketQueue[T]) Push(item T, priority int) {
	for priority >= len(q.buckets) {
		q.buckets = append(q.buckets, nil)
	}
	q.buckets[priority] = append(q.buckets[priority], item)
	if priority < q.cur {
		q.cur = priority
	}
	q.size++
}

func (q *BucketQueue[T]) Pop() (item T, priority int, ok bool) {
	if q.size == 0 {
		return item, 0, false
	}
	for len(q.buckets[q.cur]) == 0 {
		q.cur++
	}
	b := q.buckets[q.cur]
	item = b[len(b)-1]
	q.buckets[q.cur] = b[:len(b)-1]
	q.size--
	return item, q.cur, true
}

func (q *BucketQueue[T]) Len() int { return q.size }
