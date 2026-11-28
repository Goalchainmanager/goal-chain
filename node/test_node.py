import base64
from contextlib import contextmanager
import copy
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("goal_node", Path(__file__).with_name("node.py"))
node = importlib.util.module_from_spec(spec)
spec.loader.exec_module(node)

@contextmanager
def process_umask(mask):
    previous = os.umask(mask)
    try:
        yield
    finally:
        os.umask(previous)


def key(number):
    return {"@type": "/cosmos.crypto.ed25519.PubKey",
            "key": base64.b64encode(bytes([number]) * 32).decode()}


def fixture():
    public = {"nodeId": "a" * 40, "consensusPublicKey": key(1)}
    goal = {"authority": "multisig", "treasury": "approved-treasury",
            "issued": "900000000000000000000000000",
            "budgets": {"team_issued": str(360_000_000 * 10**18),
                        "game_issued": str(540_000_000 * 10**18)},
            "rewards": {"enabled": True, "annual_rate_ppm": 50000, "generated": "0",
                        "remainder": "0", "last_time_ns": 0},
            "collected": "0", "treasury_paid": "0", "rewards_funded": "0"}
    genesis = {"chain_id": "goal-mainnet-example",
        "consensus": {"params": {"block": {"max_gas": "10000000"}}}, "app_state": {
        "goal_issuance": goal,
        "bank": {"balances": [{"coins": [{"denom": "agcm", "amount": goal["issued"]}]}]},
        "staking": {"params": {"bond_denom": "agcm", "max_validators": 100}},
        "evm": {"params": {"evm_denom": "agcm", "access_control": {
            "create": {"access_type": "ACCESS_TYPE_PERMISSIONLESS", "access_control_list": []},
            "call": {"access_type": "ACCESS_TYPE_PERMISSIONLESS", "access_control_list": []}}}},
        "distribution": {"params": {"community_tax": "0"}},
        "feemarket": {"params": {"no_base_fee": False, "base_fee": "1000000000",
            "min_gas_price": "1000000000", "enable_height": "0",
            "base_fee_change_denominator": 8, "elasticity_multiplier": 2,
            "min_gas_multiplier": "0.5"}},
        "mint": {"params": dict.fromkeys(("inflation_rate_change", "inflation_min", "inflation_max"), "0"),
                 "minter": {"inflation": "0", "annual_provisions": "0"}},
        "auth": {"accounts": [{"address": "multisig", "pub_key": {
            "@type": "/cosmos.crypto.multisig.LegacyAminoPubKey", "threshold": 2,
            "public_keys": [{"@type": "/cosmos.evm.crypto.v1.ethsecp256k1.PubKey",
                             "key": base64.b64encode(bytes([i]) * 33).decode()} for i in (1, 2, 3)]}}]},
        "genutil": {"gen_txs": [{"body": {"messages": [{
            "@type": "/cosmos.staking.v1beta1.MsgCreateValidator", "pubkey": key(i)}]}} for i in range(1, 5)]},
    }}
    release = {"files": {"goalchaind": "b" * 64}, "treasurySdkAddress": "approved-treasury"}
    network = {"approved": True, "chainId": genesis["chain_id"], "evmChainId": 876543210,
               "binarySha256": "b" * 64, "minimumGasPriceAgcm": "1000000000",
               "externalAddress": "node.example.com:26656", "role": "validator",
               "peers": ["c" * 40 + "@peer.example.com:26656"]}
    return public, genesis, release, network


def validate(public, genesis, release, network):
    data = json.dumps(genesis).encode()
    network["genesisSha256"] = hashlib.sha256(data).hexdigest()
    return node.validate_network(network, data, release, public)


