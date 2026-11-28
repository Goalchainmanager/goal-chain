package goal

import (
 "context"
 "encoding/json"
 "errors"

 "cosmossdk.io/math"
)

// Immutable lifetime allocations, including genesis and coins later burned.
const TeamBudget = "3600000000000000000000000000"
const GameBudget = "10800000000000000000000000000"
const StakingBudget = "3600000000000000000000000000"
const InitialTeamIssued = "360000000000000000000000000"
const InitialGameIssued = "540000000000000000000000000"
const ManualAllocationModel = "remaining-category-proportional"
var budgetsKey = []byte{9}

type BudgetState struct {
 TeamIssued string `json:"team_issued"`
 GameIssued string `json:"game_issued"`
}

func initialBudgets() BudgetState {
 return BudgetState{TeamIssued:InitialTeamIssued,GameIssued:InitialGameIssued}
}

func (b BudgetState) Validate() error {
 team,err:=integer(b.TeamIssued);if err!=nil{return err}
 game,err:=integer(b.GameIssued);if err!=nil{return err}
 teamCap,_:=integer(TeamBudget);gameCap,_:=integer(GameBudget)
 teamInitial,_:=integer(InitialTeamIssued);gameInitial,_:=integer(InitialGameIssued)
 if team.LT(teamInitial)||team.GT(teamCap)||game.LT(gameInitial)||game.GT(gameCap){
  return errors.New("manual category issuance outside immutable budgets")
 }
 return nil
}

func (b BudgetState) manualRemaining() math.Int {
 team,_:=integer(b.TeamIssued);game,_:=integer(b.GameIssued)
 teamCap,_:=integer(TeamBudget);gameCap,_:=integer(GameBudget)
 return teamCap.Sub(team).Add(gameCap.Sub(game))
}

// Allocate against exact remaining category balances, not rounded percentages.
// Flooring the team share assigns at most one base unit of dust to games.
func (b BudgetState) splitManual(amount math.Int)(math.Int,math.Int) {
 remaining:=b.manualRemaining()
 if remaining.IsZero(){return math.ZeroInt(),math.ZeroInt()}
 issued,_:=integer(b.TeamIssued);cap,_:=integer(TeamBudget)
 team:=amount.Mul(cap.Sub(issued)).Quo(remaining)
 return team,amount.Sub(team)
}

// Display-only basis points; mint arithmetic uses the exact balances above.
func (b BudgetState) allocationBasisPoints()(uint32,uint32) {
 remaining:=b.manualRemaining()
 if remaining.IsZero(){return 0,0}
 issued,_:=integer(b.TeamIssued);cap,_:=integer(TeamBudget)
 team:=uint32(cap.Sub(issued).MulRaw(10000).Quo(remaining).Uint64())
 return team,10000-team
}

func (b BudgetState) add(amount math.Int)(BudgetState,error) {
 if err:=b.Validate();err!=nil{return b,err}
 if amount.IsNil()||amount.IsNegative()||amount.GT(b.manualRemaining()){
  return b,errors.New("manual production outside remaining category budgets")
 }
 team,game:=b.splitManual(amount)
 t,_:=integer(b.TeamIssued);g,_:=integer(b.GameIssued)
 next:=BudgetState{TeamIssued:t.Add(team).String(),GameIssued:g.Add(game).String()}
 return next,next.Validate()
}

func (b BudgetState) maximumMint() math.Int {
 return mintLimit(b.manualRemaining())
}

func(k *Keeper)budgets(ctx context.Context)(BudgetState,error) {
 raw,err:=k.store.OpenKVStore(ctx).Get(budgetsKey);if err!=nil{return BudgetState{},err}
 if len(raw)==0{return BudgetState{},errors.New("issuance budgets are not initialized; explicit genesis required")}
 var b BudgetState
 if err=json.Unmarshal(raw,&b);err!=nil{return b,err}
 return b,b.Validate()
}
func(k *Keeper)setBudgets(ctx context.Context,b BudgetState)error{
 if err:=b.Validate();err!=nil{return err}
 raw,err:=json.Marshal(b);if err!=nil{return err}
 return k.store.OpenKVStore(ctx).Set(budgetsKey,raw)
}
