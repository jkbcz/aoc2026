package main

import (
	"fmt"
	"math"
)

func main() {
	totals := map[int]int{}
	for {
		id := 0
		_, err := fmt.Scanf("%d", &id)
		if err != nil {
			break
		}

		totals[id]++
	}

	top3 := [][2]int{{0, 0}, {0, 0}, {0, 0}}

	for id, count := range totals {
		if count > top3[1][0] {
			top3[2] = top3[1]
			top3[1] = top3[0]
			if count > top3[0][0] {
				top3[0] = [2]int{count, id}
			} else {
				top3[1] = [2]int{count, id}
			}
		} else if count > top3[2][0] {
			top3[2] = [2]int{count, id}
		}
	}
	fmt.Println("top3", top3[0][1]*top3[1][1]*top3[2][1])

	bottom3 := [][2]int{{math.MaxInt, 0}, {math.MaxInt, 0}, {math.MaxInt, 0}}

	for id, count := range totals {
		if count < bottom3[1][0] {
			bottom3[2] = bottom3[1]
			bottom3[1] = bottom3[0]
			if count < bottom3[0][0] {
				bottom3[0] = [2]int{count, id}
			} else {
				bottom3[1] = [2]int{count, id}
			}
		} else if count < bottom3[2][0] {
			bottom3[2] = [2]int{count, id}
		}
	}

	fmt.Println("bottom3", bottom3[0][1]*bottom3[1][1]*bottom3[2][1])
}
