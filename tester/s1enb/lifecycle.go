// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package s1enb

import (
	"encoding/binary"
	"fmt"
	"time"

	"github.com/ellanetworks/core/nas"
	"github.com/ellanetworks/core/nas/eps"
	"github.com/ellanetworks/core/s1ap"
)

// Detach performs a UE-originating EPS detach for an attached UE (TS 24.301
// §5.5.2.2).
func (e *ENB) Detach(ue *UE, mmeUEID, enbUEID int64, timeout time.Duration) error {
	detach, err := ue.buildDetachRequest()
	if err != nil {
		return err
	}

	if err := e.SendUplinkNASTransport(mmeUEID, enbUEID, detach); err != nil {
		return fmt.Errorf("send Detach Request: %w", err)
	}

	// Skip proactive downlink NAS the MME interleaves (e.g. EMM INFORMATION),
	// which a real UE ignores, until the DETACH ACCEPT.
	deadline := time.Now().Add(timeout)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("await Detach Accept: timed out")
		}

		wire, _, err := e.WaitForDownlinkNAS(enbUEID, remaining)
		if err != nil {
			return fmt.Errorf("await Detach Accept: %w", err)
		}

		plain, err := ue.unprotectDownlink(wire)
		if err != nil {
			return fmt.Errorf("unprotect downlink NAS: %w", err)
		}

		mt, err := eps.PeekMessageType(plain)
		if err != nil {
			return fmt.Errorf("peek downlink NAS: %w", err)
		}

		if mt == eps.MsgDetachAccept {
			break
		}
	}

	return e.completeContextRelease(enbUEID, timeout)
}

func (e *ENB) WaitForEMMInformation(ue *UE, enbUEID int64, timeout time.Duration) error {
	wire, _, err := e.WaitForDownlinkNAS(enbUEID, timeout)
	if err != nil {
		return fmt.Errorf("await EMM Information: %w", err)
	}

	plain, err := ue.unprotectDownlink(wire)
	if err != nil {
		return fmt.Errorf("unprotect downlink NAS: %w", err)
	}

	mt, err := eps.PeekMessageType(plain)
	if err != nil {
		return fmt.Errorf("peek downlink NAS: %w", err)
	}

	if mt != eps.MsgEMMInformation {
		return fmt.Errorf("await EMM Information: got message type 0x%02x", uint8(mt))
	}

	return nil
}

// ReleaseContext performs an eNB-initiated S1 UE context release (TS 36.413
// §8.3.2), dropping the UE to ECM-IDLE.
func (e *ENB) ReleaseContext(mmeUEID, enbUEID int64, cause s1ap.Cause, timeout time.Duration) error {
	if err := e.SendUEContextReleaseRequest(mmeUEID, enbUEID, cause); err != nil {
		return err
	}

	return e.completeContextRelease(enbUEID, timeout)
}

// ServiceRequestResult reports the S1 identifiers and re-established S1-U endpoint
// from a completed service request.
type ServiceRequestResult struct {
	MMEUES1APID int64
	ENBUES1APID int64
	GUTI        *eps.EPSMobileIdentity
	UpfAddress  string // S-GW/UPF S1-U address (uplink target)
	ULTEID      uint32 // S-GW/UPF uplink TEID
	DLTEID      uint32 // eNB downlink TEID reported to the MME
	// UERadioCapability is the capability the MME replayed in the Initial Context
	// Setup Request, empty when it sent none (TS 36.413 §9.1.4.1).
	UERadioCapability []byte
}

// ServiceRequestOpts tunes a service-request re-establishment.
type ServiceRequestOpts struct {
	// DLTEID pins the downlink TEID reported at the next re-establishment
	// of the bearer. Zero allocates a fresh one.
	DLTEID uint32
}

// ServiceRequest performs a mobile-originated EPS service request for a UE in
// ECM-IDLE (TS 24.301 §5.6.1), re-establishing the bearer. opts may be nil.
func (e *ENB) ServiceRequest(ue *UE, guti *eps.EPSMobileIdentity, timeout time.Duration, opts *ServiceRequestOpts) (*ServiceRequestResult, error) {
	return e.serviceRequest(ue, guti, false, timeout, opts)
}

// ServiceRequestAnsweringPage is ServiceRequest for a UE woken by a page, so the
// INITIAL UE MESSAGE carries RRC establishment cause mt-Access.
func (e *ENB) ServiceRequestAnsweringPage(ue *UE, guti *eps.EPSMobileIdentity, timeout time.Duration, opts *ServiceRequestOpts) (*ServiceRequestResult, error) {
	return e.serviceRequest(ue, guti, true, timeout, opts)
}

