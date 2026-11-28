# Software releases

## Source and builds

- [Source code](https://github.com/Goalchainmanager/goal-chain)
- [Build and test history](https://github.com/Goalchainmanager/goal-chain/actions)
- [Versioned packages](https://github.com/Goalchainmanager/goal-chain/releases)
- [Build from source](build.md)
- [Build verification records](verification.md)

The repository includes the pinned upstream source reference, GOAL protocol
changes, build scripts and node management tools. Build artifacts include
Linux and Windows packages, SHA256 checksums, dependency notices and build
receipts. CI artifacts are available from each completed Actions run.

## Package checks

Match the package version and SHA256 to its release record before installation.
Keep the release's complete patched source archive, dependency inventory and
build receipt alongside your deployment records.

`SOURCE-MANIFEST.json` lists the source files and their SHA256 checksums:

```sh
node scripts/check-source.js
```

For running validators, follow the version-specific [upgrade procedure](operations.md)
and coordinate changes to preserve consensus availability.

## Mainnet configuration

`network/genesis.json` contains the mainnet launch configuration.
`network/mainnet.json` records chain identifiers, bootstrap peers, the
genesis checksum and the deployed launch binary checksum.

New nodes use `network/full-node.example.json` with their own server settings.
New validators register on-chain using the [staking guide](staking.md);
the shared genesis file stays unchanged.
