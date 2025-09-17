package main

func FindDuplicates(nums []int) []int {
	a := []int{}
	for i := 0; i < len(nums); i++ {
		k := nums[i]
		if k < 0 {
			k = -k
		}
		if nums[k-1] < 0 {
			a = append(a, k)
		} else {
			nums[k-1] = -nums[k-1]
		}
	}
	return a
}
