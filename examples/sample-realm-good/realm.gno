// The same sample realm with the cost problem fixed. It is a fixture for
// realmbudget and is not deployed. Render pages at 10 items, so RB005 passes.
package samplegood

var items = []string{"item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item"}

func Render(cur realm, path string) string {
	out := path + "\n"
	for i, item := range items {
		if i >= 10 {
			break
		}
		out += item
	}
	return out
}
