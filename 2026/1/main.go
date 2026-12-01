package main

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
)

func getIntegerFrequencies(data []int) (result [][2]int) {

	mostCommon := make(map[int]int, 0)

	for _, v := range data {
		mostCommon[v]++
	}

	// get 3 highest values

	result = make([][2]int, 0)
	for v := range mostCommon {
		result = append(result, [2]int{v, mostCommon[v]})
	}

	slices.SortFunc(result, func(a [2]int, b [2]int) int { return cmp.Compare(a[1], b[1]) })
	return

}

func partOne(data []int) (result int) {

	integerFreqs := getIntegerFrequencies(data)

	slices.Reverse(integerFreqs)

	return integerFreqs[0][0] * integerFreqs[1][0] * integerFreqs[2][0]
}

func partTwo(data []int) (result int) {

	integerFreqs := getIntegerFrequencies(data)
	return integerFreqs[0][0] * integerFreqs[1][0] * integerFreqs[2][0]

}

func processInput(input []byte) (result []int) {

	var accumulator string = ""
	result = make([]int, 0)

	for _, v := range input {

		if v == '\n' {

			i, _ := strconv.Atoi(accumulator)
			result = append(result, i)
			accumulator = ""

		} else {
			accumulator += string(v)
		}

	}

	return

}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	processedInput := processInput(data)

	fmt.Println(partOne(processedInput))
	fmt.Println(partTwo(processedInput))

}
