// The sample realm with a deliberate cost problem. It is a fixture for
// realmbudget and is not deployed. RB005 flags Render iterating all state.
package samplebad

var items = []string{"item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item", "item"}

func Render(cur realm, path string) string {
	out := path + "\n"
	for _, item := range items {
		out += item
	}
	return out
}
