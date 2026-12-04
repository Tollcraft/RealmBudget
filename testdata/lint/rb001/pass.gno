package fixture

func Sum(items []string) int {
	total := 0
	for _, item := range items {
		total += len(item)
	}
	return total
}
