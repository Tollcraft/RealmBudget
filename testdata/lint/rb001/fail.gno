package fixture

var items = []string{"a", "b"}

func Sum() int {
	total := 0
	for _, item := range items {
		total += len(item)
	}
	return total
}
