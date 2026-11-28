# Build and verify

Build on a dedicated Linux x86_64 workstation/CI runner, not a live validator.
Allow substantial disk space for the Go module/build caches. Ubuntu 24.04:

```sh
sudo apt-get update
sudo apt-get install -y ca-certificates curl git tar file python3 protobuf-compiler zip
```

Install Node.js 22+ and Go **1.26.11** from their official distributions and
verify their published checksums. `node --version`, `go version` and
`protoc --version` must succeed. Do not disable TLS verification.

From the repository root:

```sh
node scripts/check-source.js
python3 -m unittest discover -s node -p 'test_*.py'
node scripts/build.js prepare
node scripts/build.js test
node scripts/build.js linux
python3 scripts/check-cli.py
node scripts/package.js linux
python3 scripts/check-package.py
node scripts/build.js windows
node scripts/package.js windows
node scripts/build.js source-archive
```

`prepare` verifies the pinned upstream archive SHA256, extracts a fresh copy
under `build/cosmos-evm`, applies the GOAL module and guarded integration edits,
updates the pinned crypto dependency and generates protobuf bindings. It fails
if an expected upstream edit location changes. It does not modify the Go module
cache's source. Only generated `build/cosmos-evm` is replaced on a repeated run.

The **complete materialized application source**, including upstream LICENSE,
go.mod and go.sum files, is then in `build/cosmos-evm`. Do not distribute a binary
without making this corresponding source and the build recipe available.
The repository's small overlay is not a claim to have authored the upstream.

The integration changes are in `protocol/apply.js` and `protocol/goal/`.
The upstream dependency override is `golang.org/x/crypto v0.50.0 → v0.58.0`.
Generated protobuf tools are resolved through pinned Go modules. Modules and
checksums are verified; Go's checksum service must not be disabled.

Outputs:

- `build/goalchaind`, a static Linux amd64 executable.
- `build/goalchaind.exe`, a Windows amd64 console executable.
- Adjacent `.json` files: platform, source fingerprint, toolchain and binary hash.
- `build/dependencies.jsonstream`: complete Go module inventory, including
  replacement modules. This is JSON objects in a stream, not one JSON array.
- `build/dependency-licenses`: actual downloaded dependency notices and an
  inventory flagging modules whose notices still need human review.
- `build/linked-modules.json`: modules imported by the node's package graph;
  the full selected-module graph can also contain unused, lazily fetched
  modules. The notice inventory distinguishes those from used dependencies.
- `dist/goal-chain-complete-source-preview.tar.gz`: complete patched Cosmos EVM
  source, dependency inventory and collected dependency license texts.
- `dist/`: preview installation archives and detached SHA256 text files.

Builds deliberately remain **previews**. A Windows cross-build is not proof of
working Windows password entry, recovery or signing. A Linux compile is not
Ubuntu systemd/reboot acceptance. The public source fingerprint must match the
build receipt. File hashes detect alteration relative to a trusted record;
downloading an archive and its checksum from the same compromised location
does not authenticate the publisher.

## Clean-room acceptance

The GitHub workflow uses a fresh Ubuntu runner, obtains the exact toolchain,
checks the exported inventory, runs manager/protocol/crypto tests, and builds
both platforms. The CLI check generates unsigned offline validator, delegation,
undelegation and reward-withdrawal messages with public genesis test inputs.
It neither creates a wallet nor signs/broadcasts anything. This is command-format
acceptance, not a financial transaction or Windows device acceptance test.
The workflow has read-only repository permissions and never publishes a
release. A workflow file is **not** a claim that GitHub has already run it.

The package check extracts the actual Linux archive, verifies its shipped file
manifest and passes its generated release metadata, the committed genesis and
a disposable full-node plan to the shipped manager's validation function.
It also checks that mismatched treasury/binary commitments are rejected.
It does not install a service or start a node.

For a release, retain its actual CI result URL, compiler version, dependency
inventory, complete patched source, checksums and target-OS acceptance results.
Do not label an artifact stable solely because CI compiled it.
