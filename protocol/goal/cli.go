package goal

import (
 "encoding/json"
 "fmt"
 "os"
 "strconv"
 feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	"github.com/spf13/cobra"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
)

func TxCommand()*cobra.Command{
	root:=&cobra.Command{Use:"goal",Short:"Native capped GCM issuance (threshold authority only)"}
	mint:=&cobra.Command{
Use:"mint [recipient] [amount-agcm]",Short:"Prepare a 2-of-3 mint: proportional remaining category shares, 1% manual limit",
		Args:cobra.ExactArgs(2),RunE:func(cmd *cobra.Command,args []string)error{
			c,err:=client.GetClientTxContext(cmd);if err!=nil{return err}
			m:=&MsgMint{Authority:c.GetFromAddress().String(),Recipient:args[0],Amount:args[1]}
			if err=m.ValidateBasic();err!=nil{return err}
			return tx.GenerateOrBroadcastTxCLI(c,cmd.Flags(),m)
		},
	}
flags.AddTxFlagsToCmd(mint);root.AddCommand(mint)
gas:=&cobra.Command{
Use:"set-gas-policy [params-json-file]",Short:"Prepare a direct 2-of-3 fee-market parameter update",
Args:cobra.ExactArgs(1),RunE:func(cmd *cobra.Command,args []string)error{
c,err:=client.GetClientTxContext(cmd);if err!=nil{return err}
b,err:=os.ReadFile(args[0]);if err!=nil{return err}
var params feemarkettypes.Params
if err=c.Codec.UnmarshalJSON(b,&params);err!=nil{return fmt.Errorf("fee-market params: %w",err)}
// Keep ordinary JSON input strict as well as the chain's protobuf decoding.
var fields map[string]json.RawMessage
if err=json.Unmarshal(b,&fields);err!=nil{return err}
if len(fields)!=7{return fmt.Errorf("expected all seven fee-market parameter fields")}
if err=ValidateGasParams(params);err!=nil{return err}
m:=&feemarkettypes.MsgUpdateParams{Authority:c.GetFromAddress().String(),Params:params}
return tx.GenerateOrBroadcastTxCLI(c,cmd.Flags(),m)
}}
flags.AddTxFlagsToCmd(gas);root.AddCommand(gas)
rewards:=&cobra.Command{
Use:"set-rewards [enabled-true-or-false] [annual-reserve-ceiling-ppm]",Short:"Set the stake-linked reward reserve ceiling (maximum 50000 ppm; 2-of-3 only)",
Args:cobra.ExactArgs(2),RunE:func(cmd *cobra.Command,args []string)error{
c,err:=client.GetClientTxContext(cmd);if err!=nil{return err}
if args[0]!="true"&&args[0]!="false"{return fmt.Errorf("enabled must be true or false")}
rate,err:=strconv.ParseUint(args[1],10,32);if err!=nil{return err}
m:=&MsgUpdateRewards{Authority:c.GetFromAddress().String(),Enabled:args[0]=="true",AnnualRatePpm:uint32(rate)}
if err=m.ValidateBasic();err!=nil{return err}
return tx.GenerateOrBroadcastTxCLI(c,cmd.Flags(),m)
}}
flags.AddTxFlagsToCmd(rewards);root.AddCommand(rewards);return root
}
func QueryCommand()*cobra.Command{
	root:=&cobra.Command{Use:"goal",Short:"Native GCM monetary policy"}
	policy:=&cobra.Command{Use:"policy",Args:cobra.NoArgs,RunE:func(cmd *cobra.Command,_ []string)error{
		c,err:=client.GetClientQueryContext(cmd);if err!=nil{return err}
		p,err:=NewQueryClient(c).Policy(cmd.Context(),&QueryPolicyRequest{});if err!=nil{return err}
		return c.PrintProto(p)
	}}
	flags.AddQueryFlagsToCmd(policy);root.AddCommand(policy);return root
}
