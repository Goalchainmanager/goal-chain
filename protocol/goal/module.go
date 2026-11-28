package goal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

type AppModuleBasic struct{}
func (AppModuleBasic) Name() string {return ModuleName}
func (AppModuleBasic) RegisterLegacyAminoCodec(cdc *codec.LegacyAmino){
cdc.RegisterConcrete(&MsgMint{},"goal/MsgMint",nil)
cdc.RegisterConcrete(&MsgUpdateRewards{},"goal/MsgUpdateRewards",nil)
}
func (AppModuleBasic) RegisterInterfaces(r codectypes.InterfaceRegistry){
r.RegisterImplementations((*sdk.Msg)(nil),&MsgMint{},&MsgUpdateRewards{})
	msgservice.RegisterMsgServiceDesc(r,&_Msg_serviceDesc)
}
func (AppModuleBasic) DefaultGenesis(_ codec.JSONCodec)json.RawMessage{
b,_:=json.Marshal(Genesis{Issued:InitialSupply,Collected:"0",TreasuryPaid:"0",RewardsFunded:"0"});return b
}
func (AppModuleBasic) ValidateGenesis(_ codec.JSONCodec,_ client.TxEncodingConfig,b json.RawMessage)error{
	var g Genesis;if err:=json.Unmarshal(b,&g);err!=nil{return err};return g.Validate()
}
func (AppModuleBasic) RegisterGRPCGatewayRoutes(clientCtx client.Context,mux *runtime.ServeMux){
	if err:=RegisterQueryHandlerClient(context.Background(),mux,NewQueryClient(clientCtx));err!=nil{panic(err)}
}
type AppModule struct{AppModuleBasic;k *Keeper}
func NewAppModule(k *Keeper)AppModule{return AppModule{k:k}}
func (AppModule) IsAppModule(){}
func (AppModule) IsOnePerModuleType(){}
// New genesis only: budgets and the issuance clock have no implicit migration.
func (AppModule) ConsensusVersion()uint64{return 8}
func(a AppModule)BeginBlock(ctx context.Context)error{return a.k.BeginBlock(ctx)}
func (a AppModule) RegisterServices(c module.Configurator){
	RegisterMsgServer(c.MsgServer(),a.k)
	RegisterQueryServer(c.QueryServer(),a.k)
}
func (a AppModule) InitGenesis(ctx sdk.Context,_ codec.JSONCodec,b json.RawMessage){
	var g Genesis;if err:=json.Unmarshal(b,&g);err!=nil{panic(err)}
	if err:=a.k.Init(ctx,g);err!=nil{panic(fmt.Errorf("goal monetary genesis: %w",err))}
}
func (a AppModule) ExportGenesis(ctx sdk.Context,_ codec.JSONCodec)json.RawMessage{
	b,err:=json.Marshal(a.k.Export(ctx));if err!=nil{panic(err)};return b
}
func (m *MsgMint) ValidateBasic()error{
	if _,err:=sdk.AccAddressFromBech32(m.Authority);err!=nil{return err}
	if _,err:=sdk.AccAddressFromBech32(m.Recipient);err!=nil{return err}
	n,err:=integer(m.Amount);if err!=nil{return err}
	if !n.IsPositive(){return errors.New("mint amount must be positive")};return nil
}
