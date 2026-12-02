// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package coreprofile_test

import (
	"testing"
	"time"

	"github.com/ellanetworks/core/nas"
	"github.com/ellanetworks/core/nas/fgs"
	"github.com/ellanetworks/core/tester/coreprofile"
)

// The capability every 5G scenario's UE advertises: NIA2, and NEA0 and NEA2.
var scenarioUE = fgs.UESecurityCapability{EA: 0xa0, IA: 0x20}

func TestAnExpectedValueMatchesOnlyItself(t *testing.T) {
	want := coreprofile.Exactly(3600 * time.Second)

	if !want.Matches(3600 * time.Second) {
		t.Error("Exactly(3600 s) does not match 3600 s")
	}

	if want.Matches(54 * time.Minute) {
		t.Error("Exactly(3600 s) matches 54 min")
	}
}

func TestAnyMatchesEveryValue(t *testing.T) {
	var unset coreprofile.Expected[time.Duration]

	for _, d := range []time.Duration{0, time.Second, 54 * time.Minute} {
		if !unset.Matches(d) {
			t.Errorf("the zero Expected does not match %s", d)
		}
	}
}

// The AMF takes the highest-priority algorithm in its list that the UE
// supports (TS 33.501 v19.7.0 §6.7.1).
func TestTheCoreSelectsItsMostPreferredAlgorithmTheUESupports(t *testing.T) {
	p := coreprofile.Profile{
		NASIntegrity: []nas.IntegrityAlgorithm{nas.IntegritySNOW3G, nas.IntegrityAES},
		NASCiphering: []nas.CipheringAlgorithm{nas.CipheringSNOW3G, nas.CipheringNull, nas.CipheringAES},
	}

	integrity, ciphering, err := p.SelectedNASAlgorithms(scenarioUE)
	if err != nil {
		t.Fatal(err)
	}

	if integrity != nas.IntegrityAES || ciphering != nas.CipheringNull {
		t.Errorf("selected %s and %s, want 128-NIA2 and NEA0", integrity, ciphering)
	}
}

func TestNoCommonAlgorithmIsAnError(t *testing.T) {
	p := coreprofile.Profile{
		NASIntegrity: []nas.IntegrityAlgorithm{nas.IntegritySNOW3G},
		NASCiphering: []nas.CipheringAlgorithm{nas.CipheringAES},
	}

	if _, _, err := p.SelectedNASAlgorithms(scenarioUE); err == nil {
		t.Error("selected an integrity algorithm the UE does not support")
	}
}

func TestEllaCoreSelectsNIA2AndNEA2(t *testing.T) {
	integrity, ciphering, err := coreprofile.EllaCore().SelectedNASAlgorithms(scenarioUE)
	if err != nil {
		t.Fatal(err)
	}

	if integrity != nas.IntegrityAES || ciphering != nas.CipheringAES {
		t.Errorf("Ella Core selects %s and %s, want 128-NIA2 and 128-NEA2", integrity, ciphering)
	}
}
