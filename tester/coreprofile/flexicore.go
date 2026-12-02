// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package coreprofile

import (
	"fmt"

	"github.com/ellanetworks/core/nas"
)

// FlexicoreNAS is the [platform.security.nas] section of flexicore's
// deployment configuration: the NAS algorithm orders, most preferred first,
// named as the configuration names them.
type FlexicoreNAS struct {
	Integrity []string
	Ciphering []string
}

// AllInOneNAS is the NAS section of flexicore's All-in-one default
// configuration (infra/compose/flexicore.toml in flexicore). flexicore's
// acceptance harness checks the two still agree.
var AllInOneNAS = FlexicoreNAS{
	Integrity: []string{"NIA2", "NIA1"},
	Ciphering: []string{"NEA2", "NEA1", "NEA0"},
}

const flexicoreName = "flexicore"

var (
	flexicoreIntegrity = map[string]nas.IntegrityAlgorithm{
		"NIA0": nas.IntegrityNull, "NIA1": nas.IntegritySNOW3G, "NIA2": nas.IntegrityAES, "NIA3": nas.IntegrityZUC,
	}
	flexicoreCiphering = map[string]nas.CipheringAlgorithm{
		"NEA0": nas.CipheringNull, "NEA1": nas.CipheringSNOW3G, "NEA2": nas.CipheringAES, "NEA3": nas.CipheringZUC,
	}
)

// Flexicore is flexicore's profile for a deployment configured with cfg. Its
// values come from the configuration; what flexicore does not configure is
// left to the core, and it counts on no spec-optional behaviour.
func Flexicore(cfg FlexicoreNAS) (Profile, error) {
	integrity, err := algorithms(cfg.Integrity, flexicoreIntegrity)
	if err != nil {
		return Profile{}, fmt.Errorf("flexicore NAS integrity order: %w", err)
	}

	ciphering, err := algorithms(cfg.Ciphering, flexicoreCiphering)
	if err != nil {
		return Profile{}, fmt.Errorf("flexicore NAS ciphering order: %w", err)
	}

	return Profile{
		Name:         flexicoreName,
		NASIntegrity: integrity,
		NASCiphering: ciphering,
	}, nil
}

func algorithms[T any](names []string, known map[string]T) ([]T, error) {
	out := make([]T, 0, len(names))

	for _, name := range names {
		a, ok := known[name]
		if !ok {
			return nil, fmt.Errorf("unknown algorithm %q", name)
		}

		out = append(out, a)
	}

	return out, nil
}
