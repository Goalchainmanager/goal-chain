package goal

import (
 "context"
 "encoding/json"
 "errors"
 "time"

 "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

// Stake-linked issuance with a declining reserve ceiling. Neither percentage
// promises a net delegator APR; SDK commission/distribution and fees are separate.
const TargetStakeRewardRatePpm uint32 = 100000 // 10% gross annual stake target.
const DefaultAnnualRewardRatePpm uint32 = 50000 // 5% remaining reserve ceiling.
const MaxAnnualRewardRatePpm uint32 = 50000
const RewardModel = "bonded-stake-target-with-reserve-ceiling"
const MaxRewardIntervalSeconds int64 = 10
const rewardYearSeconds int64 = 365*24*60*60
var rewardKey = []byte{7}

type RewardState struct {
 Enabled bool `json:"enabled"`
 AnnualRatePpm uint32 `json:"annual_rate_ppm"`
 Generated string `json:"generated"`
 Remainder string `json:"remainder"`
 LastTimeNs int64 `json:"last_time_ns"`
}
func DefaultRewardState() RewardState {
 // Existing development profiles remain non-inflationary unless explicit.
 return RewardState{AnnualRatePpm:DefaultAnnualRewardRatePpm,Generated:"0",Remainder:"0"}
}
func rewardDenominator() math.Int {
 return math.NewInt(rewardYearSeconds).MulRaw(int64(time.Second)).MulRaw(1000000)
}
func (r RewardState) Validate() error {
 if r.AnnualRatePpm>MaxAnnualRewardRatePpm{return errors.New("annual reward reserve rate exceeds 50000 ppm")}
 if r.Enabled&&r.AnnualRatePpm==0{return errors.New("enabled rewards require a positive rate")}
 if r.LastTimeNs<0{return errors.New("negative reward timestamp")}
 generated,err:=integer(r.Generated);if err!=nil{return err}
 cap,_:=integer(StakingBudget)
 if generated.GT(cap){return errors.New("automatic rewards exceed immutable staking budget")}
 remainder,err:=integer(r.Remainder);if err!=nil{return err}
 if !remainder.LT(rewardDenominator()){return errors.New("reward remainder outside denominator")}
 return nil
}
func(k *Keeper)rewards(ctx context.Context)(RewardState,error){
 b,err:=k.store.OpenKVStore(ctx).Get(rewardKey);if err!=nil{return RewardState{},err}
 if len(b)==0{return RewardState{},errors.New("reward state is not initialized")}
 var r RewardState
 if err=json.Unmarshal(b,&r);err!=nil{return r,err}
 return r,r.Validate()
}
func(k *Keeper)setRewards(ctx context.Context,r RewardState)error{
 if err:=r.Validate();err!=nil{return err}
 b,err:=json.Marshal(r);if err!=nil{return err}
 return k.store.OpenKVStore(ctx).Set(rewardKey,b)
}
// ComputeReward is integer-only and preserves fractional base units. Long
// outages do not generate an accumulated catch-up reward: at most ten seconds
// are credited per block. Backward/equal times never create an entitlement.
func annualRewardNumerator(remaining, bonded math.Int, r RewardState)(math.Int,error){
 if err:=r.Validate();err!=nil{return math.Int{},err}
 if remaining.IsNil()||bonded.IsNil()||remaining.IsNegative()||bonded.IsNegative(){
  return math.Int{},errors.New("invalid staking reserve or bonded tokens")
 }
 target:=bonded.MulRaw(int64(TargetStakeRewardRatePpm))
 ceiling:=remaining.MulRaw(int64(r.AnnualRatePpm))
 if target.LT(ceiling){return target,nil}
 return ceiling,nil
}

func computeStakeReward(remaining,bonded math.Int,r RewardState,now int64)(math.Int,RewardState,error){
 numerator,err:=annualRewardNumerator(remaining,bonded,r);if err!=nil{return math.Int{},r,err}
 return computeReward(remaining,numerator,r,now)
}

func computeReward(remaining,annualNumerator math.Int, r RewardState, now int64)(math.Int,RewardState,error){
 if err:=r.Validate();err!=nil{return math.Int{},r,err}
 if remaining.IsNegative()||now<0{return math.Int{},r,errors.New("invalid reward capacity or time")}
 zero:=math.ZeroInt()
 if r.LastTimeNs==0{r.LastTimeNs=now;return zero,r,nil}
 if now<=r.LastTimeNs{return zero,r,nil}
 elapsed:=now-r.LastTimeNs
 r.LastTimeNs=now
 if !r.Enabled||remaining.IsZero()||annualNumerator.IsZero(){r.Remainder="0";return zero,r,nil}
 if elapsed>MaxRewardIntervalSeconds*int64(time.Second){elapsed=MaxRewardIntervalSeconds*int64(time.Second)}
 carry,_:=integer(r.Remainder)
 numerator:=annualNumerator.MulRaw(elapsed).Add(carry)
 denominator:=rewardDenominator()
 amount:=numerator.Quo(denominator)
 if amount.GT(remaining){amount=remaining}
 if amount.Equal(remaining){r.Remainder="0"}else{r.Remainder=numerator.Mod(denominator).String()}
 return amount,r,nil
}
func(k *Keeper)emitRewards(ctx context.Context)error{
 r,err:=k.rewards(ctx);if err!=nil{return err}
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 now:=sdkCtx.BlockTime().UnixNano()
 // Unit contexts and non-live genesis processing may have no valid time.
 if now<=0{return nil}
 if sdkCtx.BlockHeight()<=1{r.LastTimeNs=now;return k.setRewards(ctx,r)}
 issued,err:=k.issued(ctx);if err!=nil{return err}
 cap,_:=integer(MaximumIssuance)
 generated,_:=integer(r.Generated);stakingCap,_:=integer(StakingBudget)
 bonded,err:=k.bondedTokens(ctx);if err!=nil{return err}
 amount,next,err:=computeStakeReward(stakingCap.Sub(generated),bonded,r,now);if err!=nil{return err}
 if amount.IsPositive(){
  if issued.Add(amount).GT(cap){return errors.New("automatic reward exceeds lifetime issuance cap")}
  if k.bank.GetSupply(ctx,Denom).Amount.Add(amount).GT(cap){return errors.New("automatic reward exceeds 18 billion supply cap")}
  coins:=sdk.NewCoins(sdk.NewCoin(Denom,amount))
  if err=k.bank.MintCoins(ctx,ModuleName,coins);err!=nil{return err}
  // AFTER fee splitting, BEFORE SDK distribution: automatic rewards are not
  // taxed again as transaction fees and do not enter fee accounting counters.
  if err=k.bank.SendCoinsFromModuleToModule(ctx,ModuleName,authtypes.FeeCollectorName,coins);err!=nil{return err}
  if err=k.store.OpenKVStore(ctx).Set(issuedKey,[]byte(issued.Add(amount).String()));err!=nil{return err}
  generated,_:=integer(r.Generated);next.Generated=generated.Add(amount).String()
  sdkCtx.EventManager().EmitEvent(sdk.NewEvent("goal_automatic_reward",
   sdk.NewAttribute("amount_agcm",amount.String()),sdk.NewAttribute("issued",issued.Add(amount).String())))
 }
 return k.setRewards(ctx,next)
}
func(m *MsgUpdateRewards)ValidateBasic()error{
 if _,err:=sdk.AccAddressFromBech32(m.Authority);err!=nil{return err}
 r:=DefaultRewardState();r.Enabled=m.Enabled;r.AnnualRatePpm=m.AnnualRatePpm
 return r.Validate()
}
func(k *Keeper)UpdateRewards(ctx context.Context,msg *MsgUpdateRewards)(*MsgUpdateRewardsResponse,error){
 if msg==nil{return nil,errors.New("nil reward policy update")}
 if err:=msg.ValidateBasic();err!=nil{return nil,err}
 a,err:=k.authority(ctx);if err!=nil{return nil,err}
 if msg.Authority!=a.String(){return nil,errors.New("reward policy requires the GCM 2-of-3 authority")}
 if _,err=validateMultisig(k.accounts.GetAccount(ctx,a),a);err!=nil{return nil,err}
 sdkCtx:=sdk.UnwrapSDKContext(ctx)
 if len(sdkCtx.TxBytes())==0{return nil,errors.New("reward policy requires transaction bytes")}
 tx,err:=k.decode(sdkCtx.TxBytes());if err!=nil{return nil,err}
 if tx==nil{return nil,errors.New("reward policy requires authenticated outer transaction")}
 direct:=false
 for _,outer:=range tx.GetMsgs(){
  if update,ok:=outer.(*MsgUpdateRewards);ok&&update.Authority==msg.Authority&&update.Enabled==msg.Enabled&&update.AnnualRatePpm==msg.AnnualRatePpm{direct=true}
 }
 if !direct{return nil,errors.New("reward policy requires direct threshold approval; delegated or governance execution is forbidden")}
 r,err:=k.rewards(ctx);if err!=nil{return nil,err}
 r.Enabled=msg.Enabled;r.AnnualRatePpm=msg.AnnualRatePpm
 // Future-only update, no retroactive accrual on pause/resume/rate changes.
 r.Remainder="0"
 if now:=sdkCtx.BlockTime().UnixNano();now>r.LastTimeNs{r.LastTimeNs=now}
 if err=k.setRewards(ctx,r);err!=nil{return nil,err}
 sdkCtx.EventManager().EmitEvent(sdk.NewEvent("goal_reward_policy_updated",sdk.NewAttribute("authority",msg.Authority)))
 return &MsgUpdateRewardsResponse{},nil
}
