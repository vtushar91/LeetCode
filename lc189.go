package main

func Rotate(nums []int, k int) {
	n := len(nums)
	k = k % n
	a := nums[:n-k]
	b := nums[n-k:]
	rotated := append(b, a...)

	copy(nums, rotated)
}
