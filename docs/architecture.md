# Architecture, monetary policy and authority

## Stack and modifications

GOAL Chain uses Cosmos EVM v0.7.3 (`UPSTREAM.json`), Cosmos SDK staking,
distribution, governance and slashing, and CometBFT consensus. It is a separate
chain, not Ethereum mainnet consensus or an ERC-20 deployment.

The GOAL module in `protocol/goal` adds native issuance budgets, reserve-limited
staking rewards, issuance authorization, native queries/transactions and narrow
fee-policy guards. `protocol/apply.js` integrates it into the upstream app,
restricts alternative native mint paths and disables the upstream automatic
inflation function. It also replaces direct cgo-only signature calls with the
existing public go-ethereum crypto APIs for portable builds; it does not invent
a new signature scheme.

EVM access is permissionless in the published genesis, including contract
creation. ERC-721/1155 behavior is implemented by deployed contracts, not a
claim that every arbitrary contract is safe or all wallets support its UI.

## Supply and budgets

All quantities below are GCM; the protocol accounts in integer `agcm` (10^18
agcm per GCM).

| Budget | Lifetime cap | Genesis issuance |
| --- | ---: | ---: |
| Team / financing | 3,600,000,000 | 360,000,000 |
| Game / application mining | 10,800,000,000 | 540,000,000 |
| Automatic staking | 3,600,000,000 | 0 |
| **Total** | **18,000,000,000** | **900,000,000** |

Genesis counts against the lifetime cap. Burning does not restore issuance
capacity. Budget categories are issuance accounting, not vesting locks, proof of
downstream spending or automatic application-miner payouts.

### Manual issuance

Requires the authorized native **2-of-3 multisig** and at least 30 full days
from genesis/the preceding successful manual mint. The maximum is 1% of the
remaining **manual** budget per successful mint; unused periods do not accrue.
Team/game accounting splits proportionally to their remaining budgets
(initially 24%/76% after genesis). Both portions go to the signed recipient;
subsequent distributions are ordinary transfers.

### Automatic staking rewards

Gross annualized target is the lower of **10% of actively bonded tokens** and
**5% of remaining staking reserve**. Issuance is time-proportional with integer
rounding and bounded elapsed intervals. Zero bonded stake produces no new
rewards. Reserve depletion, staking participation, validator commission and
distribution rules affect actual receipts; this is not a fixed/net APR or a
guarantee to pay server bills.

### Fees and authority

The approved initial fee split is 20% treasury / 80% validator distribution.
The EIP-1559 fee market adjusts fees within policy without a new multisig vote
for every block. Narrow fee-policy changes and authorized monetary settings
require the native threshold authority and protocol bounds. The authority is
not a general administrator of every SDK module. An allocation recipient is
not automatically an issuance signer.

SDK governance/staking permissions remain distinct. Ordinary messages cannot
increase immutable budget caps, but no document can promise immutability
against a deliberately adopted incompatible software fork.

Full policy detail: [reward and issuance policy](REWARDS-POLICY.md) and
[gas policy](GAS-POLICY.md). Some historical test-profile notes in those
technical references are not deployment instructions.

## Consensus and participation

The genesis launches with four validator identities. Their current owners and
effective decentralization cannot be inferred from four public IPs. External
validator registration is supported by SDK staking; the active set is selected
by stake within the live maximum. Governance is stake-weighted, not
one-person-one-vote or the issuance multisig.

Use `network/genesis.json` for exact launch parameters and a trusted live native
query for current values. A genesis declaration is not proof parameters have
never changed. Public EVM RPC does not expose a complete authenticated live
staking/validator view.

## Explicit limitations

- No independent security audit, formal verification, external certification
  or measured transaction-throughput claim is made.
- Native staking/bank messages and EVM transactions are different formats.
  Explorer EVM history does not constitute complete native token movement.
- Native-coin wallet recognition, warning removal, logos, pricing feeds and
  exchange listings are outside consensus and require third-party acceptance.
- Public EVM endpoints are shared services, not unlimited capacity or SLAs.
- A compiled Windows executable is not target-device acceptance.
- Source publication does not automatically coordinate live-node upgrades.
- Source inventory hashes are integrity checks, not signed release attestations.
