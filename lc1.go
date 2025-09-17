package main

func TwoSums(nums []int, target int) []int {
	pair := map[int]int{}
	var x []int
	for i := 0; i < len(nums); i++ {
		a := target - nums[i]
		val, ok := pair[a]
		if ok {
			x = append(x, val, i)
		}
		pair[nums[i]] = i
	}
	return x
}
