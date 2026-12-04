package fixture

var kept = []string{}

func Add(name string) {
	kept = append(kept, name)
}
