package goal

import (
 "context"
 "errors"
 "testing"
 "time"
 "cosmossdk.io/math"
)

func TestStakeTargetAndDecliningReserveCeiling(t *testing.T){
 r:=DefaultRewardState();r.Enabled=true;r.LastTimeNs=int64(time.Second)
 reserve,_:=integer(StakingBudget)
 unit:=math.NewInt(1000000000000000000)
 for _,row:=range []struct{stake,annual int64}{
  {0,0},{400000,40000},{100000000,10000000},
  {400000000,40000000},{1000000000,100000000},
  {2000000000,180000000},
 }{
  bonded:=math.NewInt(row.stake).Mul(unit)
  scale,err:=annualRewardNumerator(reserve,bonded,r);if err!=nil{t.Fatal(err)}
  if !scale.QuoRaw(1000000).Equal(math.NewInt(row.annual).Mul(unit)){t.Fatalf("wrong annual scale for stake %d",row.stake)}
  amount,_,err:=computeStakeReward(reserve,bonded,r,2*int64(time.Second));if err!=nil{t.Fatal(err)}
  if !amount.Equal(scale.MulRaw(int64(time.Second)).Quo(rewardDenominator())){t.Fatal("incorrect block proration")}
 }
 highStake:=math.NewInt(2000000000).Mul(unit)
 lowReserve:=reserve.QuoRaw(10)
 lower,_:=annualRewardNumerator(lowReserve,highStake,r)
 if !lower.QuoRaw(1000000).Equal(math.NewInt(18000000).Mul(unit)){t.Fatal("depleted reserve did not lower ceiling")}
 zero,next,err:=computeStakeReward(reserve,math.ZeroInt(),r,10*int64(time.Second))
 if err!=nil||!zero.IsZero()||next.LastTimeNs!=10*int64(time.Second)||next.Remainder!="0"{t.Fatal("zero stake accrued reward/carry")}
 if _,_,err:=computeStakeReward(reserve,math.NewInt(-1),r,10);err==nil{t.Fatal("negative stake accepted")}
}

func TestBondedSourceFailsClosedAndStakeChangesApplyProspectively(t *testing.T){
 k,ctx,_,_,_:=setup(t)
 if _,err:=k.bondedTokens(ctx);err!=nil{t.Fatal(err)}
 k.staking=nil
 if _,err:=k.bondedTokens(ctx);err==nil{t.Fatal("missing source silently accepted")}
 k.staking=testStaking{bonded:math.ZeroInt(),err:errors.New("staking unavailable")}
 if _,err:=k.bondedTokens(context.Background());err==nil{t.Fatal("staking error swallowed")}
 k.staking=testStaking{bonded:math.NewInt(-1)}
 if _,err:=k.bondedTokens(ctx);err==nil{t.Fatal("negative source accepted")}
 k.staking=testStaking{bonded:math.NewInt(19000000000).MulRaw(1000000000000000000)}
 if _,err:=k.bondedTokens(ctx);err==nil{t.Fatal("stake above supply accepted")}
 k.staking=testStaking{bonded:math.ZeroInt()}
 r:=DefaultRewardState();r.Enabled=true;r.LastTimeNs=ctx.BlockTime().UnixNano()-int64(time.Second)
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 if err:=k.emitRewards(ctx.WithBlockHeight(2));err!=nil{t.Fatal(err)}
 state,_:=k.rewards(ctx)
 if state.Generated!="0"{t.Fatal("zero stake emitted")}
 k.staking=testStaking{bonded:math.NewInt(400000).MulRaw(1000000000000000000)}
 if err:=k.emitRewards(ctx.WithBlockHeight(3).WithBlockTime(ctx.BlockTime().Add(time.Second)));err!=nil{t.Fatal(err)}
 state,_=k.rewards(ctx)
 if state.Generated=="0"{t.Fatal("new bonded stake did not earn rewards")}
 p,err:=k.Policy(ctx,nil);if err!=nil{t.Fatal(err)}
 if p.RewardModel!=RewardModel||p.AnnualRewardAmount!="40000000000000000000000"{t.Fatal("policy does not expose actual annual scale")}
}
