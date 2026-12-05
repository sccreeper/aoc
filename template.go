package main

import (
	"fmt"
	"io"
	"os"
	"time"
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

	t := time.Now()
	fmt.Println(partOne(data))
	fmt.Printf("Part 1: %fs %dms %dus\n", time.Since(t).Seconds(), time.Since(t).Milliseconds(), time.Since(t).Microseconds())
	t = time.Now()
	fmt.Println(partTwo(data))
	fmt.Printf("Part 2: %fs %dms %dus\n", time.Since(t).Seconds(), time.Since(t).Milliseconds(), time.Since(t).Microseconds())

}
