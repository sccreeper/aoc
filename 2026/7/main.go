package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type locationPos uint8

const (
	isAt locationPos = iota
	isXYFrom
	isBetween
)

type location struct {
	t    locationPos
	name string
	data []string
}

func absInt(a int) int {
	if a < 0 {
		return a * -1
	} else {
		return a
	}
}

func solve(data []byte, target string) (result map[string][2]int) {

	lines := strings.Split(string(data), "\n")
	linesParsed := make([]location, 0, len(lines))

	for _, v := range lines {

		if strings.Contains(v, "at") {
			l := strings.Split(strings.ReplaceAll(v, "is at ", ""), " ")
			linesParsed = append(linesParsed, location{
				t:    isAt,
				name: l[0],
				data: []string{l[1]},
			})

		} else if strings.Contains(v, "from") {
			l := strings.Split(v, " ")
			linesParsed = append(linesParsed, location{
				t:    isXYFrom,
				name: l[0],
				data: []string{l[2], l[len(l)-1]},
			})

		} else if strings.Contains(v, "between") {
			l := strings.Split(v, " ")
			linesParsed = append(linesParsed, location{
				t:    isBetween,
				name: l[0],
				data: []string{l[3], l[len(l)-1]},
			})
		} else {
			panic("unrecognised line")
		}

	}

	result = make(map[string][2]int)

	var stillHasUnknown bool = true
	for stillHasUnknown {

		if _, ok := result[target]; ok {
			return result
		}

		stillHasUnknown = false

		for _, v := range linesParsed {

			switch v.t {
			case isAt:
				if _, ok := result[v.name]; ok {
					continue
				} else {
					coords := strings.Split(v.data[0], ",")
					x, _ := strconv.Atoi(coords[0])
					y, _ := strconv.Atoi(coords[1])
					result[v.name] = [2]int{x, y}
				}
			case isXYFrom:
				if _, ok := result[v.name]; ok {
					continue
				} else if _, ok := result[v.data[1]]; !ok {
					stillHasUnknown = true
					continue
				} else {

					coords := strings.Split(v.data[0], ",")
					x, _ := strconv.Atoi(coords[0][1:])
					y, _ := strconv.Atoi(coords[1][1:])
					if coords[0][0] == '-' {
						x *= -1
					}
					if coords[1][0] == '-' {
						y *= -1
					}

					result[v.name] = [2]int{result[v.data[1]][0] + x, result[v.data[1]][1] + y}

				}
			case isBetween:
				if _, ok := result[v.name]; ok {
					continue
				} else if _, ok := result[v.data[0]]; !ok {
					stillHasUnknown = true
					continue
				} else if _, ok := result[v.data[1]]; !ok {
					stillHasUnknown = true
					continue
				} else {

					x := (result[v.data[0]][0] + result[v.data[1]][0]) / 2
					y := (result[v.data[0]][1] + result[v.data[1]][1]) / 2

					result[v.name] = [2]int{x, y}

				}
			}

		}

	}

	return

}

func partOne(data []byte) (result string) {
	locations := solve(data, "SHOVEL")
	return fmt.Sprintf("SHOVEL is at %d,%d", locations["SHOVEL"][0], locations["SHOVEL"][1])
}

func partTwo(data []byte) (result string) {
	locations := solve(data, "X")
	return fmt.Sprintf("X is at %d,%d", locations["X"][0], locations["X"][1])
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
