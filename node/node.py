#!/usr/bin/env python3
"""Single-host PoS operations. No wallet keyrings, resets or private-key exports."""
import argparse
import base64
import fcntl
from decimal import Decimal
import hashlib
import ipaddress
import json
import os
from pathlib import Path
import pwd
import re
import subprocess
import sys
import tempfile
import urllib.request
from urllib.parse import urlsplit

APP = Path("/opt/goal-node")
HOME = Path("/var/lib/goal-node")
ETC = Path("/etc/goal-node")
UNIT = Path("/etc/systemd/system/goal-node.service")
LAUNCHER = Path("/usr/local/bin/goal-node")
BIN = APP / "goalchaind"
DEVELOPMENT_IDS = {1988, 1989, 21989, 21990, 21991}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def load(path):
    return json.loads(Path(path).read_text())


def sha(path):
    with Path(path).open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def atomic(path, data, mode=0o600, uid=None, gid=None):
    path = Path(path)
    require(not path.is_symlink(), f"Refusing symlink: {path}")
    temporary = path.with_name(path.name + ".installing")
    fd = os.open(temporary, os.O_WRONLY | os.O_CREAT | os.O_EXCL, mode)
    try:
        with os.fdopen(fd, "wb") as stream:
            stream.write(data if isinstance(data, bytes) else data.encode())
            stream.flush()
            # The installer deliberately uses umask 077. Explicit public modes
            # must still let the unprivileged service execute/read its software.
            os.fchmod(stream.fileno(), mode)
            os.fsync(stream.fileno())
        if uid is not None:
            os.chown(temporary, uid, gid)
        os.replace(temporary, path)
    finally:
        temporary.unlink(missing_ok=True)


def execute(args, account=None, timeout=90):
    kwargs = {}
    # The upstream CLI pre-instantiates an app before parsing --home and reads
    # relative data/upgrade-info.json even for informational commands.
    if account or str(args[0]) == str(BIN):
        kwargs["cwd"] = str(HOME)
    if account:
        kwargs.update(user=account.pw_uid, group=account.pw_gid, extra_groups=[],
                      env={**os.environ, "HOME": str(HOME)}, umask=0o077)
    result = subprocess.run([str(x) for x in args], capture_output=True,
                            text=True, timeout=timeout, **kwargs)
    # Never echo arbitrary CLI stderr: key material must not enter setup logs.
    require(result.returncode == 0, f"Command failed: {Path(str(args[0])).name} {args[1]}")
    return result.stdout.strip()


def identity(binary=None, home=None, account=None):
    binary = BIN if binary is None else binary
    home = HOME if home is None else home
    node_id = execute([binary, "comet", "show-node-id", "--home", home], account)
    pubkey = json.loads(execute([binary, "comet", "show-validator", "--home", home], account))
    require(re.fullmatch(r"[0-9a-f]{40}", node_id), "Invalid public peer ID")
    require(pubkey.get("@type") == "/cosmos.crypto.ed25519.PubKey", "Unexpected consensus public key")
    require(len(base64.b64decode(pubkey["key"], validate=True)) == 32, "Invalid consensus public key")
    return {"nodeId": node_id, "consensusPublicKey": pubkey}


def configure(home):
    file = home / "config/config.toml"
    text = file.read_text()
    text, count = re.subn(r'^type = "(?:flood|app)"$', 'type = "app"', text, flags=re.M)
    require(count == 1, "Upstream mempool configuration changed")
    require(re.search(r"^allow_duplicate_ip = false$", text, re.M), "Duplicate peer IPs must remain disabled")
    require(re.search(r"^addr_book_strict = true$", text, re.M), "Public peer address checks must remain enabled")
    atomic(file, text)
    file = home / "config/app.toml"
    text, count = re.subn(r'(\[api\][\s\S]*?\naddress = ")[^"]*(")',
                          r'\g<1>tcp://127.0.0.1:1317\2', file.read_text(), count=1)
    require(count == 1, "Upstream API configuration changed")
    atomic(file, text)


