# GOAL Linux node manager

Target: Ubuntu 24.04 LTS amd64 with systemd and Python 3.
Verify this archive and its executable against an independently trusted release
record before running anything as root.

```sh
sudo bash goal-node/install.sh --name "My GOAL Node"
sudo goal-node public-info
sudo goal-node status
```

Installation creates this host's identity and waits for an independently
verified genesis and host-specific network plan. It does not create a funded
wallet, join the active validator set or authorize a new network.

Read the release's `docs/node.md`, `docs/staking.md` and
`docs/operations.md` before activation, staking or maintenance. The source
repository also contains these complete guides under `docs/`.

Never copy another node's consensus key, expose RPC management ports or start
two signers with the same key. Preserve identity, ledger and anti-double-signing
state. This manager has no unattended live-validator upgrade/reset operation.
