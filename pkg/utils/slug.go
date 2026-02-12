package utils

import (
	"regexp"
	"strings"
)

// generate slug from input string user
func GenerateSlug(s string) string {
	// 1. convert to lowercase
	s = strings.ToLower(s)

	// replace character non number and letter to space
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	s = reg.ReplaceAllString(s, " ")

	// trim space
	s = strings.TrimSpace(s)

	// replace space to -
	s = strings.ReplaceAll(s, " ", "-")

	return s
}