// The measurement realm for the lint rules. Each pair does the same work with
// one cost difference: the flagged construct on one side and its fix on the
// other. It is not deployed; gnodev loads it from this directory.
package lintrealm

import (
	"strconv"
	"strings"
)

const n = 200

var (
	items   []string
	byName  map[string]int
	ordered []int
	all     []string
	bounded []string
)

func init() {
	items = make([]string, 0, n)
	byName = map[string]int{}
	ordered = make([]int, 0, n)
	for i := 0; i < n; i++ {
		key := "k" + strconv.Itoa(i)
		items = append(items, key)
		byName[key] = i
		ordered = append(ordered, i)
	}
}

// RB001: range all package state vs break at 10.
func RangeAll(cur realm) int {
	total := 0
	for _, item := range items {
		total += len(item)
	}
	return total
}

func RangeFirst(cur realm) int {
	total := 0
	for i, item := range items {
		if i >= 10 {
			break
		}
		total += len(item)
	}
	return total
}

// RB002: map lookups vs binary search over a sorted index. The index is the
// tree-backed alternative in miniature; avl.Tree is the documented fix.
func MapLookup(cur realm) int {
	total := 0
	for _, item := range items {
		total += byName[item]
	}
	return total
}

func SortedLookup(cur realm) int {
	total := 0
	for _, item := range items {
		needle := byName[item]
		low, high := 0, len(ordered)-1
		for low <= high {
			mid := (low + high) / 2
			if ordered[mid] < needle {
				low = mid + 1
			} else if ordered[mid] > needle {
				high = mid - 1
			} else {
				total += ordered[mid]
				break
			}
		}
	}
	return total
}

// RB003 at a larger size, where quadratic copying should show.
func BigConcat(cur realm) string {
	out := ""
	for i := 0; i < 4000; i++ {
		out += "x"
	}
	return out
}

func BigBuilder(cur realm) string {
	var b strings.Builder
	for i := 0; i < 4000; i++ {
		b.WriteString("x")
	}
	return b.String()
}

func BigBuffer(cur realm) string {
	buf := []byte{}
	for i := 0; i < 4000; i++ {
		buf = append(buf, 'x')
	}
	return string(buf)
}

// RB003: concat in a loop vs strings.Builder.
func Concat(cur realm) string {
	out := ""
	for i := 0; i < n; i++ {
		out += "x"
	}
	return out
}

func Builder(cur realm) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("x")
	}
	return b.String()
}

// RB004: uncapped appends vs a bounded append.
func AppendAll(cur realm) int {
	for i := 0; i < n; i++ {
		all = append(all, "x")
	}
	return len(all)
}

func AppendBounded(cur realm) int {
	for i := 0; i < n; i++ {
		if len(bounded) >= 10 {
			break
		}
		bounded = append(bounded, "x")
	}
	return len(bounded)
}

// RB005: Render all state vs Render the first page.
func Render(cur realm) string {
	out := ""
	for _, item := range items {
		out += item
	}
	return out
}

func RenderPage(cur realm) string {
	out := ""
	for i, item := range items {
		if i >= 10 {
			break
		}
		out += item
	}
	return out
}