def endpoint(value):
    require(isinstance(value, str) and re.fullmatch(r"[A-Za-z0-9.\-:\[\]]+", value), "Invalid P2P endpoint")
    parsed = urlsplit("tcp://" + value)
    require(parsed.hostname and parsed.port and 1 <= parsed.port <= 65535, "P2P endpoint requires host:port")
    require(parsed.hostname.lower() != "localhost", "Loopback peers are not production peers")
    try:
        address = ipaddress.ip_address(parsed.hostname)
    except ValueError:
        require("." in parsed.hostname, "Use an IP address or fully qualified peer hostname")
    else:
        require(not (address.is_loopback or address.is_unspecified or address.is_multicast or address.is_link_local),
                "Unusable P2P endpoint")
    return value


def validate_network(network, genesis_bytes, release, public):
    """Validate operator-approved public inputs before touching installed genesis."""
    require(network.get("approved") is True, "Operator-approved network plan is required")
    chain = network.get("chainId", "")
    require(isinstance(chain, str) and re.fullmatch(r"[a-zA-Z0-9_-]{3,50}", chain)
            and not re.search(r"dev|pending|test", chain, re.I), "Mainnet chain ID must not be a test identity")
    evm_id = network.get("evmChainId")
    require(type(evm_id) is int and 0 < evm_id < 2**53 and evm_id not in DEVELOPMENT_IDS, "Invalid or development EVM chain ID")
    require(network.get("binarySha256") == release["files"]["goalchaind"], "Network plan requires another binary")
    digest = hashlib.sha256(genesis_bytes).hexdigest()
    require(network.get("genesisSha256") == digest, "Genesis checksum mismatch")
    price = network.get("minimumGasPriceAgcm", "")
    require(isinstance(price, str) and re.fullmatch(r"[1-9][0-9]{0,39}", price), "Explicit positive minimum gas price is required")
    endpoint(network.get("externalAddress"))
    peers = network.get("peers")
    require(isinstance(peers, list) and 1 <= len(peers) <= 100, "At least one trusted initial peer is required")
    seen = set()
    for peer in peers:
        require(isinstance(peer, str) and "@" in peer, "Invalid peer")
        node_id, address = peer.split("@", 1)
        require(re.fullmatch(r"[0-9a-f]{40}", node_id) and node_id != public["nodeId"] and node_id not in seen,
                "Duplicate, self or invalid peer ID")
        seen.add(node_id)
        endpoint(address)
    role = network.get("role")
    require(role in ("validator", "full-node"), "Explicit validator/full-node role is required")
    genesis = json.loads(genesis_bytes)
    require(genesis.get("chain_id") == chain, "Genesis chain ID mismatch")
    state = genesis["app_state"]
    goal = state["goal_issuance"]
    require(goal["treasury"] == release["treasurySdkAddress"], "Genesis does not use the approved fee treasury")
    issued = goal.get("issued", "")
    require(isinstance(issued, str) and re.fullmatch(r"[1-9][0-9]*", issued)
            and int(issued) == 900_000_000 * 10**18, "Initial lifetime issuance must equal 5% (900 million GCM)")
    require(goal.get("minting") is None,
            "Fresh genesis must initialize the first 30-day cooldown from its own consensus time")
    require(goal.get("budgets") == {
        "team_issued": str(360_000_000 * 10**18),
        "game_issued": str(540_000_000 * 10**18)},
        "Genesis requires 360 million team and 540 million game/mining category counters")
    require(all(goal.get(x) == "0" for x in ("collected", "treasury_paid", "rewards_funded")), "Genesis fee counters must be zero")
    total = 0
    for account in state["bank"]["balances"]:
        for coin in account["coins"]:
            require(coin["denom"] == "agcm" and re.fullmatch(r"[0-9]+", coin["amount"]), "Unexpected genesis coin")
            total += int(coin["amount"])
    require(total == int(issued), "New genesis balances must equal initial lifetime issuance")
    require(state["staking"]["params"]["bond_denom"] == state["evm"]["params"]["evm_denom"] == "agcm", "Denomination mismatch")
    access = state["evm"]["params"].get("access_control", {})
    for operation in ("create", "call"):
        rule = access.get(operation, {})
        require(rule.get("access_type") == "ACCESS_TYPE_PERMISSIONLESS"
                and rule.get("access_control_list") == [],
                "EVM contract deployment and calls must be permissionless")
    require(state["staking"]["params"]["max_validators"] == 100, "Expected maximum 100 active validators")
    rewards = goal.get("rewards") or {}
    require(rewards.get("enabled") is True and rewards.get("annual_rate_ppm") == 50000
            and rewards.get("generated") == "0" and rewards.get("remainder") == "0"
            and rewards.get("last_time_ns") == 0, "Expected zero initial staking issuance and capped automatic reward policy")
    require(Decimal(state["distribution"]["params"]["community_tax"]) == 0, "Unexpected third fee allocation")
    require(state["feemarket"]["params"]["no_base_fee"] is False, "EIP-1559 must be enabled")
    fees = state["feemarket"]["params"]
    require(Decimal(fees["base_fee"]) == 1000000000
            and Decimal(fees["min_gas_price"]) == 1000000000
            and int(fees["enable_height"]) == 0
            and int(fees["base_fee_change_denominator"]) == 8
            and int(fees["elasticity_multiplier"]) == 2
            and Decimal(fees["min_gas_multiplier"]) == Decimal("0.5"),
            "Genesis does not match the initial GCM gas policy")
    require(int(genesis["consensus"]["params"]["block"]["max_gas"]) == 10000000,
            "Unexpected initial block gas limit")
    require(not (genesis["consensus"]["params"].get("authority") or {}).get("authority"),
            "A broad consensus administrator is not approved")
    require(Decimal(network["minimumGasPriceAgcm"]) == 1000000000,
            "Node minimum gas price must match the initial network policy")
    for field in ("inflation_rate_change", "inflation_min", "inflation_max"):
        require(Decimal(state["mint"]["params"][field]) == 0, "Uncapped upstream inflation must remain disabled")
    require(all(Decimal(state["mint"]["minter"][x]) == 0 for x in ("inflation", "annual_provisions")), "Use only capped Goal automatic rewards")
    authority = next((a for a in state["auth"]["accounts"] if a.get("address") == goal["authority"]), {})
    key = authority.get("pub_key") or {}
    members = key.get("public_keys", [])
    require(key.get("@type") == "/cosmos.crypto.multisig.LegacyAminoPubKey"
            and int(key.get("threshold", 0)) == 2 and len(members) == 3, "Expected native 2-of-3 mint authority")
    require(all(k.get("@type") == "/cosmos.evm.crypto.v1.ethsecp256k1.PubKey"
                and len(base64.b64decode(k.get("key", ""), validate=True)) == 33 for k in members), "Invalid signer public keys")
    require(len({k["key"] for k in members}) == 3, "Repeated mint signer")
    txs = state["genutil"]["gen_txs"]
    require(len(txs) == 4, "Four initial validator gentxs required")
    validators = [tx["body"]["messages"][0] for tx in txs]
    require(all(v.get("@type") == "/cosmos.staking.v1beta1.MsgCreateValidator" for v in validators), "Invalid genesis validator message")
    require(len({v["pubkey"]["key"] for v in validators}) == 4, "Repeated validator consensus key")
    if role == "validator":
        require(public["consensusPublicKey"] in [v["pubkey"] for v in validators],
                "This host's consensus public key is not a founding validator; do not copy another host's private key")
    return network


