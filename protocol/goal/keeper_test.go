package goal

import (
	"context"
	"testing"
"time"

	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/multisig"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	protov2 "google.golang.org/protobuf/proto"
)
type testBank struct{supply math.Int; minted int; fees math.Int; paid math.Int}
func(b *testBank)GetBalance(context.Context,sdk.AccAddress,string)sdk.Coin{return sdk.NewCoin(Denom,b.fees)}
func(b *testBank)GetSupply(context.Context,string)sdk.Coin{return sdk.NewCoin(Denom,b.supply)}
func(b *testBank)MintCoins(_ context.Context,_ string,coins sdk.Coins)error{
	b.supply=b.supply.Add(coins.AmountOf(Denom));b.minted++;return nil
}
func(b *testBank)SendCoinsFromModuleToModule(_ context.Context, _ string, _ string,coins sdk.Coins)error{
b.fees=b.fees.Add(coins.AmountOf(Denom));return nil
}
func(b *testBank)SendCoinsFromModuleToAccount(_ context.Context,module string,_ sdk.AccAddress,coins sdk.Coins)error{
if module==authtypes.FeeCollectorName{n:=coins.AmountOf(Denom);b.fees=b.fees.Sub(n);b.paid=b.paid.Add(n)};return nil}
func(b *testBank)BlockedAddr(sdk.AccAddress)bool{return false}
type testAccounts struct{account sdk.AccountI}
type testStaking struct{bonded math.Int;err error}
func(s testStaking)TotalValidatorPower(context.Context)(math.Int,error){return s.bonded,s.err}
func(a *testAccounts)GetModuleAddress(name string)sdk.AccAddress{return authtypes.NewModuleAddress(name)}
func(a *testAccounts)GetAccount(context.Context,sdk.AccAddress)sdk.AccountI{return a.account}
type directTx struct{msg sdk.Msg}
func(t directTx)GetMsgs()[]sdk.Msg{if t.msg==nil{return nil};return []sdk.Msg{t.msg}}
func(t directTx)GetMsgsV2()([]protov2.Message,error){return nil,nil}
func setup(t *testing.T)(*Keeper,sdk.Context,*testBank,*MsgMint,*testAccounts){
	t.Helper()
	key:=storetypes.NewKVStoreKey(ModuleName)
ctx:=testutil.DefaultContext(key,storetypes.NewTransientStoreKey("transient")).WithTxBytes([]byte{1}).WithBlockTime(time.Unix(1700000000,0))
	pub:=multisig.NewLegacyAminoPubKey(2,[]cryptotypes.PubKey{
		secp256k1.GenPrivKey().PubKey(),secp256k1.GenPrivKey().PubKey(),secp256k1.GenPrivKey().PubKey(),
	})
	authority:=sdk.AccAddress(pub.Address())
	account:=authtypes.NewBaseAccountWithAddress(authority)
	if err:=account.SetPubKey(pub);err!=nil{t.Fatal(err)}
	accounts:=&testAccounts{account}
	initial,_:=integer(InitialSupply)
bank:=&testBank{supply:initial,fees:math.ZeroInt(),paid:math.ZeroInt()}
	msg:=&MsgMint{Authority:authority.String(),Recipient:sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address()).String(),Amount:"100"}
	k:=NewKeeper(runtime.NewKVStoreService(key),bank,accounts,func([]byte)(sdk.Tx,error){return directTx{msg},nil})
