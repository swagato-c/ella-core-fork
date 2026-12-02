// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package ue

import (
	"encoding/hex"
	"fmt"

	"github.com/ellanetworks/core/internal/models"
	"github.com/ellanetworks/core/nas/fgs"
)

// nasSNSSAI renders an S-NSSAI as its NAS IE value: an SST and, when set, a
// 3-octet SD given in hex.
func nasSNSSAI(s models.Snssai) (fgs.SNSSAI, error) {
	if s.Sst < 0 || s.Sst > 255 {
		return fgs.SNSSAI{}, fmt.Errorf("SST %d is out of range", s.Sst)
	}

	out := fgs.SNSSAI{SST: uint8(s.Sst)}

	if s.Sd == "" {
		return out, nil
	}

	sd, err := hex.DecodeString(s.Sd)
	if err != nil {
		return fgs.SNSSAI{}, fmt.Errorf("SD %q: %w", s.Sd, err)
	}

	if len(sd) != 3 {
		return fgs.SNSSAI{}, fmt.Errorf("SD %q is %d octets, want 3", s.Sd, len(sd))
	}

	out.SD = &[3]byte{sd[0], sd[1], sd[2]}

	return out, nil
}
