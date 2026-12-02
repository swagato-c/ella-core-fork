// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package gnb

import (
	"fmt"

	"github.com/ellanetworks/core/ngap"
	"github.com/ellanetworks/core/tester/logger"
	"go.uber.org/zap"
)

func handleUEContextReleaseCommand(gnb *GnodeB, value []byte) error {
	cmd, err := ngap.ParseUEContextReleaseCommand(value)
	if err != nil {
		return fmt.Errorf("could not parse UEContextReleaseCommand: %w", err)
	}

	// The AMF may address the UE by the pair or by the AMF UE NGAP ID alone
	// (TS 38.413 §9.2.2.5); only the pair names a RAN UE this gNB can resolve.
	pair := cmd.UENGAPIDs.UENGAPIDPair
	if pair == nil {
		return fmt.Errorf("UEContextReleaseCommand carries no RAN UE NGAP ID")
	}

	amfUEID, ranUEID := int64(pair.AMFUENGAPID), int64(pair.RANUENGAPID)

	logger.GnbLogger.Debug("Received UE Context Release Command",
		zap.String("Cause", causeName(cmd.Cause)),
		zap.Int64("RAN UE NGAP ID", ranUEID),
		zap.Int64("AMF UE NGAP ID", amfUEID),
	)

	// A context with no UE behind it is one this gNB admitted as a handover
	// target for a UE that never arrived. An AMF may release it when the
	// handover is cancelled, and the gNB still completes the release
	// (TS 38.413 v19.4.0 §8.3.3.2).
	ue, noUE := gnb.LoadUE(ranUEID)
	if noUE != nil {
		logger.GnbLogger.Debug("Releasing a UE context with no UE", zap.Int64("RAN UE NGAP ID", ranUEID), zap.Error(noUE))
	}

	rrcRelease := func() {
		if noUE == nil {
			ue.RRCRelease()
		}
	}

	var released [16]bool

	for _, session := range gnb.pduSessionsFor(ranUEID) {
		if session.PDUSessionID >= 0 && int(session.PDUSessionID) < len(released) {
			released[session.PDUSessionID] = true
		}
	}

	selMcc, selMnc := gnb.explicitPLMN(ranUEID)

	err = gnb.SendUEContextReleaseComplete(&UEContextReleaseCompleteOpts{
		AMFUENGAPID:   amfUEID,
		RANUENGAPID:   ranUEID,
		PDUSessionIDs: released,
		Mcc:           gnb.MCC,
		Mnc:           gnb.MNC,
		SelectedMcc:   selMcc,
		SelectedMnc:   selMnc,
		GnbID:         gnb.GnbID,
		Tac:           gnb.TAC,
	})
	if err != nil {
		rrcRelease()

		return fmt.Errorf("could not send UEContextReleaseComplete: %v", err)
	}

	gnb.dropPDUSessions(ranUEID)
	gnb.dropRadioCapabilityReport(ranUEID)
	gnb.dropUEContext(ranUEID)
	gnb.dropSelectedPLMN(ranUEID)

	rrcRelease()

	logger.GnbLogger.Debug(
		"Sent UE Context Release Complete",
		zap.Int64("RAN UE NGAP ID", ranUEID),
		zap.Int64("AMF UE NGAP ID", amfUEID),
	)

	return nil
}

// causeName renders a Cause the AMF may legitimately omit (ignore criticality).
func causeName(cause *ngap.Cause) string {
	if cause == nil {
		return "absent"
	}

	return cause.String()
}
