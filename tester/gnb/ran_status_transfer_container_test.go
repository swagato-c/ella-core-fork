// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package gnb_test

import (
	"bytes"
	"testing"

	"github.com/ellanetworks/core/tester/gnb"
)

// TestRANStatusTransferContainerIsWellFormedPER pins the container the source
// gNB sends in the Uplink RAN Status Transfer. The AMF relays it without
// decoding it, but a core that does decode it (Open5GS) answers malformed PER
// with an Error Indication. Wireshark 4.2 decodes these octets as
// RANStatusTransfer-TransparentContainer (TS 38.413 v19.4.0 §9.3.4.10): one
// DRB, ID 1, UL COUNT (PDCP-SN 291, HFN 66051), DL COUNT (PDCP-SN 1110,
// HFN 5), 12-bit PDCP SNs.
func TestRANStatusTransferContainerIsWellFormedPER(t *testing.T) {
	want := []byte{0x00, 0x00, 0x00, 0x01, 0x23, 0x80, 0x01, 0x02, 0x03, 0x00, 0x04, 0x56, 0x00, 0x05}

	if got := gnb.RANStatusTransferContainer(); !bytes.Equal(got, want) {
		t.Fatalf("container = %x, want %x", got, want)
	}
}
