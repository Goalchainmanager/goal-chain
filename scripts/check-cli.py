"""Read-only CLI acceptance: help and unsigned message generation, no RPC/signing."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
binary = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else root / "build/goalchaind"
genesis = json.loads((root / "network/genesis.json").read_text())
founder = genesis["app_state"]["genutil"]["gen_txs"][0]["body"]["messages"][0]
operator = founder["validator_address"]
# Get the delegator address from the same public genesis record.
delegator = founder.get("delegator_address")
if not delegator:
    # SDK versions omit delegator_address; use an existing public base account.
    accounts = genesis["app_state"]["auth"]["accounts"]
    def address(account):
        if "address" in account:
            return account["address"]
        for key in ("base_account", "base_vesting_account"):
            if key in account:
                value = address(account[key])
                if value:
                    return value
        return None
    delegator = next(value for account in accounts if (value := address(account)))

with tempfile.TemporaryDirectory(prefix="goal-cli-") as temp:
    directory = Path(temp)
    # SDK forbids --chain-id together with --offline --generate-only:
    # chain ID belongs to the later sign document, not this unsigned body.
    common = ["--from", delegator,
              "--node", "tcp://127.0.0.1:1", "--offline", "--account-number", "0",
              "--sequence", "0", "--keyring-backend", "file", "--home", temp,
              "--gas", "500000", "--gas-prices", "1000000000agcm", "--generate-only"]
    validator = directory / "validator.json"
    validator.write_text(json.dumps({
        "pubkey": founder["pubkey"], "amount": "1000000000000000000agcm",
        "moniker": "unsigned-documentation-test", "identity": "", "website": "",
        "security": "", "details": "", "commission-rate": "0.10",
        "commission-max-rate": "0.20", "commission-max-change-rate": "0.01",
        "min-self-delegation": "1",
    }))
    cases = [
        (["tx", "staking", "create-validator", str(validator)], "MsgCreateValidator"),
        (["tx", "staking", "delegate", operator, "1000000000000000000agcm"], "MsgDelegate"),
        (["tx", "staking", "unbond", operator, "1000000000000000000agcm"], "MsgUndelegate"),
        (["tx", "distribution", "withdraw-rewards", operator], "MsgWithdrawDelegatorReward"),
    ]
    for args, suffix in cases:
        result = subprocess.run([str(binary), *args, *common], cwd=temp,
                                capture_output=True, text=True, timeout=30)
        if result.returncode:
            raise RuntimeError(f"Unsigned CLI check failed: {result.stderr}")
        tx = json.loads(result.stdout)
        assert tx["body"]["messages"][0]["@type"].endswith("." + suffix)
        assert not tx["signatures"], "Unsigned documentation test unexpectedly signed"
        assert tx["auth_info"]["fee"]["amount"][0]["denom"] == "agcm"
        print("Unsigned/offline command passed:", suffix)
    for args in [
        ["keys", "add"], ["keys", "show"], ["query", "staking", "validators"],
        ["query", "distribution", "rewards"], ["query", "tx"],
    ]:
        subprocess.run([str(binary), *args, "--help"], cwd=temp, check=True,
                       stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, timeout=30)
    assert not list(directory.glob("keyring*")), "CLI check must not create a wallet"
