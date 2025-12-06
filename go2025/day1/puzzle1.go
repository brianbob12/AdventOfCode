package day1

import (
	"fmt"
	"os"
	"strings"
	"path/filepath"
	"github.com/brianbob12/AdventOfCode/go2025/utils"
)

const (
	dialStartingPoint =  50
	dialLimit = 100
)



func Puzzle1(){
	relativePath := "day1/puzzle1Input.txt"
	currentWorkingDirectory, errorGettingWorkingDirectory := os.Getwd()
	utils.Check(errorGettingWorkingDirectory)
	absolutePath := filepath.Join(currentWorkingDirectory, relativePath)
	taskData, errorReadingTaskData := os.ReadFile(absolutePath)
	utils.Check(errorReadingTaskData)

	lines:= strings.Split(string(taskData), "\n")

	timesHitZero := 0
	dialPoint := dialStartingPoint

	for _, line := range lines {
		if line == "" {
			continue
		}

		dialPoint += ReadLine(line)
		dialPoint %= dialLimit

		if dialPoint == 0 {
			timesHitZero += 1
		}
	}

	fmt.Printf("Times hit zero: %d", timesHitZero)
	fmt.Println()
	fmt.Printf("Total lines: %d", len(lines))
	fmt.Println()
}
