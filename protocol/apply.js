'use strict';

// Small auditable application integration; never edits the upstream module cache.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const { execFileSync } = require('node:child_process');
const directory = path.join(__dirname, 'goal');
function sourceHash() {
  const hash = crypto.createHash('sha256');
  for (const file of [__filename, ...fs.readdirSync(directory).sort().map(name => path.join(directory, name))]) {
    hash.update(path.basename(file)); hash.update(fs.readFileSync(file));
  }
  return hash.digest('hex');
}
function replace(file, expression, replacement) {
  const original = fs.readFileSync(file, 'utf8');
  const matches = original.match(new RegExp(expression.source, expression.flags.replace('g', '') + 'g'));
  if (!matches || matches.length !== 1) throw new Error(`Pinned upstream integration point changed: ${path.basename(file)} / ${expression.source}`);
  fs.writeFileSync(file, original.replace(expression, replacement));
}
function apply(source) {
  const cwd = path.join(source, 'evmd');
  const destination = path.join(cwd, 'goal');
  fs.cpSync(directory, destination, { recursive: true });
  const protoRoot = path.join(source, 'goal-proto');
  const protoFile = path.join(protoRoot, 'goal/issuance/v1/issuance.proto');
  fs.mkdirSync(path.dirname(protoFile), { recursive: true });
  fs.copyFileSync(path.join(directory, 'issuance.proto'), protoFile);
  const app = path.join(cwd, 'app.go');
  replace(app, /import \(/, 'import (\n goal "github.com/cosmos/evm/evmd/goal"');
  replace(app, /(BankKeeper\s+bankkeeper.Keeper)/, '$1\n GoalKeeper *goal.Keeper');
  replace(app, /(authtypes.StoreKey, banktypes.StoreKey, stakingtypes.StoreKey,)/, '$1 goal.ModuleName,');
  replace(app, /(app.BankKeeper = app.BankKeeper.WithObjStoreKey\(oKeys\[banktypes.ObjectStoreKey\]\))/,
    '$1\n app.GoalKeeper = goal.NewKeeper(runtime.NewKVStoreService(keys[goal.ModuleName]), app.BankKeeper, app.AccountKeeper, txDecoder)\n app.BankKeeper = app.BankKeeper.WithMintCoinsRestriction(goal.RejectOtherNativeMint)');
  replace(app, /(app.MintKeeper = mintkeeper.NewKeeper\([\s\S]*?authtypes.FeeCollectorName,\s*authAddr,)/,
    '$1\n mintkeeper.WithMintFn(goal.DisableAutomaticIssuance),');
  replace(app, /(app\.StakingKeeper = stakingkeeper\.NewKeeper\([\s\S]*?\n\s*\))/,
    '$1\n app.GoalKeeper.WithStakingKeeper(app.StakingKeeper)');
  // Narrow fee-policy authority only. Never set the SDK's global consensus
  // authority, which would grant unrelated module administration as well.
  const feeKeeper = path.join(source, 'x/feemarket/keeper/keeper.go');
  replace(feeKeeper, /authority sdk\.AccAddress\n\}/,
    'authority sdk.AccAddress\n paramUpdateGuard func(sdk.Context, *types.MsgUpdateParams) error\n}');
  fs.appendFileSync(feeKeeper, `
// WithParamUpdateGuard installs the application's narrow fee-policy authority.
func (k Keeper) WithParamUpdateGuard(guard func(sdk.Context, *types.MsgUpdateParams) error) Keeper {
 if guard == nil { panic("nil fee policy guard") }
 k.paramUpdateGuard = guard
 return k
}
`);
  const feeMessages = path.join(source, 'x/feemarket/keeper/msg_server.go');
  replace(feeMessages, /if err := sdk\.ValidateAuthority\(ctx, k\.authority\.String\(\), req\.Authority\); err != nil \{\s*return nil, err\s*\}/,
    `if k.paramUpdateGuard != nil {
 if err := k.paramUpdateGuard(ctx, req); err != nil { return nil, err }
 } else if err := sdk.ValidateAuthority(ctx, k.authority.String(), req.Authority); err != nil {
 return nil, err
 }`);
  replace(app, /(app\.FeeMarketKeeper = feemarketkeeper\.NewKeeper\([\s\S]*?keys\[feemarkettypes\.StoreKey\],\s*\))/,
    '$1.WithParamUpdateGuard(app.GoalKeeper.ValidateFeeUpdate)');
  replace(app, /(app.ModuleManager = module.NewManager\()/, '$1\n goal.NewAppModule(app.GoalKeeper),');
  replace(app, /app\.SetAnteHandler\(evmante\.NewAnteHandler\(options\)\)/,
    'app.SetAnteHandler(goal.ValidateMonetaryMessages(evmante.NewAnteHandler(options)))');
  replace(app, /(SetOrderBeginBlockers\([\s\S]*?)(distrtypes.ModuleName)/, '$1goal.ModuleName, $2');
  replace(app, /(genesisModuleOrder := \[\]string\{[\s\S]*?)(\n[ \t]*\})/, '$1\n goal.ModuleName,$2');
  const permissions = path.join(cwd, 'config/permissions.go');
  replace(permissions, /(var maccPerms = map\[string\]\[\]string\{)/, '$1\n "goal_issuance": {authtypes.Minter},');
  const root = path.join(cwd, 'cmd/evmd/cmd/root.go');
  replace(root, /import \(/, 'import (\n goal "github.com/cosmos/evm/evmd/goal"');
  replace(root, /(func queryCommand\(\) \*cobra.Command \{[\s\S]*?cmd.AddCommand\()/, '$1\n goal.QueryCommand(),');
  replace(root, /(func txCommand\(\) \*cobra.Command \{[\s\S]*?cmd.AddCommand\()/, '$1\n goal.TxCommand(),');

  // Upstream calls cgo-only secp256k1 functions directly in this one file.
  // Use the already-imported public geth crypto API instead: its cgo version
  // delegates to the same functions and its nocgo version supports static builds.
  // No signature scheme, hashing, validation rules or custom crypto is added.
  const signatureFile = path.join(source, 'ante/cosmos/eip712.go');
  replace(signatureFile, /"github.com\/ethereum\/go-ethereum\/crypto\/secp256k1"\n/, '');
  replace(signatureFile, /secp256k1\.RecoverPubkey\(/, 'ethcrypto.Ecrecover(');
  replace(signatureFile, /secp256k1\.VerifySignature\(/, 'ethcrypto.VerifySignature(');
  const signatureTest = path.join(source, 'crypto/ethsecp256k1/ethsecp256k1_test.go');
  replace(signatureTest, /"github.com\/ethereum\/go-ethereum\/crypto\/secp256k1"\n/, '');
  replace(signatureTest, /secp256k1\.Sign\(sigHash\.Bytes\(\), privKey\.Bytes\(\)\)/,
    'crypto.Sign(sigHash.Bytes(), key)');

  const env = { ...process.env, GOMAXPROCS: '2' };
  // A fresh build host has no pre-populated module cache. Fetch the exact
  // protobuf include modules before invoking protoc; tool builds alone do not
  // necessarily download the SDK's proto files.
  execFileSync('go', ['mod', 'download',
    'github.com/cosmos/cosmos-sdk@v0.54.3',
    'github.com/cosmos/cosmos-proto@v1.0.0-beta.5',
    'github.com/gogo/googleapis@v1.4.1',
  ], { cwd, env, stdio: 'inherit' });
  const cache = execFileSync('go', ['env', 'GOMODCACHE'], { cwd, encoding: 'utf8' }).trim();
  const tool = name => path.join(source, name);
  for (const [name, pkg] of [
    ['protoc-gen-gocosmos', 'github.com/cosmos/gogoproto/protoc-gen-gocosmos'],
    ['protoc-gen-grpc-gateway', 'github.com/grpc-ecosystem/grpc-gateway/protoc-gen-grpc-gateway'],
  ]) execFileSync('go', ['build', '-mod=mod', '-p', '2', '-o', tool(name), pkg], { cwd, env, stdio: 'inherit' });
  const includes = [
    protoRoot,
    path.join(cache, 'github.com/cosmos/cosmos-sdk@v0.54.3/proto'),
    path.join(cache, 'github.com/cosmos/cosmos-proto@v1.0.0-beta.5/proto'),
    path.join(cache, 'github.com/cosmos/gogoproto@v1.7.2'),
    path.join(cache, 'github.com/gogo/googleapis@v1.4.1'),
  ].filter(file => fs.existsSync(file));
  const mappings = 'Mgoogle/api/annotations.proto=google.golang.org/genproto/googleapis/api/annotations,Mgoogle/api/http.proto=google.golang.org/genproto/googleapis/api/annotations';
  execFileSync('protoc', [
    ...includes.flatMap(file => ['-I', file]),
    `--plugin=protoc-gen-gocosmos=${tool('protoc-gen-gocosmos')}`,
    `--plugin=protoc-gen-grpc-gateway=${tool('protoc-gen-grpc-gateway')}`,
    `--gocosmos_out=plugins=grpc,paths=source_relative,${mappings}:${destination}`,
    `--grpc-gateway_out=paths=source_relative,${mappings}:${destination}`,
    protoFile,
  ], { cwd, env, stdio: 'inherit' });
  const generated = path.join(destination, 'goal/issuance/v1');
  for (const file of fs.readdirSync(generated)) {
    fs.renameSync(path.join(generated, file), path.join(destination, file));
  }
  fs.rmSync(path.join(destination, 'goal'), { recursive: true });
  const goRoot = execFileSync('go', ['env', 'GOROOT'], { cwd, encoding: 'utf8' }).trim();
  execFileSync(path.join(goRoot, 'bin/gofmt'), ['-w', destination, app, permissions, root, signatureFile, signatureTest, feeKeeper, feeMessages], { cwd, stdio: 'inherit' });
  return sourceHash();
}
module.exports = { apply, sourceHash };
