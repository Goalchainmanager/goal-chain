package goal

import sdk "github.com/cosmos/cosmos-sdk/types"

// ValidateMonetaryMessages runs the same stateless custom-message checks at
// admission and proposal time. Upstream's no-check PrepareProposal verifier
// assumes mempool admission already did this; tx.ValidateBasic alone does not
// invoke each custom message's ValidateBasic in the pinned SDK.
// All upstream signature, fee, sequence and EVM ante handling remains intact.
func ValidateMonetaryMessages(next sdk.AnteHandler) sdk.AnteHandler {
 return func(ctx sdk.Context,tx sdk.Tx,simulate bool)(sdk.Context,error){
  for _,msg:=range tx.GetMsgs(){
   switch m:=msg.(type){
   case *MsgMint:
    if err:=m.ValidateBasic();err!=nil{return ctx,err}
   case *MsgUpdateRewards:
    if err:=m.ValidateBasic();err!=nil{return ctx,err}
   }
  }
  return next(ctx,tx,simulate)
 }
}
