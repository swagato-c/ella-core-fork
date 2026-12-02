// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package validate

import (
	"testing"

	"github.com/ellanetworks/core/nas/fgs"
	"github.com/ellanetworks/core/tester/coreprofile"
)

// 25000 × 4 kbps, which Open5GS sends, is the same 100 Mbps as 100 × 1 Mbps,
// which Ella Core sends (TS 24.501 v19.8.0 Table 9.11.4.14.1: unit 2 is 4 kbps).
var open5GSAMBR = fgs.SessionAMBR{DownlinkUnit: 0x02, Downlink: 25000, UplinkUnit: 0x02, Uplink: 25000}

func TestSessionAMBRInAnyUnitMatchesItsBitRate(t *testing.T) {
	opts := &ExpectedPDUSessionEstablishmentAccept{MaximumBitRateUplinkMbps: 100, MaximumBitRateDownlinkMbps: 100}

	if err := sessionAMBR(open5GSAMBR, opts); err != nil {
		t.Errorf("100 Mbps in 4 kbps units: %v", err)
	}
}

func TestSessionAMBRWithTheWrongBitRateFails(t *testing.T) {
	opts := &ExpectedPDUSessionEstablishmentAccept{MaximumBitRateUplinkMbps: 100, MaximumBitRateDownlinkMbps: 60}

	if err := sessionAMBR(open5GSAMBR, opts); err == nil {
		t.Error("accepted 100 Mbps downlink where 60 Mbps was expected")
	}
}

func TestSessionAMBRInAnotherUnitThanTheProfileExpectsFails(t *testing.T) {
	opts := &ExpectedPDUSessionEstablishmentAccept{
		MaximumBitRateUplinkMbps:   100,
		MaximumBitRateDownlinkMbps: 100,
		SessionAMBRUnit:            coreprofile.Exactly(fgs.SessionAMBRUnit1Mbps),
	}

	if err := sessionAMBR(open5GSAMBR, opts); err == nil {
		t.Error("accepted 4 kbps units where the profile expects 1 Mbps")
	}
}
