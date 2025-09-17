package main

func ProductExceptSelf(nums []int) []int {
	x := make([]int, len(nums))
	c := 1
	d := 1
	for i := 0; i < len(nums); i++ {
		x[i] = c
		c *= nums[i]
	}
	for j := 0; j < len(nums); j++ {
		x[len(nums)-j-1] = x[len(nums)-j-1] * d
		d *= nums[len(nums)-j-1]
	}
	return x
}
