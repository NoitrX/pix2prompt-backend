package utils

import (
	"regexp"
	"strings"
)

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(input string) string {
	lower := strings.ToLower(strings.TrimSpace(input))
	slug := nonAlnumRegex.ReplaceAllString(lower, "-")
	return strings.Trim(slug, "-")
}

func IsValidSlug(slug string) bool {
	if slug == "" {
		return false
	}
	return slug == Slugify(slug)
}
