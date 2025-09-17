package main

func MissingNumber(nums []int) int {
	l := len(nums)
	a := make([]int, l+1)
	for _, val := range nums {
		a[val]++
	}
	for i, val := range a {
		if val == 0 {
			return i
		}
	}
	return -1
}
