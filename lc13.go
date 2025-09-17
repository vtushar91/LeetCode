package main

func RomanToInt(s string) int {
	sum := 0
	roman := map[rune]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && roman[rune(s[i])] < roman[rune(s[i+1])] {
			sum += roman[rune(s[i+1])] - roman[rune(s[i])]
			i++
		} else {
			sum += roman[rune(s[i])]
		}
	}
	return sum
}
