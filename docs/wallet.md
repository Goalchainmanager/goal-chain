# Operator wallet creation and security

The operator wallet authorizes staking/delegation transactions. It is separate
from the consensus key stored on a VPS, a treasury allocation address and the
2-of-3 monetary-policy authority. Running a node does not create a funded wallet.
Follow the [staking guide](staking.md) for transaction commands and confirmation
steps.

## Windows x64 operator client

Use a normal Windows account and a verified operator ZIP from a published
release, or the cross-build described in [build.md](build.md). Verify its SHA256
in PowerShell before extracting:

```powershell
Get-FileHash -Algorithm SHA256 .\goal-operator-windows-amd64-RELEASE.zip
```

Open the extracted `OPEN-OPERATOR.cmd`. It verifies the executable against its
local release manifest, opens public CLI help and leaves a **Command Prompt**
window with `GOAL_BIN` and `GOAL_HOME` configured. The manifest itself must come
from a trusted release. No WSL or administrator account is required.

Before funding an operator wallet, complete the
[platform checklist](verification.md#platform-acceptance-checklist) on your
own device using an unfunded account. Check password entry, recovery and signing
without exposing an existing wallet or its funds.

In that Command Prompt window:

```cmd
"%GOAL_BIN%" keys add my-operator --key-type eth_secp256k1 --coin-type 60 --keyring-backend file --home "%GOAL_HOME%"
"%GOAL_BIN%" keys show my-operator --output json --keyring-backend file --home "%GOAL_HOME%"
```

The first command displays a recovery phrase **locally**. Do not screen-share,
photograph to cloud storage, paste into chat or send it to support. Use a strong,
unique encrypted-keyring password; enter it only at the CLI's interactive
prompt. If prompted to overwrite an existing account, decline and stop.
Never use `--keyring-backend test` for real accounts.

`keys show` exports public information; `keys export` exports private material
and is not required to join the network. Do not send private exports anywhere.
EVM `0x...` and native `cosmos...` addresses are representations of the same
Ethereum-compatible account when derived with the stated key type/coin type.
Check the public result locally; do not assume an arbitrary Cosmos wallet uses
the same derivation.

## Recovery rehearsal

On a clean offline computer with verified software, use a **different empty**
home directory and interactive recovery:

```cmd
"%GOAL_BIN%" keys add recovery-check --recover --key-type eth_secp256k1 --coin-type 60 --keyring-backend file --home "%LOCALAPPDATA%\GoalChain\RecoveryCheck"
"%GOAL_BIN%" keys show recovery-check --output json --keyring-backend file --home "%LOCALAPPDATA%\GoalChain\RecoveryCheck"
```

Compare public key/address against the original. Preserve the original keyring.
Keep recovery words offline in physically secured separate locations. Losing
both recovery material and encrypted wallet access cannot be repaired by a
node operator or project administrator. Malware can defeat encrypted storage
while a wallet is unlocked.

## Linux workstation alternative

Use a verified Linux binary from a writable, private working directory:

```sh
mkdir -m 700 "$HOME/goal-operator"
cd "$HOME/goal-operator"
export GOAL_BIN=/absolute/path/to/goalchaind
export GOAL_HOME="$HOME/.goal-operator"
"$GOAL_BIN" keys add my-operator --key-type eth_secp256k1 --coin-type 60 --keyring-backend file --home "$GOAL_HOME"
"$GOAL_BIN" keys show my-operator --output json --keyring-backend file --home "$GOAL_HOME"
```

Do not create an operator wallet in a public build job or on someone else's VPS.
The upstream constructor may touch a relative `data` directory before parsing
`--home`; always work from an owned writable directory.

## MetaMask

Mainnet settings are EVM chain ID `716777`, GCM, 18 decimals, and the two HTTPS
RPC URLs in `network/mainnet.json`. MetaMask handles EVM transfers and dApps;
ordinary EVM send does not replace native Cosmos staking commands. Use the
[staking guide](staking.md) or the Explorer's GCM Wallet staking handoff for
native staking actions.
Never enter this operator recovery phrase into a website to "activate" staking.
