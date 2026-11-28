# Verification evidence

Local build record: **2026-11-28**.

[GitHub CI run](https://github.com/Goalchainmanager/goal-chain/actions/runs/46183165736):
**passed** — source checks, node tests, protocol and crypto tests, Linux and
Windows builds, offline staking commands and Linux package validation.

| Check | Result |
| --- | --- |
| Explicit standalone-source export / mutation / extra-file / symlink checks | Passed, 3 export tests |
| Linux manager and installer tests | Passed, 24 tests |
| Pinned upstream SHA256 and Go module verification | Passed |
| Real Linux archive → shipped manager → committed genesis/full-node plan | Passed, including rejection of mismatched treasury and binary commitments; no installation or activation |
| Native GOAL module Go tests | Passed |
| go-ethereum crypto and Cosmos EVM ethsecp256k1 Go tests | Passed |
| Unsigned offline native CLI generation | Passed: validator creation, delegate, unbond, withdraw rewards |
| Linux amd64 static build | Passed |
| Windows amd64 console cross-build / PE structure | Passed |
| Dependency notices | Selected graph: 853 third-party modules; used by node: 328; no used-module notice gaps in this build |
| Public EVM identity and block-one anchor | Both recorded RPC endpoints matched |

Build toolchain: Go 1.26.11, `CGO_ENABLED=0`, `-trimpath`, Linux build host.
Protocol overlay fingerprint:
`f1efc14b010ab6c93f137bdae7fb186955ff007859c4ec9eeb67e1f5e6397c93`.

The unsigned checks use public genesis inputs, an unreachable local RPC address
and offline generation. They create no wallet, perform no signature and
broadcast no financial transaction. All test identities used by installer unit
tests are temporary and unfunded.

## Platform acceptance checklist

| Acceptance area | Status |
| --- | --- |
| Windows device: encrypted keyring, password entry, recovery and signing | Pending |
| Clean Ubuntu host: systemd installation, permissions and reboot | Pending |
| Existing-validator upgrade compatibility and coordinated migration | Operator review required |
| Independent security review and load testing | Separate review |

Generated dependency inventories and exact binary/archive hashes belong to
their own build receipts, not a guessed permanent hash for all future builds.
Re-run the documented commands and retain their actual output for every release.
