// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package gnb

import (
	"testing"

	"github.com/ellanetworks/core/nas"
	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/tester/coreprofile"
	"github.com/ellanetworks/core/tester/scenarios"
)

func ngSetupResponseServing(t *testing.T, slices ...ngap.SNSSAI) *ngap.NGSetupResponse {
	t.Helper()

	plmn, err := nas.PLMN{MCC: scenarios.DefaultMCC, MNC: scenarios.DefaultMNC}.Octets()
	if err != nil {
		t.Fatal(err)
	}

	item := ngap.PLMNSupportItem{PLMNIdentity: ngap.PLMNIdentity(plmn)}
	for _, s := range slices {
		item.SliceSupportList = append(item.SliceSupportList, ngap.SliceSupportItem{SNSSAI: s})
	}

	capacity := uint8(255)

	return &ngap.NGSetupResponse{
		AMFName:             "amf",
		ServedGUAMIList:     ngap.ServedGUAMIList{{}},
		RelativeAMFCapacity: &capacity,
		PLMNSupportList:     ngap.PLMNSupportList{item},
	}
}

// defaultSlice is scenarios.DefaultSST and DefaultSD ("102030"), the slice
// every scenario provisions in Ella Core.
var (
	defaultSlice = ngap.SNSSAI{SST: scenarios.DefaultSST, SD: &ngap.SD{0x10, 0x20, 0x30}}
	secondSlice  = ngap.SNSSAI{SST: 2}
)

func TestTheDefaultSliceIsTheScenariosDefault(t *testing.T) {
	if got := snssai(defaultSlice); got.SD != scenarios.DefaultSD {
		t.Errorf("test slice SD %q, scenarios.DefaultSD %q", got.SD, scenarios.DefaultSD)
	}
}

func TestEllaCoreSupportsOnlyTheDefaultSlice(t *testing.T) {
	if err := validateNGSetupResponse(ngSetupResponseServing(t, defaultSlice), coreprofile.EllaCore()); err != nil {
		t.Errorf("rejected Ella Core's one default slice: %v", err)
	}

	if err := validateNGSetupResponse(ngSetupResponseServing(t, defaultSlice, secondSlice), coreprofile.EllaCore()); err == nil {
		t.Error("accepted a second slice from Ella Core")
	}
}

func TestAProfileThatLeavesTheSlicesToTheCoreAcceptsAny(t *testing.T) {
	flexicore, err := coreprofile.Named("flexicore")
	if err != nil {
		t.Fatal(err)
	}

	if err := validateNGSetupResponse(ngSetupResponseServing(t, defaultSlice, secondSlice), flexicore); err != nil {
		t.Errorf("rejected two slices under a profile that leaves the slices to the core: %v", err)
	}
}
