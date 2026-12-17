// Package budgetboard is the on-chain board of latest cost reports.
//
// One entry per realm path and publisher address, overwritten on publish
// (D5). No history, no ranking, no admin (D4).
//
// The local workspace resolves gno.land/p/realmbudget/costreport; deployment
// rewrites both module paths to the deployer namespace (ROADMAP 2.5).
package budgetboard

import (
	"chain/runtime"
	"chain/runtime/unsafe"

	"gno.land/p/realmbudget/costreport"
)

// entries is keyed realmPath + "|" + publisherAddr (D5).
//
// TODO(ROADMAP 2.4): replace with avl.Tree once Render needs ordering.
var entries = map[string]costreport.Summary{}

// byRealm lists the entry keys for each realm in publish order, so the detail
// page reads only that realm's rows instead of scanning the whole board.
var byRealm = map[string][]string{}

// Publish stores one summary for the calling publisher, replacing any previous
// entry for the same realm and caller. Arguments are plain strings (D6).
//
// Invalid input returns an "error: ..." string and stores nothing, so a test
// can assert rejection without relying on panic recovery inside the VM.
func Publish(cur realm, realmPath, toolVersion, source, funcs string,
	lintErrors, lintWarns int, reportHash string) string {
	parsed, err := costreport.ParseFuncs(funcs)
	if err != nil {
		return "error: " + err.Error()
	}
	publisher := unsafe.PreviousRealm().Address()
	summary := costreport.Summary{
		Realm:       realmPath,
		Publisher:   publisher,
		ToolVersion: toolVersion,
		Source:      source,
		Funcs:       parsed,
		LintErrors:  lintErrors,
		LintWarns:   lintWarns,
		ReportHash:  reportHash,
		Height:      runtime.ChainHeight(),
	}
	if lintErrors < 0 || lintWarns < 0 || !costreport.Validate(summary) {
		return "error: invalid summary"
	}
	key := realmPath + "|" + publisher.String()
	if _, exists := entries[key]; !exists {
		byRealm[realmPath] = append(byRealm[realmPath], key)
	}
	entries[key] = summary
	return "ok"
}
