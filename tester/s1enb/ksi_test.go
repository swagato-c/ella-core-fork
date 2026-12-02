// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package s1enb

import (
	"testing"

	"github.com/ellanetworks/core/nas"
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

func TestTrackingAreaUpdateRequestCarriesTheCurrentKSI(t *testing.T) {
	ue := securedTestUE(t)

	wire, err := ue.buildTrackingAreaUpdateRequest(eps.EPSUpdateTypeTA, false, testGUTI())
	if err != nil {
		t.Fatal(err)
	}

	plain, err := unprotected(eps.Unprotect(wire, nas.MakeCount(0, 7), nas.DirectionUplink, ue.sc))
	if err != nil {
		t.Fatalf("unprotect: %v", err)
	}

	req, err := eps.ParseTrackingAreaUpdateRequest(plain)
	if err != nil {
		t.Fatalf("parse tracking area update request: %v", err)
	}

	if req.NASKeySetIdentifier.Value != 3 || req.NASKeySetIdentifier.Mapped {
		t.Fatalf("KSI = %+v, want native 3", req.NASKeySetIdentifier)
	}
}

func TestDetachRequestIdentifiedByIMSICarriesTheCurrentKSI(t *testing.T) {
	ue := securedTestUE(t)

	wire, err := ue.buildDetachRequest()
	if err != nil {
		t.Fatal(err)
	}

	plain, err := unprotected(eps.Unprotect(wire, nas.MakeCount(0, 7), nas.DirectionUplink, ue.sc))
	if err != nil {
		t.Fatalf("unprotect: %v", err)
	}

	req, err := eps.ParseDetachRequestUE(plain)
	if err != nil {
		t.Fatalf("parse detach request: %v", err)
	}

	if req.EPSMobileIdentity.GUTI != nil {
		t.Fatalf("identity = %+v, want the IMSI", req.EPSMobileIdentity)
	}

	if req.NASKeySetIdentifier.Value != 3 || req.NASKeySetIdentifier.Mapped {
		t.Fatalf("KSI = %+v, want native 3", req.NASKeySetIdentifier)
	}
}
