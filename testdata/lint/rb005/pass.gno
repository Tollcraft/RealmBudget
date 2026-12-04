package fixture

var items = []string{"a", "b"}

// A break bounds the range, so Render pages and the rule does not flag it.
func Render(path string) string {
	out := path + "\n"
	for i, item := range items {
		if i >= 1 {
			break
		}
		out += item
	}
	return out
}
