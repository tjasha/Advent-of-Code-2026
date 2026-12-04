package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type ID struct {
	Key   int
	Value int
}

var IDsCount []ID

func main() {
	file, err := os.Open("data.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
			addIntIDs(&IDsCount, id)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	sort.Slice(IDsCount, func(i, j int) bool {
		return IDsCount[i].Value > IDsCount[j].Value
	})

	finalMax := IDsCount[0].Key * IDsCount[1].Key * IDsCount[2].Key

	fmt.Println("Final max of the top 3 values:", finalMax)

	len := len(IDsCount)
	finalMin := IDsCount[len-1].Key * IDsCount[len-2].Key * IDsCount[len-3].Key

	fmt.Println("Final min of the 3 values:", finalMin)
}

func addIntIDs(IDsCount *[]ID, id int) {

	exist := false
	for i := range *IDsCount {
		if (*IDsCount)[i].Key == id {
			(*IDsCount)[i].Value++
			exist = true
			break
		}
	}
	if !exist {
		*IDsCount = append(*IDsCount, ID{Key: id, Value: 1})
	}
}
