# Install a Linux full node

Supported installer target: **Ubuntu 24.04 LTS, Linux amd64, systemd**.
Starting hardware guidance: 4 vCPU, 8 GB RAM, SSD with at least 200 GB available
and room to grow, reliable connectivity and synchronized time. These are
starting recommendations, not measured throughput/capacity guarantees.

This guide joins the existing `goal-716777-1` mainnet. It does not initialize a
new network, replace its genesis or turn a full node into a validator.

## 1. Obtain and check software

Use a verified release from this repository's Releases page when one is
published, or build locally using [build.md](build.md). A missing release is not
permission to download an executable from an issue or chat. Compare its
checksum with an independently trusted release record.

```sh
sha256sum goal-node-linux-amd64-RELEASE.tar.gz
tar -tzf goal-node-linux-amd64-RELEASE.tar.gz
tar -xzf goal-node-linux-amd64-RELEASE.tar.gz
sudo bash goal-node/install.sh --name "My GOAL Node"
sudo goal-node public-info
sudo goal-node status
```

Replace `RELEASE` with the exact downloaded filename identifier, not a literal
word. Installation creates a restricted `goalnode` service account and a new
consensus identity **on this host**. `WAITING_FOR_GENESIS` is intentional.
Do not copy another operator's keys. Repeat installation with the same release
preserves identity; it is not an arbitrary upgrade mechanism.

## 2. Network and firewall

Preserve SSH access before editing either host/provider firewall. Allow
inbound TCP **26656** for peer traffic. Keep 26657 (CometBFT), 8545/8546 (EVM),
1317 (SDK REST), and 9090 (gRPC) loopback-only. Never expose key management,
unsafe RPC methods or an unauthenticated admin API.

See `network/mainnet.json` for published founding peer addresses. Their presence
in a file is not a perpetual availability guarantee. Public HTTPS RPC is for
EVM requests, not CometBFT queries or encrypted wallet custody.

## 3. Verify genesis and prepare your host plan

```sh
sha256sum network/genesis.json
```

Expected:
`745545081ba04c28012b920b0ee9436d2263073e6d9eb9ab5dae178ab752540b`.
The EVM block-one anchor is separately recorded in `network/mainnet.json`.
Genesis-file hash and EVM block hash are different commitments.

Copy `network/full-node.example.json` to a private working filename
`network.json`. Replace the external address with **your** host's public
`IP:26656`, and set `binarySha256` to the hash of the exact mainnet-compatible
binary approved for your installation. Independently review these values, then
set `approved` to `true`. The example is deliberately invalid until reviewed.
Its role must remain `full-node`; existing genesis has only the four founders'
validator registration transactions.

```sh
sudo goal-node activate --genesis ./network/genesis.json --network ./network.json
sudo goal-node status
sudo goal-node logs
```

Activation validates software/genesis/network commitments and native policy.
It starts the systemd service but **does not prove synchronization**. It does
not modify the shared genesis or register your wallet as a validator.

## 4. Confirm synchronization

On the node VPS:

```sh
curl -fsS http://127.0.0.1:26657/status
curl -fsS http://127.0.0.1:26657/net_info
curl -fsS http://127.0.0.1:26657/commit
sudo systemctl is-enabled goal-node
sudo systemctl is-active goal-node
```

Confirm chain `goal-716777-1`, increasing height, `catching_up=false`, peers,
and agreement with independently reached trusted peers at the **same height**.
A full node normally has zero voting power. A running process or a single RPC
answer is not proof of finality or validator participation.

See [staking.md](staking.md) for separate validator registration and
[operations.md](operations.md) for maintenance and recovery.
