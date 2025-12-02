package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func repeatedString(number int) bool {
	str := strconv.Itoa(number)
	if len(str)%2 == 1 {
		return false
	}
	return strings.Compare(str[:(len(str)/2)], str[len(str)/2:]) == 0
}

func repeatedStringTwo(number int) bool {
	str := strconv.Itoa(number)

	for substrLen := 1; substrLen <= len(str)/2; substrLen++ {
		if len(str)%substrLen == 0 {
			instances := len(str) / substrLen
			valid := true
			for i := 0; i < instances-1; i++ {
				startIdx := i * substrLen
				midIdx := (i + 1) * substrLen
				endIdx := (i + 2) * substrLen
				if strings.Compare(str[startIdx:midIdx], str[midIdx:endIdx]) != 0 {
					valid = false
					break
				}
			}
			if valid {
				return true
			}
		}
	}
	return false
}

func main() {
	file, err := os.Open("./q2/q2input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		sum := 0
		line := scanner.Text()
		for _, ranges := range strings.Split(line, ",") {
			start, err := strconv.Atoi(strings.Split(ranges, "-")[0])
			if err != nil {
				fmt.Println("Error converting string to int:", err)
			}
			end, err := strconv.Atoi(strings.Split(ranges, "-")[1])
			if err != nil {
				fmt.Println("Error converting string to int:", err)
			}

			for i := start; i <= end; i++ {
				if repeatedStringTwo(i) {
					sum += i
				}
			}
		}
		fmt.Println(sum)
	}
}
