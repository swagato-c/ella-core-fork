// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

// Package coreprofile holds Core Profiles: what the tester expects of the core
// under test wherever the specs leave the choice to the network. Upstream's
// scenarios hard-coded Ella Core's choices; a Core Profile names them, so the
// same scenarios run against another core with that core's profile.
//
// A profile has two kinds of entry. Values (an algorithm order, a timer, a
// name, a cause) are Expected: Exactly a value, or the zero Expected, which
// accepts whatever the core sends. Flags say whether the core performs a
// procedure the specs leave optional; the tester waits for it only when the
// flag is set.
package coreprofile

import (
	"fmt"
	"time"

	"github.com/ellanetworks/core/nas"
	"github.com/ellanetworks/core/nas/eps"
	"github.com/ellanetworks/core/nas/fgs"
	"github.com/ellanetworks/core/s1ap"
)

// Expected is a value the core is checked against. The zero Expected accepts
// any value: the profile leaves that choice to the core.
type Expected[T comparable] struct {
	value   T
	checked bool
}

// Exactly expects v.
func Exactly[T comparable](v T) Expected[T] {
	return Expected[T]{value: v, checked: true}
}

// Matches reports whether got is acceptable.
func (e Expected[T]) Matches(got T) bool {
	return !e.checked || got == e.value
}

// Value returns the expected value, and false when any value is accepted.
func (e Expected[T]) Value() (T, bool) {
	return e.value, e.checked
}

func (e Expected[T]) String() string {
	if !e.checked {
		return "any"
	}

	return fmt.Sprint(e.value)
}

// SNSSAI is an S-NSSAI as the scenarios configure it: the SST, and the SD
// in hex, empty when the slice has none.
type SNSSAI struct {
	SST int32
	SD  string
}

// Profile is one core's Core Profile.
type Profile struct {
	// Name identifies the profile in logs and on the command line.
	Name string

	// NASIntegrity and NASCiphering are the core's 5G NAS algorithm orders,
	// most preferred first. The AMF selects the first the UE supports
	// (TS 33.501 v19.7.0 §6.7.1), so the tester expects that one in the
	// Security Mode Command.
	NASIntegrity []nas.IntegrityAlgorithm
	NASCiphering []nas.CipheringAlgorithm

	// RequestsIMEISV is set when the core always asks for the IMEISV in the
	// Security Mode Command, which TS 24.501 v19.8.0 §5.4.2.2 leaves optional.
	RequestsIMEISV bool

	// T3512 is the periodic registration update timer in the Registration
	// Accept, which the network chooses (TS 24.501 v19.8.0 §5.5.1.2.4).
	T3512 Expected[time.Duration]

	// SessionAMBRUnit is the unit of the Session-AMBR in the PDU Session
	// Establishment Accept. Any unit expresses the same bit rate
	// (TS 24.501 v19.8.0 §9.11.4.14); the tester compares bit rates either way.
	SessionAMBRUnit Expected[fgs.SessionAMBRUnit]

	// AMFName and MMEName are the names in the NG and S1 Setup Responses,
	// which are configuration.
	AMFName Expected[string]
	MMEName Expected[string]

	// SupportedSlice is the one S-NSSAI the AMF lists for the PLMN in the NG
	// Setup Response's Slice Support List. The slices an AMF supports are
	// configuration (TS 23.501 v19.9.0 §5.15.8); the zero Expected accepts
	// a list of any length.
	SupportedSlice Expected[SNSSAI]

	// UnknownSUPICause and InvalidHomeNetworkKeyCause are the 5GMM causes of a
	// Registration Reject for a SUPI the UDM does not know and for a SUCI
	// concealed with a home network key it does not hold. TS 29.524 v19.0.0
	// §4.2.2.2 maps neither failure onto a 5GMM cause.
	UnknownSUPICause           Expected[fgs.GMMCause]
	InvalidHomeNetworkKeyCause Expected[fgs.GMMCause]

	// UnknownIMSICause is the EMM cause of an Attach Reject for an IMSI the
	// HSS does not know (TS 29.272 v19.5.0 Annex A suggests #8; it is
	// informative).
	UnknownIMSICause Expected[eps.EMMCause]

	// TAURejectReleaseCause is the NAS cause of the UE Context Release
	// Command that follows a Tracking Area Update Reject; TS 36.413 does not
	// fix it.
	TAURejectReleaseCause Expected[s1ap.CauseNas]

	// GUTIReallocationAfterServiceRequest is set when the MME reallocates
	// the GUTI after every 4G Service Request (optional, TS 24.301 v19.8.0
	// §5.4.1.1).
	GUTIReallocationAfterServiceRequest bool

	// GUTIReallocationAfterTAU is set when every Tracking Area Update Accept
	// carries a new GUTI (optional, TS 24.301 v19.8.0 §5.5.3.2.4).
	GUTIReallocationAfterTAU bool

	// N2ReleaseAfterRegistration is set when the AMF releases the N2
	// connection as soon as a registration with no follow-on request
	// completes. TS 24.501 v19.8.0 §5.5.1.2.4 only forbids it while a
	// follow-on request is pending.
	N2ReleaseAfterRegistration bool
}

