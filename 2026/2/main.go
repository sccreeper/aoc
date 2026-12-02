package main

import (
	"fmt"
	"io"
	"os"
)

const waypoints = "roygbv"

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

func partTwo(data []int) (result int) {
	return
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	fmt.Println(partOne(data))
	// fmt.Println(partTwo(processedInput))

}
