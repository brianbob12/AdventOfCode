package day2

import (
	"errors"
	"strconv"
	"strings"
)

// ReadRange Reads a line of the input and converts it to two integers representing the range
// Returns (start of range, end of range)
// Both the start and end are included in the range
// This function will panic under the following circumstances
// - If the input does not fit the format /^\d+-\d+$
// - If the start of the range is larger than the end of the range
func ReadRange(line string)(int, int){
	errorToThrowIfInvalid := errors.New("Input \""+line+"\" does not match the expected format: /^\\d+-\\d+$")

	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		panic(errorToThrowIfInvalid)
	}
	firstPartAsString := parts[0]
	secondPartAsString := parts[1]

	firstPartAsInt, errorConvertingFirstPartToInt := strconv.Atoi(firstPartAsString)
	if errorConvertingFirstPartToInt != nil {
		panic(errorToThrowIfInvalid)
	}

	secondPartAsInt, errorConvertingSecondPartToInt := strconv.Atoi(secondPartAsString)
	if errorConvertingSecondPartToInt != nil {
		panic(errorToThrowIfInvalid)
	}

	if firstPartAsInt > secondPartAsInt {
		panic(errors.New("Input \""+line+"\" is an invlaid range. The start exceeds the end."))
	}

	return firstPartAsInt, secondPartAsInt
}
