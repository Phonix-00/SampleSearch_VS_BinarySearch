package main

func binarySearch(arr []int, myNumber int) int {
	low := 0
	high := len(arr) - 1
	var guess = 0
	for low <= high {
		mid := (low + high) / 2
		guess = arr[mid]

		if guess == myNumber {

			return mid
		}

		if guess > myNumber {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return -1
}

func sampleSearchOrderList(myList []int, myNumber int) int {
	for i := 0; i < len(myList); i++ {
		if myList[i] == myNumber {

			return i
		}
	}

	return -1
}

func sampleSearchDisorderList(disOrderList []int, myNumber int) int {
	for i := 0; i < len(disOrderList); i++ {
		if disOrderList[i] == myNumber {

			return i
		}
	}

	return -1
}

func generateData(n int) []int {
	data := make([]int, n)
	for i := 0; i < n; i++ {
		data[i] = i + 1
	}

	return data
}
