package day1

import (
	"errors"
	"strconv"
)

// ReadLine Reads a line of the input and converts it to a integer direction.
// Right is positive, left is negative.
// This function will panic if the input does not fit the format /^[RL]\d+$
func ReadLine(line string) int{
	errorToThrowIfInvalid := errors.New("Input \""+line+"\" does not match the expected format: /^[RL]\\d+$")

	if  len(line) < 2 {
		panic(errorToThrowIfInvalid)
	}
	firstCharacter := line[0]
	restOfLine := line[1:]
	number, errorConvertingToInt:= strconv.Atoi(restOfLine)
	if errorConvertingToInt != nil {
		panic(errorToThrowIfInvalid)
	}
	if firstCharacter == 'R' {
		return number
	}
	if firstCharacter == 'L' {
		return -number
	}
	panic(errorToThrowIfInvalid)
}
