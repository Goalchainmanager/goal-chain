# Goal Chain scheduled issuance and capped PoS rewards

Status: implementation and isolated development verification, **not an approved
mainnet genesis or a live reward offer**.

## Shared lifetime cap

The native protocol limit is **18,000,000,000 GCM**, including:

* exactly **900,000,000 GCM (5%)** at fresh genesis, including bootstrap
  stake and gas funds, not in addition to them;
* scheduled direct native 2-of-3 issuance;
* automatically generated validator/delegator rewards.

There is no 4-billion founder allocation or full-supply premint.
The lifetime counter is not reset by supply reductions. No normal transaction
or reward-policy update can increase the cap.

## Independent production budgets

| Category | Lifetime cap | Counted at genesis | Initially unissued |
| --- | ---: | ---: | ---: |
| Team and financing | 3,600,000,000 GCM | 360,000,000 GCM | 3,240,000,000 GCM |
| Shared game and application-mining | 10,800,000,000 GCM | 540,000,000 GCM | 10,260,000,000 GCM |
| Automatic staking | 3,600,000,000 GCM | 0 GCM | 3,600,000,000 GCM |

These are **unissued lifetime production budgets**, not three preminted wallets.
Genesis bootstrap stake/gas of 400,500 GCM is included in the 360M team amount.
The remaining initial distribution is 359,599,500 team plus 540M game/mining.
This is an explicitly asymmetric genesis allocation for financing flexibility.
The extra 180M is charged to the existing team cap, not added to it. Subsequent
manual mints follow the exact remaining category proportions. Category counters alone do not create
separate custody accounts, multisig control or vesting locks; the public genesis
recipient still must be explicitly supplied before a new candidate is assembled.
When application mining ends, its shared category remains available for games.
Category caps cannot be reassigned or raised by an ordinary policy transaction.
Burns do not replenish any budget.

Every manual mint accounts
`floor(amount_agcm * team_remaining / manual_remaining)` to team/financing and
the remainder to game/mining. Immediately after genesis this is 24%/76%, because
the remaining budgets are 3.24B team and 10.26B game/mining. A fixed 25%/75%
would strand 540M of game capacity when the team budget runs out. Using remaining
balances avoids that mismatch; one exhausted category receives zero and the
other can still use the normal manual limit. Less than one base unit of rounding
per mint is assigned to games. Never calculate shares from rounded basis points.
Both shares go to the signed recipient in one transfer, as before. Events and
exported genesis retain the category accounting. This limits **production**;
it is not a vesting contract, a spending lock or proof of downstream use.
No extra team lock or automatic app-miner payout is introduced.

## Authorized issuance: 1% and 30 full days

Each successful, directly authorized 2-of-3 mint must satisfy:

```
manual_remaining = (team_cap - team_issued) + (game_cap - game_issued)
amount_agcm <= floor(manual_remaining / 100)
team_amount = floor(amount_agcm * (team_cap - team_issued) / manual_remaining)
game_amount = amount_agcm - team_amount
team_amount <= team_cap - team_issued
game_amount <= game_cap - game_issued
block_time_ns >= last_authorized_mint_time_ns + 2_592_000_000_000_000
```

The cooldown is **30 x 24 hours**, not a calendar month. Fresh genesis
initializes the first cooldown from the consensus genesis time. A smaller
mint still consumes that opportunity and starts the entire cooldown: there
is no top-up, second recipient or second message exception. Use a distribution
wallet and ordinary transfers to pay many recipients after a mint.

Unused time creates no additional entitlement. Waiting 60 or 90 days still
allows only 1% of the then-remaining manual budget. Unminted coins remain unissued;
they are not burned and no accrued allowance is stored. Zero, excessive,
unauthorized and otherwise failed mints do not advance the successful-mint
clock. The SDK transaction cache rolls back all messages when a later message
fails; two mint messages cannot bypass the cooldown.

At 14.4 billion manual budget and 900 million initial issuance, the first
theoretical ceiling is **135 million GCM**: 32.4M team and 102.6M game/mining.
If only 50 million is minted, the next theoretical ceiling after 30 days is
134.5 million. Automatic staking production does not change either number.

The policy query publishes `mint_basis_points`, `mint_cooldown_seconds`,
`last_mint_time_ns`, `next_mint_time_ns`, `maximum_mint_amount`, and
`mint_rights_accumulate`. It also publishes `team_budget`, `game_mining_budget`,
`staking_budget`, `team_issued`, `game_mining_issued`, `automatic_rewards_issued`,
`team_remaining`, `game_mining_remaining`, `staking_remaining`, `manual_remaining`,
`manual_team_basis_points`, `manual_game_mining_basis_points` and
`manual_allocation_model` (`remaining-category-proportional`). These basis points
are a rounded display of the current ratio, not mint arithmetic; both are zero
when the manual budget is empty.
All monetary values are canonical integer agcm strings; ratios are basis points.
The sum of the three category issued counters equals `issued`; their remaining
budgets sum to `remaining`. `maximum_mint_amount` also respects category dust limits.
The displayed maximum is a ceiling, **not permission
to mint before the published next time**. Both CLI and REST queries expose
the same on-chain policy. No existing management transaction can change the
1% ceiling, the 30-day cooldown, or clear its clock.

This is a new-genesis protocol version. Existing development ledgers and VPS
identities are preserved; do not replace a running historical executable or
reuse an older candidate genesis as an implicit migration.

## Automatic production

