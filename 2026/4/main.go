package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

var colourIndexes map[rune]int = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

const colours = "roygbv"

func solve(line string) (result int) {

	// Solve for edge case where all are ?
	var allQuestionMark bool = true
	for i := 0; i < len(line); i++ {
		if line[i] != '?' {
			allQuestionMark = false
			break
		}
	}
	if allQuestionMark {
		return 1
	}

	var n int = len(line)

	for patLen := 1; patLen < n+1; patLen++ {

		availableSlots := make([]byte, patLen)
		var ok bool = true

		for j := 0; j < len(line); j++ {
			if line[j] == '?' {
				continue
			}

			x := j % patLen
			if availableSlots[x] == 0 {
				availableSlots[x] = line[j]
			} else if availableSlots[x] != line[j] {
				ok = false
				break
			}
		}

		if ok {
			return patLen
		}

	}

	return n
}

func partOne(data []byte) (result int) {

	lines := strings.Split(string(data), "\n")
	for _, v := range lines {
		result += solve(v)
	}

	return
}

func partTwo(data []byte) (result int) {

	var concatenatedString strings.Builder

	for _, v := range data {
		if v != '\n' {
			concatenatedString.WriteByte(v)
		}
	}

	return partOne([]byte(concatenatedString.String()))
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	fmt.Println(partOne(data))
	fmt.Println(partTwo(data))

}
