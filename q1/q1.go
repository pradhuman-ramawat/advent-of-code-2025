package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func rotateDial(rotation string, start int) int {
	pos := start
	intRotation, err := strconv.Atoi(rotation[1:])
	intRotation = intRotation % 100
	if err != nil {
		fmt.Println("Error converting string to int:", err)
	}
	if rotation[0] == 'L' {
		pos -= intRotation
		pos = (pos + 100) % 100
		return pos
	} else {
		pos += intRotation
		pos = pos % 100
		return pos
	}
}

func rotateDialTwo(rotation string, start int) (int, int) {
	pos := start
	intRotation, err := strconv.Atoi(rotation[1:])
	if err != nil {
		fmt.Println("Error converting string to int:", err)
	}
	count := intRotation / 100
	intRotation = intRotation % 100
	if rotation[0] == 'L' {
		if pos != 0 && intRotation != 0 && intRotation > pos {
			count += 1
		}
		pos -= intRotation
		pos = (pos + 100) % 100
	} else {
		if pos != 0 && intRotation != 0 && pos+intRotation > 100 {
			count += 1
		}
		pos += intRotation
		pos = pos % 100
	}

	return pos, count
}

func main() {
	file, err := os.Open("./q1/q1input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	finalAns := 0
	pos := 50

	for scanner.Scan() {
		line := scanner.Text()
		var count int
		// * Part A
		// pos = rotateDial(line, pos)

		// * Part B
		pos, count = rotateDialTwo(line, pos)
		finalAns += count

		if pos == 0 {
			finalAns += 1
		}
	}
	fmt.Println(finalAns)
}