// SelectedNASAlgorithms returns the 5G NAS algorithms the core selects for a
// UE with capability ue: the first of each order that the UE supports.
func (p Profile) SelectedNASAlgorithms(ue fgs.UESecurityCapability) (nas.IntegrityAlgorithm, nas.CipheringAlgorithm, error) {
	integrity, ok := first(p.NASIntegrity, func(a nas.IntegrityAlgorithm) bool { return ue.SupportsIA(uint8(a)) })
	if !ok {
		return 0, 0, fmt.Errorf("core profile %q: no integrity algorithm of %v is in the UE's %s", p.Name, p.NASIntegrity, ue)
	}

	ciphering, ok := first(p.NASCiphering, func(a nas.CipheringAlgorithm) bool { return ue.SupportsEA(uint8(a)) })
	if !ok {
		return 0, 0, fmt.Errorf("core profile %q: no ciphering algorithm of %v is in the UE's %s", p.Name, p.NASCiphering, ue)
	}

	return integrity, ciphering, nil
}

func first[T any](order []T, supported func(T) bool) (T, bool) {
	for _, a := range order {
		if supported(a) {
			return a, true
		}
	}

	var zero T

	return zero, false
}

// OrEllaCore returns p, or Ella Core's profile when p is unnamed: upstream's
// code was written against Ella Core, so a caller that names no profile keeps
// upstream's behaviour.
func (p Profile) OrEllaCore() Profile {
	if p.Name == "" {
		return EllaCore()
	}

	return p
}

// Named returns the built-in profile called name: Ella Core's, or flexicore's
// for its All-in-one default configuration.
func Named(name string) (Profile, error) {
	switch name {
	case EllaCore().Name:
		return EllaCore(), nil
	case flexicoreName:
		return Flexicore(AllInOneNAS)
	default:
		return Profile{}, fmt.Errorf("no built-in core profile %q (have %q and %q)", name, EllaCore().Name, flexicoreName)
	}
}

// EllaCore is the profile of Ella Core at the fork's upstream pin: the values
// upstream's scenarios hard-coded.
func EllaCore() Profile {
	return Profile{
		Name:            "ella-core",
		NASIntegrity:    []nas.IntegrityAlgorithm{nas.IntegrityAES},
		NASCiphering:    []nas.CipheringAlgorithm{nas.CipheringAES},
		RequestsIMEISV:  true,
		T3512:           Exactly(3600 * time.Second),
		SessionAMBRUnit: Exactly(fgs.SessionAMBRUnit1Mbps),
		AMFName:         Exactly("amf"),
		MMEName:         Exactly("ella"),
		// The slice every scenario provisions (scenarios.DefaultSST and
		// DefaultSD), the only one Ella Core then supports.
		SupportedSlice:                      Exactly(SNSSAI{SST: 1, SD: "102030"}),
		UnknownSUPICause:                    Exactly(fgs.GMMCauseIllegalUE),
		InvalidHomeNetworkKeyCause:          Exactly(fgs.GMMCauseUEIdentityCannotBeDerived),
		UnknownIMSICause:                    Exactly(eps.EMMCauseIllegalUE),
		TAURejectReleaseCause:               Exactly(s1ap.CauseNASUnspecified),
		GUTIReallocationAfterServiceRequest: true,
		GUTIReallocationAfterTAU:            true,
		N2ReleaseAfterRegistration:          true,
	}
}
