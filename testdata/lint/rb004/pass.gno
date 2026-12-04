package fixture

func Collect(names []string) []string {
	kept := []string{}
	for _, name := range names {
		kept = append(kept, name)
	}
	return kept
}
