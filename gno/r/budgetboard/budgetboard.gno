// Package budgetboard is the on-chain board of latest cost reports.
//
// One entry per realm path and publisher address, overwritten on publish
// (D5). No history, no ranking, no admin (D4).
//
// Nothing has been compiled on chain yet. The Gnolang details below are
// [Unverified] until ROADMAP 2.3.
package budgetboard

// Entry is one board row.\n//\n// TODO(ROADMAP 2.1, 2.3): replace Funcs and this duplicated type with\n// costreport.Summary once the realm import of p/costreport resolves locally and
// on chain. A copy keeps the draft testable without inventing a workspace file.
type Entry struct {
	Realm       string
	Publisher   address
	ToolVersion string
	Source      string
	Funcs       []FuncCost
	LintErrors  int
	LintWarns   int
	ReportHash  string
	Height      int64
}

// FuncCost is the draft form of costreport.FuncCost.
type FuncCost struct {
	Name   string
	Gas    int64
	Max    int64
	Status string
}

// entries is keyed realmPath + "|" + publisherAddr (D5).
//
// TODO(ROADMAP 2.3): replace with avl.Tree once the import path is verified.
// A plain map is a placeholder, not a decision.
var entries = map[string]Entry{}

// Publish stores one summary for the calling publisher, replacing any previous
// entry for the same realm and caller. Arguments are plain strings (D6).
//
// TODO(ROADMAP 2.3): implement, with caller attribution and limits.
func Publish(cur realm, realmPath, toolVersion, source, funcs string,
	lintErrors, lintWarns int, reportHash string) string {
	panic("budgetboard: Publish not implemented (ROADMAP 2.3)")
}