def start_arguments(network):
    return [str(BIN), "start", "--home", str(HOME),
            "--chain-id", network["chainId"], "--evm.evm-chain-id", str(network["evmChainId"]),
            "--p2p.laddr", "tcp://0.0.0.0:26656", "--p2p.external-address", network["externalAddress"],
            "--p2p.persistent_peers", ",".join(network["peers"]),
            "--rpc.laddr", "tcp://127.0.0.1:26657", "--grpc.address", "127.0.0.1:9090",
            "--grpc-web.enable=false", "--api.enable=true", "--json-rpc.enable=true",
            "--json-rpc.address", "127.0.0.1:8545", "--json-rpc.ws-address", "127.0.0.1:8546",
            "--json-rpc.api", "eth,net,web3", "--json-rpc.enable-indexer=true",
            "--minimum-gas-prices", network["minimumGasPriceAgcm"] + "agcm",
            "--evm.min-tip", "0", "--log_level", "info"]


def verify_bundle(bundle):
    release = load(bundle / "release.json")
    require(release.get("platform") == "linux-amd64", "Unsupported release")
    require(set(release["files"]) == {"goalchaind", "node.py", "install.sh", "goal-node.service", "README.md"}, "Unexpected bundle contents")
    for name, digest in release["files"].items():
        file = bundle / name
        require(file.is_file() and not file.is_symlink() and sha(file) == digest, f"Release checksum mismatch: {name}")
    return release


