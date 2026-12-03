// Package costreport defines the on-chain wire format for a published cost
// report: stateless types, parsing and validation.
//
// Not compiled yet. Gnolang details below are [Unverified] until ROADMAP 2.1
// and 2.2 run them.
package costreport

// MaxFunctions bounds every stored entry. Every loop over an entry is limited
// by this value.
const MaxFunctions = 64

// FuncCost is one measured function. Status is one of
// pass, over, unbudgeted, failed.
type FuncCost struct {
	Name    string
	GasUsed int64
	Status  string
}

// Entry is the summary stored on chain. The full report never goes on chain
// (D3); the hash points at it.
type Entry struct {
	RealmPath string
	Publisher string
	Hash      string
	Functions []FuncCost
}

// ParseFuncs decodes the delimited wire form into function costs (D6).
//
// TODO(ROADMAP 2.2): implement and test malformed and hostile input.
func ParseFuncs(raw string) []FuncCost {
	panic("costreport: ParseFuncs not implemented (ROADMAP 2.2)")
}

// Validate enforces the realm limits in ARCHITECTURE_ESSENTIALS.md section 6.
//
// TODO(ROADMAP 2.2): implement.
func Validate(entry Entry) bool {
	panic("costreport: Validate not implemented (ROADMAP 2.2)")
}

// Escape makes user-supplied text safe for Render.
//
// TODO(ROADMAP 2.2): implement and test.
func Escape(text string) string {
	panic("costreport: Escape not implemented (ROADMAP 2.2)")
}
