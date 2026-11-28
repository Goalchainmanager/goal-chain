'use strict';
// Standalone, no npm runtime dependencies. Never runs an installed node.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const { execFileSync: exec } = require('node:child_process');
const root = path.resolve(__dirname, '..');
const pin = require('../UPSTREAM.json');
const { apply, sourceHash } = require('../protocol/apply');
const sha = file => crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
const build = path.join(root, 'build');
const source = path.join(build, 'cosmos-evm');
const cwd = path.join(source, 'evmd');
const env = { ...process.env, GOMAXPROCS: '2', CGO_ENABLED: '0', GOTOOLCHAIN: 'local' };
function run(command, args, options = {}) {
  return exec(command, args, { cwd, env, stdio: 'inherit', ...options });
}
async function prepare() {
  if (process.env.NODE_ENV === 'production') throw new Error('Use a dedicated build host, never a live node');
  const version = exec('go', ['version'], { encoding: 'utf8' });
  if (!version.includes(`go${pin.goVersion} `)) throw new Error(`Use Go ${pin.goVersion}; found ${version.trim()}`);
  fs.mkdirSync(build, { recursive: true });
  const archive = path.join(build, 'upstream.tar.gz');
  if (!fs.existsSync(archive) || sha(archive) !== pin.archiveSha256) {
    const response = await fetch(pin.archiveUrl, { signal: AbortSignal.timeout(120000) });
    if (!response.ok) throw new Error(`Upstream download HTTP ${response.status}`);
    const bytes = Buffer.from(await response.arrayBuffer());
    if (crypto.createHash('sha256').update(bytes).digest('hex') !== pin.archiveSha256) throw new Error('Upstream checksum mismatch');
    fs.writeFileSync(archive, bytes);
  }
  // Destructive operation restricted to this generated build directory.
  fs.rmSync(source, { recursive: true, force: true });
  fs.mkdirSync(source);
  exec('tar', ['-xzf', archive, '-C', source, '--strip-components=1']);
  for (const relative of ['go.mod', 'evmd/go.mod']) {
    const file = path.join(source, relative);
    const text = fs.readFileSync(file, 'utf8');
    if (!text.includes('golang.org/x/crypto v0.50.0')) throw new Error('Unexpected upstream crypto dependency');
    fs.writeFileSync(file, text.replace('golang.org/x/crypto v0.50.0', 'golang.org/x/crypto v0.58.0'));
  }
  apply(source);
  run('go', ['mod', 'download']);
  run('go', ['mod', 'verify']);
  const linked = exec('go', ['list', '-mod=mod', '-deps', '-f', '{{with .Module}}{{.Path}}{{end}}', './cmd/evmd'],
    { cwd, env, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
  fs.writeFileSync(path.join(build, 'linked-modules.json'),
    JSON.stringify([...new Set(linked.split(/\r?\n/).filter(Boolean))].sort(), null, 2) + '\n');
  const modules = exec('go', ['list', '-mod=mod', '-m', '-json', 'all'], { cwd, env, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
  fs.writeFileSync(path.join(build, 'dependencies.jsonstream'), modules);
  require('./dependency-notices').collect(build);
  fs.writeFileSync(path.join(build, 'prepared.json'), JSON.stringify({
    upstreamArchiveSha256: pin.archiveSha256, protocolSourceSha256: sourceHash(),
  }, null, 2) + '\n');
}
function prepared() {
  const receipt = JSON.parse(fs.readFileSync(path.join(build, 'prepared.json'), 'utf8'));
  if (receipt.protocolSourceSha256 !== sourceHash() || receipt.upstreamArchiveSha256 !== pin.archiveSha256) throw new Error('Sources changed; run prepare again');
}
async function main() {
  const action = process.argv[2];
  if (action === 'prepare') return prepare();
  prepared();
  if (action === 'test') {
    run('go', ['test', '-mod=readonly', '-p', '2', './goal',
      'github.com/ethereum/go-ethereum/crypto', 'github.com/cosmos/evm/crypto/ethsecp256k1']);
    return;
  }
  if (action === 'source-archive') {
    const output = path.join(root, 'dist');
    fs.mkdirSync(output, { recursive: true });
    const archive = path.join(output, 'goal-chain-complete-source-preview.tar.gz');
    exec('tar', ['--exclude=cosmos-evm/protoc-gen-*', '--exclude=cosmos-evm/evmd/data',
      '-czf', archive, '-C', build, 'cosmos-evm', 'dependencies.jsonstream', 'linked-modules.json', 'dependency-licenses', 'prepared.json']);
    fs.writeFileSync(`${archive}.sha256`, `${sha(archive)}  ${path.basename(archive)}\n`);
    console.log(archive);
    return;
  }
  if (!['linux', 'windows'].includes(action)) throw new Error('Usage: node scripts/build.js prepare|test|linux|windows|source-archive');
  const windows = action === 'windows';
  const out = path.join(build, windows ? 'goalchaind.exe' : 'goalchaind');
  run('go', ['build', '-mod=readonly', '-p', '2', '-trimpath', '-ldflags=-s -w', '-o', out, './cmd/evmd'],
    { env: { ...env, GOOS: windows ? 'windows' : 'linux', GOARCH: 'amd64' } });
  if (!windows) {
    const description = exec('file', [out], { encoding: 'utf8' });
    if (!/statically linked/.test(description) || !/x86-64/.test(description)) throw new Error('Not a portable Linux amd64 executable');
  } else {
    const bytes = fs.readFileSync(out);
    const offset = bytes.length >= 128 ? bytes.readUInt32LE(0x3c) : 0;
    if (bytes.toString('ascii', 0, 2) !== 'MZ' || offset < 64 || offset + 94 > bytes.length
        || bytes.readUInt32LE(offset) !== 0x00004550 || bytes.readUInt16LE(offset + 4) !== 0x8664
        || bytes.readUInt16LE(offset + 24) !== 0x20b || bytes.readUInt16LE(offset + 92) !== 3) {
      throw new Error('Not a Windows amd64 console executable');
    }
  }
  fs.writeFileSync(`${out}.json`, JSON.stringify({
    upstream: pin, protocolSourceSha256: sourceHash(), binarySha256: sha(out),
    toolchain: exec('go', ['version'], { encoding: 'utf8' }).trim(),
    platform: windows ? 'windows-amd64' : 'linux-amd64',
    windowsRuntimeVerified: false, stable: false,
  }, null, 2) + '\n');
  console.log(`Built ${out}; this is not automatic mainnet release approval.`);
}
if (require.main === module) main().catch(error => { console.error(error.message); process.exitCode = 1; });
