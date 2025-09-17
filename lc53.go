package main

func MaxSubArray(nums []int) int {
	current := nums[0]
	maxSum := nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] > (current + nums[i]) {
			current = nums[i]
		} else {
			current += nums[i]
		}
		if maxSum < current {
			maxSum = current
		}
	}
	return maxSum
}
