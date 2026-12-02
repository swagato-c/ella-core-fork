// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package gnb

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/ellanetworks/core/nas"
	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/tester/coreprofile"
	"github.com/ellanetworks/core/tester/gnb"
	"github.com/ellanetworks/core/tester/scenarios"
	"github.com/ellanetworks/core/tester/testutil"
	"github.com/spf13/pflag"
	"golang.org/x/sync/errgroup"
)

const numRadios = 24

func init() {
	scenarios.Register(scenarios.Scenario{
		Name:      "gnb/ngap/setup_response",
		BindFlags: func(fs *pflag.FlagSet) any { return struct{}{} },
		Run:       runNGSetupResponse,
	})
}

func runNGSetupResponse(_ context.Context, env scenarios.Env, _ any) error {
	eg := errgroup.Group{}

	for i := range numRadios {
		idx := i

		eg.Go(func() error { return ngSetupOneRadio(env, idx) })
	}

	if err := eg.Wait(); err != nil {
		return fmt.Errorf("NGSetup: %w", err)
	}

	return nil
}

func ngSetupOneRadio(env scenarios.Env, index int) error {
	g := env.FirstGNB()

	node, err := gnb.Start(&gnb.StartOpts{
		GnbID:           fmt.Sprintf("%06x", index+1),
		MCC:             scenarios.DefaultMCC,
		MNC:             scenarios.DefaultMNC,
		SST:             scenarios.DefaultSST,
		SD:              scenarios.DefaultSD,
		DNN:             scenarios.DefaultDNN,
		TAC:             scenarios.DefaultTAC,
		Name:            fmt.Sprintf("Ella-Core-Tester-%d", index),
		CoreN2Addresses: env.CoreN2Addresses,
		GnbN2Address:    g.N2Address,
	})
	if err != nil {
		return fmt.Errorf("start gNB %d: %w", index, err)
	}

	defer node.Close()

	frame, err := node.WaitForMessage(
		gnb.Successful,
		ngap.ProcNGSetup,
		500*time.Millisecond,
	)
	if err != nil {
		return fmt.Errorf("wait NGSetupResponse: %w", err)
	}

	if err := testutil.ValidateSCTP(frame.Info, 60, 0); err != nil {
		return fmt.Errorf("SCTP validation: %w", err)
	}

	resp, err := ngap.ParseNGSetupResponse(frame.Value)
	if err != nil {
		return fmt.Errorf("parse NGSetupResponse: %w", err)
	}

	return validateNGSetupResponse(resp, env.CoreProfile())
}

// validateNGSetupResponse checks resp for the scenarios' PLMN, and its AMF
// name and slices against profile.
func validateNGSetupResponse(resp *ngap.NGSetupResponse, profile coreprofile.Profile) error {
	if !profile.AMFName.Matches(resp.AMFName) {
		return fmt.Errorf("AMF Name: got %q, want %s", resp.AMFName, profile.AMFName)
	}

	if len(resp.ServedGUAMIList) == 0 {
		return fmt.Errorf("GUAMI List missing")
	}

	if resp.RelativeAMFCapacity == nil {
		return fmt.Errorf("relative AMF Capacity missing")
	}

	if len(resp.PLMNSupportList) != 1 {
		return fmt.Errorf("PLMN Support List: got %d entries, want 1", len(resp.PLMNSupportList))
	}

	plmn := resp.PLMNSupportList[0]

	mcc, mnc := plmnIDToString(plmn.PLMNIdentity)
	if mcc != scenarios.DefaultMCC {
		return fmt.Errorf("MCC: got %q, want %q", mcc, scenarios.DefaultMCC)
	}

	if mnc != scenarios.DefaultMNC {
		return fmt.Errorf("MNC: got %q, want %q", mnc, scenarios.DefaultMNC)
	}

	want, ok := profile.SupportedSlice.Value()
	if !ok {
		return nil
	}

	if len(plmn.SliceSupportList) != 1 {
		return fmt.Errorf("slice support list: got %d entries, want 1", len(plmn.SliceSupportList))
	}

	if got := snssai(plmn.SliceSupportList[0].SNSSAI); got != want {
		return fmt.Errorf("supported slice: got %+v, want %+v", got, want)
	}

	return nil
}

// plmnIDToString decodes the TBCD PLMN identity back to MCC/MNC digit strings
// (TS 23.003 §2.2).
func plmnIDToString(id ngap.PLMNIdentity) (string, string) {
	p, err := nas.ParsePLMN([3]byte(id))
	if err != nil {
		return "", ""
	}

	return p.MCC, p.MNC
}

func snssai(s ngap.SNSSAI) coreprofile.SNSSAI {
	sd := ""
	if s.SD != nil {
		sd = hex.EncodeToString(s.SD[:])
	}

	return coreprofile.SNSSAI{SST: int32(s.SST), SD: sd}
}