def install(args):
    require(os.geteuid() == 0, "Installation requires sudo")
    require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9 ._-]{0,39}", args.name), "Use a simple node name, at most 40 characters")
    bundle = Path(args.bundle).resolve()
    release = verify_bundle(bundle)
    for directory in (APP, HOME, ETC):
        require(not directory.is_symlink(), f"Refusing symlink: {directory}")
    # Never turn an install command into a binary upgrade or chain reset.
    if (APP / "release.json").exists():
        require(load(APP / "release.json") == release, "Another version is installed. Use a coordinated upgrade, not this installer")
    if HOME.exists() and any(HOME.iterdir()):
        require((HOME / "installed.json").exists(), "Existing/unmanaged node data found; no files were reset")
        require(load(HOME / "installed.json")["name"] == args.name, "Existing node has another name")
        require((HOME / "config/priv_validator_key.json").is_file()
                and (HOME / "config/node_key.json").is_file(), "Existing identity is incomplete; restore it, never regenerate it")
    try:
        account = pwd.getpwnam("goalnode")
    except KeyError:
        execute(["useradd", "--system", "--user-group", "--home-dir", HOME,
                 "--shell", "/usr/sbin/nologin", "goalnode"])
        account = pwd.getpwnam("goalnode")
    require(account.pw_uid != 0 and account.pw_dir == str(HOME), "Unexpected goalnode service account")
    APP.mkdir(parents=True, exist_ok=True, mode=0o755)
    os.chown(APP, 0, 0)
    os.chmod(APP, 0o755)
    HOME.mkdir(parents=True, exist_ok=True, mode=0o700)
    ETC.mkdir(parents=True, exist_ok=True, mode=0o750)
    os.chown(HOME, account.pw_uid, account.pw_gid)
    os.chmod(HOME, 0o700)
    os.chown(ETC, 0, account.pw_gid)
    os.chmod(ETC, 0o750)
    for name in ("goalchaind", "node.py"):
        atomic(APP / name, (bundle / name).read_bytes(), 0o755)
    atomic(APP / "release.json", (bundle / "release.json").read_bytes(), 0o644)
    if not (HOME / "installed.json").exists():
        execute([BIN, "init", args.name, "--chain-id", "goal-pending", "--home", HOME], account)
        configure(HOME)
        # configure() runs as root; the service must retain config-file ownership.
        for file in (HOME / "config/config.toml", HOME / "config/app.toml"):
            os.chown(file, account.pw_uid, account.pw_gid)
        public = {"name": args.name, **identity(account=account)}
        atomic(HOME / "installed.json", json.dumps(public, indent=2) + "\n",
               uid=account.pw_uid, gid=account.pw_gid)
    atomic(UNIT, (bundle / "goal-node.service").read_bytes(), 0o644)
    atomic(LAUNCHER,
           '#!/bin/sh\nexec /usr/bin/python3 -B /opt/goal-node/node.py "$@"\n', 0o755)
    execute(["systemctl", "daemon-reload"])
    execute(["systemctl", "enable", "goal-node"])
    print(json.dumps(load(HOME / "installed.json"), indent=2))
    if args.genesis:
        activate(args)
    elif (ETC / "network.json").exists():
        print("Installation checked. Existing network and signing state were preserved.")
    else:
        print("Installed. Waiting for the shared approved genesis; no blockchain has been started.")


def upgrade_software_directory():
    require(APP.is_dir() and not APP.is_symlink(), "Missing or unsafe software directory")
    require(APP.stat().st_uid == 0 and not APP.stat().st_mode & 0o022,
            "Software directory must be root-owned and not group/world writable")


