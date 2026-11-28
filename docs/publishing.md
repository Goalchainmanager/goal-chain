# Publish this source snapshot

This guide is for the repository owner using their **own trusted workstation**
and GitHub credentials. Never send a token, password, SSH key or recovery
phrase to a maintainer, chat or this repository.

The intended public repository is
https://github.com/Goalchainmanager/goal-chain . An empty repository or initial
README is not evidence that the protocol sources or a release were uploaded.

## Publish the reviewed files without private history

Use a fresh exported snapshot, not the private application's repository.
On Linux/macOS or Git Bash, change into the directory containing this
snapshot's `SOURCE-MANIFEST.json`, `protocol/`, `node/` and `docs/`.
Do not continue if an unexpected command fails.

```sh
set -eu
node scripts/check-source.js
test ! -e .git
git init -b main
git remote add origin https://github.com/Goalchainmanager/goal-chain.git
git fetch --depth=1 origin main
git reset --mixed FETCH_HEAD
node -e "require('node:child_process').execFileSync('git',['add','--',...Object.keys(require('./SOURCE-MANIFEST.json').files),'SOURCE-MANIFEST.json'],{stdio:'inherit'})"
git diff --cached --stat
git commit -m "Publish standalone GOAL Chain node sources and guides"
git push origin HEAD:main
```

The reset above adjusts the **new snapshot repository's index** to the existing
public README commit; it must not be run inside the private project. It does
not replace working source files. Only inventoried files are staged; `build/`
and `dist/` are not. If Git asks for author identity, configure your own GitHub
verified/noreply identity locally, then retry the commit. Authenticate through
your normal trusted Git credential manager/browser flow, not a token pasted
into a URL or script.

After push, inspect the public file tree and `SOURCE-MANIFEST.json` and check
the actual Actions result. If GitHub rejects `.github/workflows/verify.yml`,
the publishing credential needs the appropriate workflow write permission.
Do not silently omit CI or weaken repository protections to make upload appear
complete.

## Source preview release

Only after reviewing the public commit and its actual checks:

1. Tag that exact commit as `v0.1.0-source-preview` and push the tag.
2. Create a GitHub **prerelease**, clearly named a source preview.
3. Attach the complete patched source archive and its independently recorded
   SHA256 from the build guide. Keep the tag's automatic repository source
   download as well; it contains the build recipe and GOAL changes.
4. State local tests, actual CI result, toolchain and outstanding target-OS
   acceptance exactly. Do not present a running workflow as a passed check.
5. Do not attach/recommend these candidate Linux/Windows executables as stable
   mainnet upgrades. Their target-device and deployed-binary acceptance is
   separate.

Prefer a publisher-authenticated signature/attestation for future binary
releases. A checksum beside an archive does not itself authenticate its owner.
