// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

//go:build linux && !386

package gnb_test

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/sctp"
	"github.com/ellanetworks/core/tester/gnb"
)

// TestReleaseOfAContextWithNoUEIsCompleted covers a target gNB whose
// handover is cancelled: it admitted the UE in its Handover Request
// Acknowledge, but the UE never arrived. An AMF may release that context
// before it acknowledges the cancel (Open5GS does), and the gNB must still
// answer with UE Context Release Complete (TS 38.413 v19.4.0 §8.3.3.2).
func TestReleaseOfAContextWithNoUEIsCompleted(t *testing.T) {
	skipIfNoSCTP(t)

	const admittedRANUEID = 300

	acceptedCh := make(chan *sctp.SCTPConn, 1)
	received := make(chan []byte, 4)

	srv := sctp.NewServer(sctp.Config{PPID: 60, Name: "TEST"}, sctp.Callbacks{
		Dispatch: func(_ context.Context, conn *sctp.SCTPConn, msg []byte) {
			select {
			case acceptedCh <- conn:
			default:
			}

			received <- append([]byte(nil), msg...)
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

	loopback := &sctp.SCTPAddr{IPAddrs: []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}}

	gnbConn, err := sctp.Dial(ctx, "sctp", loopback, &sctp.SCTPAddr{IPAddrs: loopback.IPAddrs, Port: ln.Addr().(*sctp.SCTPAddr).Port}, sctp.InitMsg{NumOstreams: 2, MaxInstreams: 2})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	g := gnb.NewGnodeB("000102", "001", "01", 1, "", "internet", "000001", "test", gnbConn, nil, netip.Addr{})
	t.Cleanup(g.Close)

	if _, err := gnbConn.WriteMsg(marshalNGSetupRequest(t), &sctp.SndRcvInfo{PPID: sctp.PPIDWireOrder(60), Stream: 0}); err != nil {
		t.Fatalf("NG Setup trigger write: %v", err)
	}

	var amfConn *sctp.SCTPConn
	select {
	case amfConn = <-acceptedCh:
	case <-time.After(8 * time.Second):
		t.Fatal("server never dispatched the association")
	}

	<-received // the NG Setup Request

	cmd := &ngap.UEContextReleaseCommand{
		UENGAPIDs: ngap.UENGAPIDs{UENGAPIDPair: &ngap.UENGAPIDPair{AMFUENGAPID: 13, RANUENGAPID: admittedRANUEID}},
		Cause:     new(ngap.CauseRadioNetworkHandoverCancelled.Cause()),
	}

	pdu, err := cmd.Marshal()
	if err != nil {
		t.Fatalf("marshal UEContextReleaseCommand: %v", err)
	}

	if _, err := amfConn.WriteMsg(pdu, &sctp.SndRcvInfo{PPID: sctp.PPIDWireOrder(60), Stream: 1}); err != nil {
		t.Fatalf("write UEContextReleaseCommand: %v", err)
	}

	select {
	case msg := <-received:
		out, err := ngap.Unmarshal(msg)
		if err != nil {
			t.Fatalf("decode the gNB's answer: %v", err)
		}

		so, ok := out.(*ngap.SuccessfulOutcome)
		if !ok || so.ProcedureCode != ngap.ProcUEContextRelease {
			t.Fatalf("gNB answered %T, want UE Context Release Complete", out)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("gNB never answered the release of the context it admitted")
	}
}
