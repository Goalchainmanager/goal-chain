# Maintenance and recovery

These commands run on **your node VPS**, not in the wallet's Windows terminal.
The installer uses `/opt/goal-node` for software, `/var/lib/goal-node` for private
state and `/etc/goal-node/network.json` for its activated host plan.

```sh
sudo goal-node status
sudo goal-node logs
sudo systemctl is-enabled goal-node
sudo systemctl is-active goal-node
sudo journalctl -u goal-node -n 100 --no-pager
timedatectl status
df -h
free -h
```

Monitor height progression, sync, peers, disk, memory, clock synchronization and
validator signing participation. Keep an external alert path. A service process
being active is not proof it is signing correctly. Public RPC availability is
not a consensus audit.

## Reboot

```sh
sudo systemctl stop goal-node
sudo reboot
```

An activated installation enables the service at boot; systemd restarts it on
failure after 10 seconds. After reconnecting, check status, logs, increasing
height and peer agreement. Disk, configuration, permissions or network failure
can still prevent startup. An installation waiting for approved genesis does
not become an activated validator simply by rebooting.

Do maintenance on **one validator at a time**. CometBFT needs strictly more
than two thirds of voting power to commit. With four equally weighted
validators, at least three must be participating. Check the current voting
power distribution, not only the number of servers.

## Upgrade policy

There is no unattended live-mainnet upgrade command. Do not use
`upgrade-waiting` on an activated ledger: it is exclusively for identities
prepared **before genesis activation**. Do not rerun an installer for a
different release over a live node.

A coordinated upgrade needs:

1. Reviewed source diff, independently checked release hashes, compatibility
   and state-migration tests on a separate network.
2. An operator-approved version/height and validator coordination.
3. A consistent stopped-node backup and preserved signing state.
4. A staged one-node update/rejoin procedure appropriate to that upgrade.
5. A rollback decision that accounts for any committed state migration.

No generic binary rollback is safe after an incompatible state transition.
Do not overwrite the existing genesis or reset chain data as troubleshooting.

## Backups and disaster recovery

Protect operator recovery material offline. It is not part of a VPS backup.
Node backups include private consensus/node identity and anti-double-signing
state; encrypt them and restrict access. Never upload `/var/lib/goal-node` into
this repository, an issue or a public storage bucket.

For a consistent filesystem backup, stop the service and verify it is inactive
before using an approved encrypted backup tool. Preserve the ledger together
with `data/priv_validator_state.json`, configuration and signing identity.
Record software/genesis hashes and last known height outside the node.

**Never activate a replacement signer until the old signer is provably stopped
and fenced from the network.** Restoring stale signing state can cause double
signing, slashing and permanent tombstoning. Do not start two copies while
"checking which works". If the latest safe signing state is unknown, stop and
obtain a reviewed recovery plan; this guide does not claim an automated safe
validator-key recovery procedure.

A non-signing full node can be rebuilt from the verified genesis and available
peer history, but catch-up depends on peer retention. No trusted snapshot or
state-sync service is promised here. Never enable unsafe reset commands against
a signing validator without a separate reviewed procedure.

## RPC separation

The default node keeps all application RPC endpoints on loopback. If serving
public EVM RPC, use a reviewed reverse proxy with TLS, a method allowlist,
timeouts, request/body/batch limits, rate limits and monitoring. A validator
sharing its CPU/disk with a busy RPC can suffer missed signatures. Prefer
separate RPC full nodes as demand grows. No 100,000-client capacity guarantee
or benchmark is claimed.
