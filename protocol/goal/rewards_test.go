package goal

import (
 "testing"
 "time"
 "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestRewardArithmeticPauseClockAndRounding(t *testing.T){
 cap,_:=integer(StakingBudget)
 r:=DefaultRewardState();r.Enabled=true;r.LastTimeNs=int64(time.Second)
 amount,next,err:=computeStakeReward(cap,cap,r,2*int64(time.Second))
 if err!=nil{t.Fatal(err)}
 want:=cap.MulRaw(int64(DefaultAnnualRewardRatePpm)).Quo(rewardDenominator().QuoRaw(int64(time.Second)))
 if !amount.Equal(want)||!amount.IsPositive(){t.Fatal("unexpected starting emission")}
 long,_,err:=computeStakeReward(cap,cap,r,int64(30*365*24*time.Hour))
 ten,_,_:=computeStakeReward(cap,cap,r,11*int64(time.Second))
 if err!=nil||!long.Equal(ten){t.Fatal("outage generated catch-up issuance")}
 equal,_,_:=computeStakeReward(cap,cap,next,next.LastTimeNs)
 backwards,unchanged,_:=computeStakeReward(cap,cap,next,next.LastTimeNs-1)
 if !equal.IsZero()||!backwards.IsZero()||unchanged.LastTimeNs!=next.LastTimeNs{t.Fatal("invalid clock issued rewards")}
 next.Enabled=false
 paused,_,_:=computeStakeReward(cap,cap,next,next.LastTimeNs+int64(time.Second))
 if !paused.IsZero(){t.Fatal("pause issued rewards")}
 r.LastTimeNs=int64(time.Second);r.Remainder="0"
 // One base unit of capacity eventually pays exactly one unit, never two.
 r.AnnualRatePpm=MaxAnnualRewardRatePpm
 r.Remainder=rewardDenominator().SubRaw(1).String()
 tiny,tail,err:=computeStakeReward(math.OneInt(),cap,r,2*int64(time.Second))
 if err!=nil||!tiny.Equal(math.OneInt())||tail.Remainder!="0"{t.Fatal("base-unit tail/cap handling failed")}
 zero,_,err:=computeStakeReward(math.ZeroInt(),cap,r,2*int64(time.Second))
 if err!=nil||!zero.IsZero(){t.Fatal("exhausted capacity emitted")}
 invalid:=r;invalid.AnnualRatePpm=MaxAnnualRewardRatePpm+1
 if _,_,err:=computeStakeReward(cap,cap,invalid,2*int64(time.Second));err==nil{t.Fatal("unbounded rate accepted")}
}

func TestRewardsShareCapWithManualMintAndAreNotFeeTaxed(t *testing.T){
 k,ctx,bank,msg,_:=setup(t)
 r:=DefaultRewardState();r.Enabled=true;r.LastTimeNs=int64(time.Second)
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 r.LastTimeNs=ctx.BlockTime().UnixNano()-int64(time.Second)
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 ctx=ctx.WithBlockHeight(2)
 bank.fees=math.NewInt(10000)
 if err:=k.BeginBlock(ctx);err!=nil{t.Fatal(err)}
 state,err:=k.rewards(ctx);if err!=nil{t.Fatal(err)}
 generated,_:=integer(state.Generated)
 if !generated.IsPositive(){t.Fatal("automatic reward missing")}
 if bank.paid.String()!="2000"{t.Fatal("automatic rewards were taxed as fees")}
 if !bank.fees.Equal(generated.AddRaw(8000)){t.Fatal("rewards not sent to SDK distribution collector")}
 g:=k.Export(ctx)
 if g.Collected!="10000"||g.RewardsFunded!="8000"{t.Fatal("emission polluted fee counters")}
 cap,_:=integer(MaximumIssuance)
 budgets,_:=k.budgets(ctx)
 msg.Amount=budgets.maximumMint().String()
 if _,err=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
 // SDK distribution consumes the fee collector at the end of our hook.
 bank.fees=math.ZeroInt()
 if err=k.BeginBlock(ctx.WithBlockTime(ctx.BlockTime().Add(time.Second)));err!=nil{t.Fatal(err)}
 final,_:=k.issued(ctx)
 if !final.LT(cap)||!bank.supply.Equal(final){t.Fatal("shared cap was exceeded")}
 if err=k.Export(ctx).Validate();err!=nil{t.Fatal(err)}
 msg.Amount="1"
 if _,err=k.Mint(ctx,msg);err==nil{t.Fatal("manual mint bypassed cooldown")}
}

