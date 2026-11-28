package goal

import (
 "testing"
 "time"
 "cosmossdk.io/math"
)

func TestBudgetsGenesisAndRemainingManualAllocation(t *testing.T) {
 k,ctx,_,msg,_:=setup(t)
 p,err:=k.Policy(ctx,&QueryPolicyRequest{});if err!=nil{t.Fatal(err)}
 if p.TeamBudget!=TeamBudget||p.GameMiningBudget!=GameBudget||p.StakingBudget!=StakingBudget||
 p.TeamIssued!=InitialTeamIssued||p.GameMiningIssued!=InitialGameIssued||
 p.StakingRemaining!=StakingBudget||p.MaximumMintAmount!="135000000000000000000000000"{
  t.Fatal("incorrect initial category policy",p)
 }
 if p.ManualAllocationModel!=ManualAllocationModel||p.ManualTeamBasisPoints!=2400||p.ManualGameMiningBasisPoints!=7600{
  t.Fatal("incorrect remaining-budget allocation metadata")
 }
 // At genesis, 24% of the remaining manual budget belongs to the team.
 msg.Amount="100"
 if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
 b,err:=k.budgets(ctx);if err!=nil{t.Fatal(err)}
 team,_:=integer(InitialTeamIssued);game,_:=integer(InitialGameIssued)
 if b.TeamIssued!=team.AddRaw(24).String()||b.GameIssued!=game.AddRaw(76).String(){
  t.Fatal("manual production did not allocate proportionally")
 }
 exported:=k.Export(ctx)
 if err:=exported.Validate();err!=nil{t.Fatal(err)}
 exported.Budgets=nil
 if err:=exported.Validate();err==nil{t.Fatal("export dropped category accounting")}
}

func TestGenesisRejectsUnbalancedOrBorrowedCategoryBudgets(t *testing.T) {
 k,ctx,_,_,_:=setup(t)
 for _,b:=range []BudgetState{
  {TeamIssued:"180000000000000000000000000",GameIssued:InitialGameIssued},
  {TeamIssued:TeamBudget,GameIssued:InitialGameIssued},
  {TeamIssued:"0",GameIssued:InitialSupply},
  {TeamIssued:InitialTeamIssued,GameIssued:InitialGameIssued+"0"},
 } {
  g:=k.Export(ctx);g.Budgets=&b
  if err:=g.Validate();err==nil{t.Fatal("invalid categories accepted")}
 }
 // The superseded 720M genesis must not silently become a current network.
 old:=k.Export(ctx);old.Minting=nil
 old.Issued="720000000000000000000000000"
 old.Budgets=&BudgetState{TeamIssued:"180000000000000000000000000",GameIssued:InitialGameIssued}
 if err:=old.Validate();err==nil{t.Fatal("superseded 720M genesis accepted")}
 g:=k.Export(ctx);g.Minting=nil
 g.Rewards.Generated="1"
 if err:=g.Validate();err==nil{t.Fatal("fresh genesis pre-produced staking rewards")}
}

func TestCategoryCapsAndIntegerDustCannotBorrowFromStaking(t *testing.T) {
 teamCap,_:=integer(TeamBudget);gameCap,_:=integer(GameBudget)
 for _,left:=range []int64{0,1,2,3,4,99,100,1000} {
  b:=BudgetState{TeamIssued:teamCap.SubRaw(left).String(),GameIssued:gameCap.SubRaw(left).String()}
  max:=b.maximumMint()
  if max.IsPositive(){if _,err:=b.add(max);err!=nil{t.Fatal(err)}}
  if max.GT(mintLimit(b.manualRemaining())){t.Fatal("limit exceeds manual percent")}
 }
 b:=BudgetState{TeamIssued:TeamBudget,GameIssued:gameCap.SubRaw(1000).String()}
 if b.maximumMint().String()!="10"{t.Fatal("remaining game budget is stranded")}
 next,err:=b.add(b.maximumMint());if err!=nil{t.Fatal(err)}
 if next.TeamIssued!=TeamBudget||next.GameIssued!=gameCap.SubRaw(990).String(){t.Fatal("exhausted team was charged")}
 b=BudgetState{TeamIssued:teamCap.SubRaw(1000).String(),GameIssued:GameBudget}
 if b.maximumMint().String()!="10"{t.Fatal("remaining team budget is stranded")}
 next,err=b.add(b.maximumMint());if err!=nil{t.Fatal(err)}
 if next.GameIssued!=GameBudget||next.TeamIssued!=teamCap.SubRaw(990).String(){t.Fatal("exhausted games were charged")}
}

