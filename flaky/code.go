package flaky

func MaxValueKey(m map[string]int) string {
	max := -1 << 31
	var key string
	for k, v := range m {
		if v > max {
			max = v
			key = k
		}
	}
	return key
}
