package goal

import (
	"errors"

	"cosmossdk.io/math"
	feemarkettypes "github.com/cosmos/evm/x/feemarket/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ValidateGasParams keeps the upstream EIP-1559 algorithm, with conservative
// application bounds. It does not calculate prices or replace cryptography.
func ValidateGasParams(p feemarkettypes.Params) error {
	if p.BaseFee.IsNil() || p.MinGasPrice.IsNil() || p.MinGasMultiplier.IsNil() {
		return errors.New("gas policy decimals must be explicit")
	}
	if err := p.Validate(); err != nil {
		return err
	}
	if p.NoBaseFee || p.EnableHeight != 0 {
		return errors.New("GCM requires EIP-1559 enabled from genesis")
	}
	if p.ElasticityMultiplier != 2 || p.BaseFeeChangeDenominator < 8 || p.BaseFeeChangeDenominator > 64 {
		return errors.New("gas target must be half the block; change denominator must be 8 through 64")
	}
	minimum := math.LegacyOneDec()
	maximum := math.LegacyMustNewDecFromStr("1000000000000")
	for _, price := range []math.LegacyDec{p.BaseFee, p.MinGasPrice} {
		if price.LT(minimum) || price.GT(maximum) || !price.Equal(price.TruncateDec()) {
			return errors.New("configured gas prices must be whole agcm from 1 through 1000000000000")
		}
	}
	if p.MinGasMultiplier.LT(math.LegacyMustNewDecFromStr("0.5")) || p.MinGasMultiplier.GT(math.LegacyOneDec()) {
		return errors.New("minimum charged gas multiplier must be 0.5 through 1")
	}
	return nil
}

// ValidateFeeUpdate is installed specifically on the fee market keeper.
// It deliberately ignores the SDK's broad consensus-authority override: the
// issuance multisig may adjust fees, not become an administrator of all modules.
func (k *Keeper) ValidateFeeUpdate(ctx sdk.Context, msg *feemarkettypes.MsgUpdateParams) error {
	if msg == nil {
		return errors.New("nil gas policy update")
	}
	authority, err := k.authority(ctx)
	if err != nil {
		return err
	}
	if msg.Authority != authority.String() {
		return errors.New("gas policy requires the GCM 2-of-3 authority")
	}
	if _, err := validateMultisig(k.accounts.GetAccount(ctx, authority), authority); err != nil {
		return err
	}
	if err := ValidateGasParams(msg.Params); err != nil {
		return err
	}
	// Ante authenticates the multisig and sequence. Reject authz and governance
	// wrappers so two signatures cannot delegate a permanent single-key bypass.
	if len(ctx.TxBytes()) == 0 {
		return errors.New("gas policy update requires transaction bytes")
	}
	tx, err := k.decode(ctx.TxBytes())
	if err != nil {
		return err
	}
	if tx == nil {
		return errors.New("gas policy update requires an authenticated outer transaction")
	}
	direct := false
	for _, outer := range tx.GetMsgs() {
		if update, ok := outer.(*feemarkettypes.MsgUpdateParams); ok && update.Authority == msg.Authority &&
			ValidateGasParams(update.Params) == nil && sameGasParams(update.Params, msg.Params) {
			direct = true
		}
	}
	if !direct {
		return errors.New("gas policy requires direct threshold approval; delegated or governance execution is forbidden")
	}
	return nil
}

// The generated Params contains SDK LegacyDec custom types. Generic protobuf
// reflection equality is unsuitable; compare all seven semantic fields.
func sameGasParams(a, b feemarkettypes.Params) bool {
	return a.NoBaseFee == b.NoBaseFee && a.EnableHeight == b.EnableHeight &&
		a.BaseFeeChangeDenominator == b.BaseFeeChangeDenominator &&
		a.ElasticityMultiplier == b.ElasticityMultiplier &&
		a.BaseFee.Equal(b.BaseFee) && a.MinGasPrice.Equal(b.MinGasPrice) &&
		a.MinGasMultiplier.Equal(b.MinGasMultiplier)
}
