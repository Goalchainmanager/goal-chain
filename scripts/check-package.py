"""Check the real Linux archive/manager/genesis contract without installing."""
import copy
import importlib.util
import json
from pathlib import Path
import tarfile
import tempfile
import unittest

root = Path(__file__).resolve().parents[1]


class PackagedNetworkTests(unittest.TestCase):
    def test_archive_metadata_is_accepted_by_its_shipped_manager(self):
        archives = sorted((root / "dist").glob("goal-node-linux-amd64-*.tar.gz"))
        self.assertEqual(len(archives), 1, "Use a fresh dist directory with one Linux candidate")
        with tempfile.TemporaryDirectory(prefix="goal-package-check-") as temporary:
            with tarfile.open(archives[0], "r:gz") as archive:
                archive.extractall(temporary, filter="data")
            bundle = Path(temporary) / "goal-node"
            spec = importlib.util.spec_from_file_location("packaged_goal_node", bundle / "node.py")
            manager = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(manager)
            # Actual generated release.json, hashes and shipped files, not a fixture.
            release = manager.verify_bundle(bundle)
            genesis_bytes = (root / "network/genesis.json").read_bytes()
            genesis = json.loads(genesis_bytes)
            commitment = json.loads((root / "network/mainnet.json").read_text())
            self.assertEqual(release["treasurySdkAddress"], commitment["treasurySdkAddress"])
            self.assertEqual(release["treasurySdkAddress"], genesis["app_state"]["goal_issuance"]["treasury"])
            plan = json.loads((root / "network/full-node.example.json").read_text())
            plan.update(approved=True, binarySha256=release["files"]["goalchaind"],
                        externalAddress="203.0.113.10:26656")
            # Disposable public identity only. No private key or signer is created.
            public = {"nodeId": "f" * 40}
            self.assertEqual(manager.validate_network(plan, genesis_bytes, release, public), plan)
            wrong_treasury = copy.deepcopy(release)
            wrong_treasury["treasurySdkAddress"] = genesis["app_state"]["goal_issuance"]["authority"]
            with self.assertRaisesRegex(ValueError, "approved fee treasury"):
                manager.validate_network(plan, genesis_bytes, wrong_treasury, public)
            wrong_binary = copy.deepcopy(plan)
            wrong_binary["binarySha256"] = "0" * 64
            with self.assertRaisesRegex(ValueError, "another binary"):
                manager.validate_network(wrong_binary, genesis_bytes, release, public)


if __name__ == "__main__":
    unittest.main()
