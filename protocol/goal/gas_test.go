package goal

import (
	"errors"
	"testing"

	"cosmossdk.io/math"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

func gasParams() feemarkettypes.Params {
	p := feemarkettypes.DefaultParams()
	p.NoBaseFee = false
	p.EnableHeight = 0
	p.ElasticityMultiplier = 2
	p.BaseFeeChangeDenominator = 8
	p.BaseFee = math.LegacyMustNewDecFromStr("1000000000")
	p.MinGasPrice = math.LegacyMustNewDecFromStr("1000000000")
	p.MinGasMultiplier = math.LegacyMustNewDecFromStr("0.5")
	return p
}

func TestGasParamsRejectUnsafeAndAmbiguousPolicies(t *testing.T) {
	if err := ValidateGasParams(gasParams()); err != nil { t.Fatal(err) }
	cases := []struct{
		name string
		change func(*feemarkettypes.Params)
	}{
		{"disable base fee", func(p *feemarkettypes.Params){p.NoBaseFee=true}},
		{"delay activation", func(p *feemarkettypes.Params){p.EnableHeight=100}},
		{"zero floor", func(p *feemarkettypes.Params){p.MinGasPrice=math.LegacyZeroDec()}},
		{"fractional base unit", func(p *feemarkettypes.Params){p.MinGasPrice=math.LegacyMustNewDecFromStr("0.5")}},
		{"nil decimal", func(p *feemarkettypes.Params){p.BaseFee=math.LegacyDec{}}},
		{"negative fee", func(p *feemarkettypes.Params){p.BaseFee=math.LegacyMustNewDecFromStr("-1")}},
		{"excessive configured price", func(p *feemarkettypes.Params){p.BaseFee=math.LegacyMustNewDecFromStr("1000000000001")}},
		{"fast change", func(p *feemarkettypes.Params){p.BaseFeeChangeDenominator=1}},
		{"zero change denominator", func(p *feemarkettypes.Params){p.BaseFeeChangeDenominator=0}},
		{"wrong target", func(p *feemarkettypes.Params){p.ElasticityMultiplier=1}},
		{"unsafe gas accounting", func(p *feemarkettypes.Params){p.MinGasMultiplier=math.LegacyMustNewDecFromStr("0.1")}},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){p:=gasParams();tc.change(&p);if ValidateGasParams(p)==nil{t.Fatal("unsafe policy accepted")}}) }
}

func TestFeePolicyRequiresSameThresholdAndExactDirectMessage(t *testing.T) {
	k,ctx,bank,mint,accounts:=setup(t)
	msg:=&feemarkettypes.MsgUpdateParams{Authority:mint.Authority,Params:gasParams()}
	k.decode=func([]byte)(sdk.Tx,error){return directTx{msg},nil}
	if err:=k.ValidateFeeUpdate(ctx,msg);err!=nil{t.Fatal(err)}
	if bank.minted!=0{t.Fatal("fee update minted coins")}
	if err:=k.ValidateFeeUpdate(ctx,nil);err==nil{t.Fatal("nil request accepted")}
	if err:=k.ValidateFeeUpdate(ctx.WithTxBytes(nil),msg);err==nil{t.Fatal("unauthenticated execution accepted")}
	changed:=*msg
	changed.Params=gasParams()
	changed.Params.MinGasPrice=math.LegacyMustNewDecFromStr("2000000000")
	if err:=k.ValidateFeeUpdate(ctx,&changed);err==nil{t.Fatal("payload changed after signing")}
	attacker:=sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address()).String()
	override:=ctx.WithConsensusParams(cmtproto.ConsensusParams{Authority:&cmtproto.AuthorityParams{Authority:attacker}})
	unauthorized:=*msg
	unauthorized.Authority=attacker
	if err:=k.ValidateFeeUpdate(override,&unauthorized);err==nil{t.Fatal("broad authority override bypassed fee multisig")}
	k.decode=func([]byte)(sdk.Tx,error){return directTx{},nil}
	if err:=k.ValidateFeeUpdate(ctx,msg);err==nil{t.Fatal("governance/authz wrapper bypassed direct approval")}
	k.decode=func([]byte)(sdk.Tx,error){return nil,errors.New("bad transaction")}
	if err:=k.ValidateFeeUpdate(ctx,msg);err==nil{t.Fatal("bad tx accepted")}
	k.decode=func([]byte)(sdk.Tx,error){return directTx{msg},nil}
	single:=secp256k1.GenPrivKey().PubKey()
	account:=authtypes.NewBaseAccountWithAddress(sdk.AccAddress(single.Address()))
	if err:=account.SetPubKey(single);err!=nil{t.Fatal(err)}
	accounts.account=account
	if err:=k.ValidateFeeUpdate(ctx,msg);err==nil{t.Fatal("single-key authority accepted")}
}
