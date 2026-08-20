package domain

import "math"

func EscalationQueryLimit(maxLevel int) int {
	if maxLevel < 0 {
		return 0
	}
	if maxLevel == math.MaxInt {
		return math.MaxInt
	}
	return maxLevel + 1
}
