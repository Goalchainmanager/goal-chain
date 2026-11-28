# Verification evidence

Local acceptance run: **2026-11-28**. These are builder-reported results,
not an independent audit, a real Windows device test or a throughput benchmark.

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

## Not established by these checks

- Actual Windows encrypted-password entry, wallet recovery and signing.
- Clean Ubuntu systemd/reboot acceptance for these exact newly built candidates.
- A newly built executable's byte identity with the operator-reported deployed
  mainnet executable. The source preview must not trigger a live upgrade.
- A coordinated live-node state migration or safe automated signer recovery.
- Independent cryptographic/consensus security review or load capacity.

MetaMask network-add acceptance is a different product flow from the Windows
native operator CLI; a successful wallet network-add test does not close these
native-client checks.

Generated dependency inventories and exact binary/archive hashes belong to
their own build receipts, not a guessed permanent hash for all future builds.
Re-run the documented commands and retain their actual output for every release.
