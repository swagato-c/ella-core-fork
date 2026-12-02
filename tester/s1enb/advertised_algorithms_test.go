// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package s1enb

import (
	"testing"

	"github.com/ellanetworks/core/nas/eps"
)

// TestUEAdvertisesOnlyAlgorithmsItCanRun checks that every EEA and EIA the
// UE puts in its Attach Request's UE network capability can actually protect
// NAS for it. The MME selects its highest-priority algorithm among those the
// UE advertises (TS 33.401 v19.2.0 §7.2.4.3.1), so advertising one the UE
// cannot run fails the Security Mode procedure on a core that prefers it.
func TestUEAdvertisesOnlyAlgorithmsItCanRun(t *testing.T) {
	ue := (&ENB{}).NewUE("001010000000001", [16]byte{}, [16]byte{})

	b, err := ue.buildAttachRequest()
	if err != nil {
		t.Fatal(err)
	}

	req, err := eps.ParseAttachRequest(b)
	if err != nil {
		t.Fatalf("parse attach request: %v", err)
	}

	caps := req.UENetworkCapability

	for alg := uint8(0); alg < 8; alg++ {
		if caps.SupportsEEA(alg) {
			runs := &UE{kasme: make([]byte, 32), eea: alg, eia: 2}
			if err := runs.deriveNASKeys(); err != nil {
				t.Errorf("advertises EEA%d, which it cannot run: %v", alg, err)
			}
		}

		if caps.SupportsEIA(alg) {
			runs := &UE{kasme: make([]byte, 32), eea: 0, eia: alg}
			if err := runs.deriveNASKeys(); err != nil {
				t.Errorf("advertises EIA%d, which it cannot run: %v", alg, err)
			}
		}
	}

	if !caps.SupportsEEA(2) || !caps.SupportsEIA(2) {
		t.Errorf("UE network capability %+v, want EEA2 and EIA2 among the algorithms", caps)
	}
}
