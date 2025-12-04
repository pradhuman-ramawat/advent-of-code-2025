package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func checkNeighbours(input [][]string, i int, j int) bool {
	count := 0

	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			if x == 0 && y == 0 {
				continue
			}
			neighbourX := i + x
			neighbourY := j + y
			if neighbourX >= 0 && neighbourX < len(input) && neighbourY >= 0 && neighbourY < len(input[i]) && input[neighbourX][neighbourY] == "@" {
				count += 1
			}
		}
	}

	if count < 4 {
		return true
	}
	return false
}

func main() {
	file, err := os.Open("./q4/q4input.txt")
	if err != nil {
		fmt.Println("Error Opening File", err)
	}

	scanner := bufio.NewScanner(file)
	var input [][]string

	for scanner.Scan() {
		line := scanner.Text()
		chars := strings.Split(line, "")
		input = append(input, chars)
	}

	ans := 0
	for true {
		flag := false
		newInput := input
		for i := 0; i < len(input); i++ {
			for j := 0; j < len(input[i]); j++ {
				if input[i][j] == "@" && checkNeighbours(newInput, i, j) {
					flag = true
					input[i][j] = "."
					ans += 1
				}
			}
		}
		if flag == false {
			break
		}
	}
	fmt.Println(ans)
}
