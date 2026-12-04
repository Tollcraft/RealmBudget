package fixture

// init may append to a package-level slice: it runs once at load, not per
// call, so it is not the growth this rule flags.
var seeded []string

func init() {
	for i := 0; i < 10; i++ {
		seeded = append(seeded, "x")
	}
}

func Collect(names []string) []string {
	kept := []string{}
	for _, name := range names {
		kept = append(kept, name)
	}
	return kept
}