Rewards depend on the **actual bonded token total** reported by the SDK staking
keeper, not on a fixed payout for every node or the number of node processes.
The gross stake target is **10% per 365-day year**, limited by **5% per year of
the remaining automatic-staking budget**. The two rates have different bases.
Neither promises a net delegator APR, a fiat return, or a fixed annual payout.

This is GCM's own bounded monetary policy, not a claim to implement Ethereum's
square-root formula or Avalanche's duration-based staking formula. Those networks
likewise account for actual stake; GCM additionally ring-fences its 3.6B budget.
Reference designs: [Ethereum rewards](https://ethereum.org/en/developers/docs/consensus-mechanisms/pos/rewards-and-penalties/)
and [Avalanche rewards](https://build.avax.network/docs/primary-network/validate/rewards-formula).

Each block calculates, using integer base units and a preserved remainder:

```
annual_numerator = min(
  bonded_tokens * 100000,
  (staking_budget - automatic_rewards_issued) * annual_rate_ppm
)
reward = floor(
  (annual_numerator * credited_elapsed_nanoseconds
   + previous_remainder) / (365_days_nanoseconds * 1_000_000)
)
```

The default and immutable maximum reserve-consumption rate is **50,000 ppm (5%)**.
Two signatures can pause/resume or lower that ceiling; they cannot raise it above
5% or change the protocol's 10% gross stake target through this command.
At 400,000 bonded GCM, the initial annualized scale is **40,000 GCM**, not 180 million.
At 400 million bonded GCM it is **40 million GCM**. At 2 billion bonded GCM,
the initial reserve ceiling limits production to an annualized **180 million GCM**.
These are instantaneous scales; stake, reserve, fees, commission and performance
change actual earnings. Zero bonded tokens means **zero new rewards**.

Both limits are recomputed every block. Manual minting alone changes neither
the staking reserve nor bonded stake, so it does not increase these rewards.
Bonding newly issued coins can increase the stake-dependent limit.
In the worst-case reserve-limited continuous projection, about 22.3% of the
staking budget remains after 30 years; stake-limited production can leave more.
This is a projection, not a guaranteed payout.
Finite base units mean perpetual strictly positive issuance is not promised.

The first block initializes the reward clock. Equal/backward timestamps do not
earn rewards; at most **10 seconds** are credited per subsequent block. Time
beyond this after an outage is discarded, not accumulated for a restart mint.
The clock advances while paused. Parameter changes discard fractional carry
and apply prospectively.
Automatic rewards do **not** move or wait for the authorized-mint cooldown.
They continue during that waiting period without consuming manual capacity.
The reserve ceiling declines as its remaining budget declines. Actual production
may still increase when more tokens become bonded, until that ceiling binds.
There is no mandatory monthly reward quantity or deduction from the manual 1%.

Goal emits after the previous block's settled transaction fees have been split,
but before standard SDK distribution. Newly minted rewards go to the SDK fee
collector for normal stake-weighted validator/delegator accounting, **not to the
fee treasury**. Transaction fees retain the separate 80% rewards / 20% treasury
allocation. Reward issuance has a separate cumulative query counter.

## Narrow 2-of-3 control

`query goal policy` exposes `reward_model`, `bonded_tokens`,
`target_stake_reward_rate_ppm`, `maximum_annual_reserve_rate_ppm` and
`annual_reward_amount`. The last is the current instantaneous annualized scale
in agcm (zero while paused), not a withdrawal balance or forecast guarantee.
The API retains `annual_reward_rate_ppm` as the configurable **reserve ceiling**,
not the target stake APR. Older reserve-only binaries must not use this genesis.

```
goalchaind tx goal set-rewards true 50000 --from <multisig> --generate-only ...
goalchaind tx goal set-rewards false 50000 --from <multisig> --generate-only ...
```

Use the SDK native offline multisig flow to sign with two members and broadcast.
One signature, unrelated accounts, authz/governance wrappers and replay are
rejected. The policy supports pause, resume, and a reserve ceiling from 1 to
50,000 ppm when enabled. Lowering it can lower realized staking returns;
changing rates changes future supply and must be disclosed. It never changes
the cap, treasury recipient, staking rules or general governance authority.

The issuance authority and the fee-treasury recipient are different roles.
The treasury receives **20% of collected fees**, not 20% of automatic issuance.
Fee-market parameter changes use the narrow direct 2-of-3 fee-policy authority.
Treasury spending follows its own account's signing requirements; a normal
recipient does not inherit the mint authority's multisig protection.

Query `goalchaind query goal policy` or `/goal/issuance/v1/policy` for the shared
issued/remaining values, reserve ceiling ppm rate, enabled flag, automatic issuance total,
and credited interval limit.

## Participation and bootstrap

The initial active set is four validators. The intended maximum active set is
100, selected by bonded stake under SDK staking rules, not a founder allowlist.
Full-node installations are not subject to this active-validator quota.
Candidates outside the active set and ordinary full nodes do not earn validator
rewards merely by running software. Delegations and validator commission affect
the final reward recipient.

No new unapproved minimum self-bond, commission, downtime or double-sign penalty
values are introduced by this change. Mainnet staking/slashing parameters and
bootstrap stake allocations still require explicit finalization. Never run the
same consensus key on two active signers.

Existing development networks and installed VPS identities are not migrated or
reset by this implementation. Old binaries do not implement these new rules.
Mainnet needs a coordinated verified binary update and a shared approved genesis.