func TestLongManualSequenceLeavesOnlyPercentRoundingDust(t *testing.T) {
 b:=initialBudgets()
 teamCap,_:=integer(TeamBudget);gameCap,_:=integer(GameBudget)
 for i:=0;i<10000;i++ {
  amount:=b.maximumMint()
  if amount.IsZero(){break}
  before:=b.manualRemaining()
  next,err:=b.add(amount);if err!=nil{t.Fatal(err)}
  if !next.manualRemaining().Equal(before.Sub(amount)){t.Fatal("category accounting lost units")}
  if err:=next.Validate();err!=nil{t.Fatal(err)}
  b=next
 }
 if b.manualRemaining().GTE(math.NewInt(100)){t.Fatal("material manual reserve stranded",b)}
 team,_:=integer(b.TeamIssued);game,_:=integer(b.GameIssued)
 if team.GT(teamCap)||game.GT(gameCap){t.Fatal("lifetime category overflow")}
 // The same splitter remains safe for a complete budget amount, including
 // one exhausted category. The public mint path still enforces the 1% limit.
 next,err:=b.add(b.manualRemaining());if err!=nil{t.Fatal(err)}
 if next.TeamIssued!=TeamBudget||next.GameIssued!=GameBudget{t.Fatal("final category dust stranded")}
 for _,bad:=range []math.Int{math.NewInt(-1),math.Int{}} {
  if _,err:=b.add(bad);err==nil{t.Fatal("invalid amount accepted")}
 }
}

func TestManualMintDoesNotChangeAutomaticEmission(t *testing.T) {
 k,ctx,_,msg,_:=setup(t)
 r:=DefaultRewardState();r.Enabled=true;r.LastTimeNs=ctx.BlockTime().UnixNano()-int64(time.Second)
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 cap,_:=integer(StakingBudget)
 bonded,err:=k.bondedTokens(ctx);if err!=nil{t.Fatal(err)}
 want,_,err:=computeStakeReward(cap,bonded,r,ctx.BlockTime().UnixNano());if err!=nil{t.Fatal(err)}
 p,_:=k.Policy(ctx,&QueryPolicyRequest{})
 msg.Amount=p.MaximumMintAmount
 if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
 if err:=k.emitRewards(ctx.WithBlockHeight(2));err!=nil{t.Fatal(err)}
 after,_:=k.rewards(ctx)
 if after.Generated!=want.String(){t.Fatal("manual mint changed staking emission basis")}
}

func TestStakingBudgetExhaustionDoesNotDisableManualProduction(t *testing.T) {
 k,ctx,bank,msg,_:=setup(t)
 r:=DefaultRewardState();r.Enabled=true;r.Generated=StakingBudget
 r.LastTimeNs=ctx.BlockTime().UnixNano()-int64(time.Second)
 if err:=k.setRewards(ctx,r);err!=nil{t.Fatal(err)}
 initial,_:=integer(InitialSupply);staking,_:=integer(StakingBudget)
 issued:=initial.Add(staking)
 if err:=k.store.OpenKVStore(ctx).Set(issuedKey,[]byte(issued.String()));err!=nil{t.Fatal(err)}
 bank.supply=issued
 if err:=k.emitRewards(ctx.WithBlockHeight(2));err!=nil{t.Fatal(err)}
 if !bank.supply.Equal(issued){t.Fatal("staking exceeded its allocation")}
 msg.Amount="4"
 if _,err:=k.Mint(ctx,msg);err!=nil{t.Fatal(err)}
 if err:=k.Export(ctx).Validate();err!=nil{t.Fatal(err)}
}
