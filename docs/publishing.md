# Release maintenance

## Source changes

Submit changes to [goal-chain](https://github.com/Goalchainmanager/goal-chain)
using a pull request. Follow [CONTRIBUTING.md](../CONTRIBUTING.md).
Before merging, run source inventory checks, node tests and the complete build
workflow.

```sh
node scripts/check-source.js
python3 -m unittest discover -s node -p 'test_*.py'
```

## Versioned releases

1. Select the source commit and review its completed CI results.
2. Create a version tag and GitHub release.
3. Include the complete patched source archive, platform packages, SHA256
   checksums, dependency inventory and build receipts.
4. Document supported operating systems, installation steps and upgrade
   compatibility. Use the prerelease channel for candidate builds.
5. Link platform acceptance records from the release notes.

Keep credentials, operator keyrings, runtime data and private application
history out of the public repository. Use an authenticated release process
and retain signing or attestation records with the published artifacts.
