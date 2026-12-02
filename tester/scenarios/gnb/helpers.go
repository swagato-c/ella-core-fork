// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package gnb

import (
	"context"
	"fmt"
	"time"

	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/tester/gnb"
	"github.com/ellanetworks/core/tester/probe"
	"github.com/ellanetworks/core/tester/scenarios"
)

func awaitDownlinkReady() {
	time.Sleep(scenarios.DatapathSettleDelay)
}

func wantsIPv6Probe(env scenarios.Env) bool {
	return env.IPFamily() == scenarios.IPv6Only
}

func handoverTunnelAddress(env scenarios.Env, session gnb.PDUSessionResult) string {
	if wantsIPv6Probe(env) {
		return session.UEIPv6 + "/64"
	}

	return session.UEIPv4 + "/16"
}

func awaitHandoverTunnelReady(env scenarios.Env, iface string) error {
	if !wantsIPv6Probe(env) {
		awaitDownlinkReady()

		return nil
	}

	if err := gnb.WaitForULAAddr(iface, scenarios.DefaultUEIPv6Pool, 5*time.Second); err != nil {
		return fmt.Errorf("timeout waiting for a ULA address on %s: %w", iface, err)
	}

	return nil
}

func handoverProbe(ctx context.Context, env scenarios.Env, iface string) error {
	return probe.Run(ctx, probe.ICMP, iface, env.PingDestination(), scenarios.DefaultProbePort, wantsIPv6Probe(env))
}

func startGNB(env scenarios.Env) (*gnb.GnodeB, error) {
	return startGNBWithSlices(env, nil)
}

// startGNBWithSlices starts the default gNB advertising slices in its NG
// Setup; nil advertises only the default slice.
func startGNBWithSlices(env scenarios.Env, slices []gnb.SliceOpt) (*gnb.GnodeB, error) {
	g := env.FirstGNB()

	gNodeB, err := gnb.Start(&gnb.StartOpts{
		GnbID:           scenarios.DefaultGNBID,
		MCC:             scenarios.DefaultMCC,
		MNC:             scenarios.DefaultMNC,
		SST:             scenarios.DefaultSST,
		SD:              scenarios.DefaultSD,
		DNN:             scenarios.DefaultDNN,
		TAC:             scenarios.DefaultTAC,
		Name:            "Ella-Core-Tester",
		CoreN2Addresses: env.CoreN2Addresses,
		GnbN2Address:    g.N2Address,
		GnbN3Address:    g.N3Address,
		Slices:          slices,
	})
	if err != nil {
		return nil, fmt.Errorf("start gNB: %w", err)
	}

	if _, err := gNodeB.WaitForMessage(gnb.Successful, ngap.ProcNGSetup, scenarios.NGSetupTimeout); err != nil {
		gNodeB.Close()

		return nil, fmt.Errorf("await NG Setup Response: %w", err)
	}

	return gNodeB, nil
}
