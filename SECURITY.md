# Security policy

This policy covers responsible vulnerability disclosure for the GOAL Chain
node software, consensus integration and native monetary-policy modules.

Do not post an exploitable vulnerability in a public issue. If GitHub's
**Report a vulnerability** control is available in the Security tab, use its
private advisory flow. Otherwise contact the repository maintainers privately
through an already authenticated project channel and arrange secure disclosure.
Include the affected software version, expected impact and reproducible steps
so maintainers can assess and coordinate a fix.

Never include passwords, recovery phrases, keyring files, consensus private
keys, signing-state backups or database credentials. Public transaction hashes,
software versions, redacted logs and reproduction against a disposable local
network are normally sufficient.

Do not test exploits on mainnet or ask maintainers to import your wallet.
Validate proposed fixes on a separate local network before deployment.
