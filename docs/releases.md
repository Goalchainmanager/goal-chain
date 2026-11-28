# Release evidence and current status

## Publication status

Public source repository: https://github.com/Goalchainmanager/goal-chain .
This repository publishes the node sources, pinned build recipe and operating
guides. Available versioned previews and their exact assets are listed on the
[Releases page](https://github.com/Goalchainmanager/goal-chain/releases).
Source publication alone does not mean a binary release exists or has passed
target-device acceptance.
This repository has an independent history, not the private applications'
history. No stable/mainnet-upgrade binary is approved by this source preview.
See [verification evidence](verification.md) for local test results and separate
target-device acceptance gaps. Actual GitHub workflow results are visible in
the repository's Actions tab; the existence of a workflow is not proof it passed.

`network/mainnet.json` records the approved genesis and public founding peer
identities. Its deployed-binary SHA256 is a historical operator-reported
commitment, **not a download URL** or an assertion that a newly built binary is
byte-identical. The EVM block-one anchor can be checked independently against
both HTTPS RPC endpoints. An endpoint agreeing with a commitment is not an
independent security audit.

## Building preview archives

See [build.md](build.md). `scripts/package.js` produces Linux/Windows previews,
SHA256 files, upstream/license notices, dependency inventory and build receipts.
The Linux manager validates its explicit executable/script manifest.

Before publishing any downloadable release:

- Pin a repository tag and source inventory hash.
- Retain the **complete patched source archive**, not only a binary or overlay.
- Publish platform-specific binary/archive hashes and compiler/dependency data.
- Record actual protocol, crypto and installer test results.
- Test Linux installation, service-user permissions, stop/start and reboot on a
  clean supported Ubuntu host.
- Record real Windows startup/password/reopen/recovery/signing results before
  asserting Windows acceptance; a cross-build alone is not sufficient.
- Check artifact contents for private keys, data, credentials and host-specific
  dynamic/Nix dependencies.
- Obtain operator compatibility approval before recommending a build to
  existing mainnet validators.

A first source tag can honestly be a **source preview** with no stable binary
release. Do not relabel untested artifacts as stable for marketing.

## Source integrity

`SOURCE-MANIFEST.json` inventories every exported repository file other than
itself. Verify with `node scripts/check-source.js`. The checksum list is not a
digital signature or a full dependency vulnerability scan. The complete
upstream dependency graph is materialized during `prepare`, verified with Go's
module checksum mechanism and included in packaged builds.

## Genesis and peers

`network/genesis.json` is the reviewed public launch file, byte-for-byte.
It contains public accounts, public keys and signed genesis transactions, not
private wallet material. Do not edit it to add a new validator; use the native
registration process on the running chain. Peer IPs can change and need
operational confirmation before being treated as available bootstrap peers.
