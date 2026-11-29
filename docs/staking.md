# Validators, delegation and rewards

## Permissionless participation

Anyone can register a validator on GOAL Chain. No team approval, application
or founder allowlist is required. Install and synchronize a [full node](node.md),
create an [operator wallet](wallet.md), fund it with GCM and submit the
`create-validator` transaction below using your node's public consensus key.

Validators enter the active set according to bonded stake, including
self-delegation and delegations from other accounts. The launch maximum is
100 active validators. When the set is full, a new validator needs enough
bonded stake to rank within that set. Query current staking parameters before
registering. Keep the node online and signing to participate in consensus.

The `approved` field in a local node configuration records the operator's own
configuration review. It is not an application to the GOAL team.

Native staking uses Cosmos SDK transactions on `goal-716777-1`; the two public
HTTPS EVM RPC endpoints do **not** implement the native transaction API.
A synchronized full node alone does not earn validator rewards.

## Connect safely

Keep the node's CometBFT port private. From your own workstation, use an SSH
tunnel to **your own synchronized node**, substituting its real SSH user/IP:

```sh
ssh -N -L 127.0.0.1:36657:127.0.0.1:26657 USER@YOUR_NODE_IP
```

Leave this terminal open. The commands below run in the Windows operator
**Command Prompt** from the wallet guide (Linux users substitute `$GOAL_BIN`,
`$GOAL_HOME`, and shell syntax). `NODE_CONSENSUS_PUBLIC_KEY_JSON` below is your
new node's public consensus key, never its private-key file.

```cmd
set "COMET_RPC=tcp://127.0.0.1:36657"
set "CHAIN_ID=goal-716777-1"
"%GOAL_BIN%" status --node "%COMET_RPC%"
"%GOAL_BIN%" query staking params --node "%COMET_RPC%" --output json
"%GOAL_BIN%" query staking validators --node "%COMET_RPC%" --output json
"%GOAL_BIN%" query bank balances YOUR_COSMOS_ADDRESS --node "%COMET_RPC%" --output json
```

Confirm correct chain, advancing height and completed sync. Check live staking
parameters before acting. Mainnet genesis uses a 21-day unbonding period, 100
maximum active validators, a 5% minimum commission and each founder's initial
100,000 GCM stake. The founder stake is **not** a universal entry fee. Active-set
selection is stake-weighted, and registration does not guarantee active status.

## Register a new validator

Obtain `consensusPublicKey` from `sudo goal-node public-info` on your node.
Create `validator.json` on the operator workstation with:

```json
{
  "pubkey": {"@type": "/cosmos.crypto.ed25519.PubKey", "key": "NODE_CONSENSUS_PUBLIC_KEY_BASE64"},
  "amount": "1000000000000000000agcm",
  "moniker": "YOUR_VALIDATOR_NAME",
  "identity": "",
  "website": "",
  "security": "",
  "details": "",
  "commission-rate": "0.10",
  "commission-max-rate": "0.20",
  "commission-max-change-rate": "0.01",
  "min-self-delegation": "1"
}
```

**Replace every placeholder** and choose funded self-delegation, commission and
minimum self-delegation deliberately. The illustrated amount is 1 GCM, not
a recommendation that 1 GCM enters the active set. `min-self-delegation` is in
base units. Keep sufficient liquid GCM for fees.

Read the exact binary's help, then generate an unsigned transaction:

```cmd
"%GOAL_BIN%" tx staking create-validator --help
"%GOAL_BIN%" tx staking create-validator validator.json --from my-operator --chain-id "%CHAIN_ID%" --node "%COMET_RPC%" --keyring-backend file --home "%GOAL_HOME%" --gas 500000 --gas-prices 1000000000agcm --generate-only > unsigned-validator.json
```

Inspect the JSON's public key, addresses, amount, commission, denomination
and fee locally; verify the command's chain ID separately (an unsigned body
does not commit a signing chain ID). Gas examples are starting values, not a
guarantee of sufficient gas. To sign/broadcast the reviewed validator transaction,
rerun the same command **without** `--generate-only` and without output
redirection. Do not add `--yes`; read the CLI confirmation before accepting.
This uses real GCM and can create long-lived operator obligations.

## Delegate

Get the **`cosmosvaloper...` operator address** from a live validator query,
not the `0x` proposer or consensus address.

```cmd
"%GOAL_BIN%" tx staking delegate VALIDATOR_OPERATOR_ADDRESS AMOUNTagcm --from my-operator --chain-id "%CHAIN_ID%" --node "%COMET_RPC%" --keyring-backend file --home "%GOAL_HOME%" --gas 300000 --gas-prices 1000000000agcm --generate-only > unsigned-delegation.json
```

`AMOUNT` must be an integer number of `agcm`: 1 GCM = 10^18 agcm.
Replace the amount and validator; review the unsigned JSON. To execute, rerun
without `--generate-only` and the output redirection, then review/confirm.

## Query and withdraw rewards

```cmd
"%GOAL_BIN%" query distribution rewards YOUR_COSMOS_ADDRESS --node "%COMET_RPC%" --output json
"%GOAL_BIN%" tx distribution withdraw-rewards VALIDATOR_OPERATOR_ADDRESS --from my-operator --chain-id "%CHAIN_ID%" --node "%COMET_RPC%" --keyring-backend file --home "%GOAL_HOME%" --gas 300000 --gas-prices 1000000000agcm --generate-only > unsigned-rewards.json
```

Review, then rerun without generation/redirection to execute. A validator
withdrawing its own commission must explicitly review and add `--commission`;
delegators must not assume they own validator commission.

## Undelegate and confirm inclusion

```cmd
"%GOAL_BIN%" tx staking unbond VALIDATOR_OPERATOR_ADDRESS AMOUNTagcm --help
"%GOAL_BIN%" tx staking unbond VALIDATOR_OPERATOR_ADDRESS AMOUNTagcm --from my-operator --chain-id "%CHAIN_ID%" --node "%COMET_RPC%" --keyring-backend file --home "%GOAL_HOME%" --gas 300000 --gas-prices 1000000000agcm --generate-only > unsigned-undelegation.json
"%GOAL_BIN%" query staking delegations YOUR_COSMOS_ADDRESS --node "%COMET_RPC%" --output json
"%GOAL_BIN%" query tx TRANSACTION_HASH --node "%COMET_RPC%" --output json
```

Replace the validator and amount, inspect `unsigned-undelegation.json`, and
rerun without `--generate-only` and redirection only when ready to sign and
confirm. Undelegation begins the live unbonding period; funds are not instantly
liquid. Check the transaction query result's included height and `code=0` (protobuf JSON may
omit a zero code), not merely the broadcast response. Native tx search requires
the node's native transaction index; EVM explorer history is not its substitute.

Downtime can jail and slash; double signing can permanently tombstone a
consensus key. Never clone an active validator key. See the operations guide.
Delegator rewards depend on bonded stake, validator commission, signing
participation and the current protocol issuance limits.
