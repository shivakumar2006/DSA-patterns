// overlapping intervals
// https://www.geeksforgeeks.org/problems/overlapping-intervals--174556/1

package main

import (
	"fmt"
	"sort"
)

func main() {
	arr := [][]int{{1, 3}, {5, 7}, {2, 4}, {6, 8}}
	n := 4
	fmt.Println(overlapping(arr, n))
}

func overlapping(arr [][]int, n int) bool {
	sort.Slice(arr, func(i, j int) bool {
		return arr[i][0] < arr[j][0]
	})

	end1 := arr[0][1]

	for i := 1; i < len(arr); i++ {
		start2 := arr[i][0]
		end2 := arr[i][1]

		if end1 >= start2 {
			return true
		}

		end1 = end2
	}

	return false
}

// func overlapping(arr [][]int, n int) bool {
// 	sort.Slice(arr, func(i, j int) bool {
// 		return arr[i][0] < arr[j][0]
// 	})

// 	// start1 := arr[0][0]
// 	end1 := arr[0][1]

// 	for i := 1; i < n; i++ {
// 		start2 := arr[i][0]
// 		end2 := arr[i][1]

// 		if end1 >= start2 {
// 			return true
// 		}

// 		// start1 = start2
// 		end1 = end2
// 	}

// 	return false
// }

// time O(n)
// space O(1)
