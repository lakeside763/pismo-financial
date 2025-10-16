package util

import "math"

func AmountToCents(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

func CentsToAmount(cents int64) float64 {
	amount := float64(cents) / 100.0
	return math.Round(amount*100) / 100
}