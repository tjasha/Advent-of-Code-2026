package main

import (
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

	firstStep, secondStep, stepCount := 0, 0, 0
	for i := range data {

		if i == 0 {
			stepCount += getStepSize(1, getColourValue(data[i]))
			fmt.Println("first step: ", stepCount)
		} else {
			firstStep = getColourValue(data[i-1])
			secondStep = getColourValue(data[i])
			stepCount += getStepSize(firstStep, secondStep)
			fmt.Println(i, " step: ", firstStep, "first color: ", string(data[i-1]), " second step: ", secondStep, "second color: ", string(data[i]), " step size: ", getStepSize(firstStep, secondStep), " total steps: ", stepCount)

			if i == len(data)-1 {
				println(len(data))
				break
			}
		}
		fmt.Println("steps: ", i, "stepCount: ", stepCount)
	}

	fmt.Println("TOTAL: ", stepCount)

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
		log.Fatal("Invalid colour")
	}
	return 0
}

// roygbv 11
// 511111
// vbgyor 30
// 555555
// vvvvvv  35
// 566666

func getStepSize(firstStep, secondStep int) int {

	if secondStep > firstStep {
		return (secondStep - firstStep)
	}

	return secondStep - firstStep + 6
}
