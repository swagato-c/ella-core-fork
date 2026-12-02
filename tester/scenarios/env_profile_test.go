// SPDX-FileCopyrightText: Ella Networks Inc.
// SPDX-License-Identifier: BUSL-1.1

package scenarios_test

import (
	"testing"

	"github.com/ellanetworks/core/tester/coreprofile"
	"github.com/ellanetworks/core/tester/scenarios"
)

func TestAnEnvWithNoProfileChecksAgainstEllaCore(t *testing.T) {
	if got := (scenarios.Env{}).CoreProfile().Name; got != coreprofile.EllaCore().Name {
		t.Errorf("CoreProfile() = %q, want %q", got, coreprofile.EllaCore().Name)
	}
}

func TestAnEnvChecksAgainstTheProfileItNames(t *testing.T) {
	env := scenarios.Env{Profile: coreprofile.Profile{Name: "other-core"}}

	if got := env.CoreProfile().Name; got != "other-core" {
		t.Errorf("CoreProfile() = %q, want other-core", got)
	}
}
