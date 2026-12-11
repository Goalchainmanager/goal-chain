# GOAL Chain node

GOAL Chain mainnet is an EVM-compatible proof-of-stake blockchain built on Cosmos EVM.
This repository contains the protocol source overlay, reproducible build
tooling, Linux node manager and Windows command-line operator client.

| Mainnet | Value |
| --- | --- |
| Cosmos chain ID | `goal-716777-1` |
| EVM chain ID | `716777` (`0xaefe9`) |
| Native currency | GCM, 18 decimals; base denomination `agcm` |
| Public EVM RPC | https://rpc.goalmanager.io |
| Alternate EVM RPC | https://rpc2.goalmanager.io |
| Genesis SHA256 | `745545081ba04c28012b920b0ee9436d2263073e6d9eb9ab5dae178ab752540b` |

The source is pinned to Cosmos EVM v0.7.3, upstream commit
`c3ae9067a7eadcdea55a5192226916deb44c71c4`. See
[UPSTREAM.json](UPSTREAM.json), [changes](docs/architecture.md) and
[third-party notices](THIRD_PARTY_NOTICES.md).

- **Repository:** https://github.com/Goalchainmanager/goal-chain
- **License:** Apache-2.0 for original GOAL contributions; upstream terms retained.
- **Brand:** [Name and logo usage policy](TRADEMARKS.md).
- **Builds and tests:** [GitHub Actions](https://github.com/Goalchainmanager/goal-chain/actions)
- **Software:** [Releases](https://github.com/Goalchainmanager/goal-chain/releases)
- **Build records:** [Verification](docs/verification.md)

## Start here

1. [Build and verify from source](docs/build.md)
2. [Install and synchronize a Linux full node](docs/node.md)
3. [Create and protect an operator wallet](docs/wallet.md)
4. [Register, delegate, redelegate, undelegate and claim rewards](docs/staking.md)
5. [Maintain and recover a node safely](docs/operations.md)
6. [Architecture, monetary policy and authority](docs/architecture.md)
7. [Software releases and checksums](docs/releases.md)
8. [Publish a reviewed source snapshot](docs/publishing.md)
9. [Issuance and staking reward policy](docs/REWARDS-POLICY.md)
10. [Transaction fee policy](docs/GAS-POLICY.md)

```sh
node scripts/check-source.js
python3 -m unittest discover -s node -p 'test_*.py'
node scripts/build.js prepare
node scripts/build.js linux
```

Validator registration is permissionless. Operators register on-chain and join
the active set according to bonded stake; no team approval is required.
See the [staking guide](docs/staking.md) for validator registration, delegation,
redelegation, rewards and unbonding.

Builds need Linux x86_64, Node.js 22+, Python 3.12+, Go 1.26.11,
Protocol Buffers `protoc`, Git, tar and unzip/zip. They download verified
upstream sources and Go dependencies to produce platform packages. Node
synchronization and wallet creation are separate steps covered in the operator
guides. See the build guide for prerequisites.

## Security and scope

No private keys, funded wallets, database dumps, runtime directories or private
application history belong in this repository. Consensus keys are generated on
each destination node. Operator wallets stay on the operator's own device.
Never send a mnemonic, password or private key in an issue.

See [SECURITY.md](SECURITY.md) before reporting a vulnerability and
[CONTRIBUTING.md](CONTRIBUTING.md) before proposing a protocol change.
