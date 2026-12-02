// meeting rooms 2
// https://www.geeksforgeeks.org/problems/attend-all-meetings-ii/1

package main

import (
	"fmt"
	"sort"
)

func main() {
	start := []int{1, 10, 7}
	end := []int{4, 15, 10}
	fmt.Println(meetingRooms(start, end))
}

func meetingRooms(start []int, end []int) int {
	sort.Ints(start)
	sort.Ints(end)

	i, j := 0, 0
	roomCount := 0
	maxRooms := 0

	for i < len(start) && j < len(end) {
		if start[i] < end[j] {
			roomCount++
			i++
		} else {
			roomCount--
			j++
		}

		maxRooms = max(maxRooms, roomCount)
	}

	return maxRooms
}

// time O(n log n) - sorting
// space O(1) - if sorting is in place else O(n)
