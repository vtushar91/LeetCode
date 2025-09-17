package main

func RemoveDuplicates(nums []int) int {
	i := 1
	for j := 0; j < len(nums)-1; j++ {
		if nums[j] != nums[j+1] {
			nums[i] = nums[j+1]
			i++
		}
	}
	return i
}
