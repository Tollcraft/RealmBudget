package fixture

var items = []string{"a", "b"}

func Render(path string) string {
	out := path + "\n"
	for _, item := range items {
		out += item
	}
	return out
}
