package goal

import (
 "strings"
 "testing"
 "time"
 "cosmossdk.io/math"
)

func TestGenesisStartsCooldownAndRejectsWrongFourPercent(t *testing.T) {
 k,ready,bank,msg,_:=setup(t)
 g:=k.Export(ready)
 if g.Minting==nil {t.Fatal("missing exported authorized clock")}
 start:=g.Minting.LastMintTimeNs
 for _,now:=range []int64{start,start+MintCooldownNanoseconds-1,start-1} {
  if _,err:=k.Mint(ready.WithBlockTime(time.Unix(0,now)),msg);err==nil {
   t.Fatal("minted before first full 30-day interval")
  }
 }
 if bank.minted!=0 {t.Fatal("rejection changed bank")}
 if _,err:=k.Mint(ready,msg);err!=nil {t.Fatal(err)}
 if exported:=k.Export(ready);exported.Minting.LastMintTimeNs!=ready.BlockTime().UnixNano(){
  t.Fatal("successful issuance did not start cooldown")
 }
 g.Minting=nil;g.Issued="400500000000000000000000"
 if err:=g.Validate();err==nil{t.Fatal("old bootstrap accepted as new genesis")}
}

func TestPartialMintDoesNotAllowTopUpOrAccumulateRights(t *testing.T) {
 k,ctx,bank,msg,_:=setup(t)
 // Waiting three periods does not triple the one-percent ceiling.
 ctx=ctx.WithBlockTime(ctx.BlockTime().Add(time.Duration(2*MintCooldownNanoseconds)))
 budgets,_:=k.budgets(ctx)
 limit:=budgets.maximumMint()
 msg.Amount=limit.AddRaw(1).String()
 if _,err:=k.Mint(ctx,msg);err==nil{t.Fatal("unused periods accumulated rights")}
 msg.Amount="100"
 if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
 msg.Amount="1"
 for _,delta:=range []int64{0,1,MintCooldownNanoseconds-1}{
  if _,err:=k.Mint(ctx.WithBlockTime(ctx.BlockTime().Add(time.Duration(delta))),msg);err==nil{
   t.Fatal("partial issuance allowed a top-up or second message in same block")
  }
 }
 if bank.minted!=1{t.Fatal("failed top-up changed bank")}
 later:=ctx.WithBlockTime(ctx.BlockTime().Add(time.Duration(MintCooldownNanoseconds)))
 if _,err:=k.Mint(later,msg);err!=nil{t.Fatal(err)}
 if bank.minted!=2{t.Fatal("exact 30-day boundary rejected")}
}

func TestMintLimitShrinksAndExportImportDoesNotResetClock(t *testing.T) {
 k,ctx,bank,msg,_:=setup(t)
 budgets,_:=k.budgets(ctx)
 first:=budgets.maximumMint()
 msg.Amount=first.String()
 if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
 g:=k.Export(ctx)
 if err:=k.Init(ctx,g);err!=nil{t.Fatal(err)}
 p,err:=k.Policy(ctx,&QueryPolicyRequest{});if err!=nil{t.Fatal(err)}
 budgets,_=k.budgets(ctx)
 want:=budgets.maximumMint()
 if p.MaximumMintAmount!=want.String()||p.MintBasisPoints!=100||p.MintCooldownSeconds!=2592000||p.MintRightsAccumulate{
  t.Fatal("public schedule is incorrect",p)
 }
 msg.Amount="1"
 if _,err:=k.Mint(ctx,msg);err==nil{t.Fatal("export/import reset cooldown")}
 next:=ctx.WithBlockTime(ctx.BlockTime().Add(time.Duration(MintCooldownNanoseconds)))
 msg.Amount=first.String()
 if _,err:=k.Mint(next,msg);err==nil{t.Fatal("old larger limit remained available")}
 msg.Amount=want.String()
 if _,err:=k.Mint(next,msg);err!=nil{t.Fatal(err)}
 if bank.minted!=2{t.Fatal("unexpected number of successful mints")}
}

func TestAutomaticRewardsDoNotReduceManualLimitOrMoveAuthorizedClock(t *testing.T) {
 k,ctx,_,msg,_:=setup(t)
 before,_:=k.Policy(ctx,&QueryPolicyRequest{})
 r:=DefaultRewardState();r.Enabled=true;r.LastTimeNs=ctx.BlockTime().UnixNano()-int64(time.Second)
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 if err:=k.emitRewards(ctx.WithBlockHeight(2));err!=nil{t.Fatal(err)}
 after,_:=k.Policy(ctx,&QueryPolicyRequest{})
 if after.LastMintTimeNs!=before.LastMintTimeNs||after.NextMintTimeNs!=before.NextMintTimeNs{
  t.Fatal("automatic rewards reset authorized cooldown")
 }
 if before.MaximumMintAmount!=after.MaximumMintAmount||before.ManualRemaining!=after.ManualRemaining{
  t.Fatal("automatic issuance consumed manual capacity")
 }
 oldStaking,_:=integer(before.StakingRemaining);newStaking,_:=integer(after.StakingRemaining)
 if !newStaking.LT(oldStaking){t.Fatal("automatic issuance did not consume staking budget")}
 msg.Amount=before.MaximumMintAmount
 if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
}

func TestZeroInvalidAndFailedMintDoNotConsumeRights(t *testing.T) {
 k,ctx,_,msg,_:=setup(t)
 before:=k.Export(ctx)
 for _,amount:=range []string{"0","-1","01",MaximumIssuance}{
  msg.Amount=amount
  if _,err:=k.Mint(ctx,msg);err==nil{t.Fatal("invalid amount accepted")}
 }
 after:=k.Export(ctx)
 if before.Minting.LastMintTimeNs!=after.Minting.LastMintTimeNs||before.Issued!=after.Issued{
  t.Fatal("failed operation consumed authorization")
 }
 // At the base-unit tail, floor(remaining/100) may be zero; do not
 // manufacture a minimum-one-unit exception to the one-percent rule.
 if !mintLimit(math.NewInt(99)).IsZero(){t.Fatal("invalid tail rounding")}
 err:=validateScheduledMint(math.NewInt(99),math.OneInt(),*after.Minting,ctx.BlockTime().UnixNano())
 if err==nil||!strings.Contains(err.Error(),"1 percent"){t.Fatal("tail exceeded one percent")}
}
