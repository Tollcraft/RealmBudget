// The counter realm the live test measures. This is the exact source version
// that testdata/gnokey/increment.txt and send-failed.txt were recorded from:
// adding a function to this package changes Increment's gas even though its
// code does not change, so re-record the fixtures if this file changes.
package myrealm

import "strconv"

var count int

func Increment(_ realm) int {
	count++
	return count
}

func Render(path string) string {
	return "Count: " + strconv.Itoa(count)
}
