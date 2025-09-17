package main

import (
	"regexp"
	"strings"
)

func CountValidWords(sentence string) int {
	count := 0
	parts := strings.Fields(sentence)
	re := regexp.MustCompile(`^[a-z]+$|^[a-z]+[-][a-z]+$|^[a-z]+[,.!]$|^[a-z]+[-][a-z]+[.,!]$|^[.,!]$`)
	for _, val := range parts {
		if re.MatchString(val) {
			count++
		}
	}
	return count
}
