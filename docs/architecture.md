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

EVM access is permissionless, including contract creation. ERC-20 tokens and
ERC-721/1155 collections run as deployed EVM contracts; GCM is the native coin.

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
capacity. Budget categories account for issuance; they do not impose vesting
locks or perform automatic application-miner payouts.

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
distribution rules determine delegator receipts. The Explorer calculates
commission-adjusted estimated APR from the current on-chain issuance policy.

### Fees and authority

The approved initial fee split is 20% treasury / 80% validator distribution.
The EIP-1559 fee market adjusts fees within policy without a new multisig vote
for every block. Narrow fee-policy changes and authorized monetary settings
require the native threshold authority and protocol bounds. The authority is
not a general administrator of every SDK module. An allocation recipient is
not automatically an issuance signer.

SDK governance and staking permissions remain distinct. Ordinary transactions
cannot increase the protocol's immutable issuance budgets.

Full policy detail: [reward and issuance policy](REWARDS-POLICY.md) and
[gas policy](GAS-POLICY.md).

## Consensus and participation

The network launched with four validators. Registration is permissionless
through SDK staking, with no team approval or founder allowlist. The active
set is selected by bonded stake within the current maximum. Governance is
stake-weighted and separate from the issuance multisig.

Use `network/genesis.json` for exact launch parameters and a trusted live native
query for current values. Native staking queries use CometBFT RPC.

## Interfaces

EVM applications use the public HTTPS JSON-RPC endpoints. Native bank,
staking and distribution operations use Cosmos SDK transactions through a
node's secured CometBFT connection. See the [operator guide](wallet.md) and
[staking reference](staking.md) for commands.

Build and platform acceptance records are maintained in [verification.md](verification.md).
