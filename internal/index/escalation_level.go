package index

func overdueLevelLimit(maxLevel int) int {
	if maxLevel < 0 {
		return 0
	}
	return maxLevel + 1
}
