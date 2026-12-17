package costreport

import "testing"

const goodHash = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestParseFuncs(t *testing.T) {
	funcs, err := ParseFuncs("Increment:1678077:1700000:pass;Reset:0:0:unbudgeted")
	if err != nil {
		t.Fatalf("ParseFuncs: %v", err)
	}
	if len(funcs) != 2 {
		t.Fatalf("len = %d, want 2", len(funcs))
	}
	if funcs[0].Name != "Increment" || funcs[0].Gas != 1678077 || funcs[0].Max != 1700000 || funcs[0].Status != "pass" {
		t.Errorf("first = %+v", funcs[0])
	}
	if funcs[1].Status != "unbudgeted" || funcs[1].Max != 0 {
		t.Errorf("second = %+v", funcs[1])
	}
}

func TestParseFuncsEmpty(t *testing.T) {
	funcs, err := ParseFuncs("")
	if err != nil {
		t.Fatalf("ParseFuncs: %v", err)
	}
	if len(funcs) != 0 {
		t.Errorf("len = %d, want 0", len(funcs))
	}
}

func TestParseFuncsRejectsMalformedInput(t *testing.T) {
	inputs := []string{
		"Increment:1:2",
		"Increment:1:2:pass:extra",
		"Increment:notanumber:2:pass",
		"Increment:1:notanumber:pass",
		"Increment::2:pass",
		"One:1:2:pass;;Two:3:4:pass",
	}
	for i := 0; i < len(inputs); i++ {
		if _, err := ParseFuncs(inputs[i]); err == nil {
			t.Errorf("ParseFuncs(%q) succeeded", inputs[i])
		}
	}
}

func TestParseFuncsRejectsTooMany(t *testing.T) {
	raw := ""
	for i := 0; i < MaxFunctions+1; i++ {
		if i > 0 {
			raw += ";"
		}
		raw += "F:1:2:pass"
	}
	if _, err := ParseFuncs(raw); err == nil {
		t.Fatal("ParseFuncs accepted more than MaxFunctions")
	}
}

func goodSummary() Summary {
	return Summary{
		Realm:       "gno.land/r/myname/myrealm",
		ToolVersion: "0.1.0",
		Source:      "gnodev",
		Funcs:       []FuncCost{{Name: "Increment", Gas: 1678077, Max: 1700000, Status: "pass"}},
		ReportHash:  goodHash,
	}
}

func TestValidateAcceptsGoodSummary(t *testing.T) {
	if !Validate(goodSummary()) {
		t.Fatal("Validate rejected a valid summary")
	}
}

func TestValidateRejectsBadFields(t *testing.T) {
	bad := goodSummary()
	bad.Realm = "gno.land/p/myname/myrealm"
	if Validate(bad) {
		t.Error("accepted a package path")
	}

	bad = goodSummary()
	bad.Realm = "gno.land/r/" + string(make([]byte, MaxRealmPath))
	if Validate(bad) {
		t.Error("accepted an over-long realm path")
	}

	bad = goodSummary()
	bad.Funcs = []FuncCost{{Name: "bad name", Gas: 1, Max: 2, Status: "pass"}}
	if Validate(bad) {
		t.Error("accepted a function name with a space")
	}

	bad = goodSummary()
	bad.Funcs = []FuncCost{{Name: "Increment", Gas: -1, Max: 2, Status: "pass"}}
	if Validate(bad) {
		t.Error("accepted negative gas")
	}

	bad = goodSummary()
	bad.Funcs = []FuncCost{{Name: "Increment", Gas: 1, Max: 2, Status: "unknown"}}
	if Validate(bad) {
		t.Error("accepted an unknown status")
	}

	bad = goodSummary()
	bad.Funcs = make([]FuncCost, MaxFunctions+1)
	for i := 0; i < len(bad.Funcs); i++ {
		bad.Funcs[i] = FuncCost{Name: "F", Gas: 1, Max: 2, Status: "pass"}
	}
	if Validate(bad) {
		t.Error("accepted too many functions")
	}
}

func TestValidateRejectsBadHash(t *testing.T) {
	bad := goodSummary()
	bad.ReportHash = "sha256:short"
	if Validate(bad) {
		t.Error("accepted a short hash")
	}

	bad = goodSummary()
	bad.ReportHash = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdeZ"
	if Validate(bad) {
		t.Error("accepted a non-hex hash")
	}
}

func TestEscape(t *testing.T) {
	got := Escape(`<script>&"'`)
	want := "&lt;script&gt;&amp;&#34;&#39;"
	if got != want {
		t.Errorf("Escape = %q, want %q", got, want)
	}
	if Escape("plain text") != "plain text" {
		t.Error("Escape changed plain text")
	}
	if Escape("café") != "café" {
		t.Error("Escape changed Unicode text")
	}
}

func TestValidateRejectsBadLabels(t *testing.T) {
	bad := []struct {
		name string
		set  func(*Summary)
	}{
		{"empty source", func(s *Summary) { s.Source = "" }},
		{"empty tool version", func(s *Summary) { s.ToolVersion = "" }},
		{"source too long", func(s *Summary) { s.Source = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" }},
		{"tool version too long", func(s *Summary) { s.ToolVersion = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" }},
		{"pipe in source", func(s *Summary) { s.Source = "a|b" }},
		{"newline in source", func(s *Summary) { s.Source = "a\nb" }},
		{"space in tool version", func(s *Summary) { s.ToolVersion = "0.1.0 dev" }},
		{"markup in source", func(s *Summary) { s.Source = "<b>x" }},
	}
	for i := 0; i < len(bad); i++ {
		summary := goodSummary()
		bad[i].set(&summary)
		if Validate(summary) {
			t.Errorf("accepted %s", bad[i].name)
		}
	}
	good := goodSummary()
	good.Source = "mainnet"
	good.ToolVersion = "v0.1.0_rc-1"
	if !Validate(good) {
		t.Error("rejected valid labels")
	}
}
