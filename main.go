package main

import "fmt"

func main() {

	arr := []int{10, 20, 30, 10, 1, 10, 20}

	seen := make(map[int]bool)
	printed := make(map[int]bool)
	for i := 0; i < len(arr); i++ {
		value := arr[i]
		if seen[value] && !printed[value] {

			fmt.Println(value)
			printed[value] = true
		}
		seen[value] = true

	}

}
