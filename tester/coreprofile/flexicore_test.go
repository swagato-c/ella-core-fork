// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package coreprofile_test

import (
	"testing"

	"github.com/ellanetworks/core/nas"
	"github.com/ellanetworks/core/nas/fgs"
	"github.com/ellanetworks/core/tester/coreprofile"
)

func TestFlexicoreSelectsFromItsConfiguredOrders(t *testing.T) {
	p, err := coreprofile.Flexicore(coreprofile.FlexicoreNAS{
		Integrity: []string{"NIA1", "NIA2"},
		Ciphering: []string{"NEA1", "NEA2", "NEA0"},
	})
	if err != nil {
		t.Fatal(err)
	}

	ue := fgs.UESecurityCapability{EA: 0xe0, IA: 0x60} // NEA0-2, NIA1-2

	integrity, ciphering, err := p.SelectedNASAlgorithms(ue)
	if err != nil {
		t.Fatal(err)
	}

	if integrity != nas.IntegritySNOW3G || ciphering != nas.CipheringSNOW3G {
		t.Errorf("selected %s and %s, want 128-NIA1 and 128-NEA1", integrity, ciphering)
	}
}

func TestFlexicoreRefusesAnAlgorithmNameItDoesNotKnow(t *testing.T) {
	for _, cfg := range []coreprofile.FlexicoreNAS{
		{Integrity: []string{"NIA9"}, Ciphering: []string{"NEA2"}},
		{Integrity: []string{"NIA2"}, Ciphering: []string{"EEA2"}},
	} {
		if _, err := coreprofile.Flexicore(cfg); err == nil {
			t.Errorf("Flexicore(%+v) accepted an unknown algorithm", cfg)
		}
	}
}

// The flexicore profile leaves open what flexicore's configuration does not
// set, and counts on no spec-optional behaviour.
func TestFlexicoreLeavesUnconfiguredChoicesOpen(t *testing.T) {
	p, err := coreprofile.Flexicore(coreprofile.AllInOneNAS)
	if err != nil {
		t.Fatal(err)
	}

	if _, set := p.T3512.Value(); set {
		t.Errorf("T3512 = %s, want any", p.T3512)
	}

	if _, set := p.AMFName.Value(); set {
		t.Errorf("AMF Name = %s, want any", p.AMFName)
	}

	if p.RequestsIMEISV || p.GUTIReallocationAfterServiceRequest || p.GUTIReallocationAfterTAU || p.N2ReleaseAfterRegistration {
		t.Errorf("profile %+v counts on a spec-optional behaviour", p)
	}
}

func TestFlexicoreIsBuiltInWithTheAllInOneOrders(t *testing.T) {
	p, err := coreprofile.Named("flexicore")
	if err != nil {
		t.Fatal(err)
	}

	integrity, ciphering, err := p.SelectedNASAlgorithms(scenarioUE)
	if err != nil {
		t.Fatal(err)
	}

	if integrity != nas.IntegrityAES || ciphering != nas.CipheringAES {
		t.Errorf("selected %s and %s, want 128-NIA2 and 128-NEA2", integrity, ciphering)
	}
}
