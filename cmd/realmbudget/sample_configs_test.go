package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/measure"
	"github.com/Tollcraft/RealmBudget/internal/samplevm"
)

func TestSampleConfigsEndToEnd(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, tc := range []struct {
		name       string
		config     string
		dir        string
		module     string
		wantCode   int
		wantRB005  bool
		statusWord string
	}{
		{"bad", "realmbudget.toml", "sample-realm-bad", "samplebad", exitViolation, true, `"status":"over"`},
		{"good", "realmbudget-good.toml", "sample-realm-good", "samplegood", exitPass, false, `"status":"pass"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := config.Load(filepath.Join(root, "examples", tc.config))
			if err != nil {
				t.Fatal(err)
			}
			cfg.Realm.Dir = filepath.Join(root, "examples", tc.dir)
			out, gas, err := samplevm.Run(cfg.Realm.Dir, tc.module)
			if err != nil {
				t.Fatal(err)
			}
			if out == "" || gas == 0 {
				t.Fatalf("Render returned output=%q gas=%d", out, gas)
			}
			source := &fakeSource{
				name:    "samplevm",
				results: []measure.Result{{Name: "Render", Func: "Render", Gas: gas, Status: measure.StatusPass}},
			}
			var stdout, stderr bytes.Buffer
			code := runCheck(context.Background(), cfg, source, "json", &stdout, &stderr)
			if code != tc.wantCode {
				t.Fatalf("exit = %d, want %d; stderr=%s stdout=%s", code, tc.wantCode, stderr.String(), stdout.String())
			}
			if !strings.Contains(stdout.String(), tc.statusWord) {
				t.Errorf("report does not carry %s:\n%s", tc.statusWord, stdout.String())
			}
			hasRB005 := strings.Contains(stdout.String(), `"rule":"RB005"`)
			if hasRB005 != tc.wantRB005 {
				t.Errorf("RB005 = %v, want %v:\n%s", hasRB005, tc.wantRB005, stdout.String())
			}
		})
	}
}
