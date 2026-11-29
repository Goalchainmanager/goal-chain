# GCM fee policy and scoped 2-of-3 administration

GOAL Chain mainnet uses EIP-1559 transaction pricing and a native 2-of-3
authority for bounded fee-policy updates. The network identifiers are
`goal-716777-1` (Cosmos) and `716777` (EVM). Genesis settings are recorded in
`network/genesis.json`; query the network for current parameter values.

## Starting values

- Upstream EIP-1559 enabled from genesis, elasticity 2: target half a block.
- Initial base fee and network minimum: **1 Gwei**, or 1,000,000,000 agcm/gas.
- Initial block gas budget: **10,000,000**.
- Default base-fee change denominator: 8 (up to approximately 12.5% per full
  block under the starting target). Prices rise/fall automatically with load.
- Minimum charged-gas multiplier: 0.5, preserving upstream gas accounting.
- 1 GCM = 10^18 agcm. A 21,000-gas example at 1 Gwei costs 0.000021 GCM before
  any tip. Actual fees follow the current base fee, priority fee and gas used.
- The dynamic base fee has no fixed monetary ceiling. The guard bounds manually
  configured prices, not the congestion-generated base fee.

Native SDK transactions also pay gas; an SDK fee must cover the applicable
minimum. EVM and SDK transactions must not be described as identical fee types.
Each validator still controls its own local mempool admission floor; that does
not grant permission to alter the consensus fee-market parameters.

## Where fees go

Fees follow native settlement and refund accounting: 20% to the fee
treasury, 80% into SDK validator/delegator distribution. Fee routing itself
does not issue GCM. Separately capped automatic PoS rewards are described in
[REWARDS-POLICY.md](REWARDS-POLICY.md). Validator and delegator rewards use
native distribution accounting and are withdrawn with a signed native transaction.

The genesis allocation recipients and fee treasury are recorded in
`network/genesis.json`. A fee-treasury address is not automatically entitled to genesis
GCM, nor does it obtain mint or fee-parameter authority.

## What the three signers can change

The fee market's `MsgUpdateParams` is guarded by the **same stored native
2-of-3 authority as explicit GCM issuance**. It is not a broad administrator:
the SDK's global consensus-authority override is not used.

Both signatures approve the complete fee-market message. A direct authenticated
transaction, correct authority account and 2-of-3 key structure are required.
Authz/governance wrapper execution cannot replace direct threshold approval.
SDK ante verifies signatures, account number and sequence.

Even an authorized update must retain:

- EIP-1559 enabled from height 0 and elasticity 2.
- Base-fee change denominator between 8 and 64.
- Configured base fee and minimum price as whole agcm, from 1 to 10^12.
- Minimum charged-gas multiplier between 0.5 and 1.

This grants only fee-market parameter administration. Consensus block capacity,
upgrades and other modules retain their separate governance rules; they are
not silently assigned to the three issuance signers. Genesis starts with no
broad consensus-authority override.

## Operator workflow

1. Query current fee-market params (`query feemarket params`) and inspect the
   complete proposed replacement JSON containing all seven parameter fields.
2. Prepare an unsigned native message with
   `tx goal set-gas-policy <params-json-file> --from <multisig> --generate-only`
   and the correct production chain ID, account number, sequence and fee.
3. Each signer inspects the exact proposal and signs locally using the SDK
   multisig/offline flow. Never send recovery material to the explorer or VPS.
4. Combine two valid signatures and broadcast the exact signed transaction.
5. Confirm transaction inclusion with result code 0, then query the updated
   fee-market parameters.

The parameter file contains the object itself, not a surrounding `params`
response envelope. For example, the initial policy is:

```json
{
  "no_base_fee": false,
  "base_fee_change_denominator": 8,
  "elasticity_multiplier": 2,
  "base_fee": "1000000000.000000000000000000",
  "enable_height": "0",
  "min_gas_price": "1000000000.000000000000000000",
  "min_gas_multiplier": "0.500000000000000000"
}
```

SDK query output may omit zero/default values. Supply all seven fields
explicitly in the proposed file; do not assume a missing field authorizes a new
value. Compare the example with the current on-chain policy before preparing
an update.

Use the mainnet chain ID, authority account, sequence and fee when preparing
transactions. Each signer signs locally; combine the required signatures before
broadcasting. Preserve operator keyrings and recovery backups during client updates.

## Build and operational checks

Follow the [build guide](build.md) for source verification, protocol checks
and platform packages. Run financial transaction tests on an isolated network
with unfunded test identities. Mainnet fee-policy updates use the authorized
multisig workflow above; node software updates follow the
[operations guide](operations.md).