k.WithStakingKeeper(testStaking{bonded:math.NewInt(400000).MulRaw(1000000000000000000)})
if err:=k.Init(ctx,Genesis{Authority:authority.String(),Issued:InitialSupply,Treasury:authority.String(),Collected:"0",TreasuryPaid:"0",RewardsFunded:"0"});err!=nil{t.Fatal(err)}
return k,ctx.WithBlockTime(ctx.BlockTime().Add(time.Duration(MintCooldownNanoseconds))),bank,msg,accounts
}
func TestCumulativeCapAndBurnDoesNotRestoreMintCapacity(t *testing.T){
	k,ctx,bank,msg,_:=setup(t)
cap,_:=integer(MaximumIssuance)
	initial,_:=integer(InitialSupply)
budgets,_:=k.budgets(ctx)
limit:=budgets.maximumMint()
msg.Amount=limit.String()
	if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
if !bank.supply.Equal(initial.Add(limit)){t.Fatal("incorrect native supply")}
	bank.supply=bank.supply.SubRaw(1000) // A later real burn cannot reset issuance.
ctx=ctx.WithBlockTime(ctx.BlockTime().Add(time.Duration(MintCooldownNanoseconds)))
budgets,_=k.budgets(ctx)
msg.Amount=budgets.maximumMint().AddRaw(1).String()
if _,err:=k.Mint(ctx,msg);err==nil{t.Fatal("burn made room for forbidden re-issuance")}
	if bank.minted!=1{t.Fatal("overflow changed bank state")}
	p,err:=k.Policy(ctx,&QueryPolicyRequest{});if err!=nil{t.Fatal(err)}
if p.Issued!=initial.Add(limit).String()||p.Remaining!=cap.Sub(initial.Add(limit)).String()||p.Threshold!=2||p.Signers!=3{t.Fatal(p)}
}
func TestUnauthorizedDelegatedAndInvalidAmountsCannotMint(t *testing.T){
	k,ctx,bank,msg,_:=setup(t)
	for _,amount:=range []string{"0","-1","1.5","+1","01","99999999999999999999999999999999999999999999999999999999999999999999999999999999"}{
		msg.Amount=amount
		if _,err:=k.Mint(ctx,msg);err==nil{t.Fatalf("accepted %s",amount)}
	}
	msg.Amount="1"
	realAuthority:=msg.Authority;msg.Authority=msg.Recipient
	if _,err:=k.Mint(ctx,msg);err==nil{t.Fatal("single unrelated key minted")}
	msg.Authority=realAuthority
	k.decode=func([]byte)(sdk.Tx,error){return directTx{},nil}
	if _,err:=k.Mint(ctx,msg);err==nil{t.Fatal("nested authz/governance execution minted")}
	if bank.minted!=0{t.Fatal("failed validation changed issuance")}
}
func TestGenesisRequiresDistinctThresholdAuthority(t *testing.T){
	k,ctx,_,_,accounts:=setup(t)
	pub:=secp256k1.GenPrivKey().PubKey()
	for _,key:=range []cryptotypes.PubKey{
		pub,
		multisig.NewLegacyAminoPubKey(1,[]cryptotypes.PubKey{pub}),
		multisig.NewLegacyAminoPubKey(2,[]cryptotypes.PubKey{pub,pub}),
	}{
		addr:=sdk.AccAddress(key.Address());account:=authtypes.NewBaseAccountWithAddress(addr)
		if err:=account.SetPubKey(key);err!=nil{t.Fatal(err)}
		accounts.account=account
if err:=k.Init(ctx,Genesis{Authority:addr.String(),Issued:InitialSupply,Treasury:addr.String(),Collected:"0",TreasuryPaid:"0",RewardsFunded:"0"});err==nil{t.Fatal("unsafe authority accepted")}
	}
}
func TestOtherModulesAndAutomaticInflationCannotIssueNativeGCM(t *testing.T){
	if err:=RejectOtherNativeMint(context.Background(),sdk.NewCoins(sdk.NewInt64Coin(Denom,1)));err==nil{t.Fatal("module minted native GCM")}
	if err:=RejectOtherNativeMint(context.Background(),sdk.NewCoins(sdk.NewInt64Coin("other",1)));err!=nil{t.Fatal(err)}
	if err:=DisableAutomaticIssuance(sdk.Context{},nil);err!=nil{t.Fatal(err)}
}
func TestExportPreservesCumulativeIssuance(t *testing.T){
	k,ctx,_,msg,_:=setup(t)
	if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
	exported:=k.Export(ctx)
	initial,_:=integer(InitialSupply)
	if exported.Issued!=initial.AddRaw(100).String(){t.Fatal("export lost historical issuance")}
	if err:=exported.Validate();err!=nil{t.Fatal(err)}
}
func TestFeeSplitConservesSupplyAndExportsCounters(t *testing.T){
k,ctx,bank,_,_:=setup(t)
bank.fees=math.NewInt(10000)
if err:=k.BeginBlock(ctx.WithBlockHeight(1));err!=nil{t.Fatal(err)}
if !bank.paid.IsZero(){t.Fatal("genesis fees split before SDK distribution is active")}
ctx=ctx.WithBlockHeight(2)
before:=bank.supply
for _,value:=range []int64{10000,7,1,0}{
bank.fees=math.NewInt(value)
oldPaid:=bank.paid
if err:=k.BeginBlock(ctx);err!=nil{t.Fatal(err)}
want:=math.NewInt(value).MulRaw(2000).QuoRaw(10000)
if !bank.paid.Sub(oldPaid).Equal(want)||!bank.fees.Equal(math.NewInt(value).Sub(want)){t.Fatal("incorrect fee split/rounding")}
// Simulate distribution consuming its remaining funds before the next block.
bank.fees=math.ZeroInt()
}
g:=k.Export(ctx)
if g.Collected!="10008"||g.TreasuryPaid!="2001"||g.RewardsFunded!="8007"{t.Fatalf("wrong counters: %+v",g)}
if !bank.supply.Equal(before)||bank.minted!=0{t.Fatal("fee routing issued native coins")}
if err:=g.Validate();err!=nil{t.Fatal(err)}
g.RewardsFunded="8008";if err:=g.Validate();err==nil{t.Fatal("unbalanced exported counters accepted")}
}
