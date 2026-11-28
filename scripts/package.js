'use strict';
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const { execFileSync: exec } = require('node:child_process');
const root = path.resolve(__dirname, '..');
const digest = file => crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
const platform = process.argv[2];
if (!['linux', 'windows'].includes(platform)) throw new Error('Specify linux or windows');
exec(process.execPath, [path.join(__dirname, 'check-source.js')], { stdio: 'inherit' });
const windows = platform === 'windows';
const binary = path.join(root, 'build', windows ? 'goalchaind.exe' : 'goalchaind');
const provenance = JSON.parse(fs.readFileSync(`${binary}.json`));
if (provenance.binarySha256 !== digest(binary)
    || provenance.protocolSourceSha256 !== require('../protocol/apply').sourceHash()) throw new Error('Binary/source provenance mismatch');
const network = require('../network/mainnet.json');
const genesisFile = path.join(root, 'network/genesis.json');
const genesis = JSON.parse(fs.readFileSync(genesisFile));
if (digest(genesisFile) !== network.genesisSha256
    || typeof network.treasurySdkAddress !== 'string'
    || network.treasurySdkAddress !== genesis.app_state.goal_issuance.treasury) {
  throw new Error('Release treasury must match the reviewed public genesis commitment');
}
const output = path.join(root, 'dist');
fs.mkdirSync(output, { recursive: true });
const staging = fs.mkdtempSync(path.join(output, 'package-'));
const name = windows ? 'goal-operator' : 'goal-node';
const target = path.join(staging, name);
fs.mkdirSync(target);
try {
  const files = windows ? {
    'goalchaind.exe': binary, 'OPEN-OPERATOR.cmd': path.join(root, 'operator/OPEN-OPERATOR.cmd'),
    'README.md': path.join(root, 'docs/wallet.md'),
  } : {
    goalchaind: binary, 'node.py': path.join(root, 'node/node.py'),
    'install.sh': path.join(root, 'node/install.sh'), 'goal-node.service': path.join(root, 'node/goal-node.service'),
    'README.md': path.join(root, 'node/README.md'),
  };
  for (const [name, source] of Object.entries(files)) fs.copyFileSync(source, path.join(target, name));
  if (windows) {
    const file = path.join(target, 'README.md');
    fs.writeFileSync(file, fs.readFileSync(file, 'utf8').replaceAll('](build.md)', '](docs/build.md)'));
  }
  fs.cpSync(path.join(root, 'docs'), path.join(target, 'docs'), { recursive: true });
  if (!windows) fs.chmodSync(path.join(target, 'goalchaind'), 0o755);
  fs.cpSync(path.join(root, 'licenses'), path.join(target, 'licenses'), { recursive: true });
  fs.copyFileSync(path.join(root, 'LICENSE'), path.join(target, 'LICENSE'));
  fs.copyFileSync(path.join(root, 'THIRD_PARTY_NOTICES.md'), path.join(target, 'THIRD_PARTY_NOTICES.md'));
  fs.copyFileSync(path.join(root, 'build/dependencies.jsonstream'), path.join(target, 'dependencies.jsonstream'));
  fs.copyFileSync(path.join(root, 'build/linked-modules.json'), path.join(target, 'linked-modules.json'));
  fs.cpSync(path.join(root, 'build/dependency-licenses'), path.join(target, 'dependency-licenses'), { recursive: true });
  fs.writeFileSync(path.join(target, 'release.json'), JSON.stringify({
    schemaVersion: 1, platform: `${platform}-amd64`, stage: 'source-build-preview',
    productionReady: false, provenance, treasurySdkAddress: network.treasurySdkAddress,
    files: Object.fromEntries(Object.keys(files).map(name => [name, digest(path.join(target, name))])),
  }, null, 2) + '\n');
  const archive = path.join(output, `${name}-${platform}-amd64-${provenance.binarySha256.slice(0, 12)}.${windows ? 'zip' : 'tar.gz'}`);
  if (windows) exec('zip', ['-qr', archive, name], { cwd: staging });
  else exec('tar', ['-czf', archive, '-C', staging, name]);
  fs.writeFileSync(`${archive}.sha256`, `${digest(archive)}  ${path.basename(archive)}\n`);
  console.log(archive);
} finally { fs.rmSync(staging, { recursive: true, force: true }); }
