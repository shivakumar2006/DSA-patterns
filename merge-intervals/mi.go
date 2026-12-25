// merge intervals
// https://leetcode.com/problems/merge-intervals/description/

package main

import (
	"fmt"
	"sort"
)

func main() {
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	fmt.Println(mergeIntervals(intervals))
}

func mergeIntervals(intervals [][]int) [][]int {
	result := [][]int{}

	if len(intervals) == 0 {
		return result
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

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

// func mergeIntervals(intervals [][]int) [][]int {
// 	result := [][]int{}

// 	if len(intervals) == 0 {
// 		return result
// 	}

// 	sort.Slice(intervals, func(i, j int) bool {
// 		return intervals[i][0] < intervals[j][0]
// 	})

// 	start1 := intervals[0][0]
// 	end1 := intervals[0][1]

// 	for i := 1; i < len(intervals); i++ {
// 		start2 := intervals[i][0]
// 		end2 := intervals[i][1]

// 		if end1 >= start2 {
// 			end1 = max(end1, end2)
// 			continue
// 		}

// 		result = append(result, []int{start1, end1})

// 		start1 = start2
// 		end1 = end2
// 	}

// 	result = append(result, []int{start1, end1})
// 	return result
// }

// func mergeIntervals(intervals [][]int) [][]int {
// 	result := [][]int{}

// 	if len(intervals) == 0 {
// 		return result
// 	}

// 	sort.Slice(intervals, func(i, j int) bool {
// 		return intervals[i][0] < intervals[j][0]
// 	}) // time O(n log n)

// 	start := intervals[0][0]
// 	end := intervals[0][1]

// 	for i := 1; i < len(intervals); i++ { // time O(n)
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

// time : O(n log n) + O(n) = O(n log n)
// space O(n)

// in this question first we sort our slice array
// create start and end pointer to the first element of the array
// iterate from the second element
// if overlapping then just update the end with max of both end
// otherwise push the previous start and end in the result array
// and update the start and end with the current element
