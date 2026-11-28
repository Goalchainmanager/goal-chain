package goal

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "time"

 "cosmossdk.io/math"
)

const MintBasisPoints uint32 = 100
const MintCooldownSeconds int64 = 30 * 24 * 60 * 60
const MintCooldownNanoseconds int64 = MintCooldownSeconds * int64(time.Second)
var mintStateKey = []byte{8}

// Last successful AUTHORIZED issuance, not the automatic reward clock.
// Genesis initializes this clock even when no later mint has occurred.
type MintState struct {
 LastMintTimeNs int64 `json:"last_mint_time_ns"`
}

func (m MintState) Validate() error {
 const maxInt64 int64 = 1<<63 - 1
 if m.LastMintTimeNs <= 0 || m.LastMintTimeNs > maxInt64-MintCooldownNanoseconds {
  return errors.New("invalid authorized issuance clock")
 }
 return nil
}

func mintLimit(remaining math.Int) math.Int {
 return remaining.MulRaw(int64(MintBasisPoints)).QuoRaw(10000)
}

func validateScheduledMint(remaining, amount math.Int, m MintState, now int64) error {
 if err:=m.Validate();err!=nil{return err}
 if !amount.IsPositive(){return errors.New("mint amount must be positive")}
 if amount.GT(mintLimit(remaining)){
  return errors.New("authorized issuance exceeds 1 percent of remaining manual budget")
 }
 if now < m.LastMintTimeNs+MintCooldownNanoseconds {
  return fmt.Errorf("authorized issuance requires 30 days after the last successful mint; next mint time ns: %d",
   m.LastMintTimeNs+MintCooldownNanoseconds)
 }
 // Validate the new timestamp before any bank or counter write.
 return (MintState{LastMintTimeNs:now}).Validate()
}

func (k *Keeper) mintState(ctx context.Context)(MintState,error) {
 b,err:=k.store.OpenKVStore(ctx).Get(mintStateKey);if err!=nil{return MintState{},err}
 if len(b)==0{return MintState{},errors.New("authorized issuance clock is not initialized")}
 var m MintState
 if err=json.Unmarshal(b,&m);err!=nil{return m,err}
 return m,m.Validate()
}

func (k *Keeper) setMintState(ctx context.Context,m MintState) error {
 if err:=m.Validate();err!=nil{return err}
 b,err:=json.Marshal(m);if err!=nil{return err}
 return k.store.OpenKVStore(ctx).Set(mintStateKey,b)
}
