package goal

import (
	"context"
	"errors"
	"fmt"

	corestore "cosmossdk.io/core/store"
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/multisig"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

const ModuleName = "goal_issuance"
const Denom = "agcm"
// All bootstrap stake and gas funding must be INCLUDED in this 5% allocation.
const InitialSupply = "900000000000000000000000000"
const MaximumIssuance = "18000000000000000000000000000"

var authorityKey = []byte{1}
var issuedKey = []byte{2}
var treasuryKey = []byte{3}
var collectedKey = []byte{4}
var treasuryPaidKey = []byte{5}
var rewardsFundedKey = []byte{6}
const TreasuryBasisPoints = 2000

type Bank interface {
	GetSupply(context.Context, string) sdk.Coin
GetBalance(context.Context, sdk.AccAddress, string) sdk.Coin
	MintCoins(context.Context, string, sdk.Coins) error
	SendCoinsFromModuleToAccount(context.Context, string, sdk.AccAddress, sdk.Coins) error
SendCoinsFromModuleToModule(context.Context, string, string, sdk.Coins) error
	BlockedAddr(sdk.AccAddress) bool
}
type Accounts interface {
	GetAccount(context.Context, sdk.AccAddress) sdk.AccountI
GetModuleAddress(string) sdk.AccAddress
}
type Staking interface {
 TotalValidatorPower(context.Context) (math.Int,error)
}
type Keeper struct {
	store corestore.KVStoreService
	bank Bank
	accounts Accounts
	decode sdk.TxDecoder
staking Staking
}
func NewKeeper(store corestore.KVStoreService, bank Bank, accounts Accounts, decode sdk.TxDecoder) *Keeper {
	return &Keeper{store:store, bank:bank, accounts:accounts,decode:decode}
}
func(k *Keeper) WithStakingKeeper(staking Staking)*Keeper{
 if staking==nil||k.staking!=nil{panic("staking reward source missing or already configured")}
 k.staking=staking
 return k
}
func(k *Keeper) bondedTokens(ctx context.Context)(math.Int,error){
 if k.staking==nil{return math.Int{},errors.New("staking reward source is not configured")}
 // SDK v0.54 returns the bonded pool's exact token balance (not rounded
 // CometBFT voting power) from TotalValidatorPower.
 bonded,err:=k.staking.TotalValidatorPower(ctx);if err!=nil{return math.Int{},err}
 if bonded.IsNil()||bonded.IsNegative(){return math.Int{},errors.New("invalid bonded token total")}
 if bonded.GT(k.bank.GetSupply(ctx,Denom).Amount){return math.Int{},errors.New("bonded tokens exceed native supply")}
 return bonded,nil
}
type Genesis struct {
	Authority string `json:"authority"`
	// Export preserves gross lifetime issuance, including coins subsequently burned.
	Issued string `json:"issued"`
Treasury string `json:"treasury"`
Collected string `json:"collected"`
TreasuryPaid string `json:"treasury_paid"`
RewardsFunded string `json:"rewards_funded"`
Rewards *RewardState `json:"rewards,omitempty"`
Minting *MintState `json:"minting,omitempty"`
Budgets *BudgetState `json:"budgets,omitempty"`
}
func integer(value string) (math.Int, error) {
	n, ok := math.NewIntFromString(value)
	if !ok || n.IsNegative() { return math.Int{}, errors.New("invalid unsigned agcm integer") }
	if n.String() != value { return math.Int{}, errors.New("non-canonical agcm integer") }
	return n,nil
}
func (g Genesis) Validate() error {
	if _,err:=sdk.AccAddressFromBech32(g.Authority);err!=nil{return fmt.Errorf("issuance authority: %w",err)}
treasury,err:=sdk.AccAddressFromBech32(g.Treasury)
if err!=nil||len(treasury)!=20{return errors.New("fee treasury must be a valid 20-byte account address")}
collected,e:=integer(g.Collected);if e!=nil{return e}
paid,e:=integer(g.TreasuryPaid);if e!=nil{return e}
funded,e:=integer(g.RewardsFunded);if e!=nil{return e}
if !paid.Add(funded).Equal(collected){return errors.New("fee accounting totals do not balance")}
	n,err:=integer(g.Issued);if err!=nil{return err}
	initial,_:=integer(InitialSupply);cap,_:=integer(MaximumIssuance)
	if n.LT(initial)||n.GT(cap){return errors.New("lifetime issuance outside immutable protocol bounds")}
if g.Minting==nil {
if !n.Equal(initial){return errors.New("fresh genesis issuance must equal 5 percent (900 million GCM)")}
} else if err:=g.Minting.Validate();err!=nil{return err}
generated:=math.ZeroInt()
if g.Rewards!=nil {
if err:=g.Rewards.Validate();err!=nil{return err}
generated,_=integer(g.Rewards.Generated)
if generated.GT(n){return errors.New("automatic rewards exceed lifetime issuance")}
}
stakingCap,_:=integer(StakingBudget)
if generated.GT(stakingCap){return errors.New("automatic rewards exceed immutable staking budget")}
budgets:=initialBudgets()
if g.Budgets!=nil{budgets=*g.Budgets}else if !n.Equal(initial)||!generated.IsZero(){
return errors.New("exported genesis requires category issuance counters")
}
if err:=budgets.Validate();err!=nil{return err}
team,_:=integer(budgets.TeamIssued);game,_:=integer(budgets.GameIssued)
if !team.Add(game).Add(generated).Equal(n){return errors.New("category issuance does not balance lifetime issuance")}
if g.Minting==nil&&(budgets!=initialBudgets()||!generated.IsZero()){
return errors.New("fresh genesis requires 360 million team, 540 million game and zero staking issuance")
}
	return nil
}
func (k *Keeper) authority(ctx context.Context) (sdk.AccAddress,error) {
	b,err:=k.store.OpenKVStore(ctx).Get(authorityKey);if err!=nil{return nil,err}
	if len(b)!=20{return nil,errors.New("issuance authority is not initialized")}
	return sdk.AccAddress(b),nil
}
func (k *Keeper) issued(ctx context.Context) (math.Int,error) {
	b,err:=k.store.OpenKVStore(ctx).Get(issuedKey);if err!=nil{return math.Int{},err}
	if len(b)==0{return math.Int{},errors.New("issuance counter is not initialized")}
	return integer(string(b))
}
func validateMultisig(account sdk.AccountI, authority sdk.AccAddress) (*multisig.LegacyAminoPubKey,error) {
	if account==nil{return nil,errors.New("multisig authority account is missing")}
	key,ok:=account.GetPubKey().(*multisig.LegacyAminoPubKey)
if !ok||key.Threshold!=2||len(key.PubKeys)!=3{return nil,errors.New("issuance authority must be a 2-of-3 threshold multisig")}
	if !authority.Equals(sdk.AccAddress(key.Address())){return nil,errors.New("multisig public key does not match authority address")}
	seen:=map[string]bool{}
	for _,pub:=range key.GetPubKeys(){
		if pub==nil{return nil,errors.New("nil multisig member")}
		if _,nested:=pub.(*multisig.LegacyAminoPubKey);nested{return nil,errors.New("nested issuance multisig members are not allowed")}
		id:=string(pub.Bytes());if seen[id]{return nil,errors.New("duplicate multisig member")};seen[id]=true
	}
	return key,nil
}
func (k *Keeper) Init(ctx context.Context,g Genesis) error {
	if err:=g.Validate();err!=nil{return err}
	address,_:=sdk.AccAddressFromBech32(g.Authority)
	if _,err:=validateMultisig(k.accounts.GetAccount(ctx,address),address);err!=nil{return err}
	issued,_:=integer(g.Issued)
	supply:=k.bank.GetSupply(ctx,Denom).Amount
	if supply.GT(issued){return errors.New("genesis native supply exceeds lifetime issuance")}
// Supply cannot exceed the shared historical issuance counter. No 4B
// allocation is required; actual genesis stake is included in issued.
	store:=k.store.OpenKVStore(ctx)
treasury,_:=sdk.AccAddressFromBech32(g.Treasury)
if k.bank.BlockedAddr(treasury){return errors.New("treasury cannot be a blocked module/precompile account")}
for _,entry:=range []struct{key []byte;value []byte}{
{treasuryKey,treasury},{collectedKey,[]byte(g.Collected)},
{treasuryPaidKey,[]byte(g.TreasuryPaid)},{rewardsFundedKey,[]byte(g.RewardsFunded)},
}{if err:=store.Set(entry.key,entry.value);err!=nil{return err}}
	if err:=store.Set(authorityKey,address);err!=nil{return err}
if err:=store.Set(issuedKey,[]byte(g.Issued));err!=nil{return err}
rewards:=DefaultRewardState()
if g.Rewards!=nil{rewards=*g.Rewards}
if err:=k.setRewards(ctx,rewards);err!=nil{return err}
budgets:=initialBudgets();if g.Budgets!=nil{budgets=*g.Budgets}
if err:=k.setBudgets(ctx,budgets);err!=nil{return err}
minting:=g.Minting
if minting==nil {
minting=&MintState{LastMintTimeNs:sdk.UnwrapSDKContext(ctx).BlockTime().UnixNano()}
if !supply.Equal(issued){return errors.New("fresh genesis supply must equal initial issuance")}
}
if minting.LastMintTimeNs>sdk.UnwrapSDKContext(ctx).BlockTime().UnixNano(){return errors.New("last mint cannot be later than initialization time")}
return k.setMintState(ctx,*minting)
}
func (k *Keeper) Export(ctx context.Context) Genesis {
	a,err:=k.authority(ctx);if err!=nil{panic(err)}
	n,err:=k.issued(ctx);if err!=nil{panic(err)}
treasury,err:=k.treasury(ctx);if err!=nil{panic(err)}
c,err:=k.counter(ctx,collectedKey);if err!=nil{panic(err)}
p,err:=k.counter(ctx,treasuryPaidKey);if err!=nil{panic(err)}
r,err:=k.counter(ctx,rewardsFundedKey);if err!=nil{panic(err)}
rewards,err:=k.rewards(ctx);if err!=nil{panic(err)}
minting,err:=k.mintState(ctx);if err!=nil{panic(err)}
budgets,err:=k.budgets(ctx);if err!=nil{panic(err)}
return Genesis{Authority:a.String(),Issued:n.String(),Treasury:treasury.String(),Collected:c.String(),TreasuryPaid:p.String(),RewardsFunded:r.String(),Rewards:&rewards,Minting:&minting,Budgets:&budgets}
}
func(k *Keeper)treasury(ctx context.Context)(sdk.AccAddress,error){
b,e:=k.store.OpenKVStore(ctx).Get(treasuryKey);if e!=nil{return nil,e}
if len(b)!=20{return nil,errors.New("fee treasury not initialized")};return sdk.AccAddress(b),nil
}
func(k *Keeper)counter(ctx context.Context,key []byte)(math.Int,error){
b,e:=k.store.OpenKVStore(ctx).Get(key);if e!=nil{return math.Int{},e}
if len(b)==0{return math.Int{},errors.New("fee counter not initialized")};return integer(string(b))
}
// Run immediately BEFORE SDK distribution. Fees are already settled/refunded
// from the preceding block. No mint/burn is involved; reward funds remain in
// fee_collector for normal validator/delegator allocation by SDK distribution.
func(k *Keeper)BeginBlock(ctx context.Context)error{
if err:=k.splitFees(ctx);err!=nil{return err}
return k.emitRewards(ctx)
}
func(k *Keeper)splitFees(ctx context.Context)error{
// SDK distribution starts allocation at height 2. Splitting genesis fees at
// height 1 would leave the 80% remainder in the collector and split it twice.
if sdk.UnwrapSDKContext(ctx).BlockHeight()<=1{return nil}
address,e:=k.treasury(ctx);if e!=nil{return e}
collector:=k.accounts.GetModuleAddress(authtypes.FeeCollectorName)
if len(collector)!=20{return errors.New("fee collector account missing")}
fees:=k.bank.GetBalance(ctx,collector,Denom).Amount
if fees.IsZero(){return nil}
paid:=fees.MulRaw(TreasuryBasisPoints).QuoRaw(10000)
rewards:=fees.Sub(paid)
c,e:=k.counter(ctx,collectedKey);if e!=nil{return e}
p,e:=k.counter(ctx,treasuryPaidKey);if e!=nil{return e}
r,e:=k.counter(ctx,rewardsFundedKey);if e!=nil{return e}
if paid.IsPositive(){
if e=k.bank.SendCoinsFromModuleToAccount(ctx,authtypes.FeeCollectorName,address,sdk.NewCoins(sdk.NewCoin(Denom,paid)));e!=nil{return e}
}
for _,entry:=range []struct{key []byte;value math.Int}{
{collectedKey,c.Add(fees)},{treasuryPaidKey,p.Add(paid)},{rewardsFundedKey,r.Add(rewards)},
}{if e=k.store.OpenKVStore(ctx).Set(entry.key,[]byte(entry.value.String()));e!=nil{return e}}
sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent("goal_fee_split",
sdk.NewAttribute("treasury",address.String()),sdk.NewAttribute("collected_agcm",fees.String()),
sdk.NewAttribute("treasury_agcm",paid.String()),sdk.NewAttribute("rewards_agcm",rewards.String())))
return nil
}
// RejectOtherNativeMint is installed on the bank keeper BEFORE other modules
// receive their copies. Only this keeper retains the original mint-capable copy.
// EVM balance reconciliation uses the upstream bank balance writer, not issuance.
func RejectOtherNativeMint(_ context.Context,coins sdk.Coins) error {
	if !coins.AmountOf(Denom).IsZero(){return errors.New("native GCM issuance is restricted to threshold-authorized goal_issuance")}
	return nil
}
// Monetary issuance is explicit; changing x/mint inflation parameters through
// ordinary governance cannot replace this application-level disabled mint hook.
func DisableAutomaticIssuance(_ sdk.Context,_ *mintkeeper.Keeper)error{return nil}
func (k *Keeper) Mint(ctx context.Context,msg *MsgMint)(*MsgMintResponse,error) {
	if msg==nil{return nil,errors.New("nil mint message")}
	authority,err:=k.authority(ctx);if err!=nil{return nil,err}
	// SDK ante verification authenticates this signer and checks the account
	// sequence. Never accept an authority passed only as an unauthenticated API field.
	if msg.Authority!=authority.String(){return nil,errors.New("unauthorized GCM issuance")}
	// An authz grant must NOT turn two approvals into a permanently delegated
	// single-key minter. Require the authenticated outer transaction itself to
	// contain a direct mint message signed by the threshold authority.
	tx,err:=k.decode(sdk.UnwrapSDKContext(ctx).TxBytes());if err!=nil{return nil,err}
if tx==nil{return nil,errors.New("GCM issuance requires an authenticated outer transaction")}
	direct:=false
	for _,outer:=range tx.GetMsgs(){
		if mint,ok:=outer.(*MsgMint);ok&&mint.Authority==msg.Authority&&mint.Recipient==msg.Recipient&&mint.Amount==msg.Amount{direct=true}
	}
	if !direct{return nil,errors.New("GCM issuance requires direct threshold approval; delegated or governance execution is forbidden")}
	if _,err=validateMultisig(k.accounts.GetAccount(ctx,authority),authority);err!=nil{return nil,err}
	recipient,err:=sdk.AccAddressFromBech32(msg.Recipient);if err!=nil{return nil,err}
	if k.bank.BlockedAddr(recipient){return nil,errors.New("recipient is a blocked module/precompile account")}
	amount,err:=integer(msg.Amount);if err!=nil{return nil,err}
	if !amount.IsPositive(){return nil,errors.New("mint amount must be positive")}
	issued,err:=k.issued(ctx);if err!=nil{return nil,err}
	next:=issued.Add(amount);cap,_:=integer(MaximumIssuance)
if next.GT(cap){return nil,errors.New("18 billion GCM lifetime issuance cap exceeded")}
if k.bank.GetSupply(ctx,Denom).Amount.Add(amount).GT(cap){return nil,errors.New("18 billion GCM outstanding supply cap exceeded")}
minting,err:=k.mintState(ctx);if err!=nil{return nil,err}
now:=sdk.UnwrapSDKContext(ctx).BlockTime().UnixNano()
budgets,err:=k.budgets(ctx);if err!=nil{return nil,err}
if err:=validateScheduledMint(budgets.manualRemaining(),amount,minting,now);err!=nil{return nil,err}
nextBudgets,err:=budgets.add(amount);if err!=nil{return nil,err}
	coins:=sdk.NewCoins(sdk.NewCoin(Denom,amount))
	if err=k.bank.MintCoins(ctx,ModuleName,coins);err!=nil{return nil,err}
	if err=k.bank.SendCoinsFromModuleToAccount(ctx,ModuleName,recipient,coins);err!=nil{return nil,err}
	if err=k.store.OpenKVStore(ctx).Set(issuedKey,[]byte(next.String()));err!=nil{return nil,err}
if err=k.setBudgets(ctx,nextBudgets);err!=nil{return nil,err}
if err=k.setMintState(ctx,MintState{LastMintTimeNs:now});err!=nil{return nil,err}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent("goal_mint",
		sdk.NewAttribute("authority",msg.Authority),sdk.NewAttribute("recipient",msg.Recipient),
sdk.NewAttribute("amount",msg.Amount),sdk.NewAttribute("issued",next.String()),
sdk.NewAttribute("team_amount_agcm",amount.QuoRaw(4).String()),
sdk.NewAttribute("game_mining_amount_agcm",amount.Sub(amount.QuoRaw(4)).String()),
sdk.NewAttribute("next_mint_time_ns",fmt.Sprint(now+MintCooldownNanoseconds))))
	return &MsgMintResponse{Issued:next.String()},nil
}
func (k *Keeper) Policy(ctx context.Context,_ *QueryPolicyRequest)(*QueryPolicyResponse,error) {
	a,err:=k.authority(ctx);if err!=nil{return nil,err}
	key,err:=validateMultisig(k.accounts.GetAccount(ctx,a),a);if err!=nil{return nil,err}
	n,err:=k.issued(ctx);if err!=nil{return nil,err};cap,_:=integer(MaximumIssuance)
treasury,err:=k.treasury(ctx);if err!=nil{return nil,err}
c,err:=k.counter(ctx,collectedKey);if err!=nil{return nil,err}
p,err:=k.counter(ctx,treasuryPaidKey);if err!=nil{return nil,err}
r,err:=k.counter(ctx,rewardsFundedKey);if err!=nil{return nil,err}
rewards,err:=k.rewards(ctx);if err!=nil{return nil,err}
minting,err:=k.mintState(ctx);if err!=nil{return nil,err}
budgets,err:=k.budgets(ctx);if err!=nil{return nil,err}
team,_:=integer(budgets.TeamIssued);game,_:=integer(budgets.GameIssued)
teamCap,_:=integer(TeamBudget);gameCap,_:=integer(GameBudget);stakingCap,_:=integer(StakingBudget)
generated,_:=integer(rewards.Generated)
bonded,err:=k.bondedTokens(ctx);if err!=nil{return nil,err}
annual,err:=annualRewardNumerator(stakingCap.Sub(generated),bonded,rewards);if err!=nil{return nil,err}
if !rewards.Enabled{annual=math.ZeroInt()}
teamBps,gameBps:=budgets.allocationBasisPoints()
	return &QueryPolicyResponse{Authority:a.String(),Denomination:Denom,InitialSupply:InitialSupply,
		MaximumIssuance:MaximumIssuance,Issued:n.String(),Remaining:cap.Sub(n).String(),
Threshold:key.Threshold,Signers:uint32(len(key.PubKeys)),
Treasury:treasury.String(),TreasuryBasisPoints:TreasuryBasisPoints,
FeesCollected:c.String(),TreasuryTransferred:p.String(),RewardsFunded:r.String(),
AutomaticRewardsEnabled:rewards.Enabled,AnnualRewardRatePpm:rewards.AnnualRatePpm,
AutomaticRewardsIssued:rewards.Generated,RewardMaxIntervalSeconds:uint32(MaxRewardIntervalSeconds),
MintBasisPoints:MintBasisPoints,MintCooldownSeconds:uint32(MintCooldownSeconds),
LastMintTimeNs:minting.LastMintTimeNs,NextMintTimeNs:minting.LastMintTimeNs+MintCooldownNanoseconds,
MaximumMintAmount:budgets.maximumMint().String(),MintRightsAccumulate:false,
TeamBudget:TeamBudget,GameMiningBudget:GameBudget,StakingBudget:StakingBudget,
TeamIssued:budgets.TeamIssued,GameMiningIssued:budgets.GameIssued,
TeamRemaining:teamCap.Sub(team).String(),GameMiningRemaining:gameCap.Sub(game).String(),
StakingRemaining:stakingCap.Sub(generated).String(),ManualRemaining:budgets.manualRemaining().String(),
ManualTeamBasisPoints:teamBps,ManualGameMiningBasisPoints:gameBps,
ManualAllocationModel:ManualAllocationModel,
RewardModel:RewardModel,TargetStakeRewardRatePpm:TargetStakeRewardRatePpm,
BondedTokens:bonded.String(),AnnualRewardAmount:annual.QuoRaw(1000000).String(),
MaximumAnnualReserveRatePpm:MaxAnnualRewardRatePpm},nil
}
