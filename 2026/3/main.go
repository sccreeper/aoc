package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func getXY(x int, y int, data []string) byte {

	if x < 0 || y < 0 || y >= len(data) || x >= len(data[0]) {
		return 0
	} else {
		return data[y][x]
	}

}

func absInt(a int) int {

	if a < 0 {
		return a * -1
	} else {
		return a
	}

}

func partOne(data []byte) (result int) {

	lines := strings.Split(string(data), "\n")
	result = 0

	for y := 0; y < len(lines); y++ {
		for x := 0; x < len(lines[0]); x++ {

			if getXY(x, y, lines) == '#' {
				for currentCol := x + 1; currentCol < len(lines[0]); currentCol++ {

					// TR, BL, BR
					if getXY(currentCol, y, lines) == '#' && getXY(x, y+(currentCol-x), lines) == '#' && getXY(currentCol, y+(currentCol-x), lines) == '#' {

						result++

					}
				}
			}

		}
	}

	return
}

func partTwo(data []byte) (result int) {

	lines := strings.Split(string(data), "\n")
	result = 0

	for y := 0; y < len(lines); y++ {
		for x := 0; x < len(lines[0]); x++ {

			if getXY(x, y, lines) == '#' {

				for currentCol := 1; currentCol < len(lines[0]); currentCol++ {
					for currentRow := 0; currentRow < len(lines); currentRow++ {

						var topRightXOffset int = currentCol
						var topRightYOffset int = currentRow
						var bottomRightXOffset int = topRightXOffset - currentRow
						var bottomRightYOffset int = topRightYOffset + currentCol
						var bottomLeftXOffset int = bottomRightXOffset - currentCol
						var bottomLeftYOffset = bottomRightYOffset - currentRow

						if getXY(x+topRightXOffset, y+topRightYOffset, lines) == '#' && getXY(x+bottomRightXOffset, y+bottomRightYOffset, lines) == '#' && getXY(x+bottomLeftXOffset, y+bottomLeftYOffset, lines) == '#' {
							result++
						}

					}
				}
			}

		}
	}

	return
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	fmt.Println(partOne(data))
	fmt.Println(partTwo(data))

}
