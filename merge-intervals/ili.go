// interval list intersection
// https://leetcode.com/problems/interval-list-intersections/description/

package main

import "fmt"

func main() {
	firstList := [][]int{{0, 2}, {5, 10}, {13, 23}, {24, 25}}
	secondList := [][]int{{1, 5}, {8, 12}, {15, 24}, {25, 26}}
	fmt.Println(intervalIntersection(firstList, secondList))
}

func intervalIntersection(firstList, secondList [][]int) [][]int {
	i := 0
	j := 0

	result := [][]int{}

	if len(firstList) == 0 || len(secondList) == 0 {
		return result
	}

	for i < len(firstList) && j < len(secondList) {
		start1 := firstList[i][0]
		end1 := firstList[i][1]

		start2 := secondList[j][0]
		end2 := secondList[j][1]

		if start1 <= start2 {
			if end1 >= start2 {
				s := max(start1, start2)
				e := min(end1, end2)
				result = append(result, []int{s, e})
			}
		} else {
			if end2 >= start1 {
				s := max(start1, start2)
				e := min(end1, end2)
				result = append(result, []int{s, e})
			}
		}

		if end1 <= end2 {
			i++
		} else {
			j++
		}
	}

	return result
}

// func intervalIntersection(firstList, secondList [][]int) [][]int {
// 	i := 0
// 	j := 0

// 	result := [][]int{}

// 	if len(firstList) == 0 || len(secondList) == 0 {
// 		return result
// 	}

// 	for i < len(firstList) && j < len(secondList) {
// 		start1 := firstList[i][0]
// 		end1 := firstList[i][1]
// 		start2 := secondList[j][0]
// 		end2 := secondList[j][1]

// 		if start1 <= start2 {
// 			if end1 >= start2 {
// 				s := max(start1, start2)
// 				e := min(end1, end2)
// 				result = append(result, []int{s, e})
// 			}
// 		} else {
// 			if end2 >= start1 {
// 				s := max(start1, start2)
// 				e := min(end1, end2)
// 				result = append(result, []int{s, e})
// 			}
// 		}

// 		if end1 <= end2 {
// 			i++
// 		} else {
// 			j++
// 		}
// 	}
// 	return result
// }

// func intervalIntersection(firstList [][]int, secondList [][]int) [][]int {
// 	i := 0
// 	j := 0

// 	result := [][]int{}

// 	if len(firstList) == 0 || len(secondList) == 0 {
// 		return result
// 	}

// 	for i < len(firstList) && j < len(secondList) {
// 		start1 := firstList[i][0]
// 		end1 := firstList[i][1]
// 		start2 := secondList[j][0]
// 		end2 := secondList[j][1]

// 		if start1 <= start2 {
// 			if end1 >= start2 {
// 				s := max(start1, start2)
// 				e := min(end1, end2)
// 				result = append(result, []int{s, e})
// 			}
// 		} else { // if start2 <= start1
// 			if end2 >= start1 {
// 				s := max(start1, start2)
// 				e := min(end1, end2)
// 				result = append(result, []int{s, e})
// 			}
// 		}

// 		if end1 <= end2 {
// 			i++
// 		} else {
// 			j++
// 		}
// 	}
// 	return result
// } // time O(n + m)
// space O(n + m) -> for storing result
