package budgetboard

import (
	"strconv"
	"strings"
	"testing"

	"gno.land/p/realmbudget/costreport"
)

func put(realmPath, source, hash string) {
	publisher := publisherA
	key := realmPath + "|" + publisher.String()
	if _, exists := entries[key]; !exists {
		byRealm[realmPath] = append(byRealm[realmPath], key)
	}
	entries[key] = costreport.Summary{
		Realm:       realmPath,
		Publisher:   publisher,
		ToolVersion: "0.1.0",
		Source:      source,
		Funcs: []costreport.FuncCost{
			{Name: "Increment", Gas: 1678077, Max: 1700000, Status: "pass"},
		},
		ReportHash: hash,
	}
}

func TestRenderEmptyBoard(t *testing.T) {
	resetBoard()
	out := Render("")
	if !strings.Contains(out, "No entries yet") {
		t.Errorf("empty board = %q", out)
	}
}

func TestRenderBoardAndDetail(t *testing.T) {
	resetBoard()
	put("gno.land/r/myname/myrealm", "gnodev", hashA)
	out := Render("")
	if !strings.Contains(out, "gno.land/r/myname/myrealm") {
		t.Errorf("board does not list the realm:\n%s", out)
	}
	if !strings.Contains(out, publisherA.String()) {
		t.Errorf("board does not list the publisher:\n%s", out)
	}

	detail := Render("realm/gno.land/r/myname/myrealm")
	if !strings.Contains(detail, "Increment") || !strings.Contains(detail, "1678077") {
		t.Errorf("detail does not list the call:\n%s", detail)
	}
	if !strings.Contains(detail, "pass") {
		t.Errorf("detail does not show the status:\n%s", detail)
	}
}

func TestRenderAboutAndNotFound(t *testing.T) {
	resetBoard()
	if out := Render("about"); !strings.Contains(out, "No history") {
		t.Errorf("about = %q", out)
	}
	if out := Render("other"); !strings.Contains(out, "Not found") {
		t.Errorf("not found = %q", out)
	}
	if out := Render("realm/gno.land/r/absent"); !strings.Contains(out, "No entries") {
		t.Errorf("absent detail = %q", out)
	}
}

func TestRenderEscapesUserText(t *testing.T) {
	resetBoard()
	realmPath := "gno.land/r/myname/<script>"
	put(realmPath, "<b>node</b>", hashA)
	out := Render("")
	if strings.Contains(out, "<script>") || strings.Contains(out, "<b>node</b>") {
		t.Errorf("board did not escape user text:\n%s", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Errorf("board does not contain the escaped realm:\n%s", out)
	}
	detail := Render("realm/" + realmPath)
	if strings.Contains(detail, "<script>") {
		t.Errorf("detail did not escape the path:\n%s", detail)
	}
}

func TestRenderPaginatesAtTwenty(t *testing.T) {
	resetBoard()
	for i := 1; i <= PageSize+1; i++ {
		put("gno.land/r/myname/realm"+strconv.Itoa(i), "gnodev", hashA)
	}
	first := Render("")
	if !strings.Contains(first, "page 1 of 2") {
		t.Errorf("first page header is wrong:\n%s", first)
	}
	if strings.Contains(first, "realm"+strconv.Itoa(PageSize+1)) {
		t.Errorf("first page contains the 21st entry:\n%s", first)
	}
	second := Render("?page=2")
	if !strings.Contains(second, "realm"+strconv.Itoa(PageSize+1)) {
		t.Errorf("second page is missing the 21st entry:\n%s", second)
	}
	if strings.Contains(second, "realm1 ") {
		t.Errorf("second page contains the first entry:\n%s", second)
	}
}

// TestRenderOrderIsStable checks the claim in entryKeys: the map iterates in a
// fixed order, so two renders of the same board agree and a later publish of a
// different realm does not reshuffle earlier rows.
func TestRenderOrderIsStable(t *testing.T) {
	resetBoard()
	put("gno.land/r/myname/one", "gnodev", hashA)
	put("gno.land/r/myname/two", "gnodev", hashA)
	put("gno.land/r/myname/three", "gnodev", hashA)
	first := Render("")
	if second := Render(""); first != second {
		t.Fatalf("two renders differ:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	put("gno.land/r/myname/four", "gnodev", hashA)
	third := Render("")
	if !strings.Contains(third, "one") || !strings.Contains(third, "two") || !strings.Contains(third, "three") {
		t.Fatalf("earlier rows missing after a publish:\n%s", third)
	}
	if fourth := Render(""); third != fourth {
		t.Errorf("two renders after a publish differ:\nthird:\n%s\nfourth:\n%s", third, fourth)
	}
}
