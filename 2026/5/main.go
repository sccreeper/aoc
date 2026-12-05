package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type operationType uint8

const (
	opAppend operationType = iota
	multiply
	divide
	exchange
	octal
	backspace
)

type operation struct {
	op   operationType
	data []byte
}

const digits string = "012346789"

func applyOperation(display string, op operation) string {
	switch op.op {
	case opAppend:
		if display == "0" {
			display = string(op.data[0])
		} else {
			display += string(op.data[0])
		}
	case multiply:
		x, _ := strconv.Atoi(display)
		y, _ := strconv.Atoi(string(op.data[0]))
		z := x * y
		display = strconv.Itoa(z)
	case divide:
		x, _ := strconv.Atoi(display)
		y, _ := strconv.Atoi(string(op.data[0]))
		z := x / y
		display = strconv.Itoa(z)
	case exchange:
		display = strings.ReplaceAll(display, string(op.data[0]), string(op.data[1]))
		x, _ := strconv.Atoi(display)
		display = strconv.Itoa(x)
	case octal:
		x, _ := strconv.Atoi(display)
		display = strconv.FormatInt(int64(x), 8)
	case backspace:
		if len(display) == 1 || display == "0" {
			display = "0"
		} else {
			display = display[:len(display)-1]
		}
	}

	return display
}

func solvePartOne(buttons []operation, start string, maxPresses int) map[int]struct{} {

	uniqueNumbers := make(map[int]struct{}, 0)

	var dfs func(value string, presses int)
	dfs = func(value string, presses int) {

		x, _ := strconv.Atoi(value)
		uniqueNumbers[x] = struct{}{}

		if presses == maxPresses {
			return
		}

		for _, v := range buttons {

			dfs(applyOperation(value, v), presses+1)

		}

	}

	dfs(start, 0)
	return uniqueNumbers

}

func parse(data []byte) []operation {

	operationStrings := strings.Split(string(data), " ")
	operations := make([]operation, 0, len(operationStrings))

	for _, v := range operationStrings {

		v = strings.ReplaceAll(v, "[", "")
		v = strings.ReplaceAll(v, "]", "")

		if v[0] == '*' {
			operations = append(operations, operation{
				multiply,
				[]byte{v[1]},
			})

		} else if v[0] == '/' {
			operations = append(operations, operation{
				divide,
				[]byte{v[1]},
			})
		} else if len(v) >= 4 && v[1] == '-' {
			operations = append(operations, operation{
				exchange,
				[]byte{v[0], v[3]},
			})
		} else if v[0] == 'o' {
			operations = append(operations, operation{
				octal,
				[]byte{},
			})
		} else if v[0] == 'b' {
			operations = append(operations, operation{
				backspace,
				[]byte{},
			})
		} else {
			operations = append(operations, operation{
				opAppend,
				[]byte{v[0]},
			})
		}

	}

	return operations

}

func partOne(data []byte) (result int) {

	operations := parse(data)
	uniqueNumbers := solvePartOne(operations, "0", 3)

	for numKey := range uniqueNumbers {
		result += numKey
	}

	return
}

func solvePartTwo(buttons []operation, start string) map[int]struct{} {

	uniqueNumbers := make(map[int]struct{}, 0)

	var dfs func(value string)
	dfs = func(value string) {

		x, _ := strconv.Atoi(value)

		if _, ok := uniqueNumbers[x]; ok {
			return
		}

		uniqueNumbers[x] = struct{}{}

		for _, v := range buttons {

			newValue := applyOperation(value, v)

			if len(newValue) > 4 {
				continue
			} else {
				dfs(newValue)
			}

		}

	}

	dfs(start)
	return uniqueNumbers

}

func partTwo(data []byte) (result int) {

	operations := parse(data)
	uniqueNumbers := solvePartTwo(operations, "0")

	for numKey := range uniqueNumbers {
		result += numKey
	}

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
