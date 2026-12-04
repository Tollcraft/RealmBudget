// Package budgetboard is the on-chain board of latest cost reports.
//
// One entry per realm path and publisher address, overwritten on publish
// (D5). No history, no ranking, no admin (D4).
//
// The local workspace resolves gno.land/p/realmbudget/costreport; deployment
// rewrites both module paths to the deployer namespace (ROADMAP 2.5).
package budgetboard

import "gno.land/p/realmbudget/costreport"

// entries is keyed realmPath + "|" + publisherAddr (D5).
//
// TODO(ROADMAP 2.3): replace with avl.Tree once the import path is verified.
// A plain map is a placeholder, not a decision.
var entries = map[string]costreport.Summary{}

// Publish stores one summary for the calling publisher, replacing any previous
// entry for the same realm and caller. Arguments are plain strings (D6).
//
// TODO(ROADMAP 2.3): implement, with caller attribution and limits.
func Publish(cur realm, realmPath, toolVersion, source, funcs string,
	lintErrors, lintWarns int, reportHash string) string {
	panic("budgetboard: Publish not implemented (ROADMAP 2.3)")
}
