package main

import (
	"fmt"
	"io"
	"os"
)

func partOne(data []byte) (result int) {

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

	fmt.Println(partOne(data))
	fmt.Println(partTwo(data))

}
