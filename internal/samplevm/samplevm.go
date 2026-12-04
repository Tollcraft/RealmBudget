// Package samplevm runs the sample realms through the Gno VM for tests. gnodev
// cannot call them, so the tests use this path instead of a local chain.
package samplevm

import (
	"fmt"
	"os"

	gno "github.com/gnolang/gno/gnovm/pkg/gnolang"
	"github.com/gnolang/gno/gnovm/pkg/test"
	"github.com/gnolang/gno/tm2/pkg/db/memdb"
	"github.com/gnolang/gno/tm2/pkg/std"
	"github.com/gnolang/gno/tm2/pkg/store"
	"github.com/gnolang/gno/tm2/pkg/store/dbadapter"
	"github.com/gnolang/gno/tm2/pkg/store/iavl"
	stypes "github.com/gnolang/gno/tm2/pkg/store/types"
)

// Run loads the realm in dir as name, calls Render("board") and returns its
// output and gas used. name must match the realm's module path segment.
func Run(dir, name string) (string, int64, error) {
	source, err := os.ReadFile(dir + "/realm.gno")
	if err != nil {
		return "", 0, err
	}
	path := "gno.land/r/realmbudget/" + name
	db := memdb.NewMemDB()
	base := dbadapter.StoreConstructor(db, stypes.StoreOptions{})
	iavlStore := iavl.StoreConstructor(db, stypes.StoreOptions{})
	gasMeter := store.NewInfiniteGasMeter()
	m := test.Machine(gno.NewStore(nil, base, iavlStore), os.Stdout, path, false, gasMeter)
	defer m.Release()

	_, pv := m.RunMemPackage(&std.MemPackage{
		Type:  gno.MPUserProd,
		Name:  name,
		Path:  path,
		Files: []*std.MemFile{{Name: "realm.gno", Body: string(source)}},
	}, true)
	if pv == nil {
		return "", 0, fmt.Errorf("samplevm: package %s did not load", path)
	}
	m.SetActivePackage(pv)
	results := m.Eval(gno.Call(gno.X("Render"), gno.Nx(".cur"), gno.X(`"board"`)))
	if len(results) == 0 {
		return "", 0, fmt.Errorf("samplevm: Render returned no result")
	}
	return results[0].V.String(), gasMeter.GasConsumed(), nil
}
