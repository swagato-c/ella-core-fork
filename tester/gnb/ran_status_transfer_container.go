// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package gnb

import (
	"fmt"

	"github.com/ellanetworks/core/per"
)

// pdcpCount12 is a PDCP COUNT for 12-bit PDCP SNs: COUNTValueForPDCP-SN12
// (TS 38.413 v19.4.0 §9.4.5).
type pdcpCount12 struct {
	sn  int64 // INTEGER (0..4095)
	hfn int64 // INTEGER (0..1048575)
}

// encodeRANStatusTransferContainer encodes, in aligned PER, a
// RANStatusTransfer-TransparentContainer with one DRB using 12-bit PDCP SNs
// and no receive status. The NGAP codec relays this container as opaque
// octets and has no type for it, so the tester builds it here.
func encodeRANStatusTransferContainer(drbID int64, ul, dl pdcpCount12) ([]byte, error) {
	w := per.NewWriter()
	enc := per.Aligned

	// RANStatusTransfer-TransparentContainer: extension bit, iE-Extensions absent.
	w.WriteBit(false)
	w.WriteBit(false)

	// DRBsSubjectToStatusTransferList, SIZE(1..maxnoofDRBs = 32): one item.
	if err := per.EncodeConstrainedWholeNumber(w, enc, 1, 32, 1); err != nil {
		return nil, fmt.Errorf("DRB list size: %w", err)
	}

	// DRBsSubjectToStatusTransferItem: extension bit, iE-Extension absent.
	w.WriteBit(false)
	w.WriteBit(false)

	// DRB-ID ::= INTEGER (1..32, ...).
	if err := per.EncodeInteger(w, enc, per.Bounds{LB: 1, UB: 32, HasLB: true, HasUB: true, Extensible: true}, drbID); err != nil {
		return nil, fmt.Errorf("DRB ID: %w", err)
	}

	// DRBStatusUL CHOICE, alternative 0 of 3: dRBStatusUL12. Its SEQUENCE has an
	// extension bit and two absent optionals (receive status, iE-Extension).
	w.WriteBits(0, 2)
	w.WriteBit(false)
	w.WriteBits(0, 2)

	if err := encodeCOUNTValueForPDCPSN12(w, enc, ul); err != nil {
		return nil, fmt.Errorf("UL COUNT: %w", err)
	}

	// DRBStatusDL CHOICE, alternative 0 of 3: dRBStatusDL12. Its SEQUENCE has an
	// extension bit and one absent optional (iE-Extension).
	w.WriteBits(0, 2)
	w.WriteBit(false)
	w.WriteBit(false)

	if err := encodeCOUNTValueForPDCPSN12(w, enc, dl); err != nil {
		return nil, fmt.Errorf("DL COUNT: %w", err)
	}

	w.AlignToByte()

	return w.Bytes(), nil
}

func encodeCOUNTValueForPDCPSN12(w *per.Writer, enc per.Encoding, c pdcpCount12) error {
	// Extension bit, iE-Extensions absent.
	w.WriteBit(false)
	w.WriteBit(false)

	if err := per.EncodeInteger(w, enc, per.Bounds{LB: 0, UB: 4095, HasLB: true, HasUB: true}, c.sn); err != nil {
		return fmt.Errorf("PDCP-SN: %w", err)
	}

	if err := per.EncodeInteger(w, enc, per.Bounds{LB: 0, UB: 1048575, HasLB: true, HasUB: true}, c.hfn); err != nil {
		return fmt.Errorf("HFN: %w", err)
	}

	return nil
}
