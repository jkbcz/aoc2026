package main

import (
	"fmt"
	"slices"
)

func main() {
	data := []byte{}
	for {
		var c byte
		_, err := fmt.Scanf("%c", &c)
		if err != nil {
			break
		}
		data = append(data, c)
	}
	// p1(data)
	p2(data)

}

func p1(data []byte) {
	vMap := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	total := 0

	current := 0

	for _, c := range data {
		next := vMap[c]
		diff := next - current
		if diff <= 0 {
			diff += 6
		}
		total += diff
		current = next
	}

	fmt.Println(total)
}

func p2(data []byte) {
	typeCount := map[byte]int{}

	for _, c := range data {
		typeCount[c]++
	}

	newData := []byte{}

	for _, t := range "rvbgyo" {
		newData = append(newData, slices.Repeat([]byte{byte(t)}, typeCount[byte(t)])...)
	}

	p1(newData)
}
