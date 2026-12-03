// Package budgetboard is the on-chain board of latest cost reports.
//
// One entry per realm path and publisher address, overwritten on publish
// (D5). No history, no ranking, no admin (D4).
//
// Not compiled yet. Gnolang details are [Unverified] until ROADMAP 2.3.
package budgetboard

// Entry is one board row. It mirrors costreport.Entry so this realm keeps its
// state self-contained; the package is used for parsing and validation.
type Entry struct {
	Publisher string
	RealmPath string
	Hash      string
	Functions []FuncCost
}

// FuncCost is one function cost stored on the board.
type FuncCost struct {
	Name    string
	GasUsed int64
	Status  string
}

// entries is keyed realmPath + "|" + publisherAddr (D5).
//
// TODO(ROADMAP 2.3): replace with avl.Tree once the import path is verified;
// a plain map is a placeholder, not a decision.
var entries = map[string]Entry{}

// Publish stores one entry for the calling publisher, replacing any previous
// entry for the same realm and caller.
//
// TODO(ROADMAP 2.3): implement, with caller attribution and limits.
func Publish(cur realm, realmPath string, hash string, functions string) {
	panic("budgetboard: Publish not implemented (ROADMAP 2.3)")
}
