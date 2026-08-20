package domain

func EscalationQueryLimit(maxLevel int) int {
	if maxLevel < 0 {
		return 0
	}
	return maxLevel
}
