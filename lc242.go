package main

func IsAnagram(s string, t string) bool {
	arr := [26]int{}
	for _, val := range s {
		arr[val-97]++
	}
	for _, val1 := range t {
		arr[val1-97]--
	}
	for _, val3 := range arr {
		if val3 != 0 {
			return false
		}
	}
	return true
}
