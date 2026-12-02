# Ella Core tester, flexicore fork

This branch (`flexicore` in [swagato-c/ella-core-fork](https://github.com/swagato-c/ella-core-fork))
is a fork of [Ella Core](https://github.com/ellanetworks/core) kept as the
Primary Driver of [flexicore](https://github.com/swagato-c/flexicore)'s
acceptance harness (flexicore ADR 0020). The module path stays
`github.com/ellanetworks/core`, so imports never change; flexicore's
`acceptance/go.mod` pins this fork with `replace` directives at a fork commit.

## Licence: BUSL-1.1, non-production use only

Everything here, the fork's own commits included, is Ella Core's code or
derived from it and is licensed under the **Business Source License 1.1**
(see `LICENSE`; Licensor: Ella Networks Inc.; Additional Use Grant: none).
BUSL-1.1 permits only **non-production use**. flexicore runs this tester
against cores in development, in CI and on staging Stamps, never against a
live network serving Subscribers. No file from this fork is copied into
flexicore's Apache-2.0 repository: the harness imports it as a Go module
dependency.

## Sources taken

| What | From | At |
| --- | --- | --- |
| The whole repository, the tester (`tester/`, formerly `internal/tester/`) and its codecs (`nas`, `ngap`, `s1ap`, `sctp`, `per`, `lppa`, `nrppa`, `diameter`) | `ellanetworks/core`, BUSL-1.1 | `142edd315a1453fe72c45b6fd508ccf763651035` (2026-11-21) |
| Milenage (`internal/milenage`), used directly by the 4G UE | the same repository | the same commit |
| The Ella Core adapter's fixture logic (`tester/provisioning/ellacore`) | `integration/fixture` of the same repository | the same commit |

Nothing else is taken from other projects.

## What the fork changes

The fork's commits sit on top of the upstream pin, bottom first:

1. **Move `internal/tester` to `tester`**, so other modules can import it. Paths only.
2. **Milenage for the 4G UE.** `s1enb/ue.go` derived RES, CK, IK and AK
   through `internal/udm`, which pulls Ella Core's UDM and database layer
   into the tester. It calls `internal/milenage` instead.
3. **Provisioning port.** `tester/provisioning` is a port of plain-data
   operations (apply a fixture, change a data network, policy, profile or
   subscriber, read a subscriber's registrations and sessions, framed
   routes). Programs register an adapter with `provisioning.Use`; scenarios
   open it with `provisioning.Dial`. `tester/provisioning/ellacore` wraps
   Ella's original REST `client` and is the only tester code importing it.
   `cmd/core-tester` and `integration/fixture` use it. Scenarios for
   Ella-only surfaces (IMS, SMS settings, location) take the client from the
   adapter through `scenarios.EllaCoreClient`, which refuses any other
   core's adapter. flexicore's own adapter arrives with its provisioning
   interface.
4. **This README, `tester/Dockerfile` and `tester/rebase-onto-upstream.sh`.**

### Carried changes

flexicore ticket #135 adds the changes below. Each is its own commit, and
each goes upstream as a pull request, but the fork never waits for one.
None has been offered yet; the "Upstream" column records each change's PR
once it is opened.

| # | Change | Commit subject | Upstream |
| --- | --- | --- | --- |
| 5 | NG Setup advertises the configured SD (`gnb.Start` dropped it) | Advertise the configured SD in the gNB's NG Setup Request | carried; offer pending |
| 6 | 4G Service Request carries the current eKSI, not 0 | Send the current eKSI in the 4G Service Request | carried; offer pending |
| 7 | 4G Detach Request identified by IMSI carries the current eKSI | Send the current eKSI in a 4G Detach Request identified by IMSI | carried; offer pending |
| 8 | 4G TAU Request carries the current eKSI | Send the current eKSI in the 4G Tracking Area Update Request | carried; offer pending |
| 9 | Uplink RAN Status Transfer carries a well-formed PER container (it carried random octets, which Ella's codec relays undecoded) | Send a well-formed RAN Status Transfer container in N2 handover | carried; offer pending |
| 10 | The 4G UE advertises only EEA0-2 and EIA1-2 (no ZUC in `nas`) | Stop the 4G UE advertising 128-EEA3 and 128-EIA3 | carried; offer pending |
| 11 | Second-slice scenarios request every slice they use (`UEOpts.RequestedNSSAI`) | Request every slice a second-slice scenario uses | carried; offer pending |
| 12 | Core Profiles (`tester/coreprofile`), Ella Core's the default; `--core-profile` | Add Core Profiles, with Ella Core's as the default | carried; offer pending |
| 13 | Network-chosen values read from the Core Profile | Check the core's network-chosen values against its Core Profile | carried; offer pending |
| 14 | GUTI reallocation after Service Request or TAU, and N2 release after registration, are profile flags | Make GUTI reallocation and the post-registration release profile flags | carried; offer pending |
| 15 | flexicore's Core Profile | Add flexicore's Core Profile | carried; offer pending |
| 16 | A handover target gNB completes the release of a context its UE never reached (found once 9 let `gnb/n2_handover_cancel` reach the cancel against Open5GS) | Complete the release of a handover target context the UE never reached | carried; offer pending |
| 17 | golangci-lint clean (no behaviour change) | Make the tester pass golangci-lint | carried; offer pending |
| 18 | The NG Setup Response's Slice Support List read from the Core Profile | Read the NG Setup Response's supported slice from the Core Profile | carried; offer pending |

Changes 12 to 15 and 18 are flexicore-specific in their profile; the profile
mechanism itself is what would be offered.

### Core Profiles

A Core Profile (`tester/coreprofile`) holds what the scenarios expect
wherever the specs leave the choice to the network. Values are `Expected`:
`Exactly(v)`, or the zero value, which accepts what the core sends. Flags
say whether the core performs a spec-optional procedure.

| Entry | Ella Core | flexicore |
| --- | --- | --- |
| 5G NAS algorithm orders | NIA2 / NEA2 only | `[platform.security.nas]` of the configuration |
| IMEISV request in every Security Mode Command | yes | no |
| T3512 | 3600 s | any |
| Session-AMBR unit (bit rates are always compared) | 1 Mbps | any |
| AMF Name / MME Name | `amf` / `ella` | any |
| Slice Support List in the NG Setup Response | the default slice only (SST 1, SD `102030`) | any (no slices in flexicore's configuration yet) |
| 5GMM cause, unknown SUPI / unknown home network key | #3 / #9 | any |
| EMM cause, unknown IMSI | #3 | any |
| Release cause after a TAU Reject | NAS unspecified | any |
| GUTI reallocation after a 4G Service Request / TAU | yes / yes | no / no |
| N2 release right after a registration with no follow-on request | yes | no |

`scenarios.Env.Profile` selects the profile; an Env or `s1enb.StartOpts`
that names none gets Ella Core's, so upstream's callers are unchanged.
`core-tester run --core-profile ella-core|flexicore` picks a built-in one;
`flexicore` there uses the All-in-one defaults (`coreprofile.AllInOneNAS`),
and flexicore's harness builds it from the configuration it actually runs.

Not covered: the SMS helper (`scenarios/sms/nr.go`) still waits for the
post-registration N2 release, and idle EPS-to-5GS interworking
(`scenarios/interworking/idle.go`) still assumes NEA2/NIA2 for the mapped
context. Both families need Ella-only parts (SMSC, N26) today.

### Known issue, recorded not fixed

Per-UE workers are not reaped after a re-registration: one storm of 30k
re-registrations left 60k goroutines (flexicore #129). The fix lands with
the Load work in flexicore's roadmap stage 13.

## Rebasing onto upstream

Only at stage boundaries:

```bash
tester/rebase-onto-upstream.sh <ella-core-commit>   # or no argument for upstream/main
go build ./tester/... ./cmd/core-tester && go test ./tester/...
# run Ella's scenarios (below), then
git push --force-with-lease origin flexicore
```

Then bump the pin in flexicore's `acceptance/go.mod` (`acceptance/scripts/pin-fork.sh <fork-commit>`).

## Running Ella's own scenarios through the port

`integration/` applies every scenario's fixture through the Ella Core
adapter. On a Linux Docker host with SCTP:

```bash
docker pull ghcr.io/ellanetworks/ella-core:sha-142edd315a14
docker tag ghcr.io/ellanetworks/ella-core:sha-142edd315a14 ella-core:latest
docker build -f tester/Dockerfile -t ella-core-tester:latest .
mkdir -p ui/dist && touch ui/dist/.keep        # the UI is not needed for tests
INTEGRATION=1 IP_VERSION=ipv4 ELLA_CORE_ATTACH_MODE=xdp-generic \
  go test -run 'TestIntegrationTester$' -timeout 120m -v ./integration/
```
