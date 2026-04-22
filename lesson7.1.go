package main

import (
	"fmt"
	"math/rand"
	"sort"
)

func main() {

	var numbers [10]int

	for i := 0; i < len(numbers); i++ {

		numbers[i] = rand.Intn(100) + 1

	}

	slice := make([]int, len(numbers))
	copy(slice, numbers[:])

	sort.Ints(slice)
	fmt.Println("Исходный массив:", numbers)

	fmt.Println("Отсортированный слайс:", slice)

}
