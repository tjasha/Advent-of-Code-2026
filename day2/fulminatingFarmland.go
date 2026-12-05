package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile("data.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data))
	stepCount := calculateSteps(data)
	fmt.Println("TOTAL: ", stepCount)

	rearangedData := rearangeCommands(data)
	fmt.Println(string(rearangedData))
	fmt.Println("MAX STEPS: ", calculateSteps(rearangedData))

}

func calculateSteps(data []byte) int {
	firstStep, secondStep, stepCount := 0, 0, 0
	for i := range data {

		if i == 0 {
			stepCount += getStepSize(1, getColourValue(data[i]))
		} else {
			firstStep = getColourValue(data[i-1])
			secondStep = getColourValue(data[i])
			stepCount += getStepSize(firstStep, secondStep)

			if i == len(data)-1 {
				println(len(data))
				break
			}
		}
	}
	return stepCount
}

func getColourValue(colour byte) int {
	switch colour {
	case 'r':
		return 1
	case 'o':
		return 2
	case 'y':
		return 3
	case 'g':
		return 4
	case 'b':
		return 5
	case 'v':
		return 6
	default:
		log.Fatal("Invalid colour ", colour)
	}
	return 0
}

func getStepSize(firstStep, secondStep int) int {

	if secondStep > firstStep {
		return (secondStep - firstStep)
	}

	return secondStep - firstStep + 6
}

func rearangeCommands(data []byte) []byte {

	rearanged := make([]byte, 0)
	count := bytes.Count(data, []byte{'r'})
		rearanged = append(rearanged, bytes.Repeat([]byte{'r'}, count)...)
	count = bytes.Count(data, []byte{'v'})
		rearanged = append(rearanged, bytes.Repeat([]byte{'v'}, count)...)
	count = bytes.Count(data, []byte{'b'})
		rearanged = append(rearanged, bytes.Repeat([]byte{'b'}, count)...)
	count = bytes.Count(data, []byte{'g'})
		rearanged = append(rearanged, bytes.Repeat([]byte{'g'}, count)...)
	count = bytes.Count(data, []byte{'y'})
		rearanged = append(rearanged, bytes.Repeat([]byte{'y'}, count)...)
	count = bytes.Count(data, []byte{'o'})
	rearanged = append(rearanged, bytes.Repeat([]byte{'o'}, count)...)

	return rearanged

}
