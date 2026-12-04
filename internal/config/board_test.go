package config

import (
	"strings"
	"testing"
)

func TestBoardValidation(t *testing.T) {
	base := func() string {
		return `[realm]
path = "gno.land/r/example/counter"
dir = "."

[node]
source = "gnodev"
remote = "http://127.0.0.1:26657"
chain_id = "dev"
key = "dev"

[[call]]
name = "Increment"
func = "Increment"
max_gas = 1

[lint]
fail_on = "error"
`
	}
	cases := []struct {
		name    string
		board   string
		wantErr bool
	}{
		{"absent", "", false},
		{"valid", "\n[board]\npath = \"gno.land/r/x/budgetboard\"\n", false},
		{"bad prefix", "\n[board]\npath = \"nope\"\n", true},
		{"pipe", "\n[board]\npath = \"gno.land/r/x/b|board\"\n", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(base() + tc.board)
			_, err := Decode(data)
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
	// unknown key inside board
	data := []byte(base() + "\n[board]\npath = \"gno.land/r/x/b\"\nfoo = \"bar\"\n")
	if _, err := Decode(data); err == nil {
		t.Fatal("expected unknown field error")
	}
	_ = strings.Contains
}
