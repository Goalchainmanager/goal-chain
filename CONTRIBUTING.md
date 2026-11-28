# Contributing

Use a branch and a pull request. Explain the user-visible behavior, protocol
impact, threat model and tests. Keep changes small enough to review.

Run source integrity checks, Python manager tests and the pinned Go tests in the
build guide. Never use production keys or real balances for a test. Do not alter
the mainnet genesis to make tests pass. Test fixtures must be clearly disposable.

Changes to monetary rules, authorization, cryptography, protobuf fields or
consensus execution require compatibility review and an explicitly coordinated
upgrade. Merging code here does not upgrade any live validator or authorize a
fork. Do not describe a performance improvement without a repeatable benchmark.

Original contributions are proposed under this repository's approved license;
preserve upstream copyright, license and attribution notices. Changes to the
exported snapshot require regeneration of `SOURCE-MANIFEST.json` from the
maintained source tree; it is an integrity inventory, not a publisher signature.
