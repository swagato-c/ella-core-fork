// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package ue

import (
	"testing"

	"github.com/ellanetworks/core/internal/models"
	"github.com/ellanetworks/core/nas/fgs"
	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/tester/ue/sidf"
)

type discardUplink struct{}

func (discardUplink) SendUplinkNAS([]byte, int64, int64) error { return nil }

func (discardUplink) SendInitialUEMessage([]byte, int64, []byte, ngap.RRCEstablishmentCause) error {
	return nil
}

// A UE that will use more than one slice requests each of them, since the AMF
// rejects a session on an S-NSSAI outside the Allowed NSSAI (TS 24.501 v19.8.0
// §6.4.1.2). The Requested NSSAI is not a cleartext IE (§4.4.6), so it travels
// in the full Registration Request the UE replays in Security Mode Complete.
func TestRegistrationRequestCarriesTheRequestedNSSAI(t *testing.T) {
	u, err := NewUE(&UEOpts{
		GnodeB:           discardUplink{},
		Msin:             "0000000001",
		K:                "640f441067cd56f1474cbcacd7a0588f",
		OpC:              "cb698a2341629c3241ae01de9d89de4f",
		Amf:              "80000000000000000000000000000000",
		Sqn:              "000000000022",
		Mcc:              "001",
		Mnc:              "01",
		Sst:              1,
		Sd:               "102030",
		DNN:              "internet",
		IMEISV:           "3569380356438091",
		RoutingIndicator: "0000",
		HomeNetworkPublicKey: sidf.HomeNetworkPublicKey{
			ProtectionScheme: sidf.NullScheme,
			PublicKeyID:      "0",
		},
		RequestedNSSAI: []models.Snssai{
			{Sst: 1, Sd: "102030"},
			{Sst: 1, Sd: "204060"},
		},
	})
	if err != nil {
		t.Fatalf("NewUE: %v", err)
	}

	if err := u.SendRegistrationRequest(1, uint8(fgs.RegistrationTypeInitial)); err != nil {
		t.Fatalf("SendRegistrationRequest: %v", err)
	}

	replayed := u.replayForSecurityModeComplete(&fgs.SecurityModeCommand{})

	req, err := fgs.ParseRegistrationRequest(replayed)
	if err != nil {
		t.Fatalf("parse the replayed Registration Request: %v", err)
	}

	want := []fgs.SNSSAI{
		{SST: 1, SD: &[3]byte{0x10, 0x20, 0x30}},
		{SST: 1, SD: &[3]byte{0x20, 0x40, 0x60}},
	}

	if len(req.RequestedNSSAI) != len(want) {
		t.Fatalf("Requested NSSAI = %+v, want %d S-NSSAIs", req.RequestedNSSAI, len(want))
	}

	for i, s := range req.RequestedNSSAI {
		if s.SST != want[i].SST || s.SD == nil || *s.SD != *want[i].SD {
			t.Errorf("Requested NSSAI[%d] = SST %d SD %v, want SST %d SD %x", i, s.SST, s.SD, want[i].SST, *want[i].SD)
		}
	}
}
