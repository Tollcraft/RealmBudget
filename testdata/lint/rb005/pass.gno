package fixture

var title = "Realm"

func Render(path string) string {
	return "# " + title + "\n\n" + path
}
