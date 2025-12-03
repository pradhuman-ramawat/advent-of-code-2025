package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func findBiggestBatteries(line string) int {
	max := 0
	for i := 0; i < len(line); i++ {
		for j := i + 1; j < len(line); j++ {
			batteries, err := strconv.Atoi(string(line[i]) + string(line[j]))
			if err != nil {
				fmt.Println("Error casting to int")
			}
			if batteries > max {
				max = batteries
			}
		}
	}
	return max
}

func memo(line string, idx int, picks int, dp [][]string) string {
	//Base Case
	if idx >= len(line) || picks > len(line)-idx {
		return ""
	}
	if picks == 0 {
		return ""
	}

	var err error

	if dp[idx][picks] != "" {
		return dp[idx][picks]
	}

	//Take
	take := string(line[idx]) + memo(line, idx+1, picks-1, dp)
	takeInt := 0
	if take != "" {
		takeInt, err = strconv.Atoi(take)
		if err != nil {
			fmt.Println("Error casting to int", err)
		}
	}

	//Not Take
	notTake := memo(line, idx+1, picks, dp)
	notTakeInt := 0
	if notTake != "" {
		notTakeInt, err = strconv.Atoi(notTake)
		if err != nil {
			fmt.Println("Error casting to int", err)
		}
	}

	if takeInt > notTakeInt {
		dp[idx][picks] = take
		return take
	}
	dp[idx][picks] = notTake
	return notTake
}

func main() {
	file, err := os.Open("./q3/q3input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	sum := 0
	for scanner.Scan() {
		line := scanner.Text()
		lineLen := len(line)
		dp := make([][]string, lineLen)
		for i := range dp {
			dp[i] = make([]string, 13)
		}

		//Part 1
		//num, err := strconv.Atoi(memo(line, 0, 12, dp))
		//Part 2
		num, err := strconv.Atoi(memo(line, 0, 12, dp))
		if err != nil {
			fmt.Println("Error casting to int", err)
		}
		fmt.Println(num)
		sum += num
	}
	fmt.Println(sum)
}
