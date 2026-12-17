package budgetboard

import (
	"strings"
	"testing"

	"gno.land/p/realmbudget/costreport"
)

const (
	publisherA = address("g1vuch2um9wf047h6lta047h6lta047h6l2ewm6w")
	publisherB = address("g1wdhk6et0dej47h6lta047h6lta047h6lrnerlk")
	hashA      = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	hashB      = "sha256:fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
)

func resetBoard() {
	entries = map[string]costreport.Summary{}
	byRealm = map[string][]string{}
}

func publishAs(cur realm, publisher address, hash string) string {
	testing.SetRealm(testing.NewUserRealm(publisher))
	return Publish(cross(cur), "gno.land/r/myname/myrealm", "0.1.0", "gnodev",
		"Increment:1678077:1700000:pass", 0, 0, hash)
}

func TestPublishStoresTheCaller(cur realm, t *testing.T) {
	resetBoard()
	if got := publishAs(cur, publisherA, hashA); got != "ok" {
		t.Fatalf("Publish = %q", got)
	}
	key := "gno.land/r/myname/myrealm|" + publisherA.String()
	entry, ok := entries[key]
	if !ok {
		t.Fatalf("no entry for %s", key)
	}
	if entry.Publisher != publisherA {
		t.Errorf("publisher = %s, want %s", entry.Publisher, publisherA)
	}
	if len(entry.Funcs) != 1 || entry.Funcs[0].Name != "Increment" || entry.Funcs[0].Gas != 1678077 {
		t.Errorf("funcs = %+v", entry.Funcs)
	}
	if entry.ReportHash != hashA {
		t.Errorf("hash = %s, want %s", entry.ReportHash, hashA)
	}
}

func TestPublishOverwritesSamePublisher(cur realm, t *testing.T) {
	resetBoard()
	publishAs(cur, publisherA, hashA)
	publishAs(cur, publisherA, hashB)
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	key := "gno.land/r/myname/myrealm|" + publisherA.String()
	if entries[key].ReportHash != hashB {
		t.Errorf("hash = %s, want the latest %s", entries[key].ReportHash, hashB)
	}
}

func TestPublishKeepsTwoPublishers(cur realm, t *testing.T) {
	resetBoard()
	publishAs(cur, publisherA, hashA)
	publishAs(cur, publisherB, hashB)
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
}

func rejects(t *testing.T, got string) {
	if len(got) < 6 || got[:6] != "error:" {
		t.Errorf("Publish = %q, want an error", got)
	}
}

func TestPublishRejectsPackagePath(cur realm, t *testing.T) {
	resetBoard()
	testing.SetRealm(testing.NewUserRealm(publisherA))
	rejects(t, Publish(cross(cur), "gno.land/p/myname/myrealm", "0.1.0", "gnodev",
		"Increment:1:2:pass", 0, 0, hashA))
	if len(entries) != 0 {
		t.Errorf("stored %d entries for an invalid realm", len(entries))
	}
}

func TestPublishRejectsMalformedFuncs(cur realm, t *testing.T) {
	resetBoard()
	testing.SetRealm(testing.NewUserRealm(publisherA))
	rejects(t, Publish(cross(cur), "gno.land/r/myname/myrealm", "0.1.0", "gnodev",
		"bad", 0, 0, hashA))
}

func TestPublishRejectsBadHash(cur realm, t *testing.T) {
	resetBoard()
	testing.SetRealm(testing.NewUserRealm(publisherA))
	rejects(t, Publish(cross(cur), "gno.land/r/myname/myrealm", "0.1.0", "gnodev",
		"Increment:1:2:pass", 0, 0, "sha256:short"))
}

func TestPublishRejectsNegativeLint(cur realm, t *testing.T) {
	resetBoard()
	testing.SetRealm(testing.NewUserRealm(publisherA))
	rejects(t, Publish(cross(cur), "gno.land/r/myname/myrealm", "0.1.0", "gnodev",
		"Increment:1:2:pass", -1, 0, hashA))
}

func TestPublishRejectsBadLabels(cur realm, t *testing.T) {
	resetBoard()
	testing.SetRealm(testing.NewUserRealm(publisherA))
	rejects(t, Publish(cross(cur), "gno.land/r/myname/myrealm", "0.1.0", "bad source",
		"Increment:1:2:pass", 0, 0, hashA))
	rejects(t, Publish(cross(cur), "gno.land/r/myname/myrealm", "0.1.0|0.2.0", "gnodev",
		"Increment:1:2:pass", 0, 0, hashA))
	if len(entries) != 0 {
		t.Errorf("stored %d entries for invalid labels", len(entries))
	}
}

func TestPublishKeepsOneDetailRowOnOverwrite(cur realm, t *testing.T) {
	resetBoard()
	publishAs(cur, publisherA, hashA)
	publishAs(cur, publisherA, hashB)
	keys := byRealm["gno.land/r/myname/myrealm"]
	if len(keys) != 1 {
		t.Fatalf("index has %d keys after an overwrite, want 1", len(keys))
	}
	out := Render("realm/gno.land/r/myname/myrealm")
	if got := countString(out, "## Publisher"); got != 1 {
		t.Errorf("detail shows %d publishers, want 1:\n%s", got, out)
	}
}

func TestIndexGrowsWithBoard(cur realm, t *testing.T) {
	resetBoard()
	publishAs(cur, publisherA, hashA)
	publishAs(cur, publisherB, hashB)
	if got := len(byRealm["gno.land/r/myname/myrealm"]); got != 2 {
		t.Errorf("index has %d keys, want 2", got)
	}
}

func countString(text, part string) int {
	count := 0
	for {
		i := strings.Index(text, part)
		if i < 0 {
			return count
		}
		count++
		text = text[i+len(part):]
	}
}
