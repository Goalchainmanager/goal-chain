'use strict';
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const assert = require('node:assert/strict');
const root = path.resolve(__dirname, '..');
const manifest = require('../SOURCE-MANIFEST.json');
const actual = [];
function walk(directory, prefix = '') {
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const relative = prefix + entry.name;
    if (!prefix && ['.git', 'build', 'dist'].includes(entry.name)) continue;
    if (entry.name === '__pycache__' || entry.name.endsWith('.pyc')) continue;
    const file = path.join(directory, entry.name);
    assert(!entry.isSymbolicLink(), `Symlink forbidden: ${relative}`);
    if (entry.isDirectory()) walk(file, relative + '/');
    else {
      actual.push(relative);
      assert(!/(^|\/)(\.env(?:\.|$)|keyring[^/]*\/|node_key\.json$|priv_validator|wallets?\/|runtime\/|data\/)/i.test(relative), `Private/runtime filename: ${relative}`);
      const bytes = fs.readFileSync(file);
      assert(!/-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----|(?:mnemonic|private_key|password)\s*["']?\s*[:=]\s*["'][^"'\n]{16,}["']/i.test(bytes.toString()), `Possible secret: ${relative}`);
      if (relative === 'SOURCE-MANIFEST.json') continue;
      assert.equal(crypto.createHash('sha256').update(bytes).digest('hex'), manifest.files[relative], `Source digest mismatch: ${relative}`);
    }
  }
}
walk(root);
assert.deepEqual(actual.filter(x => x !== 'SOURCE-MANIFEST.json').sort(), Object.keys(manifest.files).sort(), 'Unexpected or missing files');
assert.equal(require('../network/mainnet.json').chainId, 716777);
assert.equal(require('../UPSTREAM.json').archiveSha256, manifest.upstreamArchiveSha256);
console.log(`Verified ${Object.keys(manifest.files).length} explicitly exported public files.`);
