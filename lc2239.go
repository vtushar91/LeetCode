package main

import "math"

func FindClosestNumber(nums []int) int {
	c := nums[0]
	for _, val := range nums {
		if math.Abs(float64(c)) > math.Abs(float64(val)) {
			c = val
		} else if math.Abs(float64(c)) == math.Abs(float64(val)) {
			if val > c {
				c = val
			}
		}
	}
	return c
}
