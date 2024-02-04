package piscine

import "strings"

func SplitWhiteSpaces(s string) []string {
	// Split the string based on spaces, tabs, and newlines
	words := strings.Fields(s)
	return words
}
