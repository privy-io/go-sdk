// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package privyclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/privy-io/go-sdk/internal/apijson"
	"github.com/privy-io/go-sdk/internal/apiquery"
	"github.com/privy-io/go-sdk/internal/requestconfig"
	"github.com/privy-io/go-sdk/option"
	"github.com/privy-io/go-sdk/packages/param"
	"github.com/privy-io/go-sdk/packages/respjson"
)

// Operations related to wallet actions
//
// WalletActionService contains methods and other services that help with
// interacting with the Privy API API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWalletActionService] method instead.
type WalletActionService struct {
	options []option.RequestOption
}

// NewWalletActionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewWalletActionService(opts ...option.RequestOption) (r WalletActionService) {
	r = WalletActionService{}
	r.options = opts
	return
}

// Get the current status of a wallet action by its ID. Use `?include=steps` to
// include step-level details.
func (r *WalletActionService) Get(ctx context.Context, actionID string, params WalletActionGetParams, opts ...option.RequestOption) (res *WalletActionResponseUnion, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if params.WalletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	if actionID == "" {
		err = errors.New("missing required action_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/actions/%s", url.PathEscape(params.WalletID), actionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Vault details for an Aave earn vault, including fee visibility.
type AaveVaultDetails struct {
	// Vault identifier.
	ID string `json:"id" api:"required"`
	// EVM address of the vault admin wallet.
	AdminWalletAddress string `json:"admin_wallet_address" api:"required"`
	// Privy wallet ID of the vault admin.
	AdminWalletID string `json:"admin_wallet_id" api:"required"`
	// Annual percentage yield earned by the app from vault fees, in basis points.
	AppApy float64 `json:"app_apy" api:"required"`
	// Asset metadata for an earn vault position.
	Asset EarnAsset `json:"asset" api:"required"`
	// Fees available to collect, in smallest unit of the underlying asset.
	AvailableFees string `json:"available_fees" api:"required"`
	// Available liquidity in USD.
	AvailableLiquidityUsd float64 `json:"available_liquidity_usd" api:"required"`
	// CAIP-2 chain identifier (e.g. "eip155:4217" for Tempo, "eip155:8453" for Base).
	Caip2 string `json:"caip2" api:"required"`
	// Human-readable vault name from the yield provider.
	Name string `json:"name" api:"required"`
	// Any of "aave".
	Provider AaveVaultDetailsProvider `json:"provider" api:"required"`
	// Total value locked in USD.
	TvlUsd float64 `json:"tvl_usd" api:"required"`
	// Annual percentage yield available to the user, after fees and excluding rewards,
	// in basis points (e.g. 500 for 5%). 1 basis point = 0.01%.
	UserApy float64 `json:"user_apy" api:"required"`
	// Onchain vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AdminWalletAddress    respjson.Field
		AdminWalletID         respjson.Field
		AppApy                respjson.Field
		Asset                 respjson.Field
		AvailableFees         respjson.Field
		AvailableLiquidityUsd respjson.Field
		Caip2                 respjson.Field
		Name                  respjson.Field
		Provider              respjson.Field
		TvlUsd                respjson.Field
		UserApy               respjson.Field
		VaultAddress          respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AaveVaultDetails) RawJSON() string { return r.JSON.raw }
func (r *AaveVaultDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AaveVaultDetailsProvider string

const (
	AaveVaultDetailsProviderAave AaveVaultDetailsProvider = "aave"
)

// A wallet action step representing a transaction executed by a custodian (e.g.
// Bridge).
type CustodianTransactionWalletActionStep struct {
	// Identifier of the custodian executing this transaction (e.g. "bridge").
	Custodian string `json:"custodian" api:"required"`
	// Status of a custodian transaction step in a wallet action.
	//
	// Any of "preparing", "queued", "custodian_reviewing", "pending", "confirmed",
	// "rejected", "failed".
	Status CustodianTransactionWalletActionStepStatus `json:"status" api:"required"`
	// Identifier of the transaction the custodian last reported on the destination
	// chain. Set on a settled transfer, and also on a failed one when the custodian
	// had already broadcast a payout that was later returned. Null until the custodian
	// reports one.
	TransactionHash string `json:"transaction_hash" api:"required"`
	// Any of "custodian_transaction".
	Type CustodianTransactionWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Custodian       respjson.Field
		Status          respjson.Field
		TransactionHash respjson.Field
		Type            respjson.Field
		FailureReason   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CustodianTransactionWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *CustodianTransactionWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CustodianTransactionWalletActionStepType string

const (
	CustodianTransactionWalletActionStepTypeCustodianTransaction CustodianTransactionWalletActionStepType = "custodian_transaction"
)

// Status of a custodian transaction step in a wallet action.
type CustodianTransactionWalletActionStepStatus string

const (
	CustodianTransactionWalletActionStepStatusPreparing          CustodianTransactionWalletActionStepStatus = "preparing"
	CustodianTransactionWalletActionStepStatusQueued             CustodianTransactionWalletActionStepStatus = "queued"
	CustodianTransactionWalletActionStepStatusCustodianReviewing CustodianTransactionWalletActionStepStatus = "custodian_reviewing"
	CustodianTransactionWalletActionStepStatusPending            CustodianTransactionWalletActionStepStatus = "pending"
	CustodianTransactionWalletActionStepStatusConfirmed          CustodianTransactionWalletActionStepStatus = "confirmed"
	CustodianTransactionWalletActionStepStatusRejected           CustodianTransactionWalletActionStepStatus = "rejected"
	CustodianTransactionWalletActionStepStatusFailed             CustodianTransactionWalletActionStepStatus = "failed"
)

// A wallet action step consisting of an EVM transaction.
type EvmTransactionWalletActionStep struct {
	// CAIP-2 chain identifier of the transaction, containing the chain ID.
	Caip2 string `json:"caip2" api:"required"`
	// Status of an EVM step in a wallet action.
	//
	// Any of "preparing", "queued", "pending", "retrying", "confirmed", "rejected",
	// "reverted", "replaced", "abandoned".
	Status EvmWalletActionStepStatus `json:"status" api:"required"`
	// The transaction hash for this step. May change while the step status is
	// non-terminal.
	TransactionHash string `json:"transaction_hash" api:"required"`
	// Any of "evm_transaction".
	Type EvmTransactionWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Whether this step has reached on-chain finality. Absent until finality is
	// confirmed.
	Finalized bool `json:"finalized"`
	// A monetary value with its currency denomination.
	GasCreditsCharged CurrencyAmount `json:"gas_credits_charged" api:"nullable"`
	// Deprecated, use `gas_credits_charged` instead; gas credits charged in USD for
	// this step, if sponsored, as a decimal string.
	//
	// Deprecated: deprecated
	GasCreditsChargedUsd string `json:"gas_credits_charged_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2                respjson.Field
		Status               respjson.Field
		TransactionHash      respjson.Field
		Type                 respjson.Field
		FailureReason        respjson.Field
		Finalized            respjson.Field
		GasCreditsCharged    respjson.Field
		GasCreditsChargedUsd respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvmTransactionWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *EvmTransactionWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EvmTransactionWalletActionStepType string

const (
	EvmTransactionWalletActionStepTypeEvmTransaction EvmTransactionWalletActionStepType = "evm_transaction"
)

// The ERC-4337 entrypoint contract version used by the user operation.
type EvmUserOperationEntrypointVersion string

const (
	EvmUserOperationEntrypointVersion0_6 EvmUserOperationEntrypointVersion = "0.6"
	EvmUserOperationEntrypointVersion0_7 EvmUserOperationEntrypointVersion = "0.7"
	EvmUserOperationEntrypointVersion0_8 EvmUserOperationEntrypointVersion = "0.8"
	EvmUserOperationEntrypointVersion0_9 EvmUserOperationEntrypointVersion = "0.9"
)

// A wallet action step consisting of an EVM user operation.
type EvmUserOperationWalletActionStep struct {
	// Transaction hash of the bundle in which this user operation was included. Null
	// until included by a bundler.
	BundleTransactionHash string `json:"bundle_transaction_hash" api:"required"`
	// CAIP-2 network identifier, containing the chain ID of the user operation.
	Caip2 string `json:"caip2" api:"required"`
	// The ERC-4337 entrypoint contract version used by the user operation.
	//
	// Any of "0.6", "0.7", "0.8", "0.9".
	EntrypointVersion EvmUserOperationEntrypointVersion `json:"entrypoint_version" api:"required"`
	// Status of an EVM step in a wallet action.
	//
	// Any of "preparing", "queued", "pending", "retrying", "confirmed", "rejected",
	// "reverted", "replaced", "abandoned".
	Status EvmWalletActionStepStatus `json:"status" api:"required"`
	// Any of "evm_user_operation".
	Type EvmUserOperationWalletActionStepType `json:"type" api:"required"`
	// The user operation hash for this step. May change while the step status is
	// non-terminal.
	UserOperationHash string `json:"user_operation_hash" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Whether this step has reached on-chain finality. Absent until finality is
	// confirmed.
	Finalized bool `json:"finalized"`
	// A monetary value with its currency denomination.
	GasCreditsCharged CurrencyAmount `json:"gas_credits_charged" api:"nullable"`
	// Deprecated, use `gas_credits_charged` instead; gas credits charged in USD for
	// this step, if sponsored, as a decimal string.
	//
	// Deprecated: deprecated
	GasCreditsChargedUsd string `json:"gas_credits_charged_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BundleTransactionHash respjson.Field
		Caip2                 respjson.Field
		EntrypointVersion     respjson.Field
		Status                respjson.Field
		Type                  respjson.Field
		UserOperationHash     respjson.Field
		FailureReason         respjson.Field
		Finalized             respjson.Field
		GasCreditsCharged     respjson.Field
		GasCreditsChargedUsd  respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvmUserOperationWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *EvmUserOperationWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EvmUserOperationWalletActionStepType string

const (
	EvmUserOperationWalletActionStepTypeEvmUserOperation EvmUserOperationWalletActionStepType = "evm_user_operation"
)

// Status of an EVM step in a wallet action.
type EvmWalletActionStepStatus string

const (
	EvmWalletActionStepStatusPreparing EvmWalletActionStepStatus = "preparing"
	EvmWalletActionStepStatusQueued    EvmWalletActionStepStatus = "queued"
	EvmWalletActionStepStatusPending   EvmWalletActionStepStatus = "pending"
	EvmWalletActionStepStatusRetrying  EvmWalletActionStepStatus = "retrying"
	EvmWalletActionStepStatusConfirmed EvmWalletActionStepStatus = "confirmed"
	EvmWalletActionStepStatusRejected  EvmWalletActionStepStatus = "rejected"
	EvmWalletActionStepStatusReverted  EvmWalletActionStepStatus = "reverted"
	EvmWalletActionStepStatusReplaced  EvmWalletActionStepStatus = "replaced"
	EvmWalletActionStepStatusAbandoned EvmWalletActionStepStatus = "abandoned"
)

// Asset metadata for an earn vault position.
type EarnAsset struct {
	// Token contract address.
	Address string `json:"address" api:"required"`
	// Number of decimals for the asset (e.g. 6 for USDC).
	Decimals int64 `json:"decimals" api:"required"`
	// Lowercase token symbol (e.g. "usdc").
	Symbol string `json:"symbol" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Decimals    respjson.Field
		Symbol      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnAsset) RawJSON() string { return r.JSON.raw }
func (r *EarnAsset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for an earn deposit action.
type EarnDepositActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// Underlying asset token address.
	AssetAddress string `json:"asset_address" api:"required"`
	// CAIP-2 chain identifier.
	Caip2 string `json:"caip2" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Base-unit amount of asset deposited (e.g. "1500000").
	RawAmount string `json:"raw_amount" api:"required"`
	// Vault shares received in base units. Populated after on-chain confirmation.
	ShareAmount string `json:"share_amount" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "earn_deposit".
	Type EarnDepositActionResponseType `json:"type" api:"required"`
	// ERC-4626 vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// The vault ID.
	VaultID string `json:"vault_id" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// Human-readable decimal amount of asset deposited (e.g. "1.5"). Only present when
	// the token is known in the asset registry.
	Amount string `json:"amount"`
	// Asset identifier (e.g. "usdc", "eth"). Only present when the token is known in
	// the asset registry.
	Asset string `json:"asset"`
	// Number of decimals for the underlying asset (e.g. 6 for USDC, 18 for ETH). Only
	// present when the token is known in the asset registry.
	Decimals int64 `json:"decimals"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AssetAddress  respjson.Field
		Caip2         respjson.Field
		CreatedAt     respjson.Field
		RawAmount     respjson.Field
		ShareAmount   respjson.Field
		Status        respjson.Field
		Type          respjson.Field
		VaultAddress  respjson.Field
		VaultID       respjson.Field
		WalletID      respjson.Field
		Amount        respjson.Field
		Asset         respjson.Field
		Decimals      respjson.Field
		FailureReason respjson.Field
		ReferenceID   respjson.Field
		Steps         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnDepositActionResponse) RawJSON() string { return r.JSON.raw }
func (r *EarnDepositActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EarnDepositActionResponseType string

const (
	EarnDepositActionResponseTypeEarnDeposit EarnDepositActionResponseType = "earn_deposit"
)

// Input for depositing assets into an ERC-4626 vault. Exactly one of `amount` or
// `raw_amount` must be provided.
//
// The property VaultID is required.
type EarnDepositRequestBody struct {
	// The ID of the vault to deposit into.
	VaultID string `json:"vault_id" api:"required"`
	// Human-readable decimal amount to deposit (e.g. "1.5" for 1.5 USDC). Exactly one
	// of `amount` or `raw_amount` must be provided.
	Amount param.Opt[string] `json:"amount,omitzero"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce param.Opt[WalletActionNonce] `json:"nonce,omitzero"`
	// Amount in smallest unit to deposit (e.g. "1500000" for 1.5 USDC with 6
	// decimals). Exactly one of `amount` or `raw_amount` must be provided.
	RawAmount param.Opt[string] `json:"raw_amount,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	paramObj
}

func (r EarnDepositRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow EarnDepositRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EarnDepositRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for an earn fee collect action.
type EarnFeeCollectActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// Underlying asset token address.
	AssetAddress string `json:"asset_address" api:"required"`
	// CAIP-2 chain identifier.
	Caip2 string `json:"caip2" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Base-unit amount of fees collected (e.g. "1500000"). Populated after on-chain
	// confirmation.
	RawAmount string `json:"raw_amount" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "earn_fee_collect".
	Type EarnFeeCollectActionResponseType `json:"type" api:"required"`
	// ERC-4626 vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// The vault ID.
	VaultID string `json:"vault_id" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// Human-readable decimal amount of fees collected (e.g. "1.5"). Omitted when the
	// token is not in the asset registry. Null while the action is pending; populated
	// after on-chain confirmation.
	Amount string `json:"amount" api:"nullable"`
	// Asset identifier (e.g. "usdc", "eth"). Only present when the token is known in
	// the asset registry.
	Asset string `json:"asset"`
	// Number of decimals for the underlying asset (e.g. 6 for USDC, 18 for ETH). Only
	// present when the token is known in the asset registry.
	Decimals int64 `json:"decimals"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AssetAddress  respjson.Field
		Caip2         respjson.Field
		CreatedAt     respjson.Field
		RawAmount     respjson.Field
		Status        respjson.Field
		Type          respjson.Field
		VaultAddress  respjson.Field
		VaultID       respjson.Field
		WalletID      respjson.Field
		Amount        respjson.Field
		Asset         respjson.Field
		Decimals      respjson.Field
		FailureReason respjson.Field
		ReferenceID   respjson.Field
		Steps         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnFeeCollectActionResponse) RawJSON() string { return r.JSON.raw }
func (r *EarnFeeCollectActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EarnFeeCollectActionResponseType string

const (
	EarnFeeCollectActionResponseTypeEarnFeeCollect EarnFeeCollectActionResponseType = "earn_fee_collect"
)

// Response for an earn incentive claim action.
type EarnIncentiveClaimActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// EVM chain name (e.g. "tempo", "base").
	Chain string `json:"chain" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Claimed reward tokens. Populated after the preparation step fetches from Merkl.
	Rewards []EarnIncetiveClaimRewardEntry `json:"rewards" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "earn_incentive_claim".
	Type EarnIncentiveClaimActionResponseType `json:"type" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		Chain         respjson.Field
		CreatedAt     respjson.Field
		Rewards       respjson.Field
		Status        respjson.Field
		Type          respjson.Field
		WalletID      respjson.Field
		FailureReason respjson.Field
		ReferenceID   respjson.Field
		Steps         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnIncentiveClaimActionResponse) RawJSON() string { return r.JSON.raw }
func (r *EarnIncentiveClaimActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EarnIncentiveClaimActionResponseType string

const (
	EarnIncentiveClaimActionResponseTypeEarnIncentiveClaim EarnIncentiveClaimActionResponseType = "earn_incentive_claim"
)

// Input for claiming incentive rewards.
//
// The property Chain is required.
type EarnIncentiveClaimRequestBody struct {
	// The blockchain network on which to perform the incentive claim. Supported chains
	// include: 'tempo', 'ethereum', 'base', 'arbitrum', 'polygon', 'solana', and more,
	// along with their respective testnets.
	Chain string `json:"chain" api:"required"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce param.Opt[WalletActionNonce] `json:"nonce,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	paramObj
}

func (r EarnIncentiveClaimRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow EarnIncentiveClaimRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EarnIncentiveClaimRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A reward token with claimed and unclaimed amounts.
type EarnIncentiveRewardEntry struct {
	// Total amount already claimed, in smallest unit.
	AmountClaimed string `json:"amount_claimed" api:"required"`
	// Amount available to claim on-chain but not yet claimed, in smallest unit.
	AmountUnclaimed string `json:"amount_unclaimed" api:"required"`
	// Address of the reward token.
	TokenAddress string `json:"token_address" api:"required"`
	// Symbol of the reward token (e.g. "MORPHO").
	TokenSymbol string `json:"token_symbol" api:"required"`
	// Number of decimals for the reward token.
	TokenDecimals int64 `json:"token_decimals"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AmountClaimed   respjson.Field
		AmountUnclaimed respjson.Field
		TokenAddress    respjson.Field
		TokenSymbol     respjson.Field
		TokenDecimals   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnIncentiveRewardEntry) RawJSON() string { return r.JSON.raw }
func (r *EarnIncentiveRewardEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// All incentive rewards for a wallet, with claimed and unclaimed amounts per
// token.
type EarnIncentiveRewardsResponse struct {
	// Reward tokens with their claimed and unclaimed amounts.
	Rewards []EarnIncentiveRewardEntry `json:"rewards" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Rewards     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnIncentiveRewardsResponse) RawJSON() string { return r.JSON.raw }
func (r *EarnIncentiveRewardsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A specific reward token and amount associated with an earn incentive claim.
type EarnIncetiveClaimRewardEntry struct {
	// Claimable amount in base units.
	Amount string `json:"amount" api:"required"`
	// Address of the reward token.
	TokenAddress string `json:"token_address" api:"required"`
	// Symbol of the reward token (e.g. "MORPHO").
	TokenSymbol string `json:"token_symbol" api:"required"`
	// Number of decimal places for the reward token.
	TokenDecimals int64 `json:"token_decimals"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		TokenAddress  respjson.Field
		TokenSymbol   respjson.Field
		TokenDecimals respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnIncetiveClaimRewardEntry) RawJSON() string { return r.JSON.raw }
func (r *EarnIncetiveClaimRewardEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An APY allocation within a vault position.
type EarnPositionApyAllocation struct {
	// Net APY in basis points, rounded to the nearest integer.
	ApyBps int64 `json:"apy_bps" api:"required"`
	// Allocated assets in the smallest unit of the underlying asset.
	AssetsInVault string `json:"assets_in_vault" api:"required"`
	// Whether an APY allocation earns the base or boosted rate.
	//
	// Any of "boost", "base".
	Type EarnPositionApyType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApyBps        respjson.Field
		AssetsInVault respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnPositionApyAllocation) RawJSON() string { return r.JSON.raw }
func (r *EarnPositionApyAllocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether an APY allocation earns the base or boosted rate.
type EarnPositionApyType string

const (
	EarnPositionApyTypeBoost EarnPositionApyType = "boost"
	EarnPositionApyTypeBase  EarnPositionApyType = "base"
)

// Response for an earn withdraw action.
type EarnWithdrawActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// Underlying asset token address.
	AssetAddress string `json:"asset_address" api:"required"`
	// CAIP-2 chain identifier.
	Caip2 string `json:"caip2" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Base-unit amount of asset withdrawn (e.g. "1500000").
	RawAmount string `json:"raw_amount" api:"required"`
	// Vault shares burned in base units. Populated after on-chain confirmation.
	ShareAmount string `json:"share_amount" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "earn_withdraw".
	Type EarnWithdrawActionResponseType `json:"type" api:"required"`
	// ERC-4626 vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// The vault ID.
	VaultID string `json:"vault_id" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// Human-readable decimal amount of asset withdrawn (e.g. "1.5"). Only present when
	// the token is known in the asset registry.
	Amount string `json:"amount"`
	// Asset identifier (e.g. "usdc", "eth"). Only present when the token is known in
	// the asset registry.
	Asset string `json:"asset"`
	// Number of decimals for the underlying asset (e.g. 6 for USDC, 18 for ETH). Only
	// present when the token is known in the asset registry.
	Decimals int64 `json:"decimals"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AssetAddress  respjson.Field
		Caip2         respjson.Field
		CreatedAt     respjson.Field
		RawAmount     respjson.Field
		ShareAmount   respjson.Field
		Status        respjson.Field
		Type          respjson.Field
		VaultAddress  respjson.Field
		VaultID       respjson.Field
		WalletID      respjson.Field
		Amount        respjson.Field
		Asset         respjson.Field
		Decimals      respjson.Field
		FailureReason respjson.Field
		ReferenceID   respjson.Field
		Steps         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EarnWithdrawActionResponse) RawJSON() string { return r.JSON.raw }
func (r *EarnWithdrawActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EarnWithdrawActionResponseType string

const (
	EarnWithdrawActionResponseTypeEarnWithdraw EarnWithdrawActionResponseType = "earn_withdraw"
)

// Input for withdrawing assets from an ERC-4626 vault. Exactly one of `amount` or
// `raw_amount` must be provided.
//
// The property VaultID is required.
type EarnWithdrawRequestBody struct {
	// The ID of the vault to withdraw from.
	VaultID string `json:"vault_id" api:"required"`
	// Human-readable decimal amount to withdraw (e.g. "1.5" for 1.5 USDC). Exactly one
	// of `amount` or `raw_amount` must be provided.
	Amount param.Opt[string] `json:"amount,omitzero"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce param.Opt[WalletActionNonce] `json:"nonce,omitzero"`
	// Amount in smallest unit to withdraw (e.g. "1500000" for 1.5 USDC with 6
	// decimals). Exactly one of `amount` or `raw_amount` must be provided.
	RawAmount param.Opt[string] `json:"raw_amount,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	paramObj
}

func (r EarnWithdrawRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow EarnWithdrawRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EarnWithdrawRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A wallet's position in an earn vault.
type EthereumEarnPositionResponse struct {
	// Asset metadata for an earn vault position.
	Asset EarnAsset `json:"asset" api:"required"`
	// Current asset value in the vault (realtime from ERC-4626), in smallest unit.
	AssetsInVault string `json:"assets_in_vault" api:"required"`
	// Current vault shares held (realtime from ERC-4626).
	SharesInVault string `json:"shares_in_vault" api:"required"`
	// Total amount deposited into the vault, in smallest unit.
	TotalDeposited string `json:"total_deposited" api:"required"`
	// Total amount withdrawn from the vault, in smallest unit.
	TotalWithdrawn string `json:"total_withdrawn" api:"required"`
	// Vault APY allocations by origin, returned together with apy_bps when available.
	ApyAllocation []EarnPositionApyAllocation `json:"apy_allocation"`
	// Wallet-specific net APY in basis points, rounded to the nearest integer.
	// Returned together with apy_allocation when available.
	ApyBps int64 `json:"apy_bps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asset          respjson.Field
		AssetsInVault  respjson.Field
		SharesInVault  respjson.Field
		TotalDeposited respjson.Field
		TotalWithdrawn respjson.Field
		ApyAllocation  respjson.Field
		ApyBps         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumEarnPositionResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumEarnPositionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// EthereumEarnVaultDetailsResponseUnion contains all possible properties and
// values from [AaveVaultDetails], [MorphoVaultDetails], [TempoVaultDetails],
// [VedaVaultDetails].
//
// Use the [EthereumEarnVaultDetailsResponseUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type EthereumEarnVaultDetailsResponseUnion struct {
	ID                 string  `json:"id"`
	AdminWalletAddress string  `json:"admin_wallet_address"`
	AdminWalletID      string  `json:"admin_wallet_id"`
	AppApy             float64 `json:"app_apy"`
	// This field is from variant [AaveVaultDetails].
	Asset EarnAsset `json:"asset"`
	// This field is from variant [AaveVaultDetails].
	AvailableFees         string  `json:"available_fees"`
	AvailableLiquidityUsd float64 `json:"available_liquidity_usd"`
	Caip2                 string  `json:"caip2"`
	Name                  string  `json:"name"`
	// Any of "aave", "morpho", "tempo", "veda".
	Provider     string  `json:"provider"`
	TvlUsd       float64 `json:"tvl_usd"`
	UserApy      float64 `json:"user_apy"`
	VaultAddress string  `json:"vault_address"`
	// This field is from variant [MorphoVaultDetails].
	TotalRewardsApr float64 `json:"total_rewards_apr"`
	JSON            struct {
		ID                    respjson.Field
		AdminWalletAddress    respjson.Field
		AdminWalletID         respjson.Field
		AppApy                respjson.Field
		Asset                 respjson.Field
		AvailableFees         respjson.Field
		AvailableLiquidityUsd respjson.Field
		Caip2                 respjson.Field
		Name                  respjson.Field
		Provider              respjson.Field
		TvlUsd                respjson.Field
		UserApy               respjson.Field
		VaultAddress          respjson.Field
		TotalRewardsApr       respjson.Field
		raw                   string
	} `json:"-"`
}

// anyEthereumEarnVaultDetailsResponse is implemented by each variant of
// [EthereumEarnVaultDetailsResponseUnion] to add type safety for the return type
// of [EthereumEarnVaultDetailsResponseUnion.AsAny]
type anyEthereumEarnVaultDetailsResponse interface {
	implEthereumEarnVaultDetailsResponseUnion()
}

func (AaveVaultDetails) implEthereumEarnVaultDetailsResponseUnion()   {}
func (MorphoVaultDetails) implEthereumEarnVaultDetailsResponseUnion() {}
func (TempoVaultDetails) implEthereumEarnVaultDetailsResponseUnion()  {}
func (VedaVaultDetails) implEthereumEarnVaultDetailsResponseUnion()   {}

// Use the following switch statement to find the correct variant
//
//	switch variant := EthereumEarnVaultDetailsResponseUnion.AsAny().(type) {
//	case privyclient.AaveVaultDetails:
//	case privyclient.MorphoVaultDetails:
//	case privyclient.TempoVaultDetails:
//	case privyclient.VedaVaultDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u EthereumEarnVaultDetailsResponseUnion) AsAny() anyEthereumEarnVaultDetailsResponse {
	switch u.Provider {
	case "aave":
		return u.AsAave()
	case "morpho":
		return u.AsMorpho()
	case "tempo":
		return u.AsTempo()
	case "veda":
		return u.AsVeda()
	}
	return nil
}

func (u EthereumEarnVaultDetailsResponseUnion) AsAave() (v AaveVaultDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u EthereumEarnVaultDetailsResponseUnion) AsMorpho() (v MorphoVaultDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u EthereumEarnVaultDetailsResponseUnion) AsTempo() (v TempoVaultDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u EthereumEarnVaultDetailsResponseUnion) AsVeda() (v VedaVaultDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u EthereumEarnVaultDetailsResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *EthereumEarnVaultDetailsResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// External provider that fills an external transaction step.
type ExternalTransactionStepProvider string

const (
	ExternalTransactionStepProviderRelay       ExternalTransactionStepProvider = "relay"
	ExternalTransactionStepProviderTempoRoutes ExternalTransactionStepProvider = "tempo_routes"
	ExternalTransactionStepProviderBridge      ExternalTransactionStepProvider = "bridge"
)

// A wallet action step representing a cross-chain/cross-asset fill by an external
// provider.
type ExternalTransactionWalletActionStep struct {
	// External provider that fills an external transaction step.
	Provider ExternalTransactionStepProvider `json:"provider" api:"required"`
	// Status of an external transaction step in a wallet action.
	//
	// Any of "preparing", "queued", "pending", "confirmed", "rejected", "failed".
	Status ExternalTransactionWalletActionStepStatus `json:"status" api:"required"`
	// Any of "external_transaction".
	Type ExternalTransactionWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider      respjson.Field
		Status        respjson.Field
		Type          respjson.Field
		FailureReason respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExternalTransactionWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *ExternalTransactionWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ExternalTransactionWalletActionStepType string

const (
	ExternalTransactionWalletActionStepTypeExternalTransaction ExternalTransactionWalletActionStepType = "external_transaction"
)

// Status of an external transaction step in a wallet action.
type ExternalTransactionWalletActionStepStatus string

const (
	ExternalTransactionWalletActionStepStatusPreparing ExternalTransactionWalletActionStepStatus = "preparing"
	ExternalTransactionWalletActionStepStatusQueued    ExternalTransactionWalletActionStepStatus = "queued"
	ExternalTransactionWalletActionStepStatusPending   ExternalTransactionWalletActionStepStatus = "pending"
	ExternalTransactionWalletActionStepStatusConfirmed ExternalTransactionWalletActionStepStatus = "confirmed"
	ExternalTransactionWalletActionStepStatusRejected  ExternalTransactionWalletActionStepStatus = "rejected"
	ExternalTransactionWalletActionStepStatusFailed    ExternalTransactionWalletActionStepStatus = "failed"
)

// A description of why a wallet action (or a step within a wallet action) failed.
type FailureReason struct {
	// Human-readable failure message.
	Message string `json:"message" api:"required"`
	// Additional error details, if available.
	Details any `json:"details"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Details     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FailureReason) RawJSON() string { return r.JSON.raw }
func (r *FailureReason) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Vault details for a Morpho earn vault.
type MorphoVaultDetails struct {
	// Vault identifier.
	ID string `json:"id" api:"required"`
	// EVM address of the vault admin wallet.
	AdminWalletAddress string `json:"admin_wallet_address" api:"required"`
	// Privy wallet ID of the vault admin.
	AdminWalletID string `json:"admin_wallet_id" api:"required"`
	// Annual percentage yield earned by the app from vault fees, in basis points.
	AppApy float64 `json:"app_apy" api:"required"`
	// Asset metadata for an earn vault position.
	Asset EarnAsset `json:"asset" api:"required"`
	// Available liquidity in USD.
	AvailableLiquidityUsd float64 `json:"available_liquidity_usd" api:"required"`
	// CAIP-2 chain identifier (e.g. "eip155:4217" for Tempo, "eip155:8453" for Base).
	Caip2 string `json:"caip2" api:"required"`
	// Human-readable vault name from the yield provider.
	Name string `json:"name" api:"required"`
	// Any of "morpho".
	Provider MorphoVaultDetailsProvider `json:"provider" api:"required"`
	// Total rewards annual percentage rate in basis points.
	TotalRewardsApr float64 `json:"total_rewards_apr" api:"required"`
	// Total value locked in USD.
	TvlUsd float64 `json:"tvl_usd" api:"required"`
	// Annual percentage yield available to the user, after fees and excluding rewards,
	// in basis points (e.g. 500 for 5%). 1 basis point = 0.01%.
	UserApy float64 `json:"user_apy" api:"required"`
	// Onchain vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AdminWalletAddress    respjson.Field
		AdminWalletID         respjson.Field
		AppApy                respjson.Field
		Asset                 respjson.Field
		AvailableLiquidityUsd respjson.Field
		Caip2                 respjson.Field
		Name                  respjson.Field
		Provider              respjson.Field
		TotalRewardsApr       respjson.Field
		TvlUsd                respjson.Field
		UserApy               respjson.Field
		VaultAddress          respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MorphoVaultDetails) RawJSON() string { return r.JSON.raw }
func (r *MorphoVaultDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MorphoVaultDetailsProvider string

const (
	MorphoVaultDetailsProviderMorpho MorphoVaultDetailsProvider = "morpho"
)

// A payout wallet action. Crypto is sent on-chain to a liquidation address that
// offramps to the destination bank account.
type PayoutResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The destination bank account for a payout.
	Destination PayoutDestinationResp `json:"destination" api:"required"`
	// A developer fee as a percentage string from 0 up to (not including) 100, e.g.
	// "1.5" for 1.5%.
	DeveloperFeePercent DeveloperFeePercent `json:"developer_fee_percent" api:"required"`
	// The Privy API environment.
	//
	// Any of "sandbox", "production".
	Environment Environment `json:"environment" api:"required"`
	// Supported fiat orchestration providers.
	//
	// Any of "bridge".
	Provider OrchestrationProvider `json:"provider" api:"required"`
	// The source crypto asset, chain, and amount for a payout.
	Source PayoutSourceResp `json:"source" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "payout".
	Type PayoutResponseType `json:"type" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Destination         respjson.Field
		DeveloperFeePercent respjson.Field
		Environment         respjson.Field
		Provider            respjson.Field
		Source              respjson.Field
		Status              respjson.Field
		Type                respjson.Field
		WalletID            respjson.Field
		FailureReason       respjson.Field
		ReferenceID         respjson.Field
		Steps               respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PayoutResponse) RawJSON() string { return r.JSON.raw }
func (r *PayoutResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PayoutResponseType string

const (
	PayoutResponseTypePayout PayoutResponseType = "payout"
)

// A wallet action step consisting of an SVM (Solana) transaction.
type SvmTransactionWalletActionStep struct {
	// CAIP-2 chain identifier for the Solana network.
	Caip2 string `json:"caip2" api:"required"`
	// Status of an SVM step in a wallet action.
	//
	// Any of "preparing", "queued", "pending", "confirmed", "rejected", "reverted",
	// "failed".
	Status SvmWalletActionStepStatus `json:"status" api:"required"`
	// The Solana transaction signature (base58-encoded). Null until broadcast.
	TransactionSignature string `json:"transaction_signature" api:"required"`
	// Any of "svm_transaction".
	Type SvmTransactionWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Whether this step has reached on-chain finality. Absent until finality is
	// confirmed.
	Finalized bool `json:"finalized"`
	// A monetary value with its currency denomination.
	GasCreditsCharged CurrencyAmount `json:"gas_credits_charged" api:"nullable"`
	// Deprecated, use `gas_credits_charged` instead; gas credits charged in USD for
	// this step, if sponsored, as a decimal string.
	//
	// Deprecated: deprecated
	GasCreditsChargedUsd string `json:"gas_credits_charged_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2                respjson.Field
		Status               respjson.Field
		TransactionSignature respjson.Field
		Type                 respjson.Field
		FailureReason        respjson.Field
		Finalized            respjson.Field
		GasCreditsCharged    respjson.Field
		GasCreditsChargedUsd respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SvmTransactionWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *SvmTransactionWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SvmTransactionWalletActionStepType string

const (
	SvmTransactionWalletActionStepTypeSvmTransaction SvmTransactionWalletActionStepType = "svm_transaction"
)

// Status of an SVM step in a wallet action.
type SvmWalletActionStepStatus string

const (
	SvmWalletActionStepStatusPreparing SvmWalletActionStepStatus = "preparing"
	SvmWalletActionStepStatusQueued    SvmWalletActionStepStatus = "queued"
	SvmWalletActionStepStatusPending   SvmWalletActionStepStatus = "pending"
	SvmWalletActionStepStatusConfirmed SvmWalletActionStepStatus = "confirmed"
	SvmWalletActionStepStatusRejected  SvmWalletActionStepStatus = "rejected"
	SvmWalletActionStepStatusReverted  SvmWalletActionStepStatus = "reverted"
	SvmWalletActionStepStatusFailed    SvmWalletActionStepStatus = "failed"
)

// Response for a swap action.
type SwapActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// CAIP-2 chain identifier for the swap.
	Caip2 string `json:"caip2" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Exact base-unit amount of input token. Populated after on-chain confirmation.
	InputAmount string `json:"input_amount" api:"required"`
	// Token address or "native" for the token being sold.
	InputToken string `json:"input_token" api:"required"`
	// Exact base-unit amount of output token. Populated after on-chain confirmation.
	OutputAmount string `json:"output_amount" api:"required"`
	// Token address or "native" for the token being bought.
	OutputToken string `json:"output_token" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "swap".
	Type SwapActionResponseType `json:"type" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// Recipient address for the swap. Present for newly created swaps; may be absent
	// for older swap actions.
	DestinationAddress string `json:"destination_address"`
	// Destination chain CAIP-2 identifier. Present for cross-chain swaps.
	DestinationCaip2 string `json:"destination_caip2"`
	// Estimated fee breakdown from the provider quote. Only present for cross-chain
	// swaps. Populated after on-chain confirmation.
	EstimatedFees []FeeLineItemUnion `json:"estimated_fees" api:"nullable"`
	// Gas cost for a blockchain action. Includes both raw base-unit amount and a
	// human-readable decimal string, plus the gas token symbol.
	EstimatedGas Gas `json:"estimated_gas" api:"nullable"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Actual fees paid for the swap. Populated after on-chain confirmation. Only
	// present for cross-chain swaps.
	Fees []FeeLineItemUnion `json:"fees" api:"nullable"`
	// Gas cost for a blockchain action. Includes both raw base-unit amount and a
	// human-readable decimal string, plus the gas token symbol.
	Gas Gas `json:"gas" api:"nullable"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Caip2              respjson.Field
		CreatedAt          respjson.Field
		InputAmount        respjson.Field
		InputToken         respjson.Field
		OutputAmount       respjson.Field
		OutputToken        respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		WalletID           respjson.Field
		DestinationAddress respjson.Field
		DestinationCaip2   respjson.Field
		EstimatedFees      respjson.Field
		EstimatedGas       respjson.Field
		FailureReason      respjson.Field
		Fees               respjson.Field
		Gas                respjson.Field
		ReferenceID        respjson.Field
		Steps              respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SwapActionResponse) RawJSON() string { return r.JSON.raw }
func (r *SwapActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SwapActionResponseType string

const (
	SwapActionResponseTypeSwap SwapActionResponseType = "swap"
)

// A wallet action step consisting of a TVM (Tron) transaction.
type TvmTransactionWalletActionStep struct {
	// CAIP-2 chain identifier for the Tron network.
	Caip2 string `json:"caip2" api:"required"`
	// Status of a TVM (Tron) step in a wallet action.
	//
	// Any of "preparing", "queued", "pending", "confirmed", "rejected", "reverted",
	// "failed".
	Status TvmWalletActionStepStatus `json:"status" api:"required"`
	// The Tron transaction ID. Null until broadcast.
	TransactionID string `json:"transaction_id" api:"required"`
	// Any of "tvm_transaction".
	Type TvmTransactionWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// A monetary value with its currency denomination.
	GasCreditsCharged CurrencyAmount `json:"gas_credits_charged" api:"nullable"`
	// Deprecated, use `gas_credits_charged` instead; gas credits charged in USD for
	// this step, if sponsored, as a decimal string.
	//
	// Deprecated: deprecated
	GasCreditsChargedUsd string `json:"gas_credits_charged_usd" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2                respjson.Field
		Status               respjson.Field
		TransactionID        respjson.Field
		Type                 respjson.Field
		FailureReason        respjson.Field
		GasCreditsCharged    respjson.Field
		GasCreditsChargedUsd respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TvmTransactionWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *TvmTransactionWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TvmTransactionWalletActionStepType string

const (
	TvmTransactionWalletActionStepTypeTvmTransaction TvmTransactionWalletActionStepType = "tvm_transaction"
)

// Status of a TVM (Tron) step in a wallet action.
type TvmWalletActionStepStatus string

const (
	TvmWalletActionStepStatusPreparing TvmWalletActionStepStatus = "preparing"
	TvmWalletActionStepStatusQueued    TvmWalletActionStepStatus = "queued"
	TvmWalletActionStepStatusPending   TvmWalletActionStepStatus = "pending"
	TvmWalletActionStepStatusConfirmed TvmWalletActionStepStatus = "confirmed"
	TvmWalletActionStepStatusRejected  TvmWalletActionStepStatus = "rejected"
	TvmWalletActionStepStatusReverted  TvmWalletActionStepStatus = "reverted"
	TvmWalletActionStepStatusFailed    TvmWalletActionStepStatus = "failed"
)

// Vault details for a Tempo earn vault.
type TempoVaultDetails struct {
	// Vault identifier.
	ID string `json:"id" api:"required"`
	// EVM address of the vault admin wallet.
	AdminWalletAddress string `json:"admin_wallet_address" api:"required"`
	// Privy wallet ID of the vault admin, or null when the Tempo vault admin is not
	// Privy-managed.
	AdminWalletID string `json:"admin_wallet_id" api:"required"`
	// Annual percentage yield earned by the app from vault fees, in basis points.
	AppApy float64 `json:"app_apy" api:"required"`
	// Asset metadata for an earn vault position.
	Asset EarnAsset `json:"asset" api:"required"`
	// Available liquidity in USD.
	AvailableLiquidityUsd float64 `json:"available_liquidity_usd" api:"required"`
	// CAIP-2 chain identifier (e.g. "eip155:4217" for Tempo, "eip155:8453" for Base).
	Caip2 string `json:"caip2" api:"required"`
	// Human-readable vault name from the yield provider.
	Name string `json:"name" api:"required"`
	// Any of "tempo".
	Provider TempoVaultDetailsProvider `json:"provider" api:"required"`
	// Total value locked in USD.
	TvlUsd float64 `json:"tvl_usd" api:"required"`
	// Annual percentage yield available to the user, after fees and excluding rewards,
	// in basis points (e.g. 500 for 5%). 1 basis point = 0.01%.
	UserApy float64 `json:"user_apy" api:"required"`
	// Onchain vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AdminWalletAddress    respjson.Field
		AdminWalletID         respjson.Field
		AppApy                respjson.Field
		Asset                 respjson.Field
		AvailableLiquidityUsd respjson.Field
		Caip2                 respjson.Field
		Name                  respjson.Field
		Provider              respjson.Field
		TvlUsd                respjson.Field
		UserApy               respjson.Field
		VaultAddress          respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TempoVaultDetails) RawJSON() string { return r.JSON.raw }
func (r *TempoVaultDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TempoVaultDetailsProvider string

const (
	TempoVaultDetailsProviderTempo TempoVaultDetailsProvider = "tempo"
)

// A wallet action step representing a Tempo Zone settlement on its parent chain.
type TempoZoneSettlementWalletActionStep struct {
	// CAIP-2 identifier of the Tempo parent chain, or null when unavailable.
	Caip2 string `json:"caip2" api:"required"`
	// Status of an external transaction step in a wallet action.
	//
	// Any of "preparing", "queued", "pending", "confirmed", "rejected", "failed".
	Status ExternalTransactionWalletActionStepStatus `json:"status" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	TransactionHash Hex `json:"transaction_hash" api:"required"`
	// Any of "tempo_zone_settlement".
	Type TempoZoneSettlementWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2           respjson.Field
		Status          respjson.Field
		TransactionHash respjson.Field
		Type            respjson.Field
		FailureReason   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TempoZoneSettlementWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *TempoZoneSettlementWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TempoZoneSettlementWalletActionStepType string

const (
	TempoZoneSettlementWalletActionStepTypeTempoZoneSettlement TempoZoneSettlementWalletActionStepType = "tempo_zone_settlement"
)

type TmmfChain = string

type TmmfCurrency = string

type TmmfDecimalAmount = string

// A tokenized money market fund (tMMF) deposit.
type TmmfDepositActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the provider expects the order to settle, as an ISO 8601 date-time (e.g.
	// `2026-11-05T21:00:00Z`), or null until it reports one.
	ExpectedSettlementDate string `json:"expected_settlement_date" api:"required"`
	// The provider's fees for a tMMF order, in the currency it settles in: the deposit
	// asset for a deposit, the withdraw asset for a withdrawal.
	Fee TmmfOrderFee `json:"fee" api:"required"`
	// NAV per share in USD the provider reports for the order, as a decimal string
	// (e.g. `1.0005`), or null until it reports one.
	NavUsd string `json:"nav_usd" api:"required"`
	// How a tMMF order fills: `secondary` from the provider pool in minutes, or
	// `primary` at the next NAV strike.
	//
	// Any of "primary", "secondary".
	OrderType TmmfOrderType `json:"order_type" api:"required"`
	// An amount of fund shares a tMMF order sends or receives.
	Received WisdomTreeSettlementFundAmount `json:"received" api:"required"`
	// An amount of the currency a tMMF deposit sends.
	Requested WisdomTreeSettlementDepositAssetAmount `json:"requested" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "tmmf_deposit".
	Type TmmfDepositActionResponseType `json:"type" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		CreatedAt              respjson.Field
		ExpectedSettlementDate respjson.Field
		Fee                    respjson.Field
		NavUsd                 respjson.Field
		OrderType              respjson.Field
		Received               respjson.Field
		Requested              respjson.Field
		Status                 respjson.Field
		Type                   respjson.Field
		WalletID               respjson.Field
		FailureReason          respjson.Field
		ReferenceID            respjson.Field
		Steps                  respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfDepositActionResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfDepositActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TmmfDepositActionResponseType string

const (
	TmmfDepositActionResponseTypeTmmfDeposit TmmfDepositActionResponseType = "tmmf_deposit"
)

// Request body for buying tMMF shares with a currency the wallet holds.
//
// The properties Amount, Chain, DepositAsset, Fund, OrderType are required.
type TmmfDepositRequestBody struct {
	// A positive decimal amount in the asset's standard unit, e.g. "1000.00".
	Amount TmmfDecimalAmount `json:"amount" api:"required"`
	// Chain the fund is held on, e.g. "ethereum_sepolia".
	Chain TmmfChain `json:"chain" api:"required"`
	// Currency symbol, e.g. "USDC". Case-insensitive.
	DepositAsset TmmfCurrency `json:"deposit_asset" api:"required"`
	// Fund ticker, e.g. "WTGXX". Case-insensitive.
	Fund TmmfFund `json:"fund" api:"required"`
	// How a tMMF order fills: `secondary` from the provider pool in minutes, or
	// `primary` at the next NAV strike.
	//
	// Any of "primary", "secondary".
	OrderType TmmfOrderType `json:"order_type,omitzero" api:"required"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce param.Opt[WalletActionNonce] `json:"nonce,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment,omitzero"`
	paramObj
}

func (r TmmfDepositRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow TmmfDepositRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TmmfDepositRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TmmfFund = string

// A tMMF fund's latest NAV, yields, and expense ratios. Fields read from the
// provider are null when that call fails.
type TmmfFundResponse struct {
	// Net expense ratio as a decimal, e.g. "0.0025" for 0.25%, or null without one or
	// when the provider call fails.
	ExpenseRatio string `json:"expense_ratio" api:"required"`
	// Fund ticker, e.g. "WTGXX". Case-insensitive.
	Fund TmmfFund `json:"fund" api:"required"`
	// The fund's total assets under management in USD, as a decimal string. Null
	// without a chain, or when the provider reports none.
	FundAssetsUsd string `json:"fund_assets_usd" api:"required"`
	// Expense ratio before fee waivers as a decimal, or null without one or when the
	// provider call fails.
	GrossExpenseRatio string `json:"gross_expense_ratio" api:"required"`
	// Smallest USD amount a purchase must pay. Sales have no minimum.
	MinimumOrderUsd string `json:"minimum_order_usd" api:"required"`
	// Publication date of the NAV, e.g. "2026-09-25", or null without one or when the
	// provider call fails.
	NavDate string `json:"nav_date" api:"required"`
	// Latest published NAV per share in USD, or null when the provider call fails.
	NavUsd string `json:"nav_usd" api:"required"`
	// The fund provider.
	Provider TmmfProvider `json:"provider" api:"required"`
	// A yield the provider published for a fund, and its date.
	SevenDayEffectiveYield TmmfFundYield `json:"seven_day_effective_yield" api:"required"`
	// A yield the provider published for a fund, and its date.
	SevenDayYield TmmfFundYield `json:"seven_day_yield" api:"required"`
	// The provider's trade terms for the fund on a chain, for each market.
	TradeTerms TmmfFundTradeTerms `json:"trade_terms" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpenseRatio           respjson.Field
		Fund                   respjson.Field
		FundAssetsUsd          respjson.Field
		GrossExpenseRatio      respjson.Field
		MinimumOrderUsd        respjson.Field
		NavDate                respjson.Field
		NavUsd                 respjson.Field
		Provider               respjson.Field
		SevenDayEffectiveYield respjson.Field
		SevenDayYield          respjson.Field
		TradeTerms             respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfFundResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfFundResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The provider's trade terms for the fund on a chain, for each market.
type TmmfFundTradeTerms struct {
	// The provider's trade terms for each side of a trade in one market.
	Primary TmmfMarketTradeTerms `json:"primary" api:"required"`
	// The provider's trade terms for each side of a trade in one market.
	Secondary TmmfMarketTradeTerms `json:"secondary" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Primary     respjson.Field
		Secondary   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfFundTradeTerms) RawJSON() string { return r.JSON.raw }
func (r *TmmfFundTradeTerms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A yield the provider published for a fund, and its date.
type TmmfFundYield struct {
	// Date of the yield, e.g. "2026-10-29".
	Date string `json:"date" api:"required"`
	// The yield as a decimal, e.g. "0.0374" for 3.74%.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfFundYield) RawJSON() string { return r.JSON.raw }
func (r *TmmfFundYield) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The provider's trade terms for each side of a trade in one market.
type TmmfMarketTradeTerms struct {
	// The provider's fee and share price for one side of a trade, in USDC.
	Deposit TmmfTradeTerms `json:"deposit" api:"required"`
	// The provider's fee and share price for one side of a trade, in USDC.
	Withdraw TmmfTradeTerms `json:"withdraw" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Deposit     respjson.Field
		Withdraw    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfMarketTradeTerms) RawJSON() string { return r.JSON.raw }
func (r *TmmfMarketTradeTerms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TmmfOrderActionResponseUnion contains all possible properties and values from
// [TmmfDepositActionResponse], [TmmfWithdrawActionResponse].
//
// Use the [TmmfOrderActionResponseUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TmmfOrderActionResponseUnion struct {
	ID                     string    `json:"id"`
	CreatedAt              time.Time `json:"created_at"`
	ExpectedSettlementDate string    `json:"expected_settlement_date"`
	// This field is from variant [TmmfDepositActionResponse].
	Fee    TmmfOrderFee `json:"fee"`
	NavUsd string       `json:"nav_usd"`
	// This field is from variant [TmmfDepositActionResponse].
	OrderType TmmfOrderType `json:"order_type"`
	// This field is a union of [WisdomTreeSettlementFundAmount],
	// [WisdomTreeSettlementWithdrawAssetAmount]
	Received TmmfOrderActionResponseUnionReceived `json:"received"`
	// This field is a union of [WisdomTreeSettlementDepositAssetAmount],
	// [WisdomTreeSettlementFundAmount]
	Requested TmmfOrderActionResponseUnionRequested `json:"requested"`
	// This field is from variant [TmmfDepositActionResponse].
	Status WalletActionStatus `json:"status"`
	// Any of "tmmf_deposit", "tmmf_withdraw".
	Type     string `json:"type"`
	WalletID string `json:"wallet_id"`
	// This field is from variant [TmmfDepositActionResponse].
	FailureReason FailureReason           `json:"failure_reason"`
	ReferenceID   string                  `json:"reference_id"`
	Steps         []WalletActionStepUnion `json:"steps"`
	JSON          struct {
		ID                     respjson.Field
		CreatedAt              respjson.Field
		ExpectedSettlementDate respjson.Field
		Fee                    respjson.Field
		NavUsd                 respjson.Field
		OrderType              respjson.Field
		Received               respjson.Field
		Requested              respjson.Field
		Status                 respjson.Field
		Type                   respjson.Field
		WalletID               respjson.Field
		FailureReason          respjson.Field
		ReferenceID            respjson.Field
		Steps                  respjson.Field
		raw                    string
	} `json:"-"`
}

// anyTmmfOrderActionResponse is implemented by each variant of
// [TmmfOrderActionResponseUnion] to add type safety for the return type of
// [TmmfOrderActionResponseUnion.AsAny]
type anyTmmfOrderActionResponse interface {
	implTmmfOrderActionResponseUnion()
}

func (TmmfDepositActionResponse) implTmmfOrderActionResponseUnion()  {}
func (TmmfWithdrawActionResponse) implTmmfOrderActionResponseUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TmmfOrderActionResponseUnion.AsAny().(type) {
//	case privyclient.TmmfDepositActionResponse:
//	case privyclient.TmmfWithdrawActionResponse:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TmmfOrderActionResponseUnion) AsAny() anyTmmfOrderActionResponse {
	switch u.Type {
	case "tmmf_deposit":
		return u.AsTmmfDeposit()
	case "tmmf_withdraw":
		return u.AsTmmfWithdraw()
	}
	return nil
}

func (u TmmfOrderActionResponseUnion) AsTmmfDeposit() (v TmmfDepositActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TmmfOrderActionResponseUnion) AsTmmfWithdraw() (v TmmfWithdrawActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TmmfOrderActionResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *TmmfOrderActionResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TmmfOrderActionResponseUnionReceived is an implicit subunion of
// [TmmfOrderActionResponseUnion]. TmmfOrderActionResponseUnionReceived provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TmmfOrderActionResponseUnion].
type TmmfOrderActionResponseUnionReceived struct {
	// This field is from variant [WisdomTreeSettlementFundAmount].
	Amount TmmfDecimalAmount `json:"amount"`
	// This field is from variant [WisdomTreeSettlementFundAmount].
	Fund TmmfFund `json:"fund"`
	// This field is from variant [WisdomTreeSettlementWithdrawAssetAmount].
	WithdrawAsset TmmfCurrency `json:"withdraw_asset"`
	JSON          struct {
		Amount        respjson.Field
		Fund          respjson.Field
		WithdrawAsset respjson.Field
		raw           string
	} `json:"-"`
}

func (r *TmmfOrderActionResponseUnionReceived) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TmmfOrderActionResponseUnionRequested is an implicit subunion of
// [TmmfOrderActionResponseUnion]. TmmfOrderActionResponseUnionRequested provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [TmmfOrderActionResponseUnion].
type TmmfOrderActionResponseUnionRequested struct {
	// This field is from variant [WisdomTreeSettlementDepositAssetAmount].
	Amount TmmfDecimalAmount `json:"amount"`
	// This field is from variant [WisdomTreeSettlementDepositAssetAmount].
	DepositAsset TmmfCurrency `json:"deposit_asset"`
	// This field is from variant [WisdomTreeSettlementFundAmount].
	Fund TmmfFund `json:"fund"`
	JSON struct {
		Amount       respjson.Field
		DepositAsset respjson.Field
		Fund         respjson.Field
		raw          string
	} `json:"-"`
}

func (r *TmmfOrderActionResponseUnionRequested) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The provider's fees for a tMMF order, in the currency it settles in: the deposit
// asset for a deposit, the withdraw asset for a withdrawal.
type TmmfOrderFee struct {
	// A non-negative decimal amount in the asset's standard unit, e.g. "0.50".
	Amount string `json:"amount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfOrderFee) RawJSON() string { return r.JSON.raw }
func (r *TmmfOrderFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How a tMMF order fills: `secondary` from the provider pool in minutes, or
// `primary` at the next NAV strike.
type TmmfOrderType string

const (
	TmmfOrderTypePrimary   TmmfOrderType = "primary"
	TmmfOrderTypeSecondary TmmfOrderType = "secondary"
)

// A wallet's position in one fund on one chain. Fields read from the provider are
// null when that call fails.
type TmmfPosition struct {
	// Chain the fund is held on, e.g. "ethereum_sepolia".
	Chain TmmfChain `json:"chain" api:"required"`
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment" api:"required"`
	// Fund ticker, e.g. "WTGXX". Case-insensitive.
	Fund TmmfFund `json:"fund" api:"required"`
	// Publication date of the NAV, e.g. "2026-09-25", or null without one or when the
	// provider call fails.
	NavDate string `json:"nav_date" api:"required"`
	// Latest published NAV per share in USD, or null when the provider call fails.
	NavUsd string `json:"nav_usd" api:"required"`
	// Accrued, undistributed income in USD that is not yet spendable, or null when the
	// provider call fails.
	PendingDividendsUsd string `json:"pending_dividends_usd" api:"required"`
	// Wallet actions for purchases and redemptions that are still pending.
	PendingOrders []TmmfOrderActionResponseUnion `json:"pending_orders" api:"required"`
	// Start date of the open accrual period, e.g. "2026-09-01", or null without one or
	// when the provider call fails.
	PendingSince string `json:"pending_since" api:"required"`
	// The fund provider.
	Provider TmmfProvider `json:"provider" api:"required"`
	// `shares` valued at `nav_usd`, or null when the provider call fails.
	ShareValueUsd string `json:"share_value_usd" api:"required"`
	// Fund shares held on-chain by the wallet.
	Shares string `json:"shares" api:"required"`
	// Estimated share value plus available pending dividends, excluding settlement
	// currency and in-transit assets; null without NAV.
	TotalPositionValueUsd string `json:"total_position_value_usd" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chain                 respjson.Field
		Environment           respjson.Field
		Fund                  respjson.Field
		NavDate               respjson.Field
		NavUsd                respjson.Field
		PendingDividendsUsd   respjson.Field
		PendingOrders         respjson.Field
		PendingSince          respjson.Field
		Provider              respjson.Field
		ShareValueUsd         respjson.Field
		Shares                respjson.Field
		TotalPositionValueUsd respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfPosition) RawJSON() string { return r.JSON.raw }
func (r *TmmfPosition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page of a wallet's tMMF positions for all providers: one per fund and chain
// the wallet is registered for.
type TmmfPositionResponse struct {
	// Cursor of the next page of positions, or null on the last page.
	NextCursor string `json:"next_cursor" api:"required"`
	// A page of the wallet's positions, one per registered fund and chain.
	Positions []TmmfPosition `json:"positions" api:"required"`
	// ID of the Privy wallet holding the positions.
	WalletID string `json:"wallet_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NextCursor  respjson.Field
		Positions   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfPositionResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfPositionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The fund provider.
type TmmfProvider string

const (
	TmmfProviderWisdomtree TmmfProvider = "wisdomtree"
)

// A registered wallet's status with its tMMF provider, read live from the
// provider.
type TmmfProviderWalletStatus string

const (
	TmmfProviderWalletStatusCreated     TmmfProviderWalletStatus = "created"
	TmmfProviderWalletStatusApproved    TmmfProviderWalletStatus = "approved"
	TmmfProviderWalletStatusRejected    TmmfProviderWalletStatus = "rejected"
	TmmfProviderWalletStatusDeactivated TmmfProviderWalletStatus = "deactivated"
)

// Request body for registering a wallet with a tMMF provider for the wallet's
// user, e.g. an organization.
//
// The properties Chain, Provider are required.
type TmmfRegisterRequestBody struct {
	// Chain the fund is held on, e.g. "ethereum_sepolia".
	Chain TmmfChain `json:"chain" api:"required"`
	// The fund provider.
	Provider TmmfProvider `json:"provider,omitzero" api:"required"`
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment,omitzero"`
	paramObj
}

func (r TmmfRegisterRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow TmmfRegisterRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TmmfRegisterRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A user's registration status with a tMMF provider, read live from the provider.
type TmmfRegistrationStatus string

const (
	TmmfRegistrationStatusPending        TmmfRegistrationStatus = "pending"
	TmmfRegistrationStatusActionRequired TmmfRegistrationStatus = "action_required"
	TmmfRegistrationStatusApproved       TmmfRegistrationStatus = "approved"
	TmmfRegistrationStatusRejected       TmmfRegistrationStatus = "rejected"
	TmmfRegistrationStatusSuspended      TmmfRegistrationStatus = "suspended"
)

// The provider's fee and share price for one side of a trade, in USDC.
type TmmfTradeTerms struct {
	// The fee in basis points, e.g. "25" for 0.25%.
	FeeBps string `json:"fee_bps" api:"required"`
	// The current price of a fund share in USDC, as a decimal string.
	Rate string `json:"rate" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FeeBps      respjson.Field
		Rate        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfTradeTerms) RawJSON() string { return r.JSON.raw }
func (r *TmmfTradeTerms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A user's registration with one tMMF provider.
type TmmfUserRegistration struct {
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment" api:"required"`
	// The fund provider.
	Provider TmmfProvider `json:"provider" api:"required"`
	// A user's registration status with a tMMF provider, read live from the provider.
	Status TmmfRegistrationStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Environment respjson.Field
		Provider    respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfUserRegistration) RawJSON() string { return r.JSON.raw }
func (r *TmmfUserRegistration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A user's registration with each tMMF provider, and the wallets registered for
// each.
type TmmfUserResponse struct {
	// ID of the Privy user, which can be an organization.
	UserID string `json:"user_id" api:"required"`
	// The user's registrations with tMMF providers.
	UserRegistrations []TmmfUserRegistration `json:"user_registrations" api:"required"`
	// A page of wallets registered for the user with tMMF providers.
	WalletRegistrations []TmmfUserWalletResponse `json:"wallet_registrations" api:"required"`
	// Cursor of the next page of wallet registrations, or null on the last page.
	WalletsNextCursor string `json:"wallets_next_cursor" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		UserID              respjson.Field
		UserRegistrations   respjson.Field
		WalletRegistrations respjson.Field
		WalletsNextCursor   respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfUserResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfUserResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A wallet registered for a user with a provider on one chain.
type TmmfUserWalletResponse struct {
	// Blockchain address of the registered wallet.
	Address string `json:"address" api:"required"`
	// Chain the fund is held on, e.g. "ethereum_sepolia".
	Chain TmmfChain `json:"chain" api:"required"`
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment" api:"required"`
	// The fund provider.
	Provider TmmfProvider `json:"provider" api:"required"`
	// A registered wallet's status with its tMMF provider, read live from the
	// provider.
	Status TmmfProviderWalletStatus `json:"status" api:"required"`
	// ID of the registered Privy wallet.
	WalletID string `json:"wallet_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Chain       respjson.Field
		Environment respjson.Field
		Provider    respjson.Field
		Status      respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfUserWalletResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfUserWalletResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Privy wallet registered for a user with one tMMF provider on one chain.
type TmmfWalletResponse struct {
	// Blockchain address of the registered wallet.
	Address string `json:"address" api:"required"`
	// Chain the fund is held on, e.g. "ethereum_sepolia".
	Chain TmmfChain `json:"chain" api:"required"`
	// Unix timestamp in milliseconds when the wallet registration was created.
	CreatedAt int64 `json:"created_at" api:"required"`
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment" api:"required"`
	// The fund provider.
	Provider TmmfProvider `json:"provider" api:"required"`
	// A registered wallet's status with its tMMF provider, read live from the
	// provider.
	Status TmmfProviderWalletStatus `json:"status" api:"required"`
	// Unix timestamp in milliseconds when the wallet registration was last updated.
	UpdatedAt int64 `json:"updated_at" api:"required"`
	// ID of the Privy user the wallet is registered for.
	UserID string `json:"user_id" api:"required"`
	// ID of the Privy wallet registered to trade and hold fund shares.
	WalletID string `json:"wallet_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Chain       respjson.Field
		CreatedAt   respjson.Field
		Environment respjson.Field
		Provider    respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		UserID      respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfWalletResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfWalletResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A tokenized money market fund (tMMF) withdrawal.
type TmmfWithdrawActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the provider expects the order to settle, as an ISO 8601 date-time (e.g.
	// `2026-11-05T21:00:00Z`), or null until it reports one.
	ExpectedSettlementDate string `json:"expected_settlement_date" api:"required"`
	// The provider's fees for a tMMF order, in the currency it settles in: the deposit
	// asset for a deposit, the withdraw asset for a withdrawal.
	Fee TmmfOrderFee `json:"fee" api:"required"`
	// NAV per share in USD the provider reports for the order, as a decimal string
	// (e.g. `1.0005`), or null until it reports one.
	NavUsd string `json:"nav_usd" api:"required"`
	// How a tMMF order fills: `secondary` from the provider pool in minutes, or
	// `primary` at the next NAV strike.
	//
	// Any of "primary", "secondary".
	OrderType TmmfOrderType `json:"order_type" api:"required"`
	// An amount of the currency a tMMF withdrawal receives.
	Received WisdomTreeSettlementWithdrawAssetAmount `json:"received" api:"required"`
	// An amount of fund shares a tMMF order sends or receives.
	Requested WisdomTreeSettlementFundAmount `json:"requested" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "tmmf_withdraw".
	Type TmmfWithdrawActionResponseType `json:"type" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		CreatedAt              respjson.Field
		ExpectedSettlementDate respjson.Field
		Fee                    respjson.Field
		NavUsd                 respjson.Field
		OrderType              respjson.Field
		Received               respjson.Field
		Requested              respjson.Field
		Status                 respjson.Field
		Type                   respjson.Field
		WalletID               respjson.Field
		FailureReason          respjson.Field
		ReferenceID            respjson.Field
		Steps                  respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TmmfWithdrawActionResponse) RawJSON() string { return r.JSON.raw }
func (r *TmmfWithdrawActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TmmfWithdrawActionResponseType string

const (
	TmmfWithdrawActionResponseTypeTmmfWithdraw TmmfWithdrawActionResponseType = "tmmf_withdraw"
)

// Request body for redeeming tMMF shares the wallet holds.
//
// The properties Chain, Fund, OrderType, Shares, WithdrawAsset are required.
type TmmfWithdrawRequestBody struct {
	// Chain the fund is held on, e.g. "ethereum_sepolia".
	Chain TmmfChain `json:"chain" api:"required"`
	// Fund ticker, e.g. "WTGXX". Case-insensitive.
	Fund TmmfFund `json:"fund" api:"required"`
	// How a tMMF order fills: `secondary` from the provider pool in minutes, or
	// `primary` at the next NAV strike.
	//
	// Any of "primary", "secondary".
	OrderType TmmfOrderType `json:"order_type,omitzero" api:"required"`
	// A positive decimal amount in the asset's standard unit, e.g. "1000.00".
	Shares TmmfDecimalAmount `json:"shares" api:"required"`
	// Currency symbol, e.g. "USDC". Case-insensitive.
	WithdrawAsset TmmfCurrency `json:"withdraw_asset" api:"required"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce param.Opt[WalletActionNonce] `json:"nonce,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	// Provider environment (production or sandbox).
	//
	// Any of "production", "sandbox".
	Environment KyxEnvironment `json:"environment,omitzero"`
	paramObj
}

func (r TmmfWithdrawRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow TmmfWithdrawRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TmmfWithdrawRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a transfer action.
type TransferActionResponse struct {
	// The ID of the wallet action.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the wallet action was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Recipient address.
	DestinationAddress string `json:"destination_address" api:"required"`
	// Amount received on the destination chain. For exact_output cross-chain
	// transfers, set at creation (the guaranteed exact amount). For exact_input
	// cross-chain transfers, null until fill confirmation.
	DestinationAmount string `json:"destination_amount" api:"required"`
	// Chain name (e.g. "tempo", "base").
	SourceChain string `json:"source_chain" api:"required"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// Any of "transfer".
	Type TransferActionResponseType `json:"type" api:"required"`
	// The ID of the wallet involved in the action.
	WalletID string `json:"wallet_id" api:"required"`
	// Whether the amount refers to the input token or output token.
	//
	// Any of "exact_input", "exact_output".
	AmountType AmountType `json:"amount_type"`
	// Destination asset for cross-asset transfers. Omitted for same-asset transfers.
	DestinationAsset string `json:"destination_asset"`
	// Destination chain for cross-chain transfers. Omitted for same-chain transfers.
	DestinationChain string `json:"destination_chain"`
	// Estimated fee breakdown from the provider quote. Only present for cross-chain or
	// cross-asset transfers. Populated after on-chain confirmation.
	EstimatedFees []FeeLineItemUnion `json:"estimated_fees" api:"nullable"`
	// Gas cost for a blockchain action. Includes both raw base-unit amount and a
	// human-readable decimal string, plus the gas token symbol.
	EstimatedGas Gas `json:"estimated_gas" api:"nullable"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// Actual fees paid for the transfer. Populated after on-chain confirmation. Only
	// present for cross-chain transfers.
	Fees []FeeLineItemUnion `json:"fees" api:"nullable"`
	// Gas cost for a blockchain action. Includes both raw base-unit amount and a
	// human-readable decimal string, plus the gas token symbol.
	Gas Gas `json:"gas" api:"nullable"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID string `json:"reference_id" api:"nullable"`
	// Decimal amount sent on the source chain (e.g. "1.5"). For exact_output
	// cross-chain transfers, null until fill confirmation.
	SourceAmount string `json:"source_amount"`
	// Asset identifier (e.g. "usdc", "eth"). Present when the transfer was initiated
	// with a named asset; omitted for custom-token transfers.
	SourceAsset string `json:"source_asset"`
	// Token contract address (EVM) or mint address (Solana). Present when the transfer
	// was initiated with `asset_address`.
	SourceAssetAddress string `json:"source_asset_address"`
	// Number of decimals for the transferred token. Present when the transfer was
	// initiated with `asset_address` and the decimals were resolved on-chain.
	SourceAssetDecimals int64 `json:"source_asset_decimals"`
	// The steps of the wallet action. Only returned if `?include=steps` is provided.
	Steps []WalletActionStepUnion `json:"steps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		DestinationAddress  respjson.Field
		DestinationAmount   respjson.Field
		SourceChain         respjson.Field
		Status              respjson.Field
		Type                respjson.Field
		WalletID            respjson.Field
		AmountType          respjson.Field
		DestinationAsset    respjson.Field
		DestinationChain    respjson.Field
		EstimatedFees       respjson.Field
		EstimatedGas        respjson.Field
		FailureReason       respjson.Field
		Fees                respjson.Field
		Gas                 respjson.Field
		ReferenceID         respjson.Field
		SourceAmount        respjson.Field
		SourceAsset         respjson.Field
		SourceAssetAddress  respjson.Field
		SourceAssetDecimals respjson.Field
		Steps               respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferActionResponse) RawJSON() string { return r.JSON.raw }
func (r *TransferActionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransferActionResponseType string

const (
	TransferActionResponseTypeTransfer TransferActionResponseType = "transfer"
)

// Vault details for a Veda (BoringVault) earn vault.
type VedaVaultDetails struct {
	// Vault identifier.
	ID string `json:"id" api:"required"`
	// EVM address of the vault admin wallet.
	AdminWalletAddress string `json:"admin_wallet_address" api:"required"`
	// Privy wallet ID of the vault admin.
	AdminWalletID string `json:"admin_wallet_id" api:"required"`
	// Annual percentage yield earned by the app from vault fees, in basis points.
	AppApy float64 `json:"app_apy" api:"required"`
	// Asset metadata for an earn vault position.
	Asset EarnAsset `json:"asset" api:"required"`
	// Available liquidity in USD.
	AvailableLiquidityUsd float64 `json:"available_liquidity_usd" api:"required"`
	// CAIP-2 chain identifier (e.g. "eip155:4217" for Tempo, "eip155:8453" for Base).
	Caip2 string `json:"caip2" api:"required"`
	// Human-readable vault name from the yield provider.
	Name string `json:"name" api:"required"`
	// Any of "veda".
	Provider VedaVaultDetailsProvider `json:"provider" api:"required"`
	// Total value locked in USD.
	TvlUsd float64 `json:"tvl_usd" api:"required"`
	// Annual percentage yield available to the user, after fees and excluding rewards,
	// in basis points (e.g. 500 for 5%). 1 basis point = 0.01%.
	UserApy float64 `json:"user_apy" api:"required"`
	// Onchain vault contract address.
	VaultAddress string `json:"vault_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AdminWalletAddress    respjson.Field
		AdminWalletID         respjson.Field
		AppApy                respjson.Field
		Asset                 respjson.Field
		AvailableLiquidityUsd respjson.Field
		Caip2                 respjson.Field
		Name                  respjson.Field
		Provider              respjson.Field
		TvlUsd                respjson.Field
		UserApy               respjson.Field
		VaultAddress          respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VedaVaultDetails) RawJSON() string { return r.JSON.raw }
func (r *VedaVaultDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VedaVaultDetailsProvider string

const (
	VedaVaultDetailsProviderVeda VedaVaultDetailsProvider = "veda"
)

// Expandable relations to include on a wallet action response.
type WalletActionInclude string

const (
	WalletActionIncludeSteps WalletActionInclude = "steps"
)

// WalletActionResponseUnion contains all possible properties and values from
// [SwapActionResponse], [TransferActionResponse], [EarnDepositActionResponse],
// [EarnWithdrawActionResponse], [EarnIncentiveClaimActionResponse],
// [EarnFeeCollectActionResponse], [PayoutResponse], [TmmfDepositActionResponse],
// [TmmfWithdrawActionResponse].
//
// Use the [WalletActionResponseUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletActionResponseUnion struct {
	ID        string    `json:"id"`
	Caip2     string    `json:"caip2"`
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [SwapActionResponse].
	InputAmount string `json:"input_amount"`
	// This field is from variant [SwapActionResponse].
	InputToken string `json:"input_token"`
	// This field is from variant [SwapActionResponse].
	OutputAmount string `json:"output_amount"`
	// This field is from variant [SwapActionResponse].
	OutputToken string `json:"output_token"`
	// This field is from variant [SwapActionResponse].
	Status WalletActionStatus `json:"status"`
	// Any of "swap", "transfer", "earn_deposit", "earn_withdraw",
	// "earn_incentive_claim", "earn_fee_collect", "payout", "tmmf_deposit",
	// "tmmf_withdraw".
	Type               string `json:"type"`
	WalletID           string `json:"wallet_id"`
	DestinationAddress string `json:"destination_address"`
	// This field is from variant [SwapActionResponse].
	DestinationCaip2 string             `json:"destination_caip2"`
	EstimatedFees    []FeeLineItemUnion `json:"estimated_fees"`
	// This field is from variant [SwapActionResponse].
	EstimatedGas Gas `json:"estimated_gas"`
	// This field is from variant [SwapActionResponse].
	FailureReason FailureReason      `json:"failure_reason"`
	Fees          []FeeLineItemUnion `json:"fees"`
	// This field is from variant [SwapActionResponse].
	Gas         Gas                     `json:"gas"`
	ReferenceID string                  `json:"reference_id"`
	Steps       []WalletActionStepUnion `json:"steps"`
	// This field is from variant [TransferActionResponse].
	DestinationAmount string `json:"destination_amount"`
	// This field is from variant [TransferActionResponse].
	SourceChain string `json:"source_chain"`
	// This field is from variant [TransferActionResponse].
	AmountType AmountType `json:"amount_type"`
	// This field is from variant [TransferActionResponse].
	DestinationAsset string `json:"destination_asset"`
	// This field is from variant [TransferActionResponse].
	DestinationChain string `json:"destination_chain"`
	// This field is from variant [TransferActionResponse].
	SourceAmount string `json:"source_amount"`
	// This field is from variant [TransferActionResponse].
	SourceAsset string `json:"source_asset"`
	// This field is from variant [TransferActionResponse].
	SourceAssetAddress string `json:"source_asset_address"`
	// This field is from variant [TransferActionResponse].
	SourceAssetDecimals int64  `json:"source_asset_decimals"`
	AssetAddress        string `json:"asset_address"`
	RawAmount           string `json:"raw_amount"`
	ShareAmount         string `json:"share_amount"`
	VaultAddress        string `json:"vault_address"`
	VaultID             string `json:"vault_id"`
	Amount              string `json:"amount"`
	Asset               string `json:"asset"`
	Decimals            int64  `json:"decimals"`
	// This field is from variant [EarnIncentiveClaimActionResponse].
	Chain string `json:"chain"`
	// This field is from variant [EarnIncentiveClaimActionResponse].
	Rewards []EarnIncetiveClaimRewardEntry `json:"rewards"`
	// This field is from variant [PayoutResponse].
	Destination PayoutDestinationResp `json:"destination"`
	// This field is from variant [PayoutResponse].
	DeveloperFeePercent DeveloperFeePercent `json:"developer_fee_percent"`
	// This field is from variant [PayoutResponse].
	Environment Environment `json:"environment"`
	// This field is from variant [PayoutResponse].
	Provider OrchestrationProvider `json:"provider"`
	// This field is from variant [PayoutResponse].
	Source                 PayoutSourceResp `json:"source"`
	ExpectedSettlementDate string           `json:"expected_settlement_date"`
	// This field is from variant [TmmfDepositActionResponse].
	Fee    TmmfOrderFee `json:"fee"`
	NavUsd string       `json:"nav_usd"`
	// This field is from variant [TmmfDepositActionResponse].
	OrderType TmmfOrderType `json:"order_type"`
	// This field is a union of [WisdomTreeSettlementFundAmount],
	// [WisdomTreeSettlementWithdrawAssetAmount]
	Received WalletActionResponseUnionReceived `json:"received"`
	// This field is a union of [WisdomTreeSettlementDepositAssetAmount],
	// [WisdomTreeSettlementFundAmount]
	Requested WalletActionResponseUnionRequested `json:"requested"`
	JSON      struct {
		ID                     respjson.Field
		Caip2                  respjson.Field
		CreatedAt              respjson.Field
		InputAmount            respjson.Field
		InputToken             respjson.Field
		OutputAmount           respjson.Field
		OutputToken            respjson.Field
		Status                 respjson.Field
		Type                   respjson.Field
		WalletID               respjson.Field
		DestinationAddress     respjson.Field
		DestinationCaip2       respjson.Field
		EstimatedFees          respjson.Field
		EstimatedGas           respjson.Field
		FailureReason          respjson.Field
		Fees                   respjson.Field
		Gas                    respjson.Field
		ReferenceID            respjson.Field
		Steps                  respjson.Field
		DestinationAmount      respjson.Field
		SourceChain            respjson.Field
		AmountType             respjson.Field
		DestinationAsset       respjson.Field
		DestinationChain       respjson.Field
		SourceAmount           respjson.Field
		SourceAsset            respjson.Field
		SourceAssetAddress     respjson.Field
		SourceAssetDecimals    respjson.Field
		AssetAddress           respjson.Field
		RawAmount              respjson.Field
		ShareAmount            respjson.Field
		VaultAddress           respjson.Field
		VaultID                respjson.Field
		Amount                 respjson.Field
		Asset                  respjson.Field
		Decimals               respjson.Field
		Chain                  respjson.Field
		Rewards                respjson.Field
		Destination            respjson.Field
		DeveloperFeePercent    respjson.Field
		Environment            respjson.Field
		Provider               respjson.Field
		Source                 respjson.Field
		ExpectedSettlementDate respjson.Field
		Fee                    respjson.Field
		NavUsd                 respjson.Field
		OrderType              respjson.Field
		Received               respjson.Field
		Requested              respjson.Field
		raw                    string
	} `json:"-"`
}

// anyWalletActionResponse is implemented by each variant of
// [WalletActionResponseUnion] to add type safety for the return type of
// [WalletActionResponseUnion.AsAny]
type anyWalletActionResponse interface {
	implWalletActionResponseUnion()
}

func (SwapActionResponse) implWalletActionResponseUnion()               {}
func (TransferActionResponse) implWalletActionResponseUnion()           {}
func (EarnDepositActionResponse) implWalletActionResponseUnion()        {}
func (EarnWithdrawActionResponse) implWalletActionResponseUnion()       {}
func (EarnIncentiveClaimActionResponse) implWalletActionResponseUnion() {}
func (EarnFeeCollectActionResponse) implWalletActionResponseUnion()     {}
func (PayoutResponse) implWalletActionResponseUnion()                   {}
func (TmmfDepositActionResponse) implWalletActionResponseUnion()        {}
func (TmmfWithdrawActionResponse) implWalletActionResponseUnion()       {}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletActionResponseUnion.AsAny().(type) {
//	case privyclient.SwapActionResponse:
//	case privyclient.TransferActionResponse:
//	case privyclient.EarnDepositActionResponse:
//	case privyclient.EarnWithdrawActionResponse:
//	case privyclient.EarnIncentiveClaimActionResponse:
//	case privyclient.EarnFeeCollectActionResponse:
//	case privyclient.PayoutResponse:
//	case privyclient.TmmfDepositActionResponse:
//	case privyclient.TmmfWithdrawActionResponse:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletActionResponseUnion) AsAny() anyWalletActionResponse {
	switch u.Type {
	case "swap":
		return u.AsSwap()
	case "transfer":
		return u.AsTransfer()
	case "earn_deposit":
		return u.AsEarnDeposit()
	case "earn_withdraw":
		return u.AsEarnWithdraw()
	case "earn_incentive_claim":
		return u.AsEarnIncentiveClaim()
	case "earn_fee_collect":
		return u.AsEarnFeeCollect()
	case "payout":
		return u.AsPayout()
	case "tmmf_deposit":
		return u.AsTmmfDeposit()
	case "tmmf_withdraw":
		return u.AsTmmfWithdraw()
	}
	return nil
}

func (u WalletActionResponseUnion) AsSwap() (v SwapActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsTransfer() (v TransferActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsEarnDeposit() (v EarnDepositActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsEarnWithdraw() (v EarnWithdrawActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsEarnIncentiveClaim() (v EarnIncentiveClaimActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsEarnFeeCollect() (v EarnFeeCollectActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsPayout() (v PayoutResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsTmmfDeposit() (v TmmfDepositActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionResponseUnion) AsTmmfWithdraw() (v TmmfWithdrawActionResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletActionResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletActionResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletActionResponseUnionReceived is an implicit subunion of
// [WalletActionResponseUnion]. WalletActionResponseUnionReceived provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletActionResponseUnion].
type WalletActionResponseUnionReceived struct {
	// This field is from variant [WisdomTreeSettlementFundAmount].
	Amount TmmfDecimalAmount `json:"amount"`
	// This field is from variant [WisdomTreeSettlementFundAmount].
	Fund TmmfFund `json:"fund"`
	// This field is from variant [WisdomTreeSettlementWithdrawAssetAmount].
	WithdrawAsset TmmfCurrency `json:"withdraw_asset"`
	JSON          struct {
		Amount        respjson.Field
		Fund          respjson.Field
		WithdrawAsset respjson.Field
		raw           string
	} `json:"-"`
}

func (r *WalletActionResponseUnionReceived) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletActionResponseUnionRequested is an implicit subunion of
// [WalletActionResponseUnion]. WalletActionResponseUnionRequested provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletActionResponseUnion].
type WalletActionResponseUnionRequested struct {
	// This field is from variant [WisdomTreeSettlementDepositAssetAmount].
	Amount TmmfDecimalAmount `json:"amount"`
	// This field is from variant [WisdomTreeSettlementDepositAssetAmount].
	DepositAsset TmmfCurrency `json:"deposit_asset"`
	// This field is from variant [WisdomTreeSettlementFundAmount].
	Fund TmmfFund `json:"fund"`
	JSON struct {
		Amount       respjson.Field
		DepositAsset respjson.Field
		Fund         respjson.Field
		raw          string
	} `json:"-"`
}

func (r *WalletActionResponseUnionRequested) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of a wallet action.
type WalletActionStatus string

const (
	WalletActionStatusPending   WalletActionStatus = "pending"
	WalletActionStatusSucceeded WalletActionStatus = "succeeded"
	WalletActionStatusRejected  WalletActionStatus = "rejected"
	WalletActionStatusFailed    WalletActionStatus = "failed"
)

// WalletActionStepUnion contains all possible properties and values from
// [EvmTransactionWalletActionStep], [EvmUserOperationWalletActionStep],
// [SvmTransactionWalletActionStep], [TvmTransactionWalletActionStep],
// [ExternalTransactionWalletActionStep], [CustodianTransactionWalletActionStep],
// [TempoZoneSettlementWalletActionStep], [WisdomTreeSettlementWalletActionStep].
//
// Use the [WalletActionStepUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletActionStepUnion struct {
	Caip2           string `json:"caip2"`
	Status          string `json:"status"`
	TransactionHash string `json:"transaction_hash"`
	// Any of "evm_transaction", "evm_user_operation", "svm_transaction",
	// "tvm_transaction", "external_transaction", "custodian_transaction",
	// "tempo_zone_settlement", "wisdomtree_settlement".
	Type string `json:"type"`
	// This field is from variant [EvmTransactionWalletActionStep].
	FailureReason FailureReason `json:"failure_reason"`
	Finalized     bool          `json:"finalized"`
	// This field is from variant [EvmTransactionWalletActionStep].
	GasCreditsCharged    CurrencyAmount `json:"gas_credits_charged"`
	GasCreditsChargedUsd string         `json:"gas_credits_charged_usd"`
	// This field is from variant [EvmUserOperationWalletActionStep].
	BundleTransactionHash string `json:"bundle_transaction_hash"`
	// This field is from variant [EvmUserOperationWalletActionStep].
	EntrypointVersion EvmUserOperationEntrypointVersion `json:"entrypoint_version"`
	// This field is from variant [EvmUserOperationWalletActionStep].
	UserOperationHash string `json:"user_operation_hash"`
	// This field is from variant [SvmTransactionWalletActionStep].
	TransactionSignature string `json:"transaction_signature"`
	// This field is from variant [TvmTransactionWalletActionStep].
	TransactionID string `json:"transaction_id"`
	// This field is from variant [ExternalTransactionWalletActionStep].
	Provider ExternalTransactionStepProvider `json:"provider"`
	// This field is from variant [CustodianTransactionWalletActionStep].
	Custodian string `json:"custodian"`
	// This field is from variant [WisdomTreeSettlementWalletActionStep].
	SettlementTransactionHash string `json:"settlement_transaction_hash"`
	JSON                      struct {
		Caip2                     respjson.Field
		Status                    respjson.Field
		TransactionHash           respjson.Field
		Type                      respjson.Field
		FailureReason             respjson.Field
		Finalized                 respjson.Field
		GasCreditsCharged         respjson.Field
		GasCreditsChargedUsd      respjson.Field
		BundleTransactionHash     respjson.Field
		EntrypointVersion         respjson.Field
		UserOperationHash         respjson.Field
		TransactionSignature      respjson.Field
		TransactionID             respjson.Field
		Provider                  respjson.Field
		Custodian                 respjson.Field
		SettlementTransactionHash respjson.Field
		raw                       string
	} `json:"-"`
}

// anyWalletActionStep is implemented by each variant of [WalletActionStepUnion] to
// add type safety for the return type of [WalletActionStepUnion.AsAny]
type anyWalletActionStep interface {
	implWalletActionStepUnion()
}

func (EvmTransactionWalletActionStep) implWalletActionStepUnion()       {}
func (EvmUserOperationWalletActionStep) implWalletActionStepUnion()     {}
func (SvmTransactionWalletActionStep) implWalletActionStepUnion()       {}
func (TvmTransactionWalletActionStep) implWalletActionStepUnion()       {}
func (ExternalTransactionWalletActionStep) implWalletActionStepUnion()  {}
func (CustodianTransactionWalletActionStep) implWalletActionStepUnion() {}
func (TempoZoneSettlementWalletActionStep) implWalletActionStepUnion()  {}
func (WisdomTreeSettlementWalletActionStep) implWalletActionStepUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletActionStepUnion.AsAny().(type) {
//	case privyclient.EvmTransactionWalletActionStep:
//	case privyclient.EvmUserOperationWalletActionStep:
//	case privyclient.SvmTransactionWalletActionStep:
//	case privyclient.TvmTransactionWalletActionStep:
//	case privyclient.ExternalTransactionWalletActionStep:
//	case privyclient.CustodianTransactionWalletActionStep:
//	case privyclient.TempoZoneSettlementWalletActionStep:
//	case privyclient.WisdomTreeSettlementWalletActionStep:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletActionStepUnion) AsAny() anyWalletActionStep {
	switch u.Type {
	case "evm_transaction":
		return u.AsEvmTransaction()
	case "evm_user_operation":
		return u.AsEvmUserOperation()
	case "svm_transaction":
		return u.AsSvmTransaction()
	case "tvm_transaction":
		return u.AsTvmTransaction()
	case "external_transaction":
		return u.AsExternalTransaction()
	case "custodian_transaction":
		return u.AsCustodianTransaction()
	case "tempo_zone_settlement":
		return u.AsTempoZoneSettlement()
	case "wisdomtree_settlement":
		return u.AsWisdomtreeSettlement()
	}
	return nil
}

func (u WalletActionStepUnion) AsEvmTransaction() (v EvmTransactionWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsEvmUserOperation() (v EvmUserOperationWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsSvmTransaction() (v SvmTransactionWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsTvmTransaction() (v TvmTransactionWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsExternalTransaction() (v ExternalTransactionWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsCustodianTransaction() (v CustodianTransactionWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsTempoZoneSettlement() (v TempoZoneSettlementWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletActionStepUnion) AsWisdomtreeSettlement() (v WisdomTreeSettlementWalletActionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletActionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletActionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type of wallet action
type WalletActionType string

const (
	WalletActionTypeSwap               WalletActionType = "swap"
	WalletActionTypeTransfer           WalletActionType = "transfer"
	WalletActionTypeEarnDeposit        WalletActionType = "earn_deposit"
	WalletActionTypeEarnWithdraw       WalletActionType = "earn_withdraw"
	WalletActionTypeEarnIncentiveClaim WalletActionType = "earn_incentive_claim"
	WalletActionTypeEarnFeeCollect     WalletActionType = "earn_fee_collect"
	WalletActionTypePayout             WalletActionType = "payout"
	WalletActionTypeTmmfDeposit        WalletActionType = "tmmf_deposit"
	WalletActionTypeTmmfWithdraw       WalletActionType = "tmmf_withdraw"
)

// An amount of the currency a tMMF deposit sends.
type WisdomTreeSettlementDepositAssetAmount struct {
	// A positive decimal amount in the asset's standard unit, e.g. "1000.00".
	Amount TmmfDecimalAmount `json:"amount" api:"required"`
	// Currency symbol, e.g. "USDC". Case-insensitive.
	DepositAsset TmmfCurrency `json:"deposit_asset" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount       respjson.Field
		DepositAsset respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WisdomTreeSettlementDepositAssetAmount) RawJSON() string { return r.JSON.raw }
func (r *WisdomTreeSettlementDepositAssetAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An amount of fund shares a tMMF order sends or receives.
type WisdomTreeSettlementFundAmount struct {
	// A positive decimal amount in the asset's standard unit, e.g. "1000.00".
	Amount TmmfDecimalAmount `json:"amount" api:"required"`
	// Fund ticker, e.g. "WTGXX". Case-insensitive.
	Fund TmmfFund `json:"fund" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Fund        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WisdomTreeSettlementFundAmount) RawJSON() string { return r.JSON.raw }
func (r *WisdomTreeSettlementFundAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A wallet action step representing the settlement of a tokenized money market
// fund (tMMF) order by WisdomTree.
type WisdomTreeSettlementWalletActionStep struct {
	// CAIP-2 identifier of the chain the order trades on.
	Caip2 string `json:"caip2" api:"required"`
	// The transaction that delivered the received asset. Null until Privy verifies the
	// settlement.
	SettlementTransactionHash string `json:"settlement_transaction_hash" api:"required"`
	// Status of a WisdomTree settlement step in a wallet action.
	Status WisdomTreeSettlementWalletActionStepStatus `json:"status" api:"required"`
	// Any of "wisdomtree_settlement".
	Type WisdomTreeSettlementWalletActionStepType `json:"type" api:"required"`
	// A description of why a wallet action (or a step within a wallet action) failed.
	FailureReason FailureReason `json:"failure_reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2                     respjson.Field
		SettlementTransactionHash respjson.Field
		Status                    respjson.Field
		Type                      respjson.Field
		FailureReason             respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WisdomTreeSettlementWalletActionStep) RawJSON() string { return r.JSON.raw }
func (r *WisdomTreeSettlementWalletActionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WisdomTreeSettlementWalletActionStepType string

const (
	WisdomTreeSettlementWalletActionStepTypeWisdomtreeSettlement WisdomTreeSettlementWalletActionStepType = "wisdomtree_settlement"
)

// Status of a WisdomTree settlement step in a wallet action.
type WisdomTreeSettlementWalletActionStepStatus string

const (
	WisdomTreeSettlementWalletActionStepStatusPreparing WisdomTreeSettlementWalletActionStepStatus = "preparing"
	WisdomTreeSettlementWalletActionStepStatusQueued    WisdomTreeSettlementWalletActionStepStatus = "queued"
	WisdomTreeSettlementWalletActionStepStatusPending   WisdomTreeSettlementWalletActionStepStatus = "pending"
	WisdomTreeSettlementWalletActionStepStatusConfirmed WisdomTreeSettlementWalletActionStepStatus = "confirmed"
	WisdomTreeSettlementWalletActionStepStatusRejected  WisdomTreeSettlementWalletActionStepStatus = "rejected"
	WisdomTreeSettlementWalletActionStepStatusFailed    WisdomTreeSettlementWalletActionStepStatus = "failed"
)

// An amount of the currency a tMMF withdrawal receives.
type WisdomTreeSettlementWithdrawAssetAmount struct {
	// A positive decimal amount in the asset's standard unit, e.g. "1000.00".
	Amount TmmfDecimalAmount `json:"amount" api:"required"`
	// Currency symbol, e.g. "USDC". Case-insensitive.
	WithdrawAsset TmmfCurrency `json:"withdraw_asset" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		WithdrawAsset respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WisdomTreeSettlementWithdrawAssetAmount) RawJSON() string { return r.JSON.raw }
func (r *WisdomTreeSettlementWithdrawAssetAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletActionGetParams struct {
	// ID of the wallet.
	WalletID string `path:"wallet_id" api:"required" json:"-"`
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Include step-level details in the response.
	//
	// Any of "steps".
	Include WalletActionInclude `query:"include,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WalletActionGetParams]'s query parameters as `url.Values`.
func (r WalletActionGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
