"""Pre-genesis software updates must never turn into identity or ledger resets."""
import base64
import contextlib
import io
import json
import os
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import patch

import node


class UpgradeTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.app, self.home, self.etc, self.bundle = [self.root / n for n in ("app", "home", "etc", "bundle")]
        for path in (self.app, self.home / "config", self.home / "data", self.etc, self.bundle):
            path.mkdir(parents=True, exist_ok=True)
        self.public = {"nodeId": "a" * 40, "consensusPublicKey": {
            "@type": "/cosmos.crypto.ed25519.PubKey", "key": base64.b64encode(b"x" * 32).decode()}}
        self.dump(self.home / "installed.json", {"name": "GOAL Atlas", **self.public})
        self.dump(self.home / "config/genesis.json", {"chain_id": "goal-pending"})
        self.dump(self.home / "data/priv_validator_state.json", {"height": "0", "round": 0, "step": 0})
        for name in ("node_key.json", "priv_validator_key.json", "config.toml", "app.toml"):
            # Deliberately synthetic, not operator or consensus secret material.
            (self.home / "config" / name).write_text("disposable fixture")
        for name in ("goalchaind", "node.py"):
            (self.app / name).write_text("old-" + name)
        self.dump(self.app / "release.json", {"files": {n: node.sha(self.app / n) for n in ("goalchaind", "node.py")}})
        for name in ("goalchaind", "node.py", "install.sh", "goal-node.service", "README.md"):
            (self.bundle / name).write_text("new-" + name)
        self.dump(self.bundle / "release.json", {"platform": "linux-amd64",
            "files": {p.name: node.sha(p) for p in self.bundle.iterdir()}})
        self.args = SimpleNamespace(bundle=str(self.bundle), expected_node_id=self.public["nodeId"],
                                    expected_binary_sha256=node.sha(self.app / "goalchaind"))
        self.before = self.snapshot()
        self.old = {p.name: p.read_bytes() for p in self.app.iterdir()}

    @staticmethod
    def dump(path, value):
        path.write_text(json.dumps(value))

    def snapshot(self):
        return {str(p.relative_to(self.home)): p.read_bytes() for p in self.home.rglob("*") if p.is_file()}

    @contextlib.contextmanager
    def mocked_host(self, public=None, active="inactive"):
        account = SimpleNamespace(pw_uid=1001, pw_gid=1001, pw_dir=str(self.home))
        with patch.multiple(node, APP=self.app, HOME=self.home, ETC=self.etc, BIN=self.app / "goalchaind"), \
             patch.object(node.os, "geteuid", return_value=0), \
             patch.object(node, "upgrade_software_directory"), \
             patch.object(node.pwd, "getpwnam", return_value=account), \
             patch.object(node, "identity", side_effect=public or [self.public] * 3), \
             patch.object(node, "execute", return_value=active) as execute, \
             contextlib.redirect_stdout(io.StringIO()):
            yield execute

    def test_upgrade_preserves_all_node_files_and_never_starts_service(self):
        with self.mocked_host() as execute:
            node.upgrade_waiting(self.args)
        self.assertEqual(self.before, self.snapshot())
        for name in ("goalchaind", "node.py", "release.json"):
            self.assertEqual((self.app / name).read_bytes(), (self.bundle / name).read_bytes())
        backups = list(self.root.glob("goal-node-previous-*"))
        self.assertEqual(len(backups), 1)
        self.assertEqual({p.name for p in backups[0].iterdir()}, set(self.old))
        for name, value in self.old.items():
            self.assertEqual((backups[0] / name).read_bytes(), value)
        self.assertEqual(backups[0].stat().st_mode & 0o777, 0o700)
        for call in execute.call_args_list:
            self.assertEqual(call.args[0], ["systemctl", "show", "goal-node", "--property=ActiveState", "--value"])

    def test_wrong_identity_or_candidate_does_not_replace_software(self):
        other = {**self.public, "nodeId": "b" * 40}
        for answers in ([other], [self.public, other]):
            with self.mocked_host(public=answers), self.assertRaises(ValueError):
                node.upgrade_waiting(self.args)
            for name, value in self.old.items():
                self.assertEqual((self.app / name).read_bytes(), value)
            self.assertEqual(self.before, self.snapshot())

    def test_failed_post_upgrade_check_restores_previous_software(self):
        other = {**self.public, "nodeId": "b" * 40}
        with self.mocked_host(public=[self.public, self.public, other]), self.assertRaises(ValueError):
            node.upgrade_waiting(self.args)
        for name, value in self.old.items():
            self.assertEqual((self.app / name).read_bytes(), value)
        self.assertEqual(self.before, self.snapshot())

    def test_refuses_activated_node_even_when_service_is_stopped(self):
        self.dump(self.etc / "network.json", {"approved": True})
        with self.mocked_host(), self.assertRaisesRegex(ValueError, "Network plan"):
            node.upgrade_waiting(self.args)
        self.assertEqual((self.app / "goalchaind").read_bytes(), self.old["goalchaind"])

    def test_mid_update_failure_restores_previous_software(self):
        original = node.atomic
        def atomic(path, data, *args, **kwargs):
            if Path(path) == self.app / "node.py" and data == (self.bundle / "node.py").read_bytes():
                raise OSError("Simulated manager replacement failure")
            return original(path, data, *args, **kwargs)
        with self.mocked_host(), patch.object(node, "atomic", side_effect=atomic), self.assertRaises(OSError):
            node.upgrade_waiting(self.args)
        for name, value in self.old.items():
            self.assertEqual((self.app / name).read_bytes(), value)
        self.assertEqual(self.before, self.snapshot())

    def test_linked_software_is_rejected_before_execution(self):
        target = self.root / "external-binary"
        target.write_bytes((self.app / "goalchaind").read_bytes())
        (self.app / "goalchaind").unlink()
        (self.app / "goalchaind").symlink_to(target)
        with self.mocked_host(), self.assertRaisesRegex(ValueError, "linked installed"):
            node.upgrade_waiting(self.args)

    def test_refuses_running_node_nonzero_state_and_ledger(self):
        with self.mocked_host(active="active"), self.assertRaisesRegex(ValueError, "inactive"):
            node.upgrade_waiting(self.args)
        state = self.home / "data/priv_validator_state.json"
        self.dump(state, {"height": "1", "round": 0, "step": 0})
        with self.mocked_host(), self.assertRaisesRegex(ValueError, "signing has started"):
            node.upgrade_waiting(self.args)
        state.write_bytes(self.before["data/priv_validator_state.json"])
        (self.home / "data/application.db").mkdir()
        with self.mocked_host(), self.assertRaisesRegex(ValueError, "Ledger"):
            node.upgrade_waiting(self.args)

    def test_refuses_tampered_old_or_new_binary(self):
        (self.bundle / "goalchaind").write_text("tampered")
        with self.mocked_host(), self.assertRaisesRegex(ValueError, "checksum"):
            node.upgrade_waiting(self.args)
        (self.app / "goalchaind").write_text("also-tampered")
        with self.mocked_host(), self.assertRaisesRegex(ValueError, "expected old release"):
            node.upgrade_waiting(self.args)

    def test_preserves_existing_directory_permission_gate(self):
        # An untrusted writable install directory must never be accepted.
        self.app.chmod(0o777)
        with patch.object(node, "APP", self.app), self.assertRaises(ValueError):
            node.upgrade_software_directory()

    def test_real_candidate_cli_preserves_generated_identity_and_height_zero_state(self):
        binary = Path(__file__).resolve().parents[3] / "tools/bin/goalchaind-linux-amd64"
        if not binary.exists() or os.getuid() == 0:
            self.skipTest("Requires the portable binary and a non-root workspace test user")
        # A real unactivated home, not the synthetic private-key fixtures above.
        real_home = self.root / "real-home"
        real_home.mkdir()
        original_execute = node.execute
        with patch.multiple(node, HOME=real_home, BIN=binary):
            node.execute([binary, "init", "GOAL Atlas", "--chain-id", "goal-pending", "--home", real_home])
            public = node.identity()
        self.dump(real_home / "installed.json", {"name": "GOAL Atlas", **public})
        for folder in (self.app, self.bundle):
            (folder / "goalchaind").write_bytes(binary.read_bytes())
            (folder / "goalchaind").chmod(0o755)
            release = node.load(folder / "release.json")
            release["files"]["goalchaind"] = node.sha(folder / "goalchaind")
            self.dump(folder / "release.json", release)
        args = SimpleNamespace(bundle=str(self.bundle), expected_node_id=public["nodeId"],
                               expected_binary_sha256=node.sha(self.app / "goalchaind"))
        before = {str(p.relative_to(real_home)): p.read_bytes() for p in real_home.rglob("*") if p.is_file()}
        account = SimpleNamespace(pw_uid=os.getuid(), pw_gid=os.getgid(), pw_dir=str(real_home))

        def execute(args, account=None, timeout=90):
            if args[0] == "systemctl":
                return "inactive"
            # The child already runs as this workspace test user's identity.
            # A real root -> service-user transition is a separate VPS check.
            with patch.object(node, "BIN", Path(args[0])):
                return original_execute(args, timeout=timeout)

        with patch.multiple(node, APP=self.app, HOME=real_home, ETC=self.etc, BIN=self.app / "goalchaind"), \
             patch.object(node.os, "geteuid", return_value=0), \
             patch.object(node, "upgrade_software_directory"), \
             patch.object(node.pwd, "getpwnam", return_value=account), \
             patch.object(node, "execute", side_effect=execute), contextlib.redirect_stdout(io.StringIO()):
            node.upgrade_waiting(args)
        after = {str(p.relative_to(real_home)): p.read_bytes() for p in real_home.rglob("*") if p.is_file()}
        self.assertEqual(before, after)


if __name__ == "__main__":
    unittest.main()
