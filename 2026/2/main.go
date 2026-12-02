package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const waypoints = "roygbv"
const waypointsOptimal = "rvbgyo"

func partOne(data []byte) (result int) {

	var currentPosition int = 0

	for _, v := range data {

		var distance int

		for true {

			distance++
			currentPosition++

			if currentPosition >= len(waypoints) {
				currentPosition = 0
			}

			if waypoints[currentPosition] == v {
				break
			}

		}

		result += distance

	}

	return
}

func partTwo(data []byte) (result int) {

	var totals map[byte]int = make(map[byte]int)

	for _, v := range data {
		totals[v]++
	}

	var interimResult strings.Builder

	for _, v1 := range waypointsOptimal {

		if v2, ok := totals[byte(v1)]; ok {

			for range v2 {
				interimResult.WriteString(string(v1))
			}
		}

	}

	return partOne([]byte(interimResult.String()))
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	fmt.Println(partOne(data))
	fmt.Println(partTwo(data))

}
