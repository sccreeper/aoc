package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func partOne(data []byte) (result int) {

	var grid map[int][]int = make(map[int][]int)

	// Firstly, create the grid

	lines := strings.SplitSeq(string(data), "\n")

	for l := range lines {

		first, _, _ := strings.Cut(l, "-")
		after := strings.Split(l, "-")[1]

		connections := strings.Split(after, ",")

		key, _ := strconv.Atoi(first)

		if _, ok := grid[key]; !ok {
			grid[key] = make([]int, 0, len(after))
		}

		for _, c := range connections {

			x, _ := strconv.Atoi(c)

			if !slices.Contains(grid[key], x) {
				grid[key] = append(grid[key], x)
			}

			if _, ok := grid[x]; !ok {
				grid[x] = make([]int, 0)
			}

			if !slices.Contains(grid[x], key) {
				grid[x] = append(grid[x], key)
			}

		}

	}

	var gridSize int = int(math.Sqrt(float64(len(grid))))

	fmt.Printf("Grid size: %d\n", gridSize)

	// Find corners

	var corners []int = make([]int, 0, 4)

	for k := range grid {

		if len(grid[k]) == 2 {
			corners = append(corners, k)
		}

	}

	// Find the "top edge"
	var currentItem int = grid[corners[0]][0]
	var topEdge []int = []int{corners[0]}
	var cornerFound bool = false

	for !cornerFound {

		topEdge = append(topEdge, currentItem)
		currentConnections := grid[currentItem]

		for _, v := range currentConnections {

			if slices.Contains(topEdge, v) {
				continue
			} else if len(grid[v]) == 3 {
				currentItem = v
				break
			} else if len(grid[v]) == 2 {
				topEdge = append(topEdge, v)
				cornerFound = true
				break
			}

		}

	}

	used := make(map[int]bool)
	for _, v := range topEdge {
		used[v] = true
	}

	// Then find each row below

	rows := [][]int{topEdge}
	startingPoints := []int{topEdge[0]}

	for i := 1; i < gridSize; i++ {

		// Figure out starting point
		// Won't be in startingPoints, or equal to the previousRow[1]
		var currentPoint int
		for _, v := range grid[startingPoints[i-1]] {

			if slices.Contains(startingPoints, v) {
				continue
			} else if v == rows[i-1][1] {
				continue
			} else {
				currentPoint = v
			}

		}
		used[currentPoint] = true
		newRow := []int{currentPoint}

		for j := 1; j < gridSize; j++ {

			for _, v := range grid[newRow[j-1]] {

				if !used[v] && slices.Contains(grid[v], rows[i-1][j]) {
					newRow = append(newRow, v)
					used[v] = true
					break
				}

			}

		}

		rows = append(rows, newRow)
		startingPoints = append(startingPoints, newRow[0])

	}

	result = rows[gridSize/2][gridSize/2]

	return
}

func partTwo(data []byte) (result int) {

	return
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	t := time.Now()
	fmt.Println(partOne(data))
	fmt.Printf("Part 1: %fs %dms %dus\n", time.Since(t).Seconds(), time.Since(t).Milliseconds(), time.Since(t).Microseconds())
	t = time.Now()
	fmt.Println(partTwo(data))
	fmt.Printf("Part 2: %fs %dms %dus\n", time.Since(t).Seconds(), time.Since(t).Milliseconds(), time.Since(t).Microseconds())

}
