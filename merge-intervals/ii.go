// insert interval
// https://leetcode.com/problems/insert-interval/description/

package main

import (
	"fmt"
)

func main() {
	intervals := [][]int{{1, 3}, {6, 9}}
	newInterval := []int{2, 5}
	fmt.Println(insertInterval(intervals, newInterval))
}

func insertInterval(intervals [][]int, newInterval []int) [][]int {
	intervals = append(intervals, newInterval)

	result := [][]int{}

	if len(intervals) == 0 {
		return result
	}

	start1 := intervals[0][0]
	end1 := intervals[0][1]

	for i := 1; i < len(intervals); i++ {
		start2 := intervals[i][0]
		end2 := intervals[i][1]

		if end1 >= start2 {
			end1 = max(end1, end2)
			continue
		}

		result = append(result, []int{start1, end1})

		start1 = start2
		end1 = end2
	}

	result = append(result, []int{start1, end1})
	return result
}

// func insertInterval(intervals [][]int, newInterval []int) [][]int {
// 	intervals = append(intervals, newInterval)

// 	result := [][]int{}

// 	if len(intervals) == 0 {
// 		return result
// 	}

// 	sort.Slice(intervals, func(i, j int) bool {
// 		return intervals[i][0] < intervals[j][0]
// 	})

// 	start := intervals[0][0]
// 	end := intervals[0][1]

// 	for i := 1; i < len(intervals); i++ {
// 		s := intervals[i][0]
// 		e := intervals[i][1]

// 		if end >= s {
// 			end = max(end, e)
// 			continue
// 		}

// 		result = append(result, []int{start, end})

// 		start = s
// 		end = e
// 	}

// 	result = append(result, []int{start, end})
// 	return result
// }

// func insertInterval(intervals [][]int, newInterval []int) [][]int {
// 	intervals = append(intervals, newInterval)

// 	result := [][]int{}

// 	if len(intervals) == 0 {
// 		return result
// 	}

// 	sort.Slice(intervals, func(i, j int) bool {
// 		return intervals[i][0] < intervals[j][0]
// 	})

// 	start := intervals[0][0]
// 	end := intervals[0][1]

// 	for i := 1; i < len(intervals); i++ {
// 		s := intervals[i][0]
// 		e := intervals[i][1]

// 		if end >= s {
// 			end = max(end, e)
// 			continue
// 		}

// 		result = append(result, []int{start, end})

// 		start = s
// 		end = e
// 	}

// 	result = append(result, []int{start, end})

// 	return result
// }

// time O(n log n)
// space O(n)
