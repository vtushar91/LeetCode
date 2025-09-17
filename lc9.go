package main

import (
	"math"
	"strconv"
)

func IsPalindrome(x int) bool {
	s := len(strconv.Itoa(x))
	if x < 0 {
		return false
	}
	for s >= 1 {
		a := x % 10
		b := x / int(math.Pow(10, float64(s-1)))
		if a != b {
			return false
		} else {
			x = x % int(math.Pow(10, float64(s-1)))
			x = x / 10
			s = s - 2
		}
	}
	return true
}