def waiting_upgrade_state():
    require(not os.path.lexists(ETC / "network.json"),
            "Network plan exists; this command is only for nodes waiting for genesis")
    require(execute(["systemctl", "show", "goal-node", "--property=ActiveState", "--value"]) == "inactive",
            "Node service must be inactive before a pre-genesis upgrade")
    require(not (HOME / "config").is_symlink() and not (HOME / "data").is_symlink(),
            "Refusing linked node config or data")
    data = HOME / "data"
    require(data.is_dir() and {p.name for p in data.iterdir()} == {"priv_validator_state.json"},
            "Ledger or unexpected data exists; refusing a pre-genesis upgrade")
    state = load(data / "priv_validator_state.json")
    require(str(state.get("height")) == "0" and state.get("round") == 0 and state.get("step") == 0
            and not state.get("signature") and not state.get("signbytes"),
            "Consensus signing has started; use a coordinated network upgrade")
    require(load(HOME / "config/genesis.json").get("chain_id") == "goal-pending",
            "Expected an unactivated placeholder genesis")
    names = ["installed.json", "config/node_key.json", "config/priv_validator_key.json",
             "config/genesis.json", "config/config.toml", "config/app.toml",
             "data/priv_validator_state.json"]
    result = {}
    for name in names:
        file = HOME / name
        require(file.is_file() and not file.is_symlink(), f"Missing or linked node file: {name}")
        result[name] = sha(file)
    return result


