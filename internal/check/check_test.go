package check

import (
	"strings"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/config"
	"github.com/Tollcraft/RealmBudget/internal/measure"
	"github.com/Tollcraft/RealmBudget/internal/report"
)

func maxGas(value int64) *int64 {
	return &value
}

func TestCompareStatuses(t *testing.T) {
	cfg := &config.Config{Calls: []config.Call{
		{Name: "Increment", Func: "Increment", MaxGas: maxGas(150000)},
		{Name: "Add", Func: "Add", MaxGas: maxGas(150000)},
		{Name: "Unbudgeted", Func: "Unbudgeted"},
		{Name: "Broken", Func: "Broken", MaxGas: maxGas(150000)},
	}}
	results := []measure.Result{
		{Name: "Increment", Func: "Increment", Gas: 100000, Status: measure.StatusPass},
		{Name: "Add", Func: "Add", Gas: 200000, Status: measure.StatusPass},
		{Name: "Unbudgeted", Func: "Unbudgeted", Gas: 50, Status: measure.StatusPass},
		{Name: "Broken", Func: "Broken", Gas: 10, Status: measure.StatusFailed, Error: "panicked"},
	}

	calls, err := Compare(cfg, results)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	want := []report.Status{
		report.StatusPass,
		report.StatusOver,
		report.StatusUnbudgeted,
		report.StatusFailed,
	}
	if len(calls) != len(want) {
		t.Fatalf("got %d calls, want %d", len(calls), len(want))
	}
	for i, status := range want {
		if calls[i].Status != status {
			t.Errorf("call %q status = %q, want %q", calls[i].Name, calls[i].Status, status)
		}
	}
	if calls[1].MaxGas != 150000 {
		t.Errorf("over call max gas = %d, want 150000", calls[1].MaxGas)
	}
	if calls[2].MaxGas != 0 {
		t.Errorf("unbudgeted call max gas = %d, want 0", calls[2].MaxGas)
	}
	if calls[3].Error != "panicked" {
		t.Errorf("failed call error = %q, want %q", calls[3].Error, "panicked")
	}
	if !Failed(calls) {
		t.Error("Failed returned false with an over and a failed call")
	}
}

func TestCompareUnbudgetedDoesNotFail(t *testing.T) {
	cfg := &config.Config{Calls: []config.Call{{Name: "Increment", Func: "Increment"}}}
	results := []measure.Result{{Name: "Increment", Func: "Increment", Gas: 1, Status: measure.StatusPass}}

	calls, err := Compare(cfg, results)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if Failed(calls) {
		t.Error("Failed returned true for an unbudgeted call")
	}
}

func TestCompareErrors(t *testing.T) {
	cfg := &config.Config{Calls: []config.Call{{Name: "Increment", Func: "Increment"}}}

	cases := map[string][]measure.Result{
		"missing result": nil,
		"unknown result": {
			{Name: "Increment", Status: measure.StatusPass},
			{Name: "Extra", Status: measure.StatusPass},
		},
		"duplicate result": {
			{Name: "Increment", Status: measure.StatusPass},
			{Name: "Increment", Status: measure.StatusPass},
		},
	}
	for name, results := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Compare(cfg, results); err == nil {
				t.Fatal("Compare accepted invalid results")
			}
		})
	}
}

// TestCompareKeepsDuplicateErrorReadable keeps the messages specific, so a
// failure names the call rather than only saying "invalid".
func TestCompareKeepsDuplicateErrorReadable(t *testing.T) {
	cfg := &config.Config{Calls: []config.Call{{Name: "Increment", Func: "Increment"}}}
	results := []measure.Result{
		{Name: "Increment", Status: measure.StatusPass},
		{Name: "Increment", Status: measure.StatusPass},
	}
	_, err := Compare(cfg, results)
	if err == nil {
		t.Fatal("Compare accepted duplicate results")
	}
	if !strings.Contains(err.Error(), "Increment") {
		t.Errorf("error %q does not name the call", err)
	}
}