class NodeTests(unittest.TestCase):
    def test_initial_fee_policy_and_narrow_authority_are_required(self):
        for field, value in (("min_gas_price", "0"), ("base_fee", "1"),
                             ("enable_height", "100"), ("elasticity_multiplier", 1)):
            public, genesis, release, network = fixture()
            genesis["app_state"]["feemarket"]["params"][field] = value
            with self.assertRaisesRegex(ValueError, "gas policy"):
                validate(public, genesis, release, network)
        public, genesis, release, network = fixture()
        genesis["consensus"]["params"]["authority"] = {"authority": "single-admin"}
        with self.assertRaisesRegex(ValueError, "broad consensus"):
            validate(public, genesis, release, network)
        genesis["consensus"]["params"]["authority"] = None
        validate(public, genesis, release, network)

    def test_valid_plan_and_full_node_role(self):
        public, genesis, release, network = fixture()
        validate(public, genesis, release, network)
        public["consensusPublicKey"] = key(99)
        with self.assertRaisesRegex(ValueError, "not a founding validator"):
            validate(public, genesis, release, network)
        network["role"] = "full-node"
        validate(public, genesis, release, network)

    def test_reject_unapproved_development_identity_and_untrusted_genesis(self):
        public, genesis, release, network = fixture()
        for change in ({"approved": False}, {"evmChainId": 21991}, {"chainId": "goal-pos-dev-21991"},
                       {"binarySha256": "0" * 64}, {"minimumGasPriceAgcm": "0"}):
            with self.assertRaises(ValueError):
                validate(public, genesis, release, {**network, **change})
        data = json.dumps(genesis).encode()
        network["genesisSha256"] = "0" * 64
        with self.assertRaisesRegex(ValueError, "Genesis checksum"):
            node.validate_network(network, data, release, public)

    def test_reject_wrong_economics_and_authority(self):
        public, genesis, release, network = fixture()
        changes = [
            lambda s: s["goal_issuance"].update(treasury="wrong"),
            lambda s: s["evm"]["params"]["access_control"]["create"].update(access_type="ACCESS_TYPE_PERMISSIONED"),
            lambda s: s["evm"]["params"]["access_control"]["call"].update(access_control_list=["unexpected"]),
            lambda s: s["goal_issuance"].update(issued="1"),
            lambda s: s["goal_issuance"].update(issued=str(720_000_000 * 10**18)),
            lambda s: s["goal_issuance"].update(minting={"last_mint_time_ns": 1}),
            lambda s: s["goal_issuance"].pop("budgets"),
            lambda s: s["goal_issuance"]["budgets"].update(team_issued="0"),
            lambda s: s["goal_issuance"]["budgets"].update(team_issued=str(180_000_000 * 10**18)),
            lambda s: s["goal_issuance"]["budgets"].update(game_issued=str(720_000_000 * 10**18)),
            lambda s: s["goal_issuance"].update(collected="1"),
            lambda s: s["bank"]["balances"][0]["coins"][0].update(amount="1"),
            lambda s: s["auth"]["accounts"][0]["pub_key"].update(threshold=1),
            lambda s: s["distribution"]["params"].update(community_tax="0.02"),
            lambda s: s["mint"]["params"].update(inflation_min="0.1"),
            lambda s: s["staking"]["params"].update(max_validators=4),
            lambda s: s["goal_issuance"]["rewards"].update(enabled=False),
            lambda s: s["goal_issuance"]["rewards"].update(annual_rate_ppm=999999),
            lambda s: s["goal_issuance"]["rewards"].update(generated="1"),
            lambda s: s["goal_issuance"].update(issued=str(18_000_000_000 * 10**18 + 1)),
        ]
        for change in changes:
            changed = copy.deepcopy(genesis)
            change(changed["app_state"])
            with self.assertRaises(ValueError):
                validate(public, changed, release, network)

    def test_peer_validation(self):
        public, genesis, release, network = fixture()
        for peers in ([], ["a" * 40 + "@peer.example.com:26656"],
                      ["c" * 40 + "@127.0.0.1:26656"], ["c" * 40 + "@peer.example.com:26656;reboot"],
                      [network["peers"][0]] * 2):
            with self.assertRaises(ValueError):
                validate(public, genesis, release, {**network, "peers": peers})

    def test_start_only_exposes_p2p(self):
        args = node.start_arguments(fixture()[3])
        self.assertEqual(args[args.index("--p2p.laddr") + 1], "tcp://0.0.0.0:26656")
        for flag in ("--rpc.laddr", "--grpc.address", "--json-rpc.address", "--json-rpc.ws-address"):
            self.assertIn("127.0.0.1", args[args.index(flag) + 1])
        self.assertEqual(args[args.index("--json-rpc.api") + 1], "eth,net,web3")

    def test_atomic_writer_preserves_original_and_refuses_symlinks(self):
        with tempfile.TemporaryDirectory() as temp:
            file = Path(temp) / "data"
            node.atomic(file, "original")
            node.atomic(file, "replacement")
            self.assertEqual(file.read_text(), "replacement")
            link = Path(temp) / "link"
            link.symlink_to(file)
            with self.assertRaises(ValueError):
                node.atomic(link, "wrong")
            self.assertEqual(file.read_text(), "replacement")

    def test_release_rejects_tampered_files(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            files = {}
            for name in ("goalchaind", "node.py", "install.sh", "goal-node.service", "README.md"):
                (root / name).write_text(name)
                files[name] = node.sha(root / name)
            (root / "release.json").write_text(json.dumps({"platform": "linux-amd64", "files": files}))
            node.verify_bundle(root)
            (root / "goalchaind").write_text("changed")
            with self.assertRaisesRegex(ValueError, "checksum"):
                node.verify_bundle(root)

    def test_explicit_file_modes_survive_private_installer_umask(self):
        with tempfile.TemporaryDirectory() as temp, process_umask(0o077):
            root = Path(temp)
            for mode in (0o755, 0o644, 0o600):
                file = root / str(mode)
                node.atomic(file, "data", mode)
                self.assertEqual(file.stat().st_mode & 0o777, mode)

    def test_service_commands_use_writable_node_home_not_invoking_directory(self):
        account = SimpleNamespace(pw_uid=1001, pw_gid=1001)
        with patch.object(node.subprocess, "run", return_value=SimpleNamespace(returncode=0, stdout="ok")) as command:
            node.execute([node.BIN, "version"], account)
            self.assertEqual(command.call_args.kwargs["cwd"], str(node.HOME))
            self.assertEqual(command.call_args.kwargs["env"]["HOME"], str(node.HOME))
            node.execute([node.BIN, "version"])
            self.assertEqual(command.call_args.kwargs["cwd"], str(node.HOME))

    def test_real_cli_works_when_invoked_from_unwritable_directory(self):
        binary = Path(__file__).resolve().parents[3] / "tools/bin/goalchaind-linux-amd64"
        if not binary.exists():
            self.skipTest("Portable binary is not built")
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            home, caller = root / "home", root / "caller"
            home.mkdir()
            caller.mkdir(mode=0o500)
            previous = Path.cwd()
            try:
                os.chdir(caller)
                with patch.multiple(node, BIN=binary, HOME=home):
                    node.execute([binary, "version"])
                self.assertFalse((caller / "data").exists())
                self.assertTrue((home / "data").is_dir())
            finally:
                os.chdir(previous)
                caller.chmod(0o700)

    def test_real_binary_generates_distinct_host_identities_and_preserves_config_keys(self):
        binary = Path(__file__).resolve().parents[3] / "tools/bin/goalchaind-linux-amd64"
        if not binary.exists():
            self.skipTest("Run pos:node:package first for real static binary identity test")
        with tempfile.TemporaryDirectory() as temp:
            identities = []
            for i in range(2):
                home = Path(temp) / str(i)
                node.execute([binary, "init", f"GOAL Test {i}", "--chain-id", "goal-pending", "--home", home])
                private_file = home / "config/priv_validator_key.json"
                private_digest = node.sha(private_file)
                node.configure(home)
                self.assertEqual(node.sha(private_file), private_digest)
                self.assertNotIn("keyring-test", [p.name for p in home.iterdir()])
                identities.append(node.identity(binary, home))
            self.assertNotEqual(identities[0]["nodeId"], identities[1]["nodeId"])
            self.assertNotEqual(identities[0]["consensusPublicKey"], identities[1]["consensusPublicKey"])

    def test_real_install_is_repeatable_without_recreating_keys_or_starting_chain(self):
        source = Path(__file__).parent
        binary = source.resolve().parents[2] / "tools/bin/goalchaind-linux-amd64"
        if not binary.exists():
            self.skipTest("Portable binary is not built")
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            bundle = root / "bundle"
            bundle.mkdir()
            import shutil
            for name in ("node.py", "install.sh", "goal-node.service", "README.md"):
                shutil.copyfile(source / name, bundle / name)
            shutil.copyfile(binary, bundle / "goalchaind")
            (bundle / "goalchaind").chmod(0o755)
            release = {"platform": "linux-amd64", "files": {
                name: node.sha(bundle / name) for name in ("goalchaind", "node.py", "install.sh", "goal-node.service", "README.md")}}
            (bundle / "release.json").write_text(json.dumps(release))
            app, home, etc = root / "app", root / "home", root / "etc"
            account = SimpleNamespace(pw_uid=os.getuid() or 1000, pw_gid=os.getgid(), pw_dir=str(home))
            calls = []
            actual_execute = node.execute

            def execute(args, account=None, timeout=90):
                if str(args[0]) == "systemctl":
                    calls.append(args)
                    return ""
                return actual_execute(args, timeout=timeout)

            with patch.multiple(node, APP=app, HOME=home, ETC=etc, BIN=app / "goalchaind",
                                UNIT=root / "unit", LAUNCHER=root / "launcher"), \
                    patch.object(node.os, "geteuid", return_value=0), \
                    patch.object(node.os, "chown"), patch.object(node.pwd, "getpwnam", return_value=account), \
                    patch.object(node, "execute", side_effect=execute), process_umask(0o077):
                args = SimpleNamespace(name="GOAL Test", bundle=str(bundle), genesis=None, network=None)
                node.install(args)
                self.assertEqual(app.stat().st_mode & 0o777, 0o755)
                self.assertEqual((app / "goalchaind").stat().st_mode & 0o777, 0o755)
                self.assertEqual((app / "release.json").stat().st_mode & 0o777, 0o644)
                self.assertEqual((home / "installed.json").stat().st_mode & 0o777, 0o600)
                self.assertEqual(etc.stat().st_mode & 0o777, 0o750)
                self.assertEqual(home.stat().st_mode & 0o777, 0o700)
                before = node.sha(home / "config/priv_validator_key.json")
                public = node.load(home / "installed.json")
                node.install(args)
                self.assertEqual(before, node.sha(home / "config/priv_validator_key.json"))
                self.assertEqual(public, node.load(home / "installed.json"))
                self.assertFalse((etc / "network.json").exists())
                self.assertFalse(any("start" in command for command in calls))
                args.name = "Another name"
                with self.assertRaisesRegex(ValueError, "another name"):
                    node.install(args)

    def test_activation_preserves_signing_state_and_rejects_network_replacement(self):
        public, genesis, release, network = fixture()
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            app, home, etc = root / "app", root / "home", root / "etc"
            for directory in (app, etc, home / "config", home / "data"):
                directory.mkdir(parents=True, exist_ok=True)
            binary = app / "goalchaind"
            binary.write_text("fixture binary")
            release["files"]["goalchaind"] = node.sha(binary)
            network["binarySha256"] = node.sha(binary)
            data = json.dumps(genesis).encode()
            network["genesisSha256"] = hashlib.sha256(data).hexdigest()
            (app / "release.json").write_text(json.dumps(release))
            (home / "config/genesis.json").write_text("placeholder")
            state = home / "data/priv_validator_state.json"
            state.write_text('{"height":"0"}')
            source = root / "genesis.json"
            source.write_bytes(data)
            plan = root / "network.json"
            plan.write_text(json.dumps(network))
            account = SimpleNamespace(pw_uid=os.getuid(), pw_gid=os.getgid())
            with patch.multiple(node, APP=app, HOME=home, ETC=etc, BIN=binary), \
                    patch.object(node.os, "geteuid", return_value=0), \
                    patch.object(node.os, "chown"), patch.object(node.pwd, "getpwnam", return_value=account), \
                    patch.object(node, "identity", return_value=public), patch.object(node, "execute") as execute:
                args = SimpleNamespace(genesis=str(source), network=str(plan))
                node.activate(args)
                node.activate(args)
                self.assertEqual((home / "config/genesis.json").read_bytes(), data)
                self.assertEqual(state.read_text(), '{"height":"0"}')
                self.assertTrue(any("validate-genesis" in call.args[0] for call in execute.call_args_list))
                plan.write_text(json.dumps({**network, "externalAddress": "different.example.com:26656"}))
                with self.assertRaisesRegex(ValueError, "already activated"):
                    node.activate(args)


if __name__ == "__main__":
    unittest.main()