def upgrade_waiting(args):
    """Update software only, never identity, genesis, signing state or service config."""
    require(os.geteuid() == 0, "Upgrade requires sudo")
    require(re.fullmatch(r"[0-9a-f]{40}", args.expected_node_id), "Invalid expected node ID")
    require(re.fullmatch(r"[0-9a-f]{64}", args.expected_binary_sha256), "Invalid expected old binary checksum")
    for directory in (APP, HOME, ETC):
        require(not directory.is_symlink(), f"Refusing symlink: {directory}")
    upgrade_software_directory()
    # A second updater must not race file promotion. Other administrative
    # changes must also remain stopped throughout this pre-genesis operation.
    lock_fd = os.open(APP / ".upgrade.lock", os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    with os.fdopen(lock_fd, "w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        protected = waiting_upgrade_state()
        for name in ("goalchaind", "node.py", "release.json"):
            require((APP / name).is_file() and not (APP / name).is_symlink(),
                    f"Missing or linked installed software: {name}")
        old_release = load(APP / "release.json")
        require(sha(BIN) == args.expected_binary_sha256 == old_release["files"]["goalchaind"],
                "Installed binary is not the expected old release")
        require(sha(APP / "node.py") == old_release["files"]["node.py"], "Installed node manager checksum mismatch")
        bundle = Path(args.bundle).resolve()
        release = verify_bundle(bundle)
        account = pwd.getpwnam("goalnode")
        require(account.pw_uid != 0 and account.pw_dir == str(HOME), "Unexpected goalnode service account")
        public = identity(account=account)
        require(public["nodeId"] == args.expected_node_id, "Wrong node identity; nothing was upgraded")
        require({**public, "name": load(HOME / "installed.json")["name"]} == load(HOME / "installed.json"),
                "Stored public node identity does not match existing keys")
        names = ("goalchaind", "node.py", "release.json")
        with tempfile.TemporaryDirectory(prefix=".upgrade-", dir=APP) as temporary:
            staging = Path(temporary)
            staging.chmod(0o755)
            for name in names:
                atomic(staging / name, (bundle / name).read_bytes(), 0o644 if name == "release.json" else 0o755)
            for name in ("goalchaind", "node.py"):
                require(sha(staging / name) == release["files"][name], "Staged software checksum mismatch")
            require(identity(binary=staging / "goalchaind", account=account) == public,
                    "Candidate program does not read the same node identity")
            require(waiting_upgrade_state() == protected, "Node files changed during preflight; upgrade cancelled")
            # Retain previous public software only. Never copy private node data
            # into a downloadable bundle or print its contents.
            backup = Path(tempfile.mkdtemp(prefix="goal-node-previous-", dir=APP.parent))
            for name in names:
                atomic(backup / name, (APP / name).read_bytes(), 0o644 if name == "release.json" else 0o755)
            try:
                # Release metadata is committed last. An interrupted partial
                # update fails the normal runtime binary checksum gate.
                for name in names:
                    atomic(APP / name, (staging / name).read_bytes(), 0o644 if name == "release.json" else 0o755)
                require(identity(account=account) == public, "Post-upgrade public identity mismatch")
                require(waiting_upgrade_state() == protected, "Node files changed during upgrade")
            except BaseException:
                for name in names:
                    atomic(APP / name, (backup / name).read_bytes(), 0o644 if name == "release.json" else 0o755)
                raise
        print(json.dumps({"name": load(HOME / "installed.json")["name"], **public,
                          "binarySha256": sha(BIN), "previousSoftwareBackup": str(backup)}, indent=2))
        print("UPGRADED_WAITING_FOR_GENESIS — identity preserved; service was not started.")


def activate(args):
    require(os.geteuid() == 0, "Activation requires sudo")
    release = load(APP / "release.json")
    require(sha(BIN) == release["files"]["goalchaind"], "Installed binary checksum mismatch")
    public = identity()
    genesis_bytes = Path(args.genesis).read_bytes()
    network = validate_network(load(args.network), genesis_bytes, release, public)
    target = HOME / "config/genesis.json"
    if (ETC / "network.json").exists():
        require(load(ETC / "network.json") == network and sha(target) == network["genesisSha256"],
                "A network is already activated; refusing to replace genesis or chain parameters")
    else:
        data = HOME / "data"
        require(all(p.name == "priv_validator_state.json" for p in data.iterdir()), "Ledger exists without an activation record")
        require(str(load(data / "priv_validator_state.json")["height"]) == "0", "Consensus signing state is not empty")
        account = pwd.getpwnam("goalnode")
        # Validate in a separate config home before replacing the placeholder.
        import tempfile
        with tempfile.TemporaryDirectory(prefix="goal-validate-") as directory:
            scratch = Path(directory)
            (scratch / "config").mkdir()
            (scratch / "config/genesis.json").write_bytes(genesis_bytes)
            execute([BIN, "genesis", "validate-genesis", "--home", scratch])
        atomic(target, genesis_bytes, uid=account.pw_uid, gid=account.pw_gid)
        atomic(ETC / "network.json", json.dumps(network, indent=2) + "\n",
               mode=0o640, uid=0, gid=account.pw_gid)
    execute(["systemctl", "start", "goal-node"])
    print("Service start requested. Check sudo goal-node status; activation is not proof of synchronization or finality.")


def run():
    os.chdir(HOME)
    release = load(APP / "release.json")
    require(sha(BIN) == release["files"]["goalchaind"], "Installed binary checksum mismatch")
    network = load(ETC / "network.json")
    validate_network(network, (HOME / "config/genesis.json").read_bytes(), release, identity())
    os.execv(str(BIN), start_arguments(network))


def status():
    if not (ETC / "network.json").exists():
        print("WAITING_FOR_GENESIS — installed identity, no approved network activated.")
        return
    subprocess.run(["systemctl", "--no-pager", "--full", "status", "goal-node"], check=False)
    try:
        with urllib.request.urlopen("http://127.0.0.1:26657/status", timeout=5) as response:
            result = json.load(response)["result"]
        print(json.dumps({"chainId": result["node_info"]["network"],
                          "height": result["sync_info"]["latest_block_height"],
                          "catchingUp": result["sync_info"]["catching_up"],
                          "votingPower": result["validator_info"]["voting_power"]}, indent=2))
    except Exception:
        print("RPC_UNAVAILABLE — inspect sudo goal-node logs")
        sys.exit(1)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    setup = commands.add_parser("install")
    setup.add_argument("--bundle", required=True)
    setup.add_argument("--name", required=True)
    setup.add_argument("--genesis")
    setup.add_argument("--network")
    activation = commands.add_parser("activate")
    activation.add_argument("--genesis", required=True)
    activation.add_argument("--network", required=True)
    upgrading = commands.add_parser("upgrade-waiting", help="Software-only upgrade before shared genesis; never starts the service")
    upgrading.add_argument("--bundle", required=True)
    upgrading.add_argument("--expected-node-id", required=True)
    upgrading.add_argument("--expected-binary-sha256", required=True)
    for command in ("run", "status", "public-info", "logs"):
        commands.add_parser(command)
    args = parser.parse_args()
    if args.command == "install":
        require(bool(args.genesis) == bool(args.network), "Supply both --genesis and --network, or neither")
    if args.command == "install":
        install(args)
    elif args.command == "activate":
        activate(args)
    elif args.command == "upgrade-waiting":
        upgrade_waiting(args)
    elif args.command == "run":
        run()
    elif args.command == "status":
        status()
    elif args.command == "public-info":
        print(json.dumps(load(HOME / "installed.json"), indent=2))
    else:
        os.execvp("journalctl", ["journalctl", "-u", "goal-node", "-n", "100", "-f"])


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, OSError, ArithmeticError, subprocess.SubprocessError) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        sys.exit(1)
