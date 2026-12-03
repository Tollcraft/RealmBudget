// Package costreport defines the on-chain wire format for a published cost
// report: stateless types, parsing and validation.
//
// Nothing has been compiled on chain yet. The Gnolang details below are
// [Unverified] until ROADMAP 2.1 and 2.2 run them.
package costreport

// MaxFunctions bounds every stored entry. All loops over an entry are limited
// by this value.
const MaxFunctions = 64

// FuncCost is one measured call. Max of 0 means the call was unbudgeted.
// Status is one of pass, over, unbudgeted, failed.
type FuncCost struct {
	Name   string
	Gas    int64
	Max    int64
	Status string
}

// Summary is the summary stored on chain. The full report never goes on chain
// (D3); the hash points at it.
type Summary struct {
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

// ParseFuncs decodes the wire form
// "Name:gas:max:status;Name:gas:max:status" (D6).
//
// TODO(ROADMAP 2.2): implement and test malformed and hostile input.
func ParseFuncs(raw string) []FuncCost {
	panic("costreport: ParseFuncs not implemented (ROADMAP 2.2)")
}

// Validate enforces the realm limits in ARCHITECTURE section 6.
//
// TODO(ROADMAP 2.2): implement.
func Validate(s Summary) bool {
	panic("costreport: Validate not implemented (ROADMAP 2.2)")
}

// Escape makes user-supplied text safe for Render.
//
// TODO(ROADMAP 2.2): implement and test.
func Escape(text string) string {
	panic("costreport: Escape not implemented (ROADMAP 2.2)")
}
