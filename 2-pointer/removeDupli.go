package main

import "fmt"

func main() {
	arr := []int{1, 1, 1, 2, 2, 3, 3, 3, 4}
	res := removeDupli(arr)
	fmt.Println(res)
}

func removeDupli(arr []int) int {
	left := 0
	right := left + 1
	result := 1

	for right < len(arr) {
		if arr[left] == arr[right] {
			right++
			continue
		}

		left++
		result++
		arr[left] = arr[right]
	}
	return result
}

// func removeDupli(arr []int) int {
// 	left := 0
// 	right := left + 1

// 	result := 1

// 	for right < len(arr) {
// 		if arr[left] == arr[right] {
// 			right++
// 			continue
// 		}

// 		left++
// 		result++
// 		arr[left] = arr[right]
// 	}
// 	return result
// }

// func removeDupli(arr []int) int {
// 	left := 0
// 	right := left + 1

// 	result := 1
// 	for right < len(arr) {
// 		if arr[left] == arr[right] {
// 			right++
// 			continue
// 		}

// 		left++
// 		result++
// 		arr[left] = arr[right]
// 	}
// 	return result
// }

// func removeDupli(arr []int) int {
// 	left := 0
// 	right := left + 1

// 	result := 1

// 	for right < len(arr) {
// 		if arr[left] == arr[right] {
// 			right++
// 			continue
// 		}

// 		left++
// 		result++
// 		arr[left] = arr[right]
// 	}
// 	return result
// }

// func removeDupli(arr []int) int {
// 	left := 0
// 	right := left + 1

// 	result := 1

// 	for right < len(arr) {
// 		if arr[left] == arr[right] {
// 			right++
// 			continue
// 		}

// 		left++
// 		result++
// 		arr[left] = arr[right]
// 	}

// 	return result
// }

// func removeDupli(arr []int) int {
// 	left := 0
// 	right := left + 1

// 	result := 1

// 	for right < len(arr) {
// 		if arr[left] == arr[right] {
// 			right++
// 			continue
// 		}
// 		left++
// 		result++
// 		arr[left] = arr[right]
// 	}

// 	return result
// }

// func removeDupli(arr []int) int {
// 	left := 0
// 	right := left + 1

// 	result := 1

// 	for right < len(arr) {
// 		if arr[left] == arr[right] {
// 			right++
// 			continue
// 		}
// 		left++
// 		result++
// 		arr[left] = arr[right]
// 	}

// 	return result
// }

// func removeDupli(arr []int) int {
// 	i := 0
// 	j := i + 1

// 	result := 1

// 	for j < len(arr) {
// 		if arr[i] == arr[j] {
// 			j++
// 			continue
// 		}

// 		i++
// 		result++
// 		arr[i] = arr[j]

// 	}
// 	return result
// }

// func removeDupli(arr []int) int {
// 	i := 0
// 	j := i + 1

// 	res := 1

// 	for j < len(arr) {
// 		if arr[i] == arr[j] {
// 			j++
// 			continue
// 		}
// 		i++
// 		res++
// 		arr[i] = arr[j]
// 	}
// 	return res
// }

// time O(n), space O(1)
