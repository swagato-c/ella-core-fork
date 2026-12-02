// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

//go:build linux && !386

package gnb_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/sctp"
	"github.com/ellanetworks/core/tester/gnb"
)

// TestStartAdvertisesTheConfiguredSD checks that the NG Setup Request a
// started gNB sends carries the SD it was given. An AMF builds the Allowed
// NSSAI only from S-NSSAIs the TA supports (TS 23.501 v19.9.0 §5.15.5.2.1),
// so a dropped SD leaves a UE on that slice with none.
func TestStartAdvertisesTheConfiguredSD(t *testing.T) {
	skipIfNoSCTP(t)

	received := make(chan []byte, 1)

	srv := sctp.NewServer(sctp.Config{PPID: 60, Name: "TEST"}, sctp.Callbacks{
		Dispatch: func(_ context.Context, _ *sctp.SCTPConn, msg []byte) {
			select {
			case received <- append([]byte(nil), msg...):
			default:
			}
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	ln, err := new(sctp.ListenConfig).Listen(ctx, &sctp.SCTPAddr{IPAddrs: []net.IPAddr{{IP: net.IPv4(127, 0, 0, 1)}}})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	srv.Serve(ctx, ln)

	t.Cleanup(func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()

		srv.Shutdown(shutdownCtx)
	})

	g, err := gnb.Start(&gnb.StartOpts{
		GnbID:           "000102",
		MCC:             "001",
		MNC:             "01",
		SST:             1,
		SD:              "102030",
		TAC:             "000001",
		Name:            "test",
		CoreN2Addresses: []string{ln.Addr().String()},
		GnbN2Address:    "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	t.Cleanup(g.Close)

	var msg []byte
	select {
	case msg = <-received:
	case <-time.After(8 * time.Second):
		t.Fatal("the AMF side never received the NG Setup Request")
	}

	pdu, err := ngap.Unmarshal(msg)
	if err != nil {
		t.Fatalf("decode PDU: %v", err)
	}

	im, ok := pdu.(*ngap.InitiatingMessage)
	if !ok || im.ProcedureCode != ngap.ProcNGSetup {
		t.Fatalf("got %T, want an NG Setup Request", pdu)
	}

	req, err := ngap.ParseNGSetupRequest(im.Value)
	if err != nil {
		t.Fatalf("parse NG Setup Request: %v", err)
	}

	slices := req.SupportedTAList[0].BroadcastPLMNList[0].TAISliceSupportList
	if len(slices) != 1 {
		t.Fatalf("advertised %d slices, want 1", len(slices))
	}

	sd := slices[0].SNSSAI.SD
	if sd == nil || *sd != (ngap.SD{0x10, 0x20, 0x30}) {
		t.Fatalf("advertised SD %v, want 102030", sd)
	}
}