func TestAutomaticRewardsRespectLastBaseUnitOfSharedCap(t *testing.T){
 k,ctx,bank,_,_:=setup(t)
 cap,_:=integer(MaximumIssuance)
 issued:=cap.SubRaw(1)
 bank.supply=issued
 if err:=k.store.OpenKVStore(ctx).Set(issuedKey,[]byte(issued.String()));err!=nil{t.Fatal(err)}
 r:=DefaultRewardState();r.Enabled=true
 stakingCap,_:=integer(StakingBudget)
 r.Generated=stakingCap.SubRaw(1).String()
 if err:=k.setBudgets(ctx,BudgetState{TeamIssued:TeamBudget,GameIssued:GameBudget});err!=nil{t.Fatal(err)}
 r.LastTimeNs=ctx.BlockTime().UnixNano()-int64(time.Second)
 r.Remainder=rewardDenominator().SubRaw(1).String()
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 if err:=k.emitRewards(ctx.WithBlockHeight(2));err!=nil{t.Fatal(err)}
 if !bank.supply.Equal(cap){t.Fatal("incorrect cap tail")}
 if err:=k.emitRewards(ctx.WithBlockHeight(3).WithBlockTime(ctx.BlockTime().Add(time.Second)));err!=nil{t.Fatal(err)}
 if !bank.supply.Equal(cap){t.Fatal("reward exceeded cap")}
}

func TestRewardPolicyRequiresDirectThresholdAuthority(t *testing.T){
 k,ctx,_,mint,_:=setup(t)
 msg:=&MsgUpdateRewards{Authority:mint.Authority,Enabled:true,AnnualRatePpm:2500}
 k.decode=func([]byte)(sdk.Tx,error){return directTx{msg},nil}
 if _,err:=k.UpdateRewards(ctx,msg);err!=nil{t.Fatal(err)}
 r,_:=k.rewards(ctx);if !r.Enabled||r.AnnualRatePpm!=2500{t.Fatal(r)}
 k.decode=func([]byte)(sdk.Tx,error){return directTx{},nil}
 if _,err:=k.UpdateRewards(ctx,msg);err==nil{t.Fatal("wrapper authorized reward changes")}
 k.decode=func([]byte)(sdk.Tx,error){return directTx{msg},nil}
 if _,err:=k.UpdateRewards(ctx.WithTxBytes(nil),msg);err==nil{t.Fatal("missing authenticated transaction accepted")}
 msg.Authority=mint.Recipient
 if _,err:=k.UpdateRewards(ctx,msg);err==nil{t.Fatal("ordinary owner changed rewards")}
}

func TestThirtyYearReserveCeilingRetainsCapacity(t *testing.T){
 // Worst-case reserve-limited projection, not a guaranteed payout/APR.
 remaining,_:=integer(StakingBudget)
 cap:=remaining
 for year:=0;year<30;year++{remaining=remaining.Sub(remaining.MulRaw(int64(MaxAnnualRewardRatePpm)).QuoRaw(1000000))}
 if remaining.LT(cap.QuoRaw(5)){t.Fatal("reserve ceiling exhausted long-term capacity")}
}

func TestMonetaryAdmissionRejectsInvalidMessagesBeforeProposal(t *testing.T){
 _,ctx,_,mint,_:=setup(t)
 calls:=0
 next:=func(ctx sdk.Context,_ sdk.Tx,_ bool)(sdk.Context,error){calls++;return ctx,nil}
 handler:=ValidateMonetaryMessages(next)
 invalid:=&MsgUpdateRewards{Authority:mint.Authority,Enabled:true,AnnualRatePpm:1000001}
 if _,err:=handler(ctx,directTx{invalid},false);err==nil||calls!=0{t.Fatal("invalid rate admitted to mempool")}
 mint.Amount="-1"
 if _,err:=handler(ctx,directTx{mint},false);err==nil||calls!=0{t.Fatal("invalid mint admitted to mempool")}
 invalid.AnnualRatePpm=2500
 if _,err:=handler(ctx,directTx{invalid},false);err!=nil||calls!=1{t.Fatal("valid message did not reach upstream ante verification")}
}
