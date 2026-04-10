// Package calc provides pure financial calculation functions
// with no dependency on UI or model types.
package calc

import (
	"strconv"
	"strings"
)

// YearResult holds the computed portfolio value at the end of a given year.
type YearResult struct {
	Year  int
	Value float64
}

// Growth computes compound interest year by year, adding a fixed
// additional contribution at the end of each period.
func Growth(amount, additional, rate float64, years int) []YearResult {
	results := make([]YearResult, years)
	r := rate / 100
	value := amount
	for y := 1; y <= years; y++ {
		value = value*(1+r) + additional
		results[y-1] = YearResult{Year: y, Value: value}
	}
	return results
}

// TotalPrincipal returns the total capital invested over the period.
func TotalPrincipal(amount, additional float64, years int) float64 {
	return amount + additional*float64(years)
}

// Validate checks user input strings and returns a non-empty error message on failure.
func Validate(amount, additional, years, rate string) string {
	a, err := strconv.ParseFloat(amount, 64)
	if err != nil || a <= 0 {
		return "Invalid amount. Please enter a positive number."
	}
	add, err := strconv.ParseFloat(additional, 64)
	if err != nil || add < 0 {
		return "Invalid additional. Please enter a non-negative number."
	}
	y, err := strconv.Atoi(years)
	if err != nil || y <= 0 || y > 50 {
		return "Invalid years. Please enter a positive integer between 1 and 50."
	}
	r, err := strconv.ParseFloat(rate, 64)
	if err != nil || r < 0 || r > 100 {
		return "Invalid rate. Please enter a number between 0 and 100."
	}
	return ""
}

// FormatNumber formats an integer with thousands separators (e.g. 1234567 → "1,234,567").
func FormatNumber(n int64) string {
	s := strconv.FormatInt(n, 10)
	var result strings.Builder
	for i, digit := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result.WriteRune(',')
		}
		result.WriteRune(digit)
	}
	return result.String()
}