func (e *ENB) serviceRequest(ue *UE, guti *eps.EPSMobileIdentity, answeringPage bool, timeout time.Duration, opts *ServiceRequestOpts) (*ServiceRequestResult, error) {
	if guti == nil {
		return nil, fmt.Errorf("s1enb: service request requires the UE's GUTI")
	}

	enbUEID := e.AllocateENBUEIDFor(ue)

	sr, err := ue.buildServiceRequest()
	if err != nil {
		return nil, err
	}

	send := e.SendInitialUEMessageWithSTMSI
	if answeringPage {
		send = e.SendPagingResponse
	}

	if err := send(enbUEID, guti.GUTI.MMECode, binary.BigEndian.Uint32(guti.GUTI.TMSI[:]), sr); err != nil {
		return nil, err
	}

	icsFrame, err := e.WaitForMessage(enbUEID, Initiating, s1ap.ProcInitialContextSetup, timeout)
	if err != nil {
		return nil, fmt.Errorf("await Initial Context Setup Request (service-request re-establishment): %w", err)
	}

	ics, err := s1ap.ParseInitialContextSetupRequest(icsFrame.Value)
	if err != nil {
		return nil, fmt.Errorf("parse Initial Context Setup Request: %w", err)
	}

	if len(ics.ERABToBeSetup) == 0 {
		return nil, fmt.Errorf("service-request Initial Context Setup without an E-RAB")
	}

	erab := ics.ERABToBeSetup[0]

	upf, err := e.selectUpfAddr(erab.TransportLayerAddress)
	if err != nil {
		return nil, err
	}

	dlTEID := e.allocTEID()
	if opts != nil && opts.DLTEID != 0 {
		dlTEID = opts.DLTEID
	}

	if err := e.sendInitialContextSetupResponse(ics, enbUEID, dlTEID); err != nil {
		return nil, err
	}

	ue.UseConnection(int64(ics.MMEUES1APID), enbUEID)

	// Reallocating the GUTI after a Service Request is the MME's choice
	// (TS 24.301 v19.8.0 §5.4.1.1); the UE keeps its GUTI when none comes.
	reallocated := guti

	if e.profile.GUTIReallocationAfterServiceRequest {
		reallocated, err = e.answerGUTIReallocation(ue, int64(ics.MMEUES1APID), enbUEID, timeout)
		if err != nil {
			return nil, err
		}
	}

	return &ServiceRequestResult{
		GUTI:              reallocated,
		UERadioCapability: []byte(ics.UERadioCapability),
		MMEUES1APID:       int64(ics.MMEUES1APID),
		ENBUES1APID:       enbUEID,
		UpfAddress:        upf.Unmap().String(),
		ULTEID:            uint32(erab.GTPTEID),
		DLTEID:            dlTEID,
	}, nil
}

// PeriodicTrackingAreaUpdate performs a mobile-originated periodic TAU for a UE
// in ECM-IDLE (TS 24.301 §5.5.3.3), acknowledging the GUTI-reallocating TAU
// ACCEPT and releasing back to ECM-IDLE.
func (e *ENB) PeriodicTrackingAreaUpdate(ue *UE, guti *eps.EPSMobileIdentity, timeout time.Duration) error {
	if guti == nil {
		return fmt.Errorf("s1enb: tracking area update requires the UE's GUTI")
	}

	enbUEID := e.AllocateENBUEIDFor(ue)

	tau, err := ue.buildTrackingAreaUpdateRequest(eps.EPSUpdateTypePeriodic, false, guti)
	if err != nil {
		return err
	}

	if err := e.SendInitialUEMessageWithSTMSI(enbUEID, guti.GUTI.MMECode, binary.BigEndian.Uint32(guti.GUTI.TMSI[:]), tau); err != nil {
		return err
	}

	// mmeUEID is taken from the Accept so the Complete is delivered on the
	// connection the MME re-keyed for this update.
	mmeUEID, acceptPlain, err := e.awaitTrackingAreaUpdateAccept(ue, enbUEID, timeout)
	if err != nil {
		return fmt.Errorf("await Tracking Area Update Accept: %w", err)
	}

	accept, err := expectDownlink[*eps.TrackingAreaUpdateAccept](acceptPlain)
	if err != nil {
		return fmt.Errorf("parse Tracking Area Update Accept: %w", err)
	}

	if _, err := e.acknowledgeTrackingAreaUpdateAccept(ue, mmeUEID, enbUEID, accept, guti); err != nil {
		return err
	}

	// With no active flag the MME releases the UE back to ECM-IDLE once the
	// update is done (TS 24.301 §5.5.3.2.4).
	return e.completeContextRelease(enbUEID, timeout)
}

func (e *ENB) TrackingAreaUpdateWithBearerStatus(ue *UE, guti *eps.EPSMobileIdentity,
	status *nas.EPSBearerContextStatus, timeout time.Duration,
) (*AttachResult, error) {
	if guti == nil {
		return nil, fmt.Errorf("s1enb: tracking area update requires the UE's GUTI")
	}

	enbUEID := e.AllocateENBUEIDFor(ue)

	tau, err := ue.buildTrackingAreaUpdateRequestWithBearerStatus(eps.EPSUpdateTypeTA, false, guti, status)
	if err != nil {
		return nil, err
	}

	if err := e.SendInitialUEMessageWithSTMSI(enbUEID, guti.GUTI.MMECode, binary.BigEndian.Uint32(guti.GUTI.TMSI[:]), tau); err != nil {
		return nil, err
	}

	return e.trackingAreaUpdateReturningToIdle(ue, enbUEID, guti, timeout)
}

