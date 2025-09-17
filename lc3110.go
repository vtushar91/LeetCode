package main

import "math"

func ScoreOfString(s string) int {
	score := 0
	for i := 0; i < len(s)-1; i++ {
		diff := int(math.Abs(float64(s[i]) - float64(s[i+1])))
		score += diff
	}
	return score
}
