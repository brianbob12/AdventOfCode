package utils


import (
	"os"
	"path/filepath"
	"strings"
)

// ReadFileLines reads a file and returns a list of strings corresponding to the lines of the file.
// This propagate any os errors
func ReadFileLines(relativeFilePath string) ([]string, error) {
	currentWorkingDirectory, errorGettingWorkingDirectory := os.Getwd()
	if errorGettingWorkingDirectory != nil {
		return nil, errorGettingWorkingDirectory
	}
	absolutePath := filepath.Join(currentWorkingDirectory, relativeFilePath)
	taskData, errorReadingTaskData := os.ReadFile(absolutePath)

	if errorReadingTaskData != nil {
		return nil, errorReadingTaskData
	}

	lines:= strings.Split(string(taskData), "\n")

	return lines, nil
}
