// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package s1enb

import (
	"testing"

	"github.com/ellanetworks/core/nas/eps"
	"github.com/ellanetworks/core/tester/coreprofile"
)

// An MME may leave the GUTI out of a TAU Accept (TS 24.301 v19.8.0
// §5.5.3.2.4). The UE then keeps its GUTI and sends no Tracking Area Update
// Complete: this eNB has no MME association, so any uplink would fail.
func TestATAUAcceptWithNoGUTILeavesTheUEItsGUTI(t *testing.T) {
	e := &ENB{profile: coreprofile.Profile{Name: "keeps-the-guti"}}
	old := testGUTI()

	got, err := e.acknowledgeTrackingAreaUpdateAccept(securedTestUE(t), 1, 1, &eps.TrackingAreaUpdateAccept{}, old)
	if err != nil {
		t.Fatalf("acknowledge: %v", err)
	}

	if got != old {
		t.Errorf("GUTI after the TAU = %+v, want the old one", got)
	}
}

func TestATAUAcceptWithNoGUTIFailsWhenTheProfileReallocates(t *testing.T) {
	e := &ENB{profile: coreprofile.EllaCore()}

	if _, err := e.acknowledgeTrackingAreaUpdateAccept(securedTestUE(t), 1, 1, &eps.TrackingAreaUpdateAccept{}, testGUTI()); err == nil {
		t.Error("accepted a TAU Accept with no GUTI from a core whose profile reallocates it")
	}
}
