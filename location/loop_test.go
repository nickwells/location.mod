package location_test

import (
	"testing"

	"github.com/nickwells/location.mod/location"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestHasLoop(t *testing.T) {
	l1 := location.New("f1")
	l2 := location.New("f2")
	l3 := location.New("f3")

	chain := location.LocChain{*l1, *l2, *l3}

	testCases := []struct {
		testhelper.ID
		locName     string
		chain       location.LocChain
		expHasLoop  bool
		expLoopDesc string
	}{
		{
			ID:          testhelper.MkID("loop expected"),
			locName:     "f2",
			chain:       chain,
			expHasLoop:  true,
			expLoopDesc: "f1:0 --> f2:0 ==> f3:0 ==> Back to f2",
		},
		{
			ID:      testhelper.MkID("loop not expected"),
			locName: "notInIncludeChain",
			chain:   chain,
		},
	}

	for _, tc := range testCases {
		hasLoop, loopDesc := tc.chain.HasLoop(tc.locName)

		testhelper.DiffBool(t, tc.IDStr(), "hasLoop", hasLoop, tc.expHasLoop)
		testhelper.DiffString(t, tc.IDStr(), "loop description",
			loopDesc, tc.expLoopDesc)
	}
}