// trackingAreaUpdateReturningToIdle completes a TAU without the active flag for
// a UE that presented its native GUTI old, and waits for the release back to
// ECM-IDLE.
func (e *ENB) trackingAreaUpdateReturningToIdle(ue *UE, enbUEID int64, old *eps.EPSMobileIdentity, timeout time.Duration) (*AttachResult, error) {
	mmeUEID, acceptPlain, err := e.awaitTrackingAreaUpdateAccept(ue, enbUEID, timeout)
	if err != nil {
		return nil, fmt.Errorf("s1enb: await Tracking Area Update Accept: %w", err)
	}

	accept, err := expectDownlink[*eps.TrackingAreaUpdateAccept](acceptPlain)
	if err != nil {
		return nil, fmt.Errorf("s1enb: parse Tracking Area Update Accept: %w", err)
	}

	guti, err := e.acknowledgeTrackingAreaUpdateAccept(ue, mmeUEID, enbUEID, accept, old)
	if err != nil {
		return nil, err
	}

	if err := e.completeContextRelease(enbUEID, timeout); err != nil {
		return nil, fmt.Errorf("s1enb: release the UE back to ECM-IDLE: %w", err)
	}

	return &AttachResult{
		MMEUES1APID:  mmeUEID,
		ENBUES1APID:  enbUEID,
		GUTI:         guti,
		BearerStatus: accept.EPSBearerContextStatus,
		EMMCause:     accept.Cause,
	}, nil
}

// acknowledgeTrackingAreaUpdateAccept answers a TAU Accept for a UE that
// presented its native GUTI old and returns the GUTI the UE holds afterwards.
// A new GUTI is the MME's choice (TS 24.301 v19.8.0 §5.5.3.2.4): with one the
// UE adopts it and sends Tracking Area Update Complete; without one it keeps
// old and sends nothing. The core profile says which this MME does.
func (e *ENB) acknowledgeTrackingAreaUpdateAccept(ue *UE, mmeUEID, enbUEID int64, accept *eps.TrackingAreaUpdateAccept,
	old *eps.EPSMobileIdentity,
) (*eps.EPSMobileIdentity, error) {
	if accept.GUTI == nil {
		if e.profile.GUTIReallocationAfterTAU {
			return nil, fmt.Errorf("tracking area update accept carries no GUTI, but core profile %q reallocates it after every TAU", e.profile.Name)
		}

		return old, nil
	}

	complete, err := ue.buildTrackingAreaUpdateComplete()
	if err != nil {
		return nil, err
	}

	if err := e.SendUplinkNASTransport(mmeUEID, enbUEID, complete); err != nil {
		return nil, fmt.Errorf("send Tracking Area Update Complete: %w", err)
	}

	return accept.GUTI, nil
}

// awaitTrackingAreaUpdateAccept waits for the UE's TAU Accept, dispatching any
// other downlink NAS that arrives first.
func (e *ENB) awaitTrackingAreaUpdateAccept(ue *UE, enbUEID int64, timeout time.Duration) (int64, []byte, error) {
	const want = eps.MsgTrackingAreaUpdateAccept

	deadline := time.Now().Add(timeout)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return 0, nil, fmt.Errorf("timed out awaiting message type %#x", want)
		}

		wire, mmeUEID, err := e.WaitForDownlinkNAS(enbUEID, remaining)
		if err != nil {
			return 0, nil, err
		}

		plain, err := ue.unprotectDownlink(wire)
		if err != nil {
			return 0, nil, fmt.Errorf("unprotect downlink NAS: %w", err)
		}

		mt, err := eps.PeekMessageType(plain)
		if err != nil {
			return 0, nil, fmt.Errorf("peek downlink NAS: %w", err)
		}

		if mt == want {
			return mmeUEID, plain, nil
		}

		if _, err := ue.dispatchUnsolicited(mmeUEID, enbUEID, plain); err != nil {
			return 0, nil, err
		}
	}
}

func (e *ENB) completeContextRelease(enbUEID int64, timeout time.Duration) error {
	cmd, err := e.WaitForUEContextReleaseCommand(enbUEID, timeout)
	if err != nil {
		return fmt.Errorf("await UE Context Release Command: %w", err)
	}

	// The MME may address the UE by the pair or by the MME UE S1AP ID alone
	// (TS 36.413 §9.1.4.6); only the pair names an eNB UE this simulator can
	// answer for.
	pair := cmd.UES1APIDs.UES1APIDPair
	if pair == nil {
		return fmt.Errorf("UE Context Release Command carries no eNB UE S1AP ID")
	}

	e.dropCapabilityReport(int64(pair.ENBUES1APID))

	return e.SendUEContextReleaseComplete(int64(pair.MMEUES1APID), int64(pair.ENBUES1APID))
}
