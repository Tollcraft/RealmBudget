package samplevm_test

import (
	"path/filepath"
	"testing"

	"github.com/Tollcraft/RealmBudget/internal/samplevm"
)

func TestSamplesRunInVM(t *testing.T) {
	root := filepath.Join("..", "..")
	bad, badGas, err := samplevm.Run(filepath.Join(root, "examples", "sample-realm-bad"), "samplebad")
	if err != nil {
		t.Fatal(err)
	}
	good, goodGas, err := samplevm.Run(filepath.Join(root, "examples", "sample-realm-good"), "samplegood")
	if err != nil {
		t.Fatal(err)
	}
	if bad == "" || good == "" {
		t.Fatalf("Render returned empty output: bad=%q good=%q", bad, good)
	}
	if badGas == 0 || goodGas == 0 {
		t.Fatalf("gas was not measured: bad=%d good=%d", badGas, goodGas)
	}
	t.Logf("bad gas %d, good gas %d", badGas, goodGas)
}
