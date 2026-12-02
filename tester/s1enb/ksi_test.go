// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package s1enb

import (
	"testing"

	"github.com/ellanetworks/core/nas/eps"
)

// A UE with a current EPS security context sends its eKSI in every request
// that carries a NAS key set identifier (TS 24.301 v19.8.0 §4.4.2.1), so the
// MME can find the context. securedTestUE holds eKSI 3.

func TestServiceRequestCarriesTheCurrentKSI(t *testing.T) {
	ue := securedTestUE(t)

	wire, err := ue.buildServiceRequest()
	if err != nil {
		t.Fatal(err)
	}

	sr, err := eps.ParseServiceRequest(wire)
	if err != nil {
		t.Fatalf("parse service request: %v", err)
	}

	if sr.KSI != 3 {
		t.Fatalf("KSI = %d, want the current eKSI 3", sr.KSI)
	}
}
