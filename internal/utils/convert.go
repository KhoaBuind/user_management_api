package utils

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	matchFirstCap = regexp.MustCompile("(.)([A-Z][a-z]+)")
	matchAllCap   = regexp.MustCompile("([a-z0-9])([A-Z])")
)

func CamelToSnakeCase(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

func FormatFileSize(size int64) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%.2fMB", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.2fKb", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func ConvertIntToInt32(value int32) *int32 {
	if value == 0 {
		return nil
	}
	return &value
}

func NormalizeString(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}

func CapitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
