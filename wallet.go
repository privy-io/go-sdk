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
	shimjson "github.com/privy-io/go-sdk/internal/encoding/json"
	"github.com/privy-io/go-sdk/internal/requestconfig"
	"github.com/privy-io/go-sdk/option"
	"github.com/privy-io/go-sdk/packages/pagination"
	"github.com/privy-io/go-sdk/packages/param"
	"github.com/privy-io/go-sdk/packages/respjson"
)

// WalletService contains methods and other services that help with interacting
// with the Privy API API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWalletService] method instead.
type WalletService struct {
	options []option.RequestOption
	// Operations related to wallet actions
	Actions WalletActionService
	// Operations related to wallets
	Balance         WalletBalanceService
	DepositAccounts WalletDepositAccountService
	Earn            WalletEarnService
	Payout          WalletPayoutService
	// Operations for swapping tokens within wallets
	Swap WalletSwapService
	// Operations related to wallets
	Transactions WalletTransactionService
}

// NewWalletService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWalletService(opts ...option.RequestOption) (r WalletService) {
	r = WalletService{}
	r.options = opts
	r.Actions = NewWalletActionService(opts...)
	r.Balance = NewWalletBalanceService(opts...)
	r.DepositAccounts = NewWalletDepositAccountService(opts...)
	r.Earn = NewWalletEarnService(opts...)
	r.Payout = NewWalletPayoutService(opts...)
	r.Swap = NewWalletSwapService(opts...)
	r.Transactions = NewWalletTransactionService(opts...)
	return
}

// Creates a new wallet on the requested chain and for the requested owner.
func (r *WalletService) New(ctx context.Context, params WalletNewParams, opts ...option.RequestOption) (res *Wallet, err error) {
	if !param.IsOmitted(params.PrivyIdempotencyKey) {
		opts = append(opts, option.WithHeader("privy-idempotency-key", fmt.Sprintf("%v", params.PrivyIdempotencyKey.Value)))
	}
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Update a wallet's policies or authorization key configuration.
func (r *WalletService) Update(ctx context.Context, walletID string, params WalletUpdateParams, opts ...option.RequestOption) (res *Wallet, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Get all wallets in your app.
func (r *WalletService) List(ctx context.Context, query WalletListParams, opts ...option.RequestOption) (res *pagination.Cursor[Wallet], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/wallets"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Get all wallets in your app.
func (r *WalletService) ListAutoPaging(ctx context.Context, query WalletListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[Wallet] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Initialize a wallet import. Complete by submitting the import.
func (r *WalletService) InitImport(ctx context.Context, body WalletInitImportParams, opts ...option.RequestOption) (res *WalletInitImportResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets/import/init"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Submit a wallet import request.
func (r *WalletService) SubmitImport(ctx context.Context, body WalletSubmitImportParams, opts ...option.RequestOption) (res *Wallet, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets/import/submit"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Archives a wallet, preventing it from being used in any write or signing
// operations. Archived wallets are hidden from list endpoints by default. Returns
// 404 if the wallet does not exist or is already archived.
func (r *WalletService) Archive(ctx context.Context, walletID string, opts ...option.RequestOption) (res *Wallet, err error) {
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/archive", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Assign a user or organization to a wallet.
func (r *WalletService) AssignEntity(ctx context.Context, walletID string, body WalletAssignEntityParams, opts ...option.RequestOption) (res *WalletEntityAssignmentResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/entity", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Attach one or more automations to a wallet.
func (r *WalletService) AttachAutomations(ctx context.Context, walletID string, params WalletAttachAutomationsParams, opts ...option.RequestOption) (res *WalletAutomationAttachmentListResponse, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/automations/attach", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Exchange a user JWT for a session key authorized to act on the user's wallets.
// Returns the encrypted authorization key and the list of wallets it can access.
func (r *WalletService) AuthenticateWithJwt(ctx context.Context, params WalletAuthenticateWithJwtParams, opts ...option.RequestOption) (res *WalletAuthenticateWithJwtResponseUnion, err error) {
	if !param.IsOmitted(params.MfaToken) {
		opts = append(opts, option.WithHeader("privy-mfa-token", fmt.Sprintf("%v", params.MfaToken.Value)))
	}
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets/authenticate"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Creates multiple wallets in a single request. Each wallet creation is
// independent; failures for one wallet do not affect others. Maximum batch size is
// 100 wallets.
func (r *WalletService) NewBatch(ctx context.Context, body WalletNewBatchParams, opts ...option.RequestOption) (res *WalletBatchCreateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets/batch"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Create one or more wallets associated with a recovery user, so the user can
// later regain wallet access via the linked accounts. Deprecated; prefer the
// standard wallet creation flow combined with a separate recovery setup.
//
// Deprecated: deprecated
func (r *WalletService) NewWalletsWithRecovery(ctx context.Context, body WalletNewWalletsWithRecoveryParams, opts ...option.RequestOption) (res *WalletCreateWalletsWithRecoveryResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets_with_recovery"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Detach one or more automations from a wallet.
func (r *WalletService) DetachAutomations(ctx context.Context, walletID string, params WalletDetachAutomationsParams, opts ...option.RequestOption) (res *WalletAutomationSuccessResponse, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/automations/detach", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Export a wallet's private key
func (r *WalletService) Export(ctx context.Context, walletID string, params WalletExportParams, opts ...option.RequestOption) (res *WalletExportResponseBody, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/export", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get a wallet by wallet ID.
func (r *WalletService) Get(ctx context.Context, walletID string, query WalletGetParams, opts ...option.RequestOption) (res *Wallet, err error) {
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Look up a wallet by its blockchain address. Returns the wallet object if found.
func (r *WalletService) GetWalletByAddress(ctx context.Context, body WalletGetWalletByAddressParams, opts ...option.RequestOption) (res *Wallet, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/wallets/address"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Sign a message with a wallet by wallet ID.
func (r *WalletService) RawSign(ctx context.Context, walletID string, params WalletRawSignParams, opts ...option.RequestOption) (res *RawSignResponse, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyIdempotencyKey) {
		opts = append(opts, option.WithHeader("privy-idempotency-key", fmt.Sprintf("%v", params.PrivyIdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/raw_sign", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Sign a message or transaction with a wallet by wallet ID.
func (r *WalletService) Rpc(ctx context.Context, walletID string, params WalletRpcParams, opts ...option.RequestOption) (res *WalletRpcResponseUnion, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyIdempotencyKey) {
		opts = append(opts, option.WithHeader("privy-idempotency-key", fmt.Sprintf("%v", params.PrivyIdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/rpc", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Transfer tokens from a wallet to a destination address.
func (r *WalletService) Transfer(ctx context.Context, walletID string, params WalletTransferParams, opts ...option.RequestOption) (res *TransferActionResponse, err error) {
	if !param.IsOmitted(params.PrivyAuthorizationSignature) {
		opts = append(opts, option.WithHeader("privy-authorization-signature", fmt.Sprintf("%v", params.PrivyAuthorizationSignature.Value)))
	}
	if !param.IsOmitted(params.PrivyIdempotencyKey) {
		opts = append(opts, option.WithHeader("privy-idempotency-key", fmt.Sprintf("%v", params.PrivyIdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/wallets/%s/transfer", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// An entry in an EIP-2930 access list, specifying an address and its storage keys.
type AccessListEntryResp struct {
	Address     string `json:"address" api:"required"`
	StorageKeys []Hex  `json:"storage_keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		StorageKeys respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccessListEntryResp) RawJSON() string { return r.JSON.raw }
func (r *AccessListEntryResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AccessListEntryResp to a AccessListEntry.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AccessListEntry.Overrides()
func (r AccessListEntryResp) ToParam() AccessListEntry {
	return param.Override[AccessListEntry](json.RawMessage(r.RawJSON()))
}

// An entry in an EIP-2930 access list, specifying an address and its storage keys.
//
// The properties Address, StorageKeys are required.
type AccessListEntry struct {
	Address     string `json:"address" api:"required"`
	StorageKeys []Hex  `json:"storage_keys,omitzero" api:"required"`
	paramObj
}

func (r AccessListEntry) MarshalJSON() (data []byte, err error) {
	type shadow AccessListEntry
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccessListEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdditionalSignerInputResp []AdditionalSignerItemInputResp

type AdditionalSignerInput []AdditionalSignerItemInput

// A single additional signer for a wallet, with an optional policy override.
type AdditionalSignerItemInputResp struct {
	// A unique identifier for a key quorum.
	SignerID KeyQuorumID `json:"signer_id" api:"required" format:"cuid2"`
	// An optional list of up to one policy ID to enforce on the wallet.
	OverridePolicyIDs PolicyInput `json:"override_policy_ids" format:"cuid2"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SignerID          respjson.Field
		OverridePolicyIDs respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AdditionalSignerItemInputResp) RawJSON() string { return r.JSON.raw }
func (r *AdditionalSignerItemInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AdditionalSignerItemInputResp to a
// AdditionalSignerItemInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AdditionalSignerItemInput.Overrides()
func (r AdditionalSignerItemInputResp) ToParam() AdditionalSignerItemInput {
	return param.Override[AdditionalSignerItemInput](json.RawMessage(r.RawJSON()))
}

// A single additional signer for a wallet, with an optional policy override.
//
// The property SignerID is required.
type AdditionalSignerItemInput struct {
	// A unique identifier for a key quorum.
	SignerID KeyQuorumID `json:"signer_id" api:"required" format:"cuid2"`
	// An optional list of up to one policy ID to enforce on the wallet.
	OverridePolicyIDs PolicyInput `json:"override_policy_ids,omitzero" format:"cuid2"`
	paramObj
}

func (r AdditionalSignerItemInput) MarshalJSON() (data []byte, err error) {
	type shadow AdditionalSignerItemInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AdditionalSignerItemInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Address = string

// Whether the amount refers to the input token or output token.
type AmountType string

const (
	AmountTypeExactInput  AmountType = "exact_input"
	AmountTypeExactOutput AmountType = "exact_output"
)

type AptosBcsHex = string

// Executes the Aptos `aptos_signTransaction` RPC to sign a legacy single-signer
// Ed25519 RawTransaction. The caller is responsible for broadcasting.
type AptosSignTransactionRpcInputResp struct {
	// Any of "aptos_signTransaction".
	Method AptosSignTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Aptos `aptos_signTransaction` RPC.
	Params AptosSignTransactionRpcInputParamsResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AptosSignTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *AptosSignTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AptosSignTransactionRpcInputResp to a
// AptosSignTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AptosSignTransactionRpcInput.Overrides()
func (r AptosSignTransactionRpcInputResp) ToParam() AptosSignTransactionRpcInput {
	return param.Override[AptosSignTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type AptosSignTransactionRpcInputMethod string

const (
	AptosSignTransactionRpcInputMethodAptosSignTransaction AptosSignTransactionRpcInputMethod = "aptos_signTransaction"
)

// Executes the Aptos `aptos_signTransaction` RPC to sign a legacy single-signer
// Ed25519 RawTransaction. The caller is responsible for broadcasting.
//
// The properties Method, Params are required.
type AptosSignTransactionRpcInput struct {
	// Any of "aptos_signTransaction".
	Method AptosSignTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Aptos `aptos_signTransaction` RPC.
	Params AptosSignTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	paramObj
}

func (r AptosSignTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow AptosSignTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AptosSignTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Aptos `aptos_signTransaction` RPC.
type AptosSignTransactionRpcInputParamsResp struct {
	// A non-empty, 0x-prefixed, even-length BCS hex string.
	Transaction AptosBcsHex `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AptosSignTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *AptosSignTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AptosSignTransactionRpcInputParamsResp to a
// AptosSignTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AptosSignTransactionRpcInputParams.Overrides()
func (r AptosSignTransactionRpcInputParamsResp) ToParam() AptosSignTransactionRpcInputParams {
	return param.Override[AptosSignTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Aptos `aptos_signTransaction` RPC.
//
// The property Transaction is required.
type AptosSignTransactionRpcInputParams struct {
	// A non-empty, 0x-prefixed, even-length BCS hex string.
	Transaction AptosBcsHex `json:"transaction" api:"required"`
	paramObj
}

func (r AptosSignTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow AptosSignTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AptosSignTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Aptos `aptos_signTransaction` RPC.
type AptosSignTransactionRpcResponse struct {
	// Data returned by the Aptos `aptos_signTransaction` RPC.
	Data AptosSignTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "aptos_signTransaction".
	Method AptosSignTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AptosSignTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *AptosSignTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AptosSignTransactionRpcResponseMethod string

const (
	AptosSignTransactionRpcResponseMethodAptosSignTransaction AptosSignTransactionRpcResponseMethod = "aptos_signTransaction"
)

// Data returned by the Aptos `aptos_signTransaction` RPC.
type AptosSignTransactionRpcResponseData struct {
	// Any of "hex".
	Encoding AptosSignTransactionRpcResponseDataEncoding `json:"encoding" api:"required"`
	// A non-empty, 0x-prefixed, even-length BCS legacy Ed25519 SignedTransaction.
	SignedTransaction AptosSignedTransactionBcsHex `json:"signed_transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding          respjson.Field
		SignedTransaction respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AptosSignTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *AptosSignTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AptosSignTransactionRpcResponseDataEncoding string

const (
	AptosSignTransactionRpcResponseDataEncodingHex AptosSignTransactionRpcResponseDataEncoding = "hex"
)

type AptosSignedTransactionBcsHex = string

// Request body for attaching automations to a wallet (wallet ID comes from the
// URL).
//
// The property AutomationIDs is required.
type AttachWalletAutomationRequestBody struct {
	AutomationIDs []string `json:"automation_ids,omitzero" api:"required"`
	// Per-attachment parameters for swap automations.
	Params SwapAttachmentParams `json:"params,omitzero"`
	paramObj
}

func (r AttachWalletAutomationRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow AttachWalletAutomationRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttachWalletAutomationRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A summary of an automation attached to a wallet.
type AttachedWalletAutomation struct {
	// ID of the automation.
	ID string `json:"id" api:"required"`
	// Whether this attachment is currently active — true only if both the attachment
	// and the underlying automation are enabled.
	Enabled bool `json:"enabled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Enabled     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AttachedWalletAutomation) RawJSON() string { return r.JSON.raw }
func (r *AttachedWalletAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func CreateCryptoDepositAccountRequestBodyOfDepositConfig(depositConfigID string) CreateCryptoDepositAccountRequestBodyUnion {
	var depositConfig CreateCryptoDepositAccountWithConfigRequestBody
	depositConfig.DepositConfigID = depositConfigID
	return CreateCryptoDepositAccountRequestBodyUnion{OfDepositConfig: &depositConfig}
}

func CreateCryptoDepositAccountRequestBodyOfInlineRoute[
	T CryptoDepositAssetFilterAll | CryptoDepositAssetFilterInclude | CryptoDepositAssetFilterExclude,
](destination CryptoDepositAsset, source T, type_ CreateCryptoDepositAccountWithRouteRequestBodyType) CreateCryptoDepositAccountRequestBodyUnion {
	var inlineRoute CreateCryptoDepositAccountWithRouteRequestBody
	inlineRoute.Destination = destination
	switch v := any(source).(type) {
	case CryptoDepositAssetFilterAll:
		inlineRoute.Source.OfAll = &v
	case CryptoDepositAssetFilterInclude:
		inlineRoute.Source.OfInclude = &v
	case CryptoDepositAssetFilterExclude:
		inlineRoute.Source.OfExclude = &v
	}
	inlineRoute.Type = type_
	return CreateCryptoDepositAccountRequestBodyUnion{OfInlineRoute: &inlineRoute}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CreateCryptoDepositAccountRequestBodyUnion struct {
	OfDepositConfig *CreateCryptoDepositAccountWithConfigRequestBody `json:",omitzero,inline"`
	OfInlineRoute   *CreateCryptoDepositAccountWithRouteRequestBody  `json:",omitzero,inline"`
	paramUnion
}

func (u CreateCryptoDepositAccountRequestBodyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfDepositConfig, u.OfInlineRoute)
}
func (u *CreateCryptoDepositAccountRequestBodyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[CreateCryptoDepositAccountRequestBodyUnion](
		"type",
		apijson.Discriminator[CreateCryptoDepositAccountWithConfigRequestBody]("deposit_config"),
		apijson.Discriminator[CreateCryptoDepositAccountWithRouteRequestBody]("inline_route"),
	)
}

// Response returned after creating a crypto deposit account.
type CreateCryptoDepositAccountResponse struct {
	DepositAccounts []CryptoDepositAddressRoute `json:"deposit_accounts" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DepositAccounts respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CreateCryptoDepositAccountResponse) RawJSON() string { return r.JSON.raw }
func (r *CreateCryptoDepositAccountResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Creates a crypto deposit account from an existing deposit configuration.
//
// The properties DepositConfigID, Type are required.
type CreateCryptoDepositAccountWithConfigRequestBody struct {
	DepositConfigID string `json:"deposit_config_id" api:"required"`
	// Any of "deposit_config".
	Type CreateCryptoDepositAccountWithConfigRequestBodyType `json:"type,omitzero" api:"required"`
	// How deposit source wallets are chosen. Omission uses `dedicated`. Destination
	// reuse applies only to the destination's own chain type.
	//
	// Any of "dedicated", "prefer_destination", "require_destination".
	DepositAddressStrategy CryptoDepositAddressStrategy `json:"deposit_address_strategy,omitzero"`
	paramObj
}

func (r CreateCryptoDepositAccountWithConfigRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow CreateCryptoDepositAccountWithConfigRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreateCryptoDepositAccountWithConfigRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreateCryptoDepositAccountWithConfigRequestBodyType string

const (
	CreateCryptoDepositAccountWithConfigRequestBodyTypeDepositConfig CreateCryptoDepositAccountWithConfigRequestBodyType = "deposit_config"
)

// Creates a crypto deposit account from an inline source and destination.
//
// The properties Destination, Source, Type are required.
type CreateCryptoDepositAccountWithRouteRequestBody struct {
	// An asset on a chain. Uses a human-readable alias (usdc, tempo) when one is on
	// file, otherwise the raw asset address and CAIP-2.
	Destination CryptoDepositAsset `json:"destination,omitzero" api:"required"`
	// Which assets a deposit address accepts. Asset and chain use human-readable
	// aliases when known.
	Source CryptoDepositAssetFilterUnion `json:"source,omitzero" api:"required"`
	// Any of "inline_route".
	Type CreateCryptoDepositAccountWithRouteRequestBodyType `json:"type,omitzero" api:"required"`
	// How deposit source wallets are chosen. Omission uses `dedicated`. Destination
	// reuse applies only to the destination's own chain type.
	//
	// Any of "dedicated", "prefer_destination", "require_destination".
	DepositAddressStrategy CryptoDepositAddressStrategy `json:"deposit_address_strategy,omitzero"`
	paramObj
}

func (r CreateCryptoDepositAccountWithRouteRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow CreateCryptoDepositAccountWithRouteRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreateCryptoDepositAccountWithRouteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CreateCryptoDepositAccountWithRouteRequestBodyType string

const (
	CreateCryptoDepositAccountWithRouteRequestBodyTypeInlineRoute CreateCryptoDepositAccountWithRouteRequestBodyType = "inline_route"
)

type CryptoDepositAccountCaip2 = string

// Chain metadata for rendering the crypto deposit-account source picker.
type CryptoDepositAccountChain struct {
	// EVM CAIP-2 chain identifier (e.g. "eip155:4217" for Tempo, "eip155:1" for
	// Ethereum).
	Caip2 CryptoDepositAccountCaip2 `json:"caip2" api:"required"`
	// Numeric chain id used by some clients as an alias.
	ChainID     int64  `json:"chain_id" api:"required"`
	DisplayName string `json:"display_name" api:"required"`
	// URL of the chain icon.
	IconURL string `json:"icon_url" api:"required"`
	// Execution VM, e.g. evm or svm.
	VmType string `json:"vm_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2       respjson.Field
		ChainID     respjson.Field
		DisplayName respjson.Field
		IconURL     respjson.Field
		VmType      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAccountChain) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAccountChain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Source-token catalog for crypto deposit accounts. Only automation-sweepable,
// gas-sponsored mainnets.
type CryptoDepositAccountConfigResponse struct {
	Chains     map[string]CryptoDepositAccountChain `json:"chains" api:"required"`
	Currencies []CryptoDepositAccountSourceCurrency `json:"currencies" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chains      respjson.Field
		Currencies  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAccountConfigResponse) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAccountConfigResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Source tokens matching a crypto deposit-account search.
type CryptoDepositAccountConfigSearchResponse struct {
	Chains     map[string]CryptoDepositAccountChain `json:"chains" api:"required"`
	Currencies []CryptoDepositAccountSearchCurrency `json:"currencies" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chains      respjson.Field
		Currencies  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAccountConfigSearchResponse) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAccountConfigSearchResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A source token matched by crypto deposit-account search.
type CryptoDepositAccountSearchCurrency struct {
	Chains []CryptoDepositAccountSourceChain `json:"chains" api:"required"`
	Name   string                            `json:"name" api:"required"`
	Symbol string                            `json:"symbol" api:"required"`
	// Whether this token is verified as the canonical token for its symbol, since
	// unverified tokens may be lookalikes.
	Verified bool `json:"verified" api:"required"`
	// URL of the token logo, omitted when none is known.
	LogoUri string `json:"logo_uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chains      respjson.Field
		Name        respjson.Field
		Symbol      respjson.Field
		Verified    respjson.Field
		LogoUri     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAccountSearchCurrency) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAccountSearchCurrency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A token contract on one source chain in the crypto deposit-account catalog.
type CryptoDepositAccountSourceChain struct {
	// Token contract or native asset address on this chain.
	Address string `json:"address" api:"required"`
	// EVM CAIP-2 chain identifier (e.g. "eip155:4217" for Tempo, "eip155:1" for
	// Ethereum).
	Caip2 CryptoDepositAccountCaip2 `json:"caip2" api:"required"`
	// Token decimals on this chain.
	Decimals int64 `json:"decimals" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Caip2       respjson.Field
		Decimals    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAccountSourceChain) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAccountSourceChain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A source token in the crypto deposit-account catalog, with the chains it can be
// sent from.
type CryptoDepositAccountSourceCurrency struct {
	Chains []CryptoDepositAccountSourceChain `json:"chains" api:"required"`
	// URL of the token logo.
	LogoUri string `json:"logo_uri" api:"required"`
	Name    string `json:"name" api:"required"`
	Symbol  string `json:"symbol" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chains      respjson.Field
		LogoUri     respjson.Field
		Name        respjson.Field
		Symbol      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAccountSourceCurrency) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAccountSourceCurrency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One deposit address and the source/destination route it accepts.
type CryptoDepositAddressRoute struct {
	DepositAddress string `json:"deposit_address" api:"required"`
	// An asset on a chain. Uses a human-readable alias (usdc, tempo) when one is on
	// file, otherwise the raw asset address and CAIP-2.
	Destination CryptoDepositAssetResp `json:"destination" api:"required"`
	// Which assets a deposit address accepts. Asset and chain use human-readable
	// aliases when known.
	Source   CryptoDepositAssetFilterUnionResp `json:"source" api:"required"`
	WalletID string                            `json:"wallet_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DepositAddress respjson.Field
		Destination    respjson.Field
		Source         respjson.Field
		WalletID       respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAddressRoute) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAddressRoute) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How deposit source wallets are chosen. Omission uses `dedicated`. Destination
// reuse applies only to the destination's own chain type.
type CryptoDepositAddressStrategy string

const (
	CryptoDepositAddressStrategyDedicated          CryptoDepositAddressStrategy = "dedicated"
	CryptoDepositAddressStrategyPreferDestination  CryptoDepositAddressStrategy = "prefer_destination"
	CryptoDepositAddressStrategyRequireDestination CryptoDepositAddressStrategy = "require_destination"
)

// An asset on a chain. Uses a human-readable alias (usdc, tempo) when one is on
// file, otherwise the raw asset address and CAIP-2.
type CryptoDepositAssetResp struct {
	// Known alias (usdc) or raw asset address.
	Asset string `json:"asset" api:"required"`
	// Known alias (base) or CAIP-2. Omit on a source value to match every supported
	// chain for that asset.
	Chain string `json:"chain"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asset       respjson.Field
		Chain       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAssetResp) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAssetResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CryptoDepositAssetResp to a CryptoDepositAsset.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CryptoDepositAsset.Overrides()
func (r CryptoDepositAssetResp) ToParam() CryptoDepositAsset {
	return param.Override[CryptoDepositAsset](json.RawMessage(r.RawJSON()))
}

// An asset on a chain. Uses a human-readable alias (usdc, tempo) when one is on
// file, otherwise the raw asset address and CAIP-2.
//
// The property Asset is required.
type CryptoDepositAsset struct {
	// Known alias (usdc) or raw asset address.
	Asset string `json:"asset" api:"required"`
	// Known alias (base) or CAIP-2. Omit on a source value to match every supported
	// chain for that asset.
	Chain param.Opt[string] `json:"chain,omitzero"`
	paramObj
}

func (r CryptoDepositAsset) MarshalJSON() (data []byte, err error) {
	type shadow CryptoDepositAsset
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CryptoDepositAsset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CryptoDepositAssetFilterUnionResp contains all possible properties and values
// from [CryptoDepositAssetFilterAllResp], [CryptoDepositAssetFilterIncludeResp],
// [CryptoDepositAssetFilterExcludeResp].
//
// Use the [CryptoDepositAssetFilterUnionResp.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CryptoDepositAssetFilterUnionResp struct {
	// Any of "all", "include", "exclude".
	Mode   string                   `json:"mode"`
	Values []CryptoDepositAssetResp `json:"values"`
	JSON   struct {
		Mode   respjson.Field
		Values respjson.Field
		raw    string
	} `json:"-"`
}

// anyCryptoDepositAssetFilterResp is implemented by each variant of
// [CryptoDepositAssetFilterUnionResp] to add type safety for the return type of
// [CryptoDepositAssetFilterUnionResp.AsAny]
type anyCryptoDepositAssetFilterResp interface {
	implCryptoDepositAssetFilterUnionResp()
}

func (CryptoDepositAssetFilterAllResp) implCryptoDepositAssetFilterUnionResp()     {}
func (CryptoDepositAssetFilterIncludeResp) implCryptoDepositAssetFilterUnionResp() {}
func (CryptoDepositAssetFilterExcludeResp) implCryptoDepositAssetFilterUnionResp() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CryptoDepositAssetFilterUnionResp.AsAny().(type) {
//	case privyclient.CryptoDepositAssetFilterAllResp:
//	case privyclient.CryptoDepositAssetFilterIncludeResp:
//	case privyclient.CryptoDepositAssetFilterExcludeResp:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CryptoDepositAssetFilterUnionResp) AsAny() anyCryptoDepositAssetFilterResp {
	switch u.Mode {
	case "all":
		return u.AsAll()
	case "include":
		return u.AsInclude()
	case "exclude":
		return u.AsExclude()
	}
	return nil
}

func (u CryptoDepositAssetFilterUnionResp) AsAll() (v CryptoDepositAssetFilterAllResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CryptoDepositAssetFilterUnionResp) AsInclude() (v CryptoDepositAssetFilterIncludeResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CryptoDepositAssetFilterUnionResp) AsExclude() (v CryptoDepositAssetFilterExcludeResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CryptoDepositAssetFilterUnionResp) RawJSON() string { return u.JSON.raw }

func (r *CryptoDepositAssetFilterUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CryptoDepositAssetFilterUnionResp to a
// CryptoDepositAssetFilterUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CryptoDepositAssetFilterUnion.Overrides()
func (r CryptoDepositAssetFilterUnionResp) ToParam() CryptoDepositAssetFilterUnion {
	return param.Override[CryptoDepositAssetFilterUnion](json.RawMessage(r.RawJSON()))
}

func CryptoDepositAssetFilterOfAll(mode CryptoDepositAssetFilterAllMode) CryptoDepositAssetFilterUnion {
	var all CryptoDepositAssetFilterAll
	all.Mode = mode
	return CryptoDepositAssetFilterUnion{OfAll: &all}
}

func CryptoDepositAssetFilterOfInclude(values []CryptoDepositAsset) CryptoDepositAssetFilterUnion {
	var include CryptoDepositAssetFilterInclude
	include.Values = values
	return CryptoDepositAssetFilterUnion{OfInclude: &include}
}

func CryptoDepositAssetFilterOfExclude(values []CryptoDepositAsset) CryptoDepositAssetFilterUnion {
	var exclude CryptoDepositAssetFilterExclude
	exclude.Values = values
	return CryptoDepositAssetFilterUnion{OfExclude: &exclude}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CryptoDepositAssetFilterUnion struct {
	OfAll     *CryptoDepositAssetFilterAll     `json:",omitzero,inline"`
	OfInclude *CryptoDepositAssetFilterInclude `json:",omitzero,inline"`
	OfExclude *CryptoDepositAssetFilterExclude `json:",omitzero,inline"`
	paramUnion
}

func (u CryptoDepositAssetFilterUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfAll, u.OfInclude, u.OfExclude)
}
func (u *CryptoDepositAssetFilterUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[CryptoDepositAssetFilterUnion](
		"mode",
		apijson.Discriminator[CryptoDepositAssetFilterAll]("all"),
		apijson.Discriminator[CryptoDepositAssetFilterInclude]("include"),
		apijson.Discriminator[CryptoDepositAssetFilterExclude]("exclude"),
	)
}

// Match all assets.
type CryptoDepositAssetFilterAllResp struct {
	// Any of "all".
	Mode CryptoDepositAssetFilterAllMode `json:"mode" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mode        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAssetFilterAllResp) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAssetFilterAllResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CryptoDepositAssetFilterAllResp to a
// CryptoDepositAssetFilterAll.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CryptoDepositAssetFilterAll.Overrides()
func (r CryptoDepositAssetFilterAllResp) ToParam() CryptoDepositAssetFilterAll {
	return param.Override[CryptoDepositAssetFilterAll](json.RawMessage(r.RawJSON()))
}

type CryptoDepositAssetFilterAllMode string

const (
	CryptoDepositAssetFilterAllModeAll CryptoDepositAssetFilterAllMode = "all"
)

// Match all assets.
//
// The property Mode is required.
type CryptoDepositAssetFilterAll struct {
	// Any of "all".
	Mode CryptoDepositAssetFilterAllMode `json:"mode,omitzero" api:"required"`
	paramObj
}

func (r CryptoDepositAssetFilterAll) MarshalJSON() (data []byte, err error) {
	type shadow CryptoDepositAssetFilterAll
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CryptoDepositAssetFilterAll) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Match all assets except the specified ones, using human-readable aliases when
// known.
type CryptoDepositAssetFilterExcludeResp struct {
	// Any of "exclude".
	Mode   CryptoDepositAssetFilterExcludeMode `json:"mode" api:"required"`
	Values []CryptoDepositAssetResp            `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mode        respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAssetFilterExcludeResp) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAssetFilterExcludeResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CryptoDepositAssetFilterExcludeResp to a
// CryptoDepositAssetFilterExclude.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CryptoDepositAssetFilterExclude.Overrides()
func (r CryptoDepositAssetFilterExcludeResp) ToParam() CryptoDepositAssetFilterExclude {
	return param.Override[CryptoDepositAssetFilterExclude](json.RawMessage(r.RawJSON()))
}

type CryptoDepositAssetFilterExcludeMode string

const (
	CryptoDepositAssetFilterExcludeModeExclude CryptoDepositAssetFilterExcludeMode = "exclude"
)

// Match all assets except the specified ones, using human-readable aliases when
// known.
//
// The properties Mode, Values are required.
type CryptoDepositAssetFilterExclude struct {
	// Any of "exclude".
	Mode   CryptoDepositAssetFilterExcludeMode `json:"mode,omitzero" api:"required"`
	Values []CryptoDepositAsset                `json:"values,omitzero" api:"required"`
	paramObj
}

func (r CryptoDepositAssetFilterExclude) MarshalJSON() (data []byte, err error) {
	type shadow CryptoDepositAssetFilterExclude
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CryptoDepositAssetFilterExclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Match only the specified assets, using human-readable aliases when known.
type CryptoDepositAssetFilterIncludeResp struct {
	// Any of "include".
	Mode   CryptoDepositAssetFilterIncludeMode `json:"mode" api:"required"`
	Values []CryptoDepositAssetResp            `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mode        respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CryptoDepositAssetFilterIncludeResp) RawJSON() string { return r.JSON.raw }
func (r *CryptoDepositAssetFilterIncludeResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CryptoDepositAssetFilterIncludeResp to a
// CryptoDepositAssetFilterInclude.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CryptoDepositAssetFilterInclude.Overrides()
func (r CryptoDepositAssetFilterIncludeResp) ToParam() CryptoDepositAssetFilterInclude {
	return param.Override[CryptoDepositAssetFilterInclude](json.RawMessage(r.RawJSON()))
}

type CryptoDepositAssetFilterIncludeMode string

const (
	CryptoDepositAssetFilterIncludeModeInclude CryptoDepositAssetFilterIncludeMode = "include"
)

// Match only the specified assets, using human-readable aliases when known.
//
// The properties Mode, Values are required.
type CryptoDepositAssetFilterInclude struct {
	// Any of "include".
	Mode   CryptoDepositAssetFilterIncludeMode `json:"mode,omitzero" api:"required"`
	Values []CryptoDepositAsset                `json:"values,omitzero" api:"required"`
	paramObj
}

func (r CryptoDepositAssetFilterInclude) MarshalJSON() (data []byte, err error) {
	type shadow CryptoDepositAssetFilterInclude
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CryptoDepositAssetFilterInclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The wallet chain types that support curve-based signing.
type CurveSigningChainType string

const (
	CurveSigningChainTypeCosmos         CurveSigningChainType = "cosmos"
	CurveSigningChainTypeStellar        CurveSigningChainType = "stellar"
	CurveSigningChainTypeSui            CurveSigningChainType = "sui"
	CurveSigningChainTypeAptos          CurveSigningChainType = "aptos"
	CurveSigningChainTypeMovement       CurveSigningChainType = "movement"
	CurveSigningChainTypeTron           CurveSigningChainType = "tron"
	CurveSigningChainTypeBitcoinSegwit  CurveSigningChainType = "bitcoin-segwit"
	CurveSigningChainTypeBitcoinTaproot CurveSigningChainType = "bitcoin-taproot"
	CurveSigningChainTypePearl          CurveSigningChainType = "pearl"
	CurveSigningChainTypeNear           CurveSigningChainType = "near"
	CurveSigningChainTypeTon            CurveSigningChainType = "ton"
	CurveSigningChainTypeStarknet       CurveSigningChainType = "starknet"
	CurveSigningChainTypeXrpl           CurveSigningChainType = "xrpl"
	CurveSigningChainTypeCanton         CurveSigningChainType = "canton"
)

// The chain of the custodial wallet.
type CustodialWalletChain string

const (
	CustodialWalletChainBase   CustodialWalletChain = "base"
	CustodialWalletChainSolana CustodialWalletChain = "solana"
	CustodialWalletChainTempo  CustodialWalletChain = "tempo"
)

// Source for a transfer identified by a token contract address (EVM) or mint
// address (Solana). Use this variant for tokens that are not first-class assets.
type CustomTokenTransferSourceResp struct {
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	AssetAddress StellarAddress `json:"asset_address" api:"required"`
	// The blockchain network on which to perform the transfer. Supported chains
	// include: 'tempo', 'ethereum', 'base', 'arbitrum', 'polygon', 'solana', and their
	// respective testnets.
	Chain string `json:"chain" api:"required"`
	// Amount as a decimal string in the token's standard unit (e.g. "1.5" for 1.5
	// USDC, "0.01" for 0.01 ETH). For exact_input, specifies the amount to send. Not
	// in the smallest on-chain unit (wei, lamports, etc.). Maximum 100 characters.
	// Deprecated: use the top-level `amount` field instead.
	//
	// Deprecated: deprecated
	Amount string `json:"amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssetAddress respjson.Field
		Chain        respjson.Field
		Amount       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CustomTokenTransferSourceResp) RawJSON() string { return r.JSON.raw }
func (r *CustomTokenTransferSourceResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CustomTokenTransferSourceResp to a
// CustomTokenTransferSource.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CustomTokenTransferSource.Overrides()
func (r CustomTokenTransferSourceResp) ToParam() CustomTokenTransferSource {
	return param.Override[CustomTokenTransferSource](json.RawMessage(r.RawJSON()))
}

// Source for a transfer identified by a token contract address (EVM) or mint
// address (Solana). Use this variant for tokens that are not first-class assets.
//
// The properties AssetAddress, Chain are required.
type CustomTokenTransferSource struct {
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	AssetAddress StellarAddress `json:"asset_address" api:"required"`
	// The blockchain network on which to perform the transfer. Supported chains
	// include: 'tempo', 'ethereum', 'base', 'arbitrum', 'polygon', 'solana', and their
	// respective testnets.
	Chain string `json:"chain" api:"required"`
	// Amount as a decimal string in the token's standard unit (e.g. "1.5" for 1.5
	// USDC, "0.01" for 0.01 ETH). For exact_input, specifies the amount to send. Not
	// in the smallest on-chain unit (wei, lamports, etc.). Maximum 100 characters.
	// Deprecated: use the top-level `amount` field instead.
	//
	// Deprecated: deprecated
	Amount param.Opt[string] `json:"amount,omitzero"`
	paramObj
}

func (r CustomTokenTransferSource) MarshalJSON() (data []byte, err error) {
	type shadow CustomTokenTransferSource
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CustomTokenTransferSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DepositAccountCryptoQuoteAmount = string

// An asset and chain for an indicative crypto deposit-account quote.
//
// The properties Asset, Chain are required.
type DepositAccountCryptoQuoteAsset struct {
	// Named asset ID (e.g. "usdc", "eth") or chain-specific token contract or mint
	// address
	Asset string `json:"asset" api:"required"`
	// Friendly chain name or CAIP-2 identifier (e.g. "base", "eip155:8453")
	Chain string `json:"chain" api:"required"`
	paramObj
}

func (r DepositAccountCryptoQuoteAsset) MarshalJSON() (data []byte, err error) {
	type shadow DepositAccountCryptoQuoteAsset
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DepositAccountCryptoQuoteAsset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for an indicative crypto deposit-account route quote.
//
// The properties Destination, Source are required.
type DepositAccountCryptoQuoteRequestBody struct {
	// An asset and chain for an indicative crypto deposit-account quote.
	Destination DepositAccountCryptoQuoteAsset `json:"destination,omitzero" api:"required"`
	// An asset and chain for an indicative crypto deposit-account quote.
	Source DepositAccountCryptoQuoteAsset `json:"source,omitzero" api:"required"`
	// A positive decimal amount in the source token’s standard unit, not its smallest
	// on-chain unit.
	InputAmount param.Opt[DepositAccountCryptoQuoteAmount] `json:"input_amount,omitzero"`
	// Value in basis points: integer from 0 to 10000 (0% to 100%).
	SlippageBps param.Opt[Bps] `json:"slippage_bps,omitzero"`
	paramObj
}

func (r DepositAccountCryptoQuoteRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow DepositAccountCryptoQuoteRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DepositAccountCryptoQuoteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An indicative crypto deposit-account quote. Amounts are in token standard units.
type DepositAccountCryptoQuoteResponse struct {
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Estimated output amount as a decimal string in the destination token's standard
	// unit. Not in the smallest on-chain unit.
	EstimatedOutputAmount string `json:"estimated_output_amount" api:"required"`
	// Quoted input amount as a decimal string in the source token's standard unit
	// (e.g. "0.02" for 0.02 ETH). Not in the smallest on-chain unit.
	InputAmount string `json:"input_amount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt             respjson.Field
		EstimatedOutputAmount respjson.Field
		InputAmount           respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DepositAccountCryptoQuoteResponse) RawJSON() string { return r.JSON.raw }
func (r *DepositAccountCryptoQuoteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Derives the new wallet from an existing HD root wallet so both share one seed
// phrase.
//
// The property WalletID is required.
type DerivationInput struct {
	// ID of the HD root wallet to derive the new wallet from.
	WalletID string `json:"wallet_id" api:"required" format:"cuid2"`
	paramObj
}

func (r DerivationInput) MarshalJSON() (data []byte, err error) {
	type shadow DerivationInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DerivationInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for detaching automations from a wallet (wallet ID comes from the
// URL).
//
// The property AutomationIDs is required.
type DetachWalletAutomationRequestBody struct {
	AutomationIDs []string `json:"automation_ids,omitzero" api:"required"`
	paramObj
}

func (r DetachWalletAutomationRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow DetachWalletAutomationRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DetachWalletAutomationRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Estimated fee paid to the developer.
type DeveloperFee struct {
	// Amount in USD (in decimals).
	Amount string `json:"amount" api:"required"`
	// Any of "developer".
	Type DeveloperFeeType `json:"type" api:"required"`
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	Recipient StellarAddress `json:"recipient"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Type        respjson.Field
		Recipient   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeveloperFee) RawJSON() string { return r.JSON.raw }
func (r *DeveloperFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeveloperFeeType string

const (
	DeveloperFeeTypeDeveloper DeveloperFeeType = "developer"
)

// HPKE-encrypted authorization key with encapsulated key and ciphertext.
type EncryptedAuthorizationKey struct {
	// The encrypted authorization key corresponding to the user's current
	// authentication session.
	Ciphertext string `json:"ciphertext" api:"required"`
	// Base64-encoded ephemeral public key used in the HPKE encryption process.
	// Required for decryption.
	EncapsulatedKey string `json:"encapsulated_key" api:"required"`
	// The encryption type used. Currently only supports HPKE.
	//
	// Any of "HPKE".
	EncryptionType EncryptedAuthorizationKeyEncryptionType `json:"encryption_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ciphertext      respjson.Field
		EncapsulatedKey respjson.Field
		EncryptionType  respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EncryptedAuthorizationKey) RawJSON() string { return r.JSON.raw }
func (r *EncryptedAuthorizationKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The encryption type used. Currently only supports HPKE.
type EncryptedAuthorizationKeyEncryptionType string

const (
	EncryptedAuthorizationKeyEncryptionTypeHpke EncryptedAuthorizationKeyEncryptionType = "HPKE"
)

// The response from authenticating a wallet with HPKE encryption, containing an
// encrypted authorization key and wallet data.
type EncryptedWalletAuthenticateResponse struct {
	// HPKE-encrypted authorization key with encapsulated key and ciphertext.
	EncryptedAuthorizationKey EncryptedAuthorizationKey `json:"encrypted_authorization_key" api:"required"`
	// The expiration time of the authorization key in milliseconds since the epoch.
	ExpiresAt float64  `json:"expires_at" api:"required"`
	Wallets   []Wallet `json:"wallets" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EncryptedAuthorizationKey respjson.Field
		ExpiresAt                 respjson.Field
		Wallets                   respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EncryptedWalletAuthenticateResponse) RawJSON() string { return r.JSON.raw }
func (r *EncryptedWalletAuthenticateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EntityID = string

// Executes the EVM `personal_sign` RPC (EIP-191) to sign a message.
type EthereumPersonalSignRpcInputResp struct {
	// Any of "personal_sign".
	Method EthereumPersonalSignRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `personal_sign` RPC.
	Params  EthereumPersonalSignRpcInputParamsResp `json:"params" api:"required"`
	Address string                                 `json:"address"`
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2"`
	// Any of "ethereum".
	ChainType EthereumPersonalSignRpcInputChainType `json:"chain_type"`
	// Options controlling signature production for personal_sign and
	// eth_signTypedData_v4.
	SignatureOptions SignatureOptionsResp `json:"signature_options"`
	WalletID         string               `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method           respjson.Field
		Params           respjson.Field
		Address          respjson.Field
		Caip2            respjson.Field
		ChainType        respjson.Field
		SignatureOptions respjson.Field
		WalletID         respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumPersonalSignRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumPersonalSignRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumPersonalSignRpcInputResp to a
// EthereumPersonalSignRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumPersonalSignRpcInput.Overrides()
func (r EthereumPersonalSignRpcInputResp) ToParam() EthereumPersonalSignRpcInput {
	return param.Override[EthereumPersonalSignRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumPersonalSignRpcInputMethod string

const (
	EthereumPersonalSignRpcInputMethodPersonalSign EthereumPersonalSignRpcInputMethod = "personal_sign"
)

type EthereumPersonalSignRpcInputChainType string

const (
	EthereumPersonalSignRpcInputChainTypeEthereum EthereumPersonalSignRpcInputChainType = "ethereum"
)

// Executes the EVM `personal_sign` RPC (EIP-191) to sign a message.
//
// The properties Method, Params are required.
type EthereumPersonalSignRpcInput struct {
	// Any of "personal_sign".
	Method EthereumPersonalSignRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `personal_sign` RPC.
	Params  EthereumPersonalSignRpcInputParams `json:"params,omitzero" api:"required"`
	Address param.Opt[string]                  `json:"address,omitzero"`
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2    param.Opt[Caip2]  `json:"caip2,omitzero"`
	WalletID param.Opt[string] `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumPersonalSignRpcInputChainType `json:"chain_type,omitzero"`
	// Options controlling signature production for personal_sign and
	// eth_signTypedData_v4.
	SignatureOptions SignatureOptions `json:"signature_options,omitzero"`
	paramObj
}

func (r EthereumPersonalSignRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumPersonalSignRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumPersonalSignRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `personal_sign` RPC.
type EthereumPersonalSignRpcInputParamsResp struct {
	// Any of "utf-8", "hex".
	Encoding EthereumPersonalSignRpcInputParamsEncoding `json:"encoding" api:"required"`
	Message  string                                     `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumPersonalSignRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumPersonalSignRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumPersonalSignRpcInputParamsResp to a
// EthereumPersonalSignRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumPersonalSignRpcInputParams.Overrides()
func (r EthereumPersonalSignRpcInputParamsResp) ToParam() EthereumPersonalSignRpcInputParams {
	return param.Override[EthereumPersonalSignRpcInputParams](json.RawMessage(r.RawJSON()))
}

type EthereumPersonalSignRpcInputParamsEncoding string

const (
	EthereumPersonalSignRpcInputParamsEncodingUtf8 EthereumPersonalSignRpcInputParamsEncoding = "utf-8"
	EthereumPersonalSignRpcInputParamsEncodingHex  EthereumPersonalSignRpcInputParamsEncoding = "hex"
)

// Parameters for the EVM `personal_sign` RPC.
//
// The properties Encoding, Message are required.
type EthereumPersonalSignRpcInputParams struct {
	// Any of "utf-8", "hex".
	Encoding EthereumPersonalSignRpcInputParamsEncoding `json:"encoding,omitzero" api:"required"`
	Message  string                                     `json:"message" api:"required"`
	paramObj
}

func (r EthereumPersonalSignRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumPersonalSignRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumPersonalSignRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `personal_sign` RPC.
type EthereumPersonalSignRpcResponse struct {
	// Data returned by the EVM `personal_sign` RPC.
	Data EthereumPersonalSignRpcResponseData `json:"data" api:"required"`
	// Any of "personal_sign".
	Method EthereumPersonalSignRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumPersonalSignRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumPersonalSignRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumPersonalSignRpcResponseMethod string

const (
	EthereumPersonalSignRpcResponseMethodPersonalSign EthereumPersonalSignRpcResponseMethod = "personal_sign"
)

// Data returned by the EVM `personal_sign` RPC.
type EthereumPersonalSignRpcResponseData struct {
	// Any of "hex".
	Encoding  EthereumPersonalSignRpcResponseDataEncoding `json:"encoding" api:"required"`
	Signature string                                      `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumPersonalSignRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumPersonalSignRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumPersonalSignRpcResponseDataEncoding string

const (
	EthereumPersonalSignRpcResponseDataEncodingHex EthereumPersonalSignRpcResponseDataEncoding = "hex"
)

// Signs a raw hash on the secp256k1 curve.
type EthereumSecp256k1SignRpcInputResp struct {
	// Any of "secp256k1_sign".
	Method EthereumSecp256k1SignRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `secp256k1_sign` RPC.
	Params  EthereumSecp256k1SignRpcInputParamsResp `json:"params" api:"required"`
	Address string                                  `json:"address"`
	// Any of "ethereum".
	ChainType EthereumSecp256k1SignRpcInputChainType `json:"chain_type"`
	WalletID  string                                 `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Address     respjson.Field
		ChainType   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSecp256k1SignRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSecp256k1SignRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSecp256k1SignRpcInputResp to a
// EthereumSecp256k1SignRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSecp256k1SignRpcInput.Overrides()
func (r EthereumSecp256k1SignRpcInputResp) ToParam() EthereumSecp256k1SignRpcInput {
	return param.Override[EthereumSecp256k1SignRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSecp256k1SignRpcInputMethod string

const (
	EthereumSecp256k1SignRpcInputMethodSecp256k1Sign EthereumSecp256k1SignRpcInputMethod = "secp256k1_sign"
)

type EthereumSecp256k1SignRpcInputChainType string

const (
	EthereumSecp256k1SignRpcInputChainTypeEthereum EthereumSecp256k1SignRpcInputChainType = "ethereum"
)

// Signs a raw hash on the secp256k1 curve.
//
// The properties Method, Params are required.
type EthereumSecp256k1SignRpcInput struct {
	// Any of "secp256k1_sign".
	Method EthereumSecp256k1SignRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `secp256k1_sign` RPC.
	Params   EthereumSecp256k1SignRpcInputParams `json:"params,omitzero" api:"required"`
	Address  param.Opt[string]                   `json:"address,omitzero"`
	WalletID param.Opt[string]                   `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSecp256k1SignRpcInputChainType `json:"chain_type,omitzero"`
	paramObj
}

func (r EthereumSecp256k1SignRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSecp256k1SignRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSecp256k1SignRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `secp256k1_sign` RPC.
type EthereumSecp256k1SignRpcInputParamsResp struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Hash Hex `json:"hash" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hash        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSecp256k1SignRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSecp256k1SignRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSecp256k1SignRpcInputParamsResp to a
// EthereumSecp256k1SignRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSecp256k1SignRpcInputParams.Overrides()
func (r EthereumSecp256k1SignRpcInputParamsResp) ToParam() EthereumSecp256k1SignRpcInputParams {
	return param.Override[EthereumSecp256k1SignRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the EVM `secp256k1_sign` RPC.
//
// The property Hash is required.
type EthereumSecp256k1SignRpcInputParams struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Hash Hex `json:"hash" api:"required"`
	paramObj
}

func (r EthereumSecp256k1SignRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSecp256k1SignRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSecp256k1SignRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `secp256k1_sign` RPC.
type EthereumSecp256k1SignRpcResponse struct {
	// Data returned by the EVM `secp256k1_sign` RPC.
	Data EthereumSecp256k1SignRpcResponseData `json:"data" api:"required"`
	// Any of "secp256k1_sign".
	Method EthereumSecp256k1SignRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSecp256k1SignRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSecp256k1SignRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSecp256k1SignRpcResponseMethod string

const (
	EthereumSecp256k1SignRpcResponseMethodSecp256k1Sign EthereumSecp256k1SignRpcResponseMethod = "secp256k1_sign"
)

// Data returned by the EVM `secp256k1_sign` RPC.
type EthereumSecp256k1SignRpcResponseData struct {
	// Any of "hex".
	Encoding EthereumSecp256k1SignRpcResponseDataEncoding `json:"encoding" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Signature Hex `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSecp256k1SignRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSecp256k1SignRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSecp256k1SignRpcResponseDataEncoding string

const (
	EthereumSecp256k1SignRpcResponseDataEncodingHex EthereumSecp256k1SignRpcResponseDataEncoding = "hex"
)

// A single call within a batched wallet_sendCalls request.
type EthereumSendCallsCallResp struct {
	To string `json:"to" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Data Hex `json:"data"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Value QuantityUnionResp `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		To          respjson.Field
		Data        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendCallsCallResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendCallsCallResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSendCallsCallResp to a EthereumSendCallsCall.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSendCallsCall.Overrides()
func (r EthereumSendCallsCallResp) ToParam() EthereumSendCallsCall {
	return param.Override[EthereumSendCallsCall](json.RawMessage(r.RawJSON()))
}

// A single call within a batched wallet_sendCalls request.
//
// The property To is required.
type EthereumSendCallsCall struct {
	To string `json:"to" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Data param.Opt[Hex] `json:"data,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Value QuantityUnion `json:"value,omitzero"`
	paramObj
}

func (r EthereumSendCallsCall) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSendCallsCall
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSendCallsCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the `wallet_sendCalls` RPC (EIP-5792) to batch multiple calls into a
// single atomic transaction.
type EthereumSendCallsRpcInputResp struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2" api:"required"`
	// Any of "wallet_sendCalls".
	Method EthereumSendCallsRpcInputMethod `json:"method" api:"required"`
	// Parameters for the `wallet_sendCalls` RPC.
	Params  EthereumSendCallsRpcInputParamsResp `json:"params" api:"required"`
	Address string                              `json:"address"`
	// Any of "ethereum".
	ChainType EthereumSendCallsRpcInputChainType `json:"chain_type"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	ExperimentalDataSuffix Hex  `json:"experimental_data_suffix"`
	Sponsor                bool `json:"sponsor"`
	// Options for user-pays gas sponsorship on the RPC endpoint. When provided
	// alongside `sponsor: true`, controls which token asset the user pays gas with.
	SponsorOptions RpcSponsorOptionsResp `json:"sponsor_options"`
	WalletID       string                `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2                  respjson.Field
		Method                 respjson.Field
		Params                 respjson.Field
		Address                respjson.Field
		ChainType              respjson.Field
		ExperimentalDataSuffix respjson.Field
		Sponsor                respjson.Field
		SponsorOptions         respjson.Field
		WalletID               respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendCallsRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendCallsRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSendCallsRpcInputResp to a
// EthereumSendCallsRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSendCallsRpcInput.Overrides()
func (r EthereumSendCallsRpcInputResp) ToParam() EthereumSendCallsRpcInput {
	return param.Override[EthereumSendCallsRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSendCallsRpcInputMethod string

const (
	EthereumSendCallsRpcInputMethodWalletSendCalls EthereumSendCallsRpcInputMethod = "wallet_sendCalls"
)

type EthereumSendCallsRpcInputChainType string

const (
	EthereumSendCallsRpcInputChainTypeEthereum EthereumSendCallsRpcInputChainType = "ethereum"
)

// Executes the `wallet_sendCalls` RPC (EIP-5792) to batch multiple calls into a
// single atomic transaction.
//
// The properties Caip2, Method, Params are required.
type EthereumSendCallsRpcInput struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2" api:"required"`
	// Any of "wallet_sendCalls".
	Method EthereumSendCallsRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the `wallet_sendCalls` RPC.
	Params  EthereumSendCallsRpcInputParams `json:"params,omitzero" api:"required"`
	Address param.Opt[string]               `json:"address,omitzero"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	ExperimentalDataSuffix param.Opt[Hex]    `json:"experimental_data_suffix,omitzero"`
	Sponsor                param.Opt[bool]   `json:"sponsor,omitzero"`
	WalletID               param.Opt[string] `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSendCallsRpcInputChainType `json:"chain_type,omitzero"`
	// Options for user-pays gas sponsorship on the RPC endpoint. When provided
	// alongside `sponsor: true`, controls which token asset the user pays gas with.
	SponsorOptions RpcSponsorOptions `json:"sponsor_options,omitzero"`
	paramObj
}

func (r EthereumSendCallsRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSendCallsRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSendCallsRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the `wallet_sendCalls` RPC.
type EthereumSendCallsRpcInputParamsResp struct {
	Calls []EthereumSendCallsCallResp `json:"calls" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Calls       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendCallsRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendCallsRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSendCallsRpcInputParamsResp to a
// EthereumSendCallsRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSendCallsRpcInputParams.Overrides()
func (r EthereumSendCallsRpcInputParamsResp) ToParam() EthereumSendCallsRpcInputParams {
	return param.Override[EthereumSendCallsRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the `wallet_sendCalls` RPC.
//
// The property Calls is required.
type EthereumSendCallsRpcInputParams struct {
	Calls []EthereumSendCallsCall `json:"calls,omitzero" api:"required"`
	paramObj
}

func (r EthereumSendCallsRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSendCallsRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSendCallsRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the `wallet_sendCalls` RPC.
type EthereumSendCallsRpcResponse struct {
	// Data returned by the `wallet_sendCalls` RPC.
	Data EthereumSendCallsRpcResponseData `json:"data" api:"required"`
	// Any of "wallet_sendCalls".
	Method EthereumSendCallsRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendCallsRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendCallsRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSendCallsRpcResponseMethod string

const (
	EthereumSendCallsRpcResponseMethodWalletSendCalls EthereumSendCallsRpcResponseMethod = "wallet_sendCalls"
)

// Data returned by the `wallet_sendCalls` RPC.
type EthereumSendCallsRpcResponseData struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2         Caip2  `json:"caip2" api:"required"`
	TransactionID string `json:"transaction_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2         respjson.Field
		TransactionID respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendCallsRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendCallsRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the EVM `eth_sendTransaction` RPC to sign and broadcast a transaction.
type EthereumSendTransactionRpcInputResp struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2" api:"required"`
	// Any of "eth_sendTransaction".
	Method EthereumSendTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `eth_sendTransaction` RPC.
	Params  EthereumSendTransactionRpcInputParamsResp `json:"params" api:"required"`
	Address string                                    `json:"address"`
	// Any of "ethereum".
	ChainType EthereumSendTransactionRpcInputChainType `json:"chain_type"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	ExperimentalDataSuffix Hex `json:"experimental_data_suffix"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID string `json:"reference_id"`
	Sponsor     bool   `json:"sponsor"`
	// Options for user-pays gas sponsorship on the RPC endpoint. When provided
	// alongside `sponsor: true`, controls which token asset the user pays gas with.
	SponsorOptions RpcSponsorOptionsResp `json:"sponsor_options"`
	WalletID       string                `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2                  respjson.Field
		Method                 respjson.Field
		Params                 respjson.Field
		Address                respjson.Field
		ChainType              respjson.Field
		ExperimentalDataSuffix respjson.Field
		ReferenceID            respjson.Field
		Sponsor                respjson.Field
		SponsorOptions         respjson.Field
		WalletID               respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSendTransactionRpcInputResp to a
// EthereumSendTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSendTransactionRpcInput.Overrides()
func (r EthereumSendTransactionRpcInputResp) ToParam() EthereumSendTransactionRpcInput {
	return param.Override[EthereumSendTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSendTransactionRpcInputMethod string

const (
	EthereumSendTransactionRpcInputMethodEthSendTransaction EthereumSendTransactionRpcInputMethod = "eth_sendTransaction"
)

type EthereumSendTransactionRpcInputChainType string

const (
	EthereumSendTransactionRpcInputChainTypeEthereum EthereumSendTransactionRpcInputChainType = "ethereum"
)

// Executes the EVM `eth_sendTransaction` RPC to sign and broadcast a transaction.
//
// The properties Caip2, Method, Params are required.
type EthereumSendTransactionRpcInput struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2" api:"required"`
	// Any of "eth_sendTransaction".
	Method EthereumSendTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `eth_sendTransaction` RPC.
	Params  EthereumSendTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	Address param.Opt[string]                     `json:"address,omitzero"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	ExperimentalDataSuffix param.Opt[Hex] `json:"experimental_data_suffix,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	Sponsor     param.Opt[bool]   `json:"sponsor,omitzero"`
	WalletID    param.Opt[string] `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSendTransactionRpcInputChainType `json:"chain_type,omitzero"`
	// Options for user-pays gas sponsorship on the RPC endpoint. When provided
	// alongside `sponsor: true`, controls which token asset the user pays gas with.
	SponsorOptions RpcSponsorOptions `json:"sponsor_options,omitzero"`
	paramObj
}

func (r EthereumSendTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSendTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSendTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `eth_sendTransaction` RPC.
type EthereumSendTransactionRpcInputParamsResp struct {
	// An unsigned Ethereum transaction object. Supports standard EVM transaction types
	// (0, 2, 4) and Tempo transactions (type 118).
	Transaction UnsignedEthereumTransactionUnionResp `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSendTransactionRpcInputParamsResp to a
// EthereumSendTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSendTransactionRpcInputParams.Overrides()
func (r EthereumSendTransactionRpcInputParamsResp) ToParam() EthereumSendTransactionRpcInputParams {
	return param.Override[EthereumSendTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the EVM `eth_sendTransaction` RPC.
//
// The property Transaction is required.
type EthereumSendTransactionRpcInputParams struct {
	// An unsigned Ethereum transaction object. Supports standard EVM transaction types
	// (0, 2, 4) and Tempo transactions (type 118).
	Transaction UnsignedEthereumTransactionUnion `json:"transaction,omitzero" api:"required"`
	paramObj
}

func (r EthereumSendTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSendTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSendTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `eth_sendTransaction` RPC.
type EthereumSendTransactionRpcResponse struct {
	// Data returned by the EVM `eth_sendTransaction` RPC.
	Data EthereumSendTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "eth_sendTransaction".
	Method EthereumSendTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSendTransactionRpcResponseMethod string

const (
	EthereumSendTransactionRpcResponseMethodEthSendTransaction EthereumSendTransactionRpcResponseMethod = "eth_sendTransaction"
)

// Data returned by the EVM `eth_sendTransaction` RPC.
type EthereumSendTransactionRpcResponseData struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2  `json:"caip2" api:"required"`
	Hash  string `json:"hash" api:"required"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID   string `json:"reference_id" api:"nullable"`
	TransactionID string `json:"transaction_id"`
	// An unsigned Ethereum transaction object. Supports standard EVM transaction types
	// (0, 2, 4) and Tempo transactions (type 118).
	TransactionRequest UnsignedEthereumTransactionUnionResp `json:"transaction_request"`
	UserOperationHash  string                               `json:"user_operation_hash"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2              respjson.Field
		Hash               respjson.Field
		ReferenceID        respjson.Field
		TransactionID      respjson.Field
		TransactionRequest respjson.Field
		UserOperationHash  respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSendTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSendTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A signed EIP-7702 authorization that delegates code execution to a contract
// address.
type EthereumSign7702AuthorizationResp struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnionResp `json:"chain_id" api:"required"`
	Contract string            `json:"contract" api:"required"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnionResp `json:"nonce" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	R Hex `json:"r" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	S       Hex     `json:"s" api:"required"`
	YParity float64 `json:"y_parity" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChainID     respjson.Field
		Contract    respjson.Field
		Nonce       respjson.Field
		R           respjson.Field
		S           respjson.Field
		YParity     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSign7702AuthorizationResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSign7702AuthorizationResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSign7702AuthorizationResp to a
// EthereumSign7702Authorization.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSign7702Authorization.Overrides()
func (r EthereumSign7702AuthorizationResp) ToParam() EthereumSign7702Authorization {
	return param.Override[EthereumSign7702Authorization](json.RawMessage(r.RawJSON()))
}

// A signed EIP-7702 authorization that delegates code execution to a contract
// address.
//
// The properties ChainID, Contract, Nonce, R, S, YParity are required.
type EthereumSign7702Authorization struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnion `json:"chain_id,omitzero" api:"required"`
	Contract string        `json:"contract" api:"required"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnion `json:"nonce,omitzero" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	R Hex `json:"r" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	S       Hex     `json:"s" api:"required"`
	YParity float64 `json:"y_parity" api:"required"`
	paramObj
}

func (r EthereumSign7702Authorization) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSign7702Authorization
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSign7702Authorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Signs an EIP-7702 authorization.
type EthereumSign7702AuthorizationRpcInputResp struct {
	// Any of "eth_sign7702Authorization".
	Method EthereumSign7702AuthorizationRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `eth_sign7702Authorization` RPC.
	Params  EthereumSign7702AuthorizationRpcInputParamsResp `json:"params" api:"required"`
	Address string                                          `json:"address"`
	// Any of "ethereum".
	ChainType EthereumSign7702AuthorizationRpcInputChainType `json:"chain_type"`
	WalletID  string                                         `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Address     respjson.Field
		ChainType   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSign7702AuthorizationRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSign7702AuthorizationRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSign7702AuthorizationRpcInputResp to a
// EthereumSign7702AuthorizationRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSign7702AuthorizationRpcInput.Overrides()
func (r EthereumSign7702AuthorizationRpcInputResp) ToParam() EthereumSign7702AuthorizationRpcInput {
	return param.Override[EthereumSign7702AuthorizationRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSign7702AuthorizationRpcInputMethod string

const (
	EthereumSign7702AuthorizationRpcInputMethodEthSign7702Authorization EthereumSign7702AuthorizationRpcInputMethod = "eth_sign7702Authorization"
)

type EthereumSign7702AuthorizationRpcInputChainType string

const (
	EthereumSign7702AuthorizationRpcInputChainTypeEthereum EthereumSign7702AuthorizationRpcInputChainType = "ethereum"
)

// Signs an EIP-7702 authorization.
//
// The properties Method, Params are required.
type EthereumSign7702AuthorizationRpcInput struct {
	// Any of "eth_sign7702Authorization".
	Method EthereumSign7702AuthorizationRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `eth_sign7702Authorization` RPC.
	Params   EthereumSign7702AuthorizationRpcInputParams `json:"params,omitzero" api:"required"`
	Address  param.Opt[string]                           `json:"address,omitzero"`
	WalletID param.Opt[string]                           `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSign7702AuthorizationRpcInputChainType `json:"chain_type,omitzero"`
	paramObj
}

func (r EthereumSign7702AuthorizationRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSign7702AuthorizationRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSign7702AuthorizationRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `eth_sign7702Authorization` RPC.
type EthereumSign7702AuthorizationRpcInputParamsResp struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnionResp `json:"chain_id" api:"required"`
	Contract string            `json:"contract" api:"required"`
	// Any of "self".
	Executor EthereumSign7702AuthorizationRpcInputParamsExecutor `json:"executor"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnionResp `json:"nonce"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChainID     respjson.Field
		Contract    respjson.Field
		Executor    respjson.Field
		Nonce       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSign7702AuthorizationRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSign7702AuthorizationRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSign7702AuthorizationRpcInputParamsResp to a
// EthereumSign7702AuthorizationRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSign7702AuthorizationRpcInputParams.Overrides()
func (r EthereumSign7702AuthorizationRpcInputParamsResp) ToParam() EthereumSign7702AuthorizationRpcInputParams {
	return param.Override[EthereumSign7702AuthorizationRpcInputParams](json.RawMessage(r.RawJSON()))
}

type EthereumSign7702AuthorizationRpcInputParamsExecutor string

const (
	EthereumSign7702AuthorizationRpcInputParamsExecutorSelf EthereumSign7702AuthorizationRpcInputParamsExecutor = "self"
)

// Parameters for the EVM `eth_sign7702Authorization` RPC.
//
// The properties ChainID, Contract are required.
type EthereumSign7702AuthorizationRpcInputParams struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnion `json:"chain_id,omitzero" api:"required"`
	Contract string        `json:"contract" api:"required"`
	// Any of "self".
	Executor EthereumSign7702AuthorizationRpcInputParamsExecutor `json:"executor,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnion `json:"nonce,omitzero"`
	paramObj
}

func (r EthereumSign7702AuthorizationRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSign7702AuthorizationRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSign7702AuthorizationRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `eth_sign7702Authorization` RPC.
type EthereumSign7702AuthorizationRpcResponse struct {
	// Data returned by the EVM `eth_sign7702Authorization` RPC.
	Data EthereumSign7702AuthorizationRpcResponseData `json:"data" api:"required"`
	// Any of "eth_sign7702Authorization".
	Method EthereumSign7702AuthorizationRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSign7702AuthorizationRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSign7702AuthorizationRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSign7702AuthorizationRpcResponseMethod string

const (
	EthereumSign7702AuthorizationRpcResponseMethodEthSign7702Authorization EthereumSign7702AuthorizationRpcResponseMethod = "eth_sign7702Authorization"
)

// Data returned by the EVM `eth_sign7702Authorization` RPC.
type EthereumSign7702AuthorizationRpcResponseData struct {
	// A signed EIP-7702 authorization that delegates code execution to a contract
	// address.
	Authorization EthereumSign7702AuthorizationResp `json:"authorization" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Authorization respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSign7702AuthorizationRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSign7702AuthorizationRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the EVM `eth_signTransaction` RPC to sign a transaction.
type EthereumSignTransactionRpcInputResp struct {
	// Any of "eth_signTransaction".
	Method EthereumSignTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `eth_signTransaction` RPC.
	Params  EthereumSignTransactionRpcInputParamsResp `json:"params" api:"required"`
	Address string                                    `json:"address"`
	// Any of "ethereum".
	ChainType EthereumSignTransactionRpcInputChainType `json:"chain_type"`
	WalletID  string                                   `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Address     respjson.Field
		ChainType   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSignTransactionRpcInputResp to a
// EthereumSignTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSignTransactionRpcInput.Overrides()
func (r EthereumSignTransactionRpcInputResp) ToParam() EthereumSignTransactionRpcInput {
	return param.Override[EthereumSignTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSignTransactionRpcInputMethod string

const (
	EthereumSignTransactionRpcInputMethodEthSignTransaction EthereumSignTransactionRpcInputMethod = "eth_signTransaction"
)

type EthereumSignTransactionRpcInputChainType string

const (
	EthereumSignTransactionRpcInputChainTypeEthereum EthereumSignTransactionRpcInputChainType = "ethereum"
)

// Executes the EVM `eth_signTransaction` RPC to sign a transaction.
//
// The properties Method, Params are required.
type EthereumSignTransactionRpcInput struct {
	// Any of "eth_signTransaction".
	Method EthereumSignTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `eth_signTransaction` RPC.
	Params   EthereumSignTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	Address  param.Opt[string]                     `json:"address,omitzero"`
	WalletID param.Opt[string]                     `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSignTransactionRpcInputChainType `json:"chain_type,omitzero"`
	paramObj
}

func (r EthereumSignTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSignTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSignTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `eth_signTransaction` RPC.
type EthereumSignTransactionRpcInputParamsResp struct {
	// An unsigned Ethereum transaction object. Supports standard EVM transaction types
	// (0, 2, 4) and Tempo transactions (type 118).
	Transaction UnsignedEthereumTransactionUnionResp `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSignTransactionRpcInputParamsResp to a
// EthereumSignTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSignTransactionRpcInputParams.Overrides()
func (r EthereumSignTransactionRpcInputParamsResp) ToParam() EthereumSignTransactionRpcInputParams {
	return param.Override[EthereumSignTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the EVM `eth_signTransaction` RPC.
//
// The property Transaction is required.
type EthereumSignTransactionRpcInputParams struct {
	// An unsigned Ethereum transaction object. Supports standard EVM transaction types
	// (0, 2, 4) and Tempo transactions (type 118).
	Transaction UnsignedEthereumTransactionUnion `json:"transaction,omitzero" api:"required"`
	paramObj
}

func (r EthereumSignTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSignTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSignTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `eth_signTransaction` RPC.
type EthereumSignTransactionRpcResponse struct {
	// Data returned by the EVM `eth_signTransaction` RPC.
	Data EthereumSignTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "eth_signTransaction".
	Method EthereumSignTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSignTransactionRpcResponseMethod string

const (
	EthereumSignTransactionRpcResponseMethodEthSignTransaction EthereumSignTransactionRpcResponseMethod = "eth_signTransaction"
)

// Data returned by the EVM `eth_signTransaction` RPC.
type EthereumSignTransactionRpcResponseData struct {
	// Any of "rlp".
	Encoding          EthereumSignTransactionRpcResponseDataEncoding `json:"encoding" api:"required"`
	SignedTransaction string                                         `json:"signed_transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding          respjson.Field
		SignedTransaction respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSignTransactionRpcResponseDataEncoding string

const (
	EthereumSignTransactionRpcResponseDataEncodingRlp EthereumSignTransactionRpcResponseDataEncoding = "rlp"
)

// Executes the EVM `eth_signTypedData_v4` RPC (EIP-712) to sign a typed data
// object.
type EthereumSignTypedDataRpcInputResp struct {
	// Any of "eth_signTypedData_v4".
	Method EthereumSignTypedDataRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `eth_signTypedData_v4` RPC.
	Params  EthereumSignTypedDataRpcInputParamsResp `json:"params" api:"required"`
	Address string                                  `json:"address"`
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2"`
	// Any of "ethereum".
	ChainType EthereumSignTypedDataRpcInputChainType `json:"chain_type"`
	// Options controlling signature production for personal_sign and
	// eth_signTypedData_v4.
	SignatureOptions SignatureOptionsResp `json:"signature_options"`
	WalletID         string               `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method           respjson.Field
		Params           respjson.Field
		Address          respjson.Field
		Caip2            respjson.Field
		ChainType        respjson.Field
		SignatureOptions respjson.Field
		WalletID         respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTypedDataRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTypedDataRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSignTypedDataRpcInputResp to a
// EthereumSignTypedDataRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSignTypedDataRpcInput.Overrides()
func (r EthereumSignTypedDataRpcInputResp) ToParam() EthereumSignTypedDataRpcInput {
	return param.Override[EthereumSignTypedDataRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSignTypedDataRpcInputMethod string

const (
	EthereumSignTypedDataRpcInputMethodEthSignTypedDataV4 EthereumSignTypedDataRpcInputMethod = "eth_signTypedData_v4"
)

type EthereumSignTypedDataRpcInputChainType string

const (
	EthereumSignTypedDataRpcInputChainTypeEthereum EthereumSignTypedDataRpcInputChainType = "ethereum"
)

// Executes the EVM `eth_signTypedData_v4` RPC (EIP-712) to sign a typed data
// object.
//
// The properties Method, Params are required.
type EthereumSignTypedDataRpcInput struct {
	// Any of "eth_signTypedData_v4".
	Method EthereumSignTypedDataRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `eth_signTypedData_v4` RPC.
	Params  EthereumSignTypedDataRpcInputParams `json:"params,omitzero" api:"required"`
	Address param.Opt[string]                   `json:"address,omitzero"`
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2    param.Opt[Caip2]  `json:"caip2,omitzero"`
	WalletID param.Opt[string] `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSignTypedDataRpcInputChainType `json:"chain_type,omitzero"`
	// Options controlling signature production for personal_sign and
	// eth_signTypedData_v4.
	SignatureOptions SignatureOptions `json:"signature_options,omitzero"`
	paramObj
}

func (r EthereumSignTypedDataRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSignTypedDataRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSignTypedDataRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `eth_signTypedData_v4` RPC.
type EthereumSignTypedDataRpcInputParamsResp struct {
	// EIP-712 typed data object.
	TypedData EthereumTypedDataInputResp `json:"typed_data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TypedData   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTypedDataRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTypedDataRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSignTypedDataRpcInputParamsResp to a
// EthereumSignTypedDataRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSignTypedDataRpcInputParams.Overrides()
func (r EthereumSignTypedDataRpcInputParamsResp) ToParam() EthereumSignTypedDataRpcInputParams {
	return param.Override[EthereumSignTypedDataRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the EVM `eth_signTypedData_v4` RPC.
//
// The property TypedData is required.
type EthereumSignTypedDataRpcInputParams struct {
	// EIP-712 typed data object.
	TypedData EthereumTypedDataInput `json:"typed_data,omitzero" api:"required"`
	paramObj
}

func (r EthereumSignTypedDataRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSignTypedDataRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSignTypedDataRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `eth_signTypedData_v4` RPC.
type EthereumSignTypedDataRpcResponse struct {
	// Data returned by the EVM `eth_signTypedData_v4` RPC.
	Data EthereumSignTypedDataRpcResponseData `json:"data" api:"required"`
	// Any of "eth_signTypedData_v4".
	Method EthereumSignTypedDataRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTypedDataRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTypedDataRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSignTypedDataRpcResponseMethod string

const (
	EthereumSignTypedDataRpcResponseMethodEthSignTypedDataV4 EthereumSignTypedDataRpcResponseMethod = "eth_signTypedData_v4"
)

// Data returned by the EVM `eth_signTypedData_v4` RPC.
type EthereumSignTypedDataRpcResponseData struct {
	// Any of "hex".
	Encoding  EthereumSignTypedDataRpcResponseDataEncoding `json:"encoding" api:"required"`
	Signature string                                       `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignTypedDataRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignTypedDataRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSignTypedDataRpcResponseDataEncoding string

const (
	EthereumSignTypedDataRpcResponseDataEncodingHex EthereumSignTypedDataRpcResponseDataEncoding = "hex"
)

// Executes an RPC method to hash and sign a UserOperation.
type EthereumSignUserOperationRpcInputResp struct {
	// Any of "eth_signUserOperation".
	Method EthereumSignUserOperationRpcInputMethod `json:"method" api:"required"`
	// Parameters for the EVM `eth_signUserOperation` RPC.
	Params  EthereumSignUserOperationRpcInputParamsResp `json:"params" api:"required"`
	Address string                                      `json:"address"`
	// Any of "ethereum".
	ChainType EthereumSignUserOperationRpcInputChainType `json:"chain_type"`
	WalletID  string                                     `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Address     respjson.Field
		ChainType   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignUserOperationRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignUserOperationRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSignUserOperationRpcInputResp to a
// EthereumSignUserOperationRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSignUserOperationRpcInput.Overrides()
func (r EthereumSignUserOperationRpcInputResp) ToParam() EthereumSignUserOperationRpcInput {
	return param.Override[EthereumSignUserOperationRpcInput](json.RawMessage(r.RawJSON()))
}

type EthereumSignUserOperationRpcInputMethod string

const (
	EthereumSignUserOperationRpcInputMethodEthSignUserOperation EthereumSignUserOperationRpcInputMethod = "eth_signUserOperation"
)

type EthereumSignUserOperationRpcInputChainType string

const (
	EthereumSignUserOperationRpcInputChainTypeEthereum EthereumSignUserOperationRpcInputChainType = "ethereum"
)

// Executes an RPC method to hash and sign a UserOperation.
//
// The properties Method, Params are required.
type EthereumSignUserOperationRpcInput struct {
	// Any of "eth_signUserOperation".
	Method EthereumSignUserOperationRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the EVM `eth_signUserOperation` RPC.
	Params   EthereumSignUserOperationRpcInputParams `json:"params,omitzero" api:"required"`
	Address  param.Opt[string]                       `json:"address,omitzero"`
	WalletID param.Opt[string]                       `json:"wallet_id,omitzero"`
	// Any of "ethereum".
	ChainType EthereumSignUserOperationRpcInputChainType `json:"chain_type,omitzero"`
	paramObj
}

func (r EthereumSignUserOperationRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSignUserOperationRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSignUserOperationRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the EVM `eth_signUserOperation` RPC.
type EthereumSignUserOperationRpcInputParamsResp struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnionResp `json:"chain_id" api:"required"`
	Contract string            `json:"contract" api:"required"`
	// An ERC-4337 user operation.
	UserOperation UserOperationInputResp `json:"user_operation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChainID       respjson.Field
		Contract      respjson.Field
		UserOperation respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignUserOperationRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignUserOperationRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumSignUserOperationRpcInputParamsResp to a
// EthereumSignUserOperationRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumSignUserOperationRpcInputParams.Overrides()
func (r EthereumSignUserOperationRpcInputParamsResp) ToParam() EthereumSignUserOperationRpcInputParams {
	return param.Override[EthereumSignUserOperationRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the EVM `eth_signUserOperation` RPC.
//
// The properties ChainID, Contract, UserOperation are required.
type EthereumSignUserOperationRpcInputParams struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnion `json:"chain_id,omitzero" api:"required"`
	Contract string        `json:"contract" api:"required"`
	// An ERC-4337 user operation.
	UserOperation UserOperationInput `json:"user_operation,omitzero" api:"required"`
	paramObj
}

func (r EthereumSignUserOperationRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow EthereumSignUserOperationRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumSignUserOperationRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the EVM `eth_signUserOperation` RPC.
type EthereumSignUserOperationRpcResponse struct {
	// Data returned by the EVM `eth_signUserOperation` RPC.
	Data EthereumSignUserOperationRpcResponseData `json:"data" api:"required"`
	// Any of "eth_signUserOperation".
	Method EthereumSignUserOperationRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignUserOperationRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignUserOperationRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSignUserOperationRpcResponseMethod string

const (
	EthereumSignUserOperationRpcResponseMethodEthSignUserOperation EthereumSignUserOperationRpcResponseMethod = "eth_signUserOperation"
)

// Data returned by the EVM `eth_signUserOperation` RPC.
type EthereumSignUserOperationRpcResponseData struct {
	// Any of "hex".
	Encoding  EthereumSignUserOperationRpcResponseDataEncoding `json:"encoding" api:"required"`
	Signature string                                           `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumSignUserOperationRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *EthereumSignUserOperationRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EthereumSignUserOperationRpcResponseDataEncoding string

const (
	EthereumSignUserOperationRpcResponseDataEncodingHex EthereumSignUserOperationRpcResponseDataEncoding = "hex"
)

// EIP-712 typed data object.
type EthereumTypedDataInputResp struct {
	// The domain parameters for EIP-712 typed data signing.
	Domain      TypedDataDomainInputParams `json:"domain" api:"required"`
	Message     map[string]any             `json:"message" api:"required"`
	PrimaryType string                     `json:"primary_type" api:"required"`
	// The type definitions for EIP-712 typed data signing.
	Types TypedDataTypesInputParamsResp `json:"types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Domain      respjson.Field
		Message     respjson.Field
		PrimaryType respjson.Field
		Types       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EthereumTypedDataInputResp) RawJSON() string { return r.JSON.raw }
func (r *EthereumTypedDataInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EthereumTypedDataInputResp to a EthereumTypedDataInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EthereumTypedDataInput.Overrides()
func (r EthereumTypedDataInputResp) ToParam() EthereumTypedDataInput {
	return param.Override[EthereumTypedDataInput](json.RawMessage(r.RawJSON()))
}

// EIP-712 typed data object.
//
// The properties Domain, Message, PrimaryType, Types are required.
type EthereumTypedDataInput struct {
	// The domain parameters for EIP-712 typed data signing.
	Domain      TypedDataDomainInputParams `json:"domain,omitzero" api:"required"`
	Message     map[string]any             `json:"message,omitzero" api:"required"`
	PrimaryType string                     `json:"primary_type" api:"required"`
	// The type definitions for EIP-712 typed data signing.
	Types TypedDataTypesInputParams `json:"types,omitzero" api:"required"`
	paramObj
}

func (r EthereumTypedDataInput) MarshalJSON() (data []byte, err error) {
	type shadow EthereumTypedDataInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EthereumTypedDataInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Exports the private key of the wallet.
type ExportPrivateKeyRpcInputResp struct {
	Address string `json:"address" api:"required"`
	// Any of "exportPrivateKey".
	Method ExportPrivateKeyRpcInputMethod `json:"method" api:"required"`
	// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
	Params PrivateKeyExportInputResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Method      respjson.Field
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExportPrivateKeyRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *ExportPrivateKeyRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ExportPrivateKeyRpcInputResp to a
// ExportPrivateKeyRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ExportPrivateKeyRpcInput.Overrides()
func (r ExportPrivateKeyRpcInputResp) ToParam() ExportPrivateKeyRpcInput {
	return param.Override[ExportPrivateKeyRpcInput](json.RawMessage(r.RawJSON()))
}

type ExportPrivateKeyRpcInputMethod string

const (
	ExportPrivateKeyRpcInputMethodExportPrivateKey ExportPrivateKeyRpcInputMethod = "exportPrivateKey"
)

// Exports the private key of the wallet.
//
// The properties Address, Method, Params are required.
type ExportPrivateKeyRpcInput struct {
	Address string `json:"address" api:"required"`
	// Any of "exportPrivateKey".
	Method ExportPrivateKeyRpcInputMethod `json:"method,omitzero" api:"required"`
	// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
	Params PrivateKeyExportInput `json:"params,omitzero" api:"required"`
	paramObj
}

func (r ExportPrivateKeyRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow ExportPrivateKeyRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ExportPrivateKeyRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the `exportPrivateKey` RPC.
type ExportPrivateKeyRpcResponse struct {
	// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
	Data PrivateKeyExportInputResp `json:"data" api:"required"`
	// Any of "exportPrivateKey".
	Method ExportPrivateKeyRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExportPrivateKeyRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *ExportPrivateKeyRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ExportPrivateKeyRpcResponseMethod string

const (
	ExportPrivateKeyRpcResponseMethodExportPrivateKey ExportPrivateKeyRpcResponseMethod = "exportPrivateKey"
)

// Exports the seed phrase of the wallet.
type ExportSeedPhraseRpcInputResp struct {
	Address string `json:"address" api:"required"`
	// Any of "exportSeedPhrase".
	Method ExportSeedPhraseRpcInputMethod `json:"method" api:"required"`
	// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
	Params SeedPhraseExportInputResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Method      respjson.Field
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExportSeedPhraseRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *ExportSeedPhraseRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ExportSeedPhraseRpcInputResp to a
// ExportSeedPhraseRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ExportSeedPhraseRpcInput.Overrides()
func (r ExportSeedPhraseRpcInputResp) ToParam() ExportSeedPhraseRpcInput {
	return param.Override[ExportSeedPhraseRpcInput](json.RawMessage(r.RawJSON()))
}

type ExportSeedPhraseRpcInputMethod string

const (
	ExportSeedPhraseRpcInputMethodExportSeedPhrase ExportSeedPhraseRpcInputMethod = "exportSeedPhrase"
)

// Exports the seed phrase of the wallet.
//
// The properties Address, Method, Params are required.
type ExportSeedPhraseRpcInput struct {
	Address string `json:"address" api:"required"`
	// Any of "exportSeedPhrase".
	Method ExportSeedPhraseRpcInputMethod `json:"method,omitzero" api:"required"`
	// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
	Params SeedPhraseExportInput `json:"params,omitzero" api:"required"`
	paramObj
}

func (r ExportSeedPhraseRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow ExportSeedPhraseRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ExportSeedPhraseRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the `exportSeedPhrase` RPC.
type ExportSeedPhraseRpcResponse struct {
	// Response containing HPKE-encrypted wallet data (private key or seed phrase).
	Data SeedPhraseExportResponse `json:"data" api:"required"`
	// Any of "exportSeedPhrase".
	Method ExportSeedPhraseRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExportSeedPhraseRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *ExportSeedPhraseRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ExportSeedPhraseRpcResponseMethod string

const (
	ExportSeedPhraseRpcResponseMethodExportSeedPhrase ExportSeedPhraseRpcResponseMethod = "exportSeedPhrase"
)

// The export type. 'display' is for showing the key to the user in the UI,
// 'client' is for exporting to the client application.
type ExportType string

const (
	ExportTypeDisplay ExportType = "display"
	ExportTypeClient  ExportType = "client"
)

// Total fees assessed on a transfer, in BPS
type FeeConfigurationResp struct {
	// Discriminator: total fee specified in BPS.
	//
	// Any of "total_fee_bps".
	Type FeeConfigurationType `json:"type" api:"required"`
	// Total fee in basis points (1 bps = 0.01%).
	Value int64 `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FeeConfigurationResp) RawJSON() string { return r.JSON.raw }
func (r *FeeConfigurationResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this FeeConfigurationResp to a FeeConfiguration.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// FeeConfiguration.Overrides()
func (r FeeConfigurationResp) ToParam() FeeConfiguration {
	return param.Override[FeeConfiguration](json.RawMessage(r.RawJSON()))
}

// Discriminator: total fee specified in BPS.
type FeeConfigurationType string

const (
	FeeConfigurationTypeTotalFeeBps FeeConfigurationType = "total_fee_bps"
)

// Total fees assessed on a transfer, in BPS
//
// The properties Type, Value are required.
type FeeConfiguration struct {
	// Discriminator: total fee specified in BPS.
	//
	// Any of "total_fee_bps".
	Type FeeConfigurationType `json:"type,omitzero" api:"required"`
	// Total fee in basis points (1 bps = 0.01%).
	Value int64 `json:"value" api:"required"`
	paramObj
}

func (r FeeConfiguration) MarshalJSON() (data []byte, err error) {
	type shadow FeeConfiguration
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FeeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FeeLineItemUnion contains all possible properties and values from [RelayerFee],
// [PrivyFee], [DeveloperFee].
//
// Use the [FeeLineItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FeeLineItemUnion struct {
	Amount string `json:"amount"`
	// Any of "relayer", "privy", "developer".
	Type string `json:"type"`
	// This field is from variant [RelayerFee].
	Recipient StellarAddress `json:"recipient"`
	JSON      struct {
		Amount    respjson.Field
		Type      respjson.Field
		Recipient respjson.Field
		raw       string
	} `json:"-"`
}

// anyFeeLineItem is implemented by each variant of [FeeLineItemUnion] to add type
// safety for the return type of [FeeLineItemUnion.AsAny]
type anyFeeLineItem interface {
	implFeeLineItemUnion()
}

func (RelayerFee) implFeeLineItemUnion()   {}
func (PrivyFee) implFeeLineItemUnion()     {}
func (DeveloperFee) implFeeLineItemUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FeeLineItemUnion.AsAny().(type) {
//	case privyclient.RelayerFee:
//	case privyclient.PrivyFee:
//	case privyclient.DeveloperFee:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FeeLineItemUnion) AsAny() anyFeeLineItem {
	switch u.Type {
	case "relayer":
		return u.AsRelayer()
	case "privy":
		return u.AsPrivy()
	case "developer":
		return u.AsDeveloper()
	}
	return nil
}

func (u FeeLineItemUnion) AsRelayer() (v RelayerFee) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FeeLineItemUnion) AsPrivy() (v PrivyFee) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FeeLineItemUnion) AsDeveloper() (v DeveloperFee) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FeeLineItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FeeLineItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The wallet chain types that offer first class support.
type FirstClassChainType string

const (
	FirstClassChainTypeEthereum FirstClassChainType = "ethereum"
	FirstClassChainTypeSolana   FirstClassChainType = "solana"
)

// Gas cost for a blockchain action. Includes both raw base-unit amount and a
// human-readable decimal string, plus the gas token symbol.
type Gas struct {
	// Gas cost in the gas token as a human-readable decimal string (e.g. "0.0001").
	Amount string `json:"amount" api:"required"`
	// Gas cost in the gas token's base units (e.g. wei).
	BaseAmount string `json:"base_amount" api:"required"`
	// Gas token symbol (e.g. "ETH", "USDC").
	GasAsset string `json:"gas_asset" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		BaseAmount  respjson.Field
		GasAsset    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Gas) RawJSON() string { return r.JSON.raw }
func (r *Gas) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for looking up a wallet by its blockchain address.
//
// The property Address is required.
type GetByWalletAddressRequestBody struct {
	// A blockchain wallet address. Ethereum addresses are normalized to EIP-55
	// checksum format. Solana addresses are validated as base58. All other chain
	// addresses (Stellar, Tron, Sui, Aptos, etc.) are accepted as-is.
	Address Address `json:"address" api:"required"`
	// Include archived wallets in lookup. Defaults to false (archived wallets return
	// 404).
	IncludeArchived param.Opt[bool] `json:"include_archived,omitzero"`
	paramObj
}

func (r GetByWalletAddressRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow GetByWalletAddressRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GetByWalletAddressRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The next crypto deposit-account sweep into the path wallet after `after`, or
// null if none. The order object matches GET order.
type GetCryptoDepositAccountNextOrderResponse struct {
	// A crypto deposit-account sweep identified by its wallet action ID. Status is the
	// wallet-action status.
	Order GetCryptoDepositAccountOrderResponse `json:"order" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Order       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GetCryptoDepositAccountNextOrderResponse) RawJSON() string { return r.JSON.raw }
func (r *GetCryptoDepositAccountNextOrderResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A crypto deposit-account sweep identified by its wallet action ID. Status is the
// wallet-action status.
type GetCryptoDepositAccountOrderResponse struct {
	// Wallet action ID of the deposit sweep.
	ID string `json:"id" api:"required" format:"uuid"`
	// Status of a wallet action.
	//
	// Any of "pending", "succeeded", "rejected", "failed".
	Status WalletActionStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GetCryptoDepositAccountOrderResponse) RawJSON() string { return r.JSON.raw }
func (r *GetCryptoDepositAccountOrderResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The input for HD wallets.
//
// The properties Address, ChainType, EncryptionType, EntropyType, Index are
// required.
type HDInitInput struct {
	// The address of the wallet to import.
	Address string `json:"address" api:"required"`
	// The chain type of the wallet to import. Supports `ethereum`, `solana`,
	// `stellar`, `tron`, `sui`, `aptos`, and `xrpl`.
	//
	// Any of "ethereum", "solana", "stellar", "tron", "sui", "aptos", "xrpl".
	ChainType WalletImportSupportedChains `json:"chain_type,omitzero" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// The entropy type of the wallet to import.
	//
	// Any of "hd".
	EntropyType HDInitInputEntropyType `json:"entropy_type,omitzero" api:"required"`
	// The index of the wallet to import.
	Index int64 `json:"index" api:"required"`
	paramObj
}

func (r HDInitInput) MarshalJSON() (data []byte, err error) {
	type shadow HDInitInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HDInitInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The entropy type of the wallet to import.
type HDInitInputEntropyType string

const (
	HDInitInputEntropyTypeHD HDInitInputEntropyType = "hd"
)

// The submission input for importing an HD wallet.
//
// The properties Address, ChainType, Ciphertext, EncapsulatedKey, EncryptionType,
// EntropyType, Index are required.
type HDSubmitInput struct {
	// The address of the wallet to import.
	Address string `json:"address" api:"required"`
	// The chain type of the wallet to import. Supports `ethereum`, `solana`,
	// `stellar`, `tron`, `sui`, `aptos`, and `xrpl`.
	//
	// Any of "ethereum", "solana", "stellar", "tron", "sui", "aptos", "xrpl".
	ChainType WalletImportSupportedChains `json:"chain_type,omitzero" api:"required"`
	// The encrypted entropy of the wallet to import.
	Ciphertext string `json:"ciphertext" api:"required"`
	// The base64-encoded encapsulated key that was generated during encryption, for
	// use during decryption inside the TEE.
	EncapsulatedKey string `json:"encapsulated_key" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// The entropy type of the wallet to import.
	//
	// Any of "hd".
	EntropyType HDSubmitInputEntropyType `json:"entropy_type,omitzero" api:"required"`
	// The index of the wallet to import.
	Index int64 `json:"index" api:"required"`
	// Optional HPKE configuration for wallet import decryption. These parameters allow
	// importing wallets encrypted by external providers that use different HPKE
	// configurations.
	HpkeConfig HpkeImportConfig `json:"hpke_config,omitzero"`
	paramObj
}

func (r HDSubmitInput) MarshalJSON() (data []byte, err error) {
	type shadow HDSubmitInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HDSubmitInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The entropy type of the wallet to import.
type HDSubmitInputEntropyType string

const (
	HDSubmitInputEntropyTypeHD HDSubmitInputEntropyType = "hd"
)

// The AEAD algorithm used for HPKE encryption.
type HpkeAeadAlgorithm string

const (
	HpkeAeadAlgorithmChacha20Poly1305 HpkeAeadAlgorithm = "CHACHA20_POLY1305"
	HpkeAeadAlgorithmAesGcm256        HpkeAeadAlgorithm = "AES_GCM256"
)

// The encryption type of the wallet to import. Currently only supports `HPKE`.
type HpkeEncryption string

const (
	HpkeEncryptionHpke HpkeEncryption = "HPKE"
)

// Optional HPKE configuration for wallet import decryption. These parameters allow
// importing wallets encrypted by external providers that use different HPKE
// configurations.
type HpkeImportConfig struct {
	// Additional Authenticated Data (AAD) used during encryption. Should be
	// base64-encoded bytes.
	Aad param.Opt[string] `json:"aad,omitzero"`
	// Application-specific context information (INFO) used during HPKE encryption.
	// Should be base64-encoded bytes.
	Info param.Opt[string] `json:"info,omitzero"`
	// The AEAD algorithm used for HPKE encryption.
	//
	// Any of "CHACHA20_POLY1305", "AES_GCM256".
	AeadAlgorithm HpkeAeadAlgorithm `json:"aead_algorithm,omitzero"`
	paramObj
}

func (r HpkeImportConfig) MarshalJSON() (data []byte, err error) {
	type shadow HpkeImportConfig
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HpkeImportConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Hex = string

// A page of active crypto deposit accounts for a destination wallet.
type ListCryptoDepositAccountsResponse struct {
	// Items in this page.
	Data []CryptoDepositAddressRoute `json:"data" api:"required"`
	// Cursor for the next page. Null when there are no further pages.
	NextCursor string `json:"next_cursor" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ListCryptoDepositAccountsResponse) RawJSON() string { return r.JSON.raw }
func (r *ListCryptoDepositAccountsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Source for a transfer identified by a named asset (e.g. "usdc", "eth"). Use this
// variant for first-class assets maintained by Privy.
type NamedTokenTransferSourceResp struct {
	// The asset to transfer. Supported: 'usdc', 'usdb', 'usdt', 'eurc', 'ousd',
	// 'pathusd' (stablecoins), 'eth' (native Ethereum), 'sol' (native Solana).
	Asset string `json:"asset" api:"required"`
	// The blockchain network on which to perform the transfer. Supported chains
	// include: 'tempo', 'ethereum', 'base', 'arbitrum', 'polygon', 'solana', and their
	// respective testnets.
	Chain string `json:"chain" api:"required"`
	// Amount as a decimal string in the token's standard unit (e.g. "1.5" for 1.5
	// USDC, "0.01" for 0.01 ETH). For exact_input, specifies the amount to send. Not
	// in the smallest on-chain unit (wei, lamports, etc.). Maximum 100 characters.
	// Deprecated: use the top-level `amount` field instead.
	//
	// Deprecated: deprecated
	Amount string `json:"amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asset       respjson.Field
		Chain       respjson.Field
		Amount      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamedTokenTransferSourceResp) RawJSON() string { return r.JSON.raw }
func (r *NamedTokenTransferSourceResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NamedTokenTransferSourceResp to a
// NamedTokenTransferSource.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NamedTokenTransferSource.Overrides()
func (r NamedTokenTransferSourceResp) ToParam() NamedTokenTransferSource {
	return param.Override[NamedTokenTransferSource](json.RawMessage(r.RawJSON()))
}

// Source for a transfer identified by a named asset (e.g. "usdc", "eth"). Use this
// variant for first-class assets maintained by Privy.
//
// The properties Asset, Chain are required.
type NamedTokenTransferSource struct {
	// The asset to transfer. Supported: 'usdc', 'usdb', 'usdt', 'eurc', 'ousd',
	// 'pathusd' (stablecoins), 'eth' (native Ethereum), 'sol' (native Solana).
	Asset string `json:"asset" api:"required"`
	// The blockchain network on which to perform the transfer. Supported chains
	// include: 'tempo', 'ethereum', 'base', 'arbitrum', 'polygon', 'solana', and their
	// respective testnets.
	Chain string `json:"chain" api:"required"`
	// Amount as a decimal string in the token's standard unit (e.g. "1.5" for 1.5
	// USDC, "0.01" for 0.01 ETH). For exact_input, specifies the amount to send. Not
	// in the smallest on-chain unit (wei, lamports, etc.). Maximum 100 characters.
	// Deprecated: use the top-level `amount` field instead.
	//
	// Deprecated: deprecated
	Amount param.Opt[string] `json:"amount,omitzero"`
	paramObj
}

func (r NamedTokenTransferSource) MarshalJSON() (data []byte, err error) {
	type shadow NamedTokenTransferSource
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamedTokenTransferSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the NEAR `near_signTransaction` RPC to sign a transaction. The caller
// is responsible for broadcasting.
type NearSignTransactionRpcRequestBodyResp struct {
	// Any of "near_signTransaction".
	Method NearSignTransactionRpcRequestBodyMethod `json:"method" api:"required"`
	// Parameters for the NEAR `near_signTransaction` RPC.
	Params NearSignTransactionRpcRequestBodyParamsResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NearSignTransactionRpcRequestBodyResp) RawJSON() string { return r.JSON.raw }
func (r *NearSignTransactionRpcRequestBodyResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NearSignTransactionRpcRequestBodyResp to a
// NearSignTransactionRpcRequestBody.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NearSignTransactionRpcRequestBody.Overrides()
func (r NearSignTransactionRpcRequestBodyResp) ToParam() NearSignTransactionRpcRequestBody {
	return param.Override[NearSignTransactionRpcRequestBody](json.RawMessage(r.RawJSON()))
}

type NearSignTransactionRpcRequestBodyMethod string

const (
	NearSignTransactionRpcRequestBodyMethodNearSignTransaction NearSignTransactionRpcRequestBodyMethod = "near_signTransaction"
)

// Executes the NEAR `near_signTransaction` RPC to sign a transaction. The caller
// is responsible for broadcasting.
//
// The properties Method, Params are required.
type NearSignTransactionRpcRequestBody struct {
	// Any of "near_signTransaction".
	Method NearSignTransactionRpcRequestBodyMethod `json:"method,omitzero" api:"required"`
	// Parameters for the NEAR `near_signTransaction` RPC.
	Params NearSignTransactionRpcRequestBodyParams `json:"params,omitzero" api:"required"`
	paramObj
}

func (r NearSignTransactionRpcRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow NearSignTransactionRpcRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NearSignTransactionRpcRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the NEAR `near_signTransaction` RPC.
type NearSignTransactionRpcRequestBodyParamsResp struct {
	// A non-empty, base64-encoded Borsh NEAR Transaction.
	Transaction NearUnsignedTransactionBorshBase64 `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NearSignTransactionRpcRequestBodyParamsResp) RawJSON() string { return r.JSON.raw }
func (r *NearSignTransactionRpcRequestBodyParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NearSignTransactionRpcRequestBodyParamsResp to a
// NearSignTransactionRpcRequestBodyParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NearSignTransactionRpcRequestBodyParams.Overrides()
func (r NearSignTransactionRpcRequestBodyParamsResp) ToParam() NearSignTransactionRpcRequestBodyParams {
	return param.Override[NearSignTransactionRpcRequestBodyParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the NEAR `near_signTransaction` RPC.
//
// The property Transaction is required.
type NearSignTransactionRpcRequestBodyParams struct {
	// A non-empty, base64-encoded Borsh NEAR Transaction.
	Transaction NearUnsignedTransactionBorshBase64 `json:"transaction" api:"required"`
	paramObj
}

func (r NearSignTransactionRpcRequestBodyParams) MarshalJSON() (data []byte, err error) {
	type shadow NearSignTransactionRpcRequestBodyParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NearSignTransactionRpcRequestBodyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the NEAR `near_signTransaction` RPC.
type NearSignTransactionRpcResponse struct {
	// Data returned by the NEAR `near_signTransaction` RPC.
	Data NearSignTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "near_signTransaction".
	Method NearSignTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NearSignTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *NearSignTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NearSignTransactionRpcResponseMethod string

const (
	NearSignTransactionRpcResponseMethodNearSignTransaction NearSignTransactionRpcResponseMethod = "near_signTransaction"
)

// Data returned by the NEAR `near_signTransaction` RPC.
type NearSignTransactionRpcResponseData struct {
	// Any of "base64".
	Encoding NearSignTransactionRpcResponseDataEncoding `json:"encoding" api:"required"`
	// A non-empty, base64-encoded NEAR Ed25519 SignedTransaction.
	SignedTransaction NearSignedTransactionBorshBase64 `json:"signed_transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding          respjson.Field
		SignedTransaction respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NearSignTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *NearSignTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NearSignTransactionRpcResponseDataEncoding string

const (
	NearSignTransactionRpcResponseDataEncodingBase64 NearSignTransactionRpcResponseDataEncoding = "base64"
)

type NearSignedTransactionBorshBase64 = string

type NearUnsignedTransactionBorshBase64 = string

// A Spark token output with its previous transaction data.
type OutputWithPreviousTransactionDataResp struct {
	PreviousTransactionHash string  `json:"previous_transaction_hash" api:"required"`
	PreviousTransactionVout float64 `json:"previous_transaction_vout" api:"required"`
	// A Spark token output.
	Output TokenOutputResp `json:"output"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PreviousTransactionHash respjson.Field
		PreviousTransactionVout respjson.Field
		Output                  respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutputWithPreviousTransactionDataResp) RawJSON() string { return r.JSON.raw }
func (r *OutputWithPreviousTransactionDataResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this OutputWithPreviousTransactionDataResp to a
// OutputWithPreviousTransactionData.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// OutputWithPreviousTransactionData.Overrides()
func (r OutputWithPreviousTransactionDataResp) ToParam() OutputWithPreviousTransactionData {
	return param.Override[OutputWithPreviousTransactionData](json.RawMessage(r.RawJSON()))
}

// A Spark token output with its previous transaction data.
//
// The properties PreviousTransactionHash, PreviousTransactionVout are required.
type OutputWithPreviousTransactionData struct {
	PreviousTransactionHash string  `json:"previous_transaction_hash" api:"required"`
	PreviousTransactionVout float64 `json:"previous_transaction_vout" api:"required"`
	// A Spark token output.
	Output TokenOutput `json:"output,omitzero"`
	paramObj
}

func (r OutputWithPreviousTransactionData) MarshalJSON() (data []byte, err error) {
	type shadow OutputWithPreviousTransactionData
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OutputWithPreviousTransactionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PolicyInput []PolicyID

// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
type PrivateKeyExportInputResp struct {
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type" api:"required"`
	// The recipient public key for HPKE encryption, in PEM or DER (base64-encoded)
	// format.
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key" api:"required"`
	ExportSeedPhrase   bool               `json:"export_seed_phrase"`
	// The export type. 'display' is for showing the key to the user in the UI,
	// 'client' is for exporting to the client application.
	//
	// Any of "display", "client".
	ExportType ExportType `json:"export_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EncryptionType     respjson.Field
		RecipientPublicKey respjson.Field
		ExportSeedPhrase   respjson.Field
		ExportType         respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrivateKeyExportInputResp) RawJSON() string { return r.JSON.raw }
func (r *PrivateKeyExportInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PrivateKeyExportInputResp to a PrivateKeyExportInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PrivateKeyExportInput.Overrides()
func (r PrivateKeyExportInputResp) ToParam() PrivateKeyExportInput {
	return param.Override[PrivateKeyExportInput](json.RawMessage(r.RawJSON()))
}

// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
//
// The properties EncryptionType, RecipientPublicKey are required.
type PrivateKeyExportInput struct {
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// The recipient public key for HPKE encryption, in PEM or DER (base64-encoded)
	// format.
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key" api:"required"`
	ExportSeedPhrase   param.Opt[bool]    `json:"export_seed_phrase,omitzero"`
	// The export type. 'display' is for showing the key to the user in the UI,
	// 'client' is for exporting to the client application.
	//
	// Any of "display", "client".
	ExportType ExportType `json:"export_type,omitzero"`
	paramObj
}

func (r PrivateKeyExportInput) MarshalJSON() (data []byte, err error) {
	type shadow PrivateKeyExportInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrivateKeyExportInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The input for private key wallets.
//
// The properties Address, ChainType, EncryptionType, EntropyType are required.
type PrivateKeyInitInput struct {
	// The address of the wallet to import.
	Address string `json:"address" api:"required"`
	// The chain type of the wallet to import. Supports `ethereum`, `solana`,
	// `stellar`, `tron`, `sui`, `aptos`, and `xrpl`.
	//
	// Any of "ethereum", "solana", "stellar", "tron", "sui", "aptos", "xrpl".
	ChainType WalletImportSupportedChains `json:"chain_type,omitzero" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// Any of "private-key".
	EntropyType PrivateKeyInitInputEntropyType `json:"entropy_type,omitzero" api:"required"`
	paramObj
}

func (r PrivateKeyInitInput) MarshalJSON() (data []byte, err error) {
	type shadow PrivateKeyInitInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrivateKeyInitInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrivateKeyInitInputEntropyType string

const (
	PrivateKeyInitInputEntropyTypePrivateKey PrivateKeyInitInputEntropyType = "private-key"
)

// The submission input for importing a private key wallet.
//
// The properties Address, ChainType, Ciphertext, EncapsulatedKey, EncryptionType,
// EntropyType are required.
type PrivateKeySubmitInput struct {
	// The address of the wallet to import.
	Address string `json:"address" api:"required"`
	// The chain type of the wallet to import. Supports `ethereum`, `solana`,
	// `stellar`, `tron`, `sui`, `aptos`, and `xrpl`.
	//
	// Any of "ethereum", "solana", "stellar", "tron", "sui", "aptos", "xrpl".
	ChainType WalletImportSupportedChains `json:"chain_type,omitzero" api:"required"`
	// The encrypted entropy of the wallet to import.
	Ciphertext string `json:"ciphertext" api:"required"`
	// The base64-encoded encapsulated key that was generated during encryption, for
	// use during decryption inside the TEE.
	EncapsulatedKey string `json:"encapsulated_key" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// Any of "private-key".
	EntropyType PrivateKeySubmitInputEntropyType `json:"entropy_type,omitzero" api:"required"`
	// Optional HPKE configuration for wallet import decryption. These parameters allow
	// importing wallets encrypted by external providers that use different HPKE
	// configurations.
	HpkeConfig HpkeImportConfig `json:"hpke_config,omitzero"`
	paramObj
}

func (r PrivateKeySubmitInput) MarshalJSON() (data []byte, err error) {
	type shadow PrivateKeySubmitInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrivateKeySubmitInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrivateKeySubmitInputEntropyType string

const (
	PrivateKeySubmitInputEntropyTypePrivateKey PrivateKeySubmitInputEntropyType = "private-key"
)

// Estimated fee paid to Privy.
type PrivyFee struct {
	// Amount in USD (in decimals).
	Amount string `json:"amount" api:"required"`
	// Any of "privy".
	Type PrivyFeeType `json:"type" api:"required"`
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	Recipient StellarAddress `json:"recipient"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Type        respjson.Field
		Recipient   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrivyFee) RawJSON() string { return r.JSON.raw }
func (r *PrivyFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrivyFeeType string

const (
	PrivyFeeTypePrivy PrivyFeeType = "privy"
)

// QuantityUnionResp contains all possible properties and values from [Hex],
// [int64].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfInt]
type QuantityUnionResp struct {
	// This field will be present if the value is a [Hex] instead of an object.
	OfString Hex `json:",inline"`
	// This field will be present if the value is a [int64] instead of an object.
	OfInt int64 `json:",inline"`
	JSON  struct {
		OfString respjson.Field
		OfInt    respjson.Field
		raw      string
	} `json:"-"`
}

func (u QuantityUnionResp) AsString() (v Hex) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u QuantityUnionResp) AsInt() (v int64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u QuantityUnionResp) RawJSON() string { return u.JSON.raw }

func (r *QuantityUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this QuantityUnionResp to a QuantityUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// QuantityUnion.Overrides()
func (r QuantityUnionResp) ToParam() QuantityUnion {
	return param.Override[QuantityUnion](json.RawMessage(r.RawJSON()))
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type QuantityUnion struct {
	OfString param.Opt[Hex]   `json:",omitzero,inline"`
	OfInt    param.Opt[int64] `json:",omitzero,inline"`
	paramUnion
}

func (u QuantityUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfInt)
}
func (u *QuantityUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Encoding scheme for bytes in the `raw_sign` RPC.
type RawSignBytesEncoding string

const (
	RawSignBytesEncodingUtf8   RawSignBytesEncoding = "utf-8"
	RawSignBytesEncodingHex    RawSignBytesEncoding = "hex"
	RawSignBytesEncodingBase64 RawSignBytesEncoding = "base64"
)

// Hash function for bytes in the `raw_sign` RPC.
type RawSignBytesHashFunction string

const (
	RawSignBytesHashFunctionKeccak256  RawSignBytesHashFunction = "keccak256"
	RawSignBytesHashFunctionSha256     RawSignBytesHashFunction = "sha256"
	RawSignBytesHashFunctionBlake2b256 RawSignBytesHashFunction = "blake2b256"
)

// Parameters for hashing and signing bytes with the `raw_sign` RPC.
type RawSignBytesParamsResp struct {
	// The bytes to hash and sign.
	Bytes string `json:"bytes" api:"required"`
	// Encoding scheme for bytes in the `raw_sign` RPC.
	//
	// Any of "utf-8", "hex", "base64".
	Encoding RawSignBytesEncoding `json:"encoding" api:"required"`
	// Hash function for bytes in the `raw_sign` RPC.
	//
	// Any of "keccak256", "sha256", "blake2b256".
	HashFunction RawSignBytesHashFunction `json:"hash_function" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bytes        respjson.Field
		Encoding     respjson.Field
		HashFunction respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawSignBytesParamsResp) RawJSON() string { return r.JSON.raw }
func (r *RawSignBytesParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RawSignBytesParamsResp to a RawSignBytesParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RawSignBytesParams.Overrides()
func (r RawSignBytesParamsResp) ToParam() RawSignBytesParams {
	return param.Override[RawSignBytesParams](json.RawMessage(r.RawJSON()))
}

// Parameters for hashing and signing bytes with the `raw_sign` RPC.
//
// The properties Bytes, Encoding, HashFunction are required.
type RawSignBytesParams struct {
	// The bytes to hash and sign.
	Bytes string `json:"bytes" api:"required"`
	// Encoding scheme for bytes in the `raw_sign` RPC.
	//
	// Any of "utf-8", "hex", "base64".
	Encoding RawSignBytesEncoding `json:"encoding,omitzero" api:"required"`
	// Hash function for bytes in the `raw_sign` RPC.
	//
	// Any of "keccak256", "sha256", "blake2b256".
	HashFunction RawSignBytesHashFunction `json:"hash_function,omitzero" api:"required"`
	paramObj
}

func (r RawSignBytesParams) MarshalJSON() (data []byte, err error) {
	type shadow RawSignBytesParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RawSignBytesParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for signing a pre-computed hash with the `raw_sign` RPC.
type RawSignHashParamsResp struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Hash Hex `json:"hash" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hash        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawSignHashParamsResp) RawJSON() string { return r.JSON.raw }
func (r *RawSignHashParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RawSignHashParamsResp to a RawSignHashParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RawSignHashParams.Overrides()
func (r RawSignHashParamsResp) ToParam() RawSignHashParams {
	return param.Override[RawSignHashParams](json.RawMessage(r.RawJSON()))
}

// Parameters for signing a pre-computed hash with the `raw_sign` RPC.
//
// The property Hash is required.
type RawSignHashParams struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Hash Hex `json:"hash" api:"required"`
	paramObj
}

func (r RawSignHashParams) MarshalJSON() (data []byte, err error) {
	type shadow RawSignHashParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RawSignHashParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provide either `hash` (to sign a pre-computed hash) OR `bytes`, `encoding`, and
// `hash_function` (to hash and then sign). These options are mutually exclusive.
type RawSignInputResp struct {
	// Parameters for the `raw_sign` RPC.
	Params RawSignInputParamsUnionResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawSignInputResp) RawJSON() string { return r.JSON.raw }
func (r *RawSignInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RawSignInputResp to a RawSignInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RawSignInput.Overrides()
func (r RawSignInputResp) ToParam() RawSignInput {
	return param.Override[RawSignInput](json.RawMessage(r.RawJSON()))
}

// Provide either `hash` (to sign a pre-computed hash) OR `bytes`, `encoding`, and
// `hash_function` (to hash and then sign). These options are mutually exclusive.
//
// The property Params is required.
type RawSignInput struct {
	// Parameters for the `raw_sign` RPC.
	Params RawSignInputParamsUnion `json:"params,omitzero" api:"required"`
	paramObj
}

func (r RawSignInput) MarshalJSON() (data []byte, err error) {
	type shadow RawSignInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RawSignInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// RawSignInputParamsUnionResp contains all possible properties and values from
// [RawSignHashParamsResp], [RawSignBytesParamsResp].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type RawSignInputParamsUnionResp struct {
	// This field is from variant [RawSignHashParamsResp].
	Hash Hex `json:"hash"`
	// This field is from variant [RawSignBytesParamsResp].
	Bytes string `json:"bytes"`
	// This field is from variant [RawSignBytesParamsResp].
	Encoding RawSignBytesEncoding `json:"encoding"`
	// This field is from variant [RawSignBytesParamsResp].
	HashFunction RawSignBytesHashFunction `json:"hash_function"`
	JSON         struct {
		Hash         respjson.Field
		Bytes        respjson.Field
		Encoding     respjson.Field
		HashFunction respjson.Field
		raw          string
	} `json:"-"`
}

func (u RawSignInputParamsUnionResp) AsRawSignHashParams() (v RawSignHashParamsResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u RawSignInputParamsUnionResp) AsRawSignBytesParams() (v RawSignBytesParamsResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u RawSignInputParamsUnionResp) RawJSON() string { return u.JSON.raw }

func (r *RawSignInputParamsUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RawSignInputParamsUnionResp to a RawSignInputParamsUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RawSignInputParamsUnion.Overrides()
func (r RawSignInputParamsUnionResp) ToParam() RawSignInputParamsUnion {
	return param.Override[RawSignInputParamsUnion](json.RawMessage(r.RawJSON()))
}

func RawSignInputParamsOfRawSignHashs(hash Hex) RawSignInputParamsUnion {
	var variant RawSignHashParams
	variant.Hash = hash
	return RawSignInputParamsUnion{OfRawSignHashs: &variant}
}

func RawSignInputParamsOfRawSignBytess(bytes string, encoding RawSignBytesEncoding, hashFunction RawSignBytesHashFunction) RawSignInputParamsUnion {
	var variant RawSignBytesParams
	variant.Bytes = bytes
	variant.Encoding = encoding
	variant.HashFunction = hashFunction
	return RawSignInputParamsUnion{OfRawSignBytess: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type RawSignInputParamsUnion struct {
	OfRawSignHashs  *RawSignHashParams  `json:",omitzero,inline"`
	OfRawSignBytess *RawSignBytesParams `json:",omitzero,inline"`
	paramUnion
}

func (u RawSignInputParamsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRawSignHashs, u.OfRawSignBytess)
}
func (u *RawSignInputParamsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Response to the `raw_sign` RPC.
type RawSignResponse struct {
	// Data returned by the `raw_sign` RPC.
	Data RawSignResponseData `json:"data" api:"required"`
	// Any of "raw_sign".
	Method RawSignResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawSignResponse) RawJSON() string { return r.JSON.raw }
func (r *RawSignResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RawSignResponseMethod string

const (
	RawSignResponseMethodRawSign RawSignResponseMethod = "raw_sign"
)

// Data returned by the `raw_sign` RPC.
type RawSignResponseData struct {
	// Any of "hex".
	Encoding RawSignResponseDataEncoding `json:"encoding" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Signature Hex `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawSignResponseData) RawJSON() string { return r.JSON.raw }
func (r *RawSignResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RawSignResponseDataEncoding string

const (
	RawSignResponseDataEncodingHex RawSignResponseDataEncoding = "hex"
)

// The response from authenticating a wallet without encryption, containing a raw
// authorization key and wallet data.
type RawWalletAuthenticateResponse struct {
	// The raw authorization key data.
	AuthorizationKey string `json:"authorization_key" api:"required"`
	// The expiration time of the authorization key in milliseconds since the epoch.
	ExpiresAt float64  `json:"expires_at" api:"required"`
	Wallets   []Wallet `json:"wallets" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthorizationKey respjson.Field
		ExpiresAt        respjson.Field
		Wallets          respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawWalletAuthenticateResponse) RawJSON() string { return r.JSON.raw }
func (r *RawWalletAuthenticateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecipientPublicKey = string

// Estimated fee paid to the relayer.
type RelayerFee struct {
	// Amount in USD (in decimals).
	Amount string `json:"amount" api:"required"`
	// Any of "relayer".
	Type RelayerFeeType `json:"type" api:"required"`
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	Recipient StellarAddress `json:"recipient"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Type        respjson.Field
		Recipient   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RelayerFee) RawJSON() string { return r.JSON.raw }
func (r *RelayerFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RelayerFeeType string

const (
	RelayerFeeTypeRelayer RelayerFeeType = "relayer"
)

type RpcSponsorAsset = string

// Options for user-pays gas sponsorship on the RPC endpoint. When provided
// alongside `sponsor: true`, controls which token asset the user pays gas with.
type RpcSponsorOptionsResp struct {
	// Token asset identifier for user-pays gas sponsorship. Common values: 'usdc',
	// 'usdt', 'eurc', 'usdg', 'usdc_e'. Available tokens vary by chain.
	Asset RpcSponsorAsset `json:"asset" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asset       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RpcSponsorOptionsResp) RawJSON() string { return r.JSON.raw }
func (r *RpcSponsorOptionsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RpcSponsorOptionsResp to a RpcSponsorOptions.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RpcSponsorOptions.Overrides()
func (r RpcSponsorOptionsResp) ToParam() RpcSponsorOptions {
	return param.Override[RpcSponsorOptions](json.RawMessage(r.RawJSON()))
}

// Options for user-pays gas sponsorship on the RPC endpoint. When provided
// alongside `sponsor: true`, controls which token asset the user pays gas with.
//
// The property Asset is required.
type RpcSponsorOptions struct {
	// Token asset identifier for user-pays gas sponsorship. Common values: 'usdc',
	// 'usdt', 'eurc', 'usdg', 'usdc_e'. Available tokens vary by chain.
	Asset RpcSponsorAsset `json:"asset" api:"required"`
	paramObj
}

func (r RpcSponsorOptions) MarshalJSON() (data []byte, err error) {
	type shadow RpcSponsorOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RpcSponsorOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
type SeedPhraseExportInputResp struct {
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type" api:"required"`
	// The recipient public key for HPKE encryption, in PEM or DER (base64-encoded)
	// format.
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key" api:"required"`
	ExportSeedPhrase   bool               `json:"export_seed_phrase"`
	// The export type. 'display' is for showing the key to the user in the UI,
	// 'client' is for exporting to the client application.
	//
	// Any of "display", "client".
	ExportType ExportType `json:"export_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EncryptionType     respjson.Field
		RecipientPublicKey respjson.Field
		ExportSeedPhrase   respjson.Field
		ExportType         respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SeedPhraseExportInputResp) RawJSON() string { return r.JSON.raw }
func (r *SeedPhraseExportInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SeedPhraseExportInputResp to a SeedPhraseExportInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SeedPhraseExportInput.Overrides()
func (r SeedPhraseExportInputResp) ToParam() SeedPhraseExportInput {
	return param.Override[SeedPhraseExportInput](json.RawMessage(r.RawJSON()))
}

// Input for exporting a wallet (private key or seed phrase) with HPKE encryption.
//
// The properties EncryptionType, RecipientPublicKey are required.
type SeedPhraseExportInput struct {
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// The recipient public key for HPKE encryption, in PEM or DER (base64-encoded)
	// format.
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key" api:"required"`
	ExportSeedPhrase   param.Opt[bool]    `json:"export_seed_phrase,omitzero"`
	// The export type. 'display' is for showing the key to the user in the UI,
	// 'client' is for exporting to the client application.
	//
	// Any of "display", "client".
	ExportType ExportType `json:"export_type,omitzero"`
	paramObj
}

func (r SeedPhraseExportInput) MarshalJSON() (data []byte, err error) {
	type shadow SeedPhraseExportInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SeedPhraseExportInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response containing HPKE-encrypted wallet data (private key or seed phrase).
type SeedPhraseExportResponse struct {
	Ciphertext      string `json:"ciphertext" api:"required"`
	EncapsulatedKey string `json:"encapsulated_key" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ciphertext      respjson.Field
		EncapsulatedKey respjson.Field
		EncryptionType  respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SeedPhraseExportResponse) RawJSON() string { return r.JSON.raw }
func (r *SeedPhraseExportResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Options controlling signature production for personal_sign and
// eth_signTypedData_v4.
type SignatureOptionsResp struct {
	// The type of cryptographic signature to produce. Use "ecdsa" for standard ECDSA
	// signatures, or "erc1271" for ERC-1271 compliant signatures for smart account
	// wallets.
	//
	// Any of "ecdsa", "erc1271".
	Type SignatureType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SignatureOptionsResp) RawJSON() string { return r.JSON.raw }
func (r *SignatureOptionsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SignatureOptionsResp to a SignatureOptions.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SignatureOptions.Overrides()
func (r SignatureOptionsResp) ToParam() SignatureOptions {
	return param.Override[SignatureOptions](json.RawMessage(r.RawJSON()))
}

// Options controlling signature production for personal_sign and
// eth_signTypedData_v4.
//
// The property Type is required.
type SignatureOptions struct {
	// The type of cryptographic signature to produce. Use "ecdsa" for standard ECDSA
	// signatures, or "erc1271" for ERC-1271 compliant signatures for smart account
	// wallets.
	//
	// Any of "ecdsa", "erc1271".
	Type SignatureType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r SignatureOptions) MarshalJSON() (data []byte, err error) {
	type shadow SignatureOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SignatureOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of cryptographic signature to produce. Use "ecdsa" for standard ECDSA
// signatures, or "erc1271" for ERC-1271 compliant signatures for smart account
// wallets.
type SignatureType string

const (
	SignatureTypeEcdsa   SignatureType = "ecdsa"
	SignatureTypeErc1271 SignatureType = "erc1271"
)

// Executes the SVM `signAndSendTransaction` RPC to sign and broadcast a
// transaction.
type SolanaSignAndSendTransactionRpcInputResp struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2" api:"required"`
	// Any of "signAndSendTransaction".
	Method SolanaSignAndSendTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the SVM `signAndSendTransaction` RPC.
	Params  SolanaSignAndSendTransactionRpcInputParamsResp `json:"params" api:"required"`
	Address string                                         `json:"address"`
	// Any of "solana".
	ChainType           SolanaSignAndSendTransactionRpcInputChainType `json:"chain_type"`
	OptimisticBroadcast bool                                          `json:"optimistic_broadcast"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID string `json:"reference_id"`
	Sponsor     bool   `json:"sponsor"`
	// Options for user-pays gas sponsorship on the RPC endpoint. When provided
	// alongside `sponsor: true`, controls which token asset the user pays gas with.
	SponsorOptions RpcSponsorOptionsResp `json:"sponsor_options"`
	WalletID       string                `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2               respjson.Field
		Method              respjson.Field
		Params              respjson.Field
		Address             respjson.Field
		ChainType           respjson.Field
		OptimisticBroadcast respjson.Field
		ReferenceID         respjson.Field
		Sponsor             respjson.Field
		SponsorOptions      respjson.Field
		WalletID            respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignAndSendTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignAndSendTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SolanaSignAndSendTransactionRpcInputResp to a
// SolanaSignAndSendTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SolanaSignAndSendTransactionRpcInput.Overrides()
func (r SolanaSignAndSendTransactionRpcInputResp) ToParam() SolanaSignAndSendTransactionRpcInput {
	return param.Override[SolanaSignAndSendTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type SolanaSignAndSendTransactionRpcInputMethod string

const (
	SolanaSignAndSendTransactionRpcInputMethodSignAndSendTransaction SolanaSignAndSendTransactionRpcInputMethod = "signAndSendTransaction"
)

type SolanaSignAndSendTransactionRpcInputChainType string

const (
	SolanaSignAndSendTransactionRpcInputChainTypeSolana SolanaSignAndSendTransactionRpcInputChainType = "solana"
)

// Executes the SVM `signAndSendTransaction` RPC to sign and broadcast a
// transaction.
//
// The properties Caip2, Method, Params are required.
type SolanaSignAndSendTransactionRpcInput struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2" api:"required"`
	// Any of "signAndSendTransaction".
	Method SolanaSignAndSendTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the SVM `signAndSendTransaction` RPC.
	Params              SolanaSignAndSendTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	Address             param.Opt[string]                          `json:"address,omitzero"`
	OptimisticBroadcast param.Opt[bool]                            `json:"optimistic_broadcast,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	Sponsor     param.Opt[bool]   `json:"sponsor,omitzero"`
	WalletID    param.Opt[string] `json:"wallet_id,omitzero"`
	// Any of "solana".
	ChainType SolanaSignAndSendTransactionRpcInputChainType `json:"chain_type,omitzero"`
	// Options for user-pays gas sponsorship on the RPC endpoint. When provided
	// alongside `sponsor: true`, controls which token asset the user pays gas with.
	SponsorOptions RpcSponsorOptions `json:"sponsor_options,omitzero"`
	paramObj
}

func (r SolanaSignAndSendTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SolanaSignAndSendTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SolanaSignAndSendTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the SVM `signAndSendTransaction` RPC.
type SolanaSignAndSendTransactionRpcInputParamsResp struct {
	// Any of "base64".
	Encoding    SolanaSignAndSendTransactionRpcInputParamsEncoding `json:"encoding" api:"required"`
	Transaction string                                             `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignAndSendTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignAndSendTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SolanaSignAndSendTransactionRpcInputParamsResp to a
// SolanaSignAndSendTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SolanaSignAndSendTransactionRpcInputParams.Overrides()
func (r SolanaSignAndSendTransactionRpcInputParamsResp) ToParam() SolanaSignAndSendTransactionRpcInputParams {
	return param.Override[SolanaSignAndSendTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

type SolanaSignAndSendTransactionRpcInputParamsEncoding string

const (
	SolanaSignAndSendTransactionRpcInputParamsEncodingBase64 SolanaSignAndSendTransactionRpcInputParamsEncoding = "base64"
)

// Parameters for the SVM `signAndSendTransaction` RPC.
//
// The properties Encoding, Transaction are required.
type SolanaSignAndSendTransactionRpcInputParams struct {
	// Any of "base64".
	Encoding    SolanaSignAndSendTransactionRpcInputParamsEncoding `json:"encoding,omitzero" api:"required"`
	Transaction string                                             `json:"transaction" api:"required"`
	paramObj
}

func (r SolanaSignAndSendTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SolanaSignAndSendTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SolanaSignAndSendTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the SVM `signAndSendTransaction` RPC.
type SolanaSignAndSendTransactionRpcResponse struct {
	// Data returned by the SVM `signAndSendTransaction` RPC.
	Data SolanaSignAndSendTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "signAndSendTransaction".
	Method SolanaSignAndSendTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignAndSendTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignAndSendTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SolanaSignAndSendTransactionRpcResponseMethod string

const (
	SolanaSignAndSendTransactionRpcResponseMethodSignAndSendTransaction SolanaSignAndSendTransactionRpcResponseMethod = "signAndSendTransaction"
)

// Data returned by the SVM `signAndSendTransaction` RPC.
type SolanaSignAndSendTransactionRpcResponseData struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2  `json:"caip2" api:"required"`
	Hash  string `json:"hash" api:"required"`
	// Developer-provided reference ID, if one was included in the request.
	ReferenceID       string `json:"reference_id" api:"nullable"`
	SignedTransaction string `json:"signed_transaction"`
	TransactionID     string `json:"transaction_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2             respjson.Field
		Hash              respjson.Field
		ReferenceID       respjson.Field
		SignedTransaction respjson.Field
		TransactionID     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignAndSendTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignAndSendTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the SVM `signMessage` RPC to sign a message.
type SolanaSignMessageRpcInputResp struct {
	// Any of "signMessage".
	Method SolanaSignMessageRpcInputMethod `json:"method" api:"required"`
	// Parameters for the SVM `signMessage` RPC.
	Params  SolanaSignMessageRpcInputParamsResp `json:"params" api:"required"`
	Address string                              `json:"address"`
	// Any of "solana".
	ChainType SolanaSignMessageRpcInputChainType `json:"chain_type"`
	WalletID  string                             `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Address     respjson.Field
		ChainType   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignMessageRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignMessageRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SolanaSignMessageRpcInputResp to a
// SolanaSignMessageRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SolanaSignMessageRpcInput.Overrides()
func (r SolanaSignMessageRpcInputResp) ToParam() SolanaSignMessageRpcInput {
	return param.Override[SolanaSignMessageRpcInput](json.RawMessage(r.RawJSON()))
}

type SolanaSignMessageRpcInputMethod string

const (
	SolanaSignMessageRpcInputMethodSignMessage SolanaSignMessageRpcInputMethod = "signMessage"
)

type SolanaSignMessageRpcInputChainType string

const (
	SolanaSignMessageRpcInputChainTypeSolana SolanaSignMessageRpcInputChainType = "solana"
)

// Executes the SVM `signMessage` RPC to sign a message.
//
// The properties Method, Params are required.
type SolanaSignMessageRpcInput struct {
	// Any of "signMessage".
	Method SolanaSignMessageRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the SVM `signMessage` RPC.
	Params   SolanaSignMessageRpcInputParams `json:"params,omitzero" api:"required"`
	Address  param.Opt[string]               `json:"address,omitzero"`
	WalletID param.Opt[string]               `json:"wallet_id,omitzero"`
	// Any of "solana".
	ChainType SolanaSignMessageRpcInputChainType `json:"chain_type,omitzero"`
	paramObj
}

func (r SolanaSignMessageRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SolanaSignMessageRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SolanaSignMessageRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the SVM `signMessage` RPC.
type SolanaSignMessageRpcInputParamsResp struct {
	// Any of "base64".
	Encoding SolanaSignMessageRpcInputParamsEncoding `json:"encoding" api:"required"`
	Message  string                                  `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignMessageRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignMessageRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SolanaSignMessageRpcInputParamsResp to a
// SolanaSignMessageRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SolanaSignMessageRpcInputParams.Overrides()
func (r SolanaSignMessageRpcInputParamsResp) ToParam() SolanaSignMessageRpcInputParams {
	return param.Override[SolanaSignMessageRpcInputParams](json.RawMessage(r.RawJSON()))
}

type SolanaSignMessageRpcInputParamsEncoding string

const (
	SolanaSignMessageRpcInputParamsEncodingBase64 SolanaSignMessageRpcInputParamsEncoding = "base64"
)

// Parameters for the SVM `signMessage` RPC.
//
// The properties Encoding, Message are required.
type SolanaSignMessageRpcInputParams struct {
	// Any of "base64".
	Encoding SolanaSignMessageRpcInputParamsEncoding `json:"encoding,omitzero" api:"required"`
	Message  string                                  `json:"message" api:"required"`
	paramObj
}

func (r SolanaSignMessageRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SolanaSignMessageRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SolanaSignMessageRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the SVM `signMessage` RPC.
type SolanaSignMessageRpcResponse struct {
	// Data returned by the SVM `signMessage` RPC.
	Data SolanaSignMessageRpcResponseData `json:"data" api:"required"`
	// Any of "signMessage".
	Method SolanaSignMessageRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignMessageRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignMessageRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SolanaSignMessageRpcResponseMethod string

const (
	SolanaSignMessageRpcResponseMethodSignMessage SolanaSignMessageRpcResponseMethod = "signMessage"
)

// Data returned by the SVM `signMessage` RPC.
type SolanaSignMessageRpcResponseData struct {
	// Any of "base64".
	Encoding  SolanaSignMessageRpcResponseDataEncoding `json:"encoding" api:"required"`
	Signature string                                   `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignMessageRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignMessageRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SolanaSignMessageRpcResponseDataEncoding string

const (
	SolanaSignMessageRpcResponseDataEncodingBase64 SolanaSignMessageRpcResponseDataEncoding = "base64"
)

// Executes the SVM `signTransaction` RPC to sign a transaction.
type SolanaSignTransactionRpcInputResp struct {
	// Any of "signTransaction".
	Method SolanaSignTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the SVM `signTransaction` RPC.
	Params  SolanaSignTransactionRpcInputParamsResp `json:"params" api:"required"`
	Address string                                  `json:"address"`
	// Any of "solana".
	ChainType SolanaSignTransactionRpcInputChainType `json:"chain_type"`
	WalletID  string                                 `json:"wallet_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Address     respjson.Field
		ChainType   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SolanaSignTransactionRpcInputResp to a
// SolanaSignTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SolanaSignTransactionRpcInput.Overrides()
func (r SolanaSignTransactionRpcInputResp) ToParam() SolanaSignTransactionRpcInput {
	return param.Override[SolanaSignTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type SolanaSignTransactionRpcInputMethod string

const (
	SolanaSignTransactionRpcInputMethodSignTransaction SolanaSignTransactionRpcInputMethod = "signTransaction"
)

type SolanaSignTransactionRpcInputChainType string

const (
	SolanaSignTransactionRpcInputChainTypeSolana SolanaSignTransactionRpcInputChainType = "solana"
)

// Executes the SVM `signTransaction` RPC to sign a transaction.
//
// The properties Method, Params are required.
type SolanaSignTransactionRpcInput struct {
	// Any of "signTransaction".
	Method SolanaSignTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the SVM `signTransaction` RPC.
	Params   SolanaSignTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	Address  param.Opt[string]                   `json:"address,omitzero"`
	WalletID param.Opt[string]                   `json:"wallet_id,omitzero"`
	// Any of "solana".
	ChainType SolanaSignTransactionRpcInputChainType `json:"chain_type,omitzero"`
	paramObj
}

func (r SolanaSignTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SolanaSignTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SolanaSignTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the SVM `signTransaction` RPC.
type SolanaSignTransactionRpcInputParamsResp struct {
	// Any of "base64".
	Encoding    SolanaSignTransactionRpcInputParamsEncoding `json:"encoding" api:"required"`
	Transaction string                                      `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SolanaSignTransactionRpcInputParamsResp to a
// SolanaSignTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SolanaSignTransactionRpcInputParams.Overrides()
func (r SolanaSignTransactionRpcInputParamsResp) ToParam() SolanaSignTransactionRpcInputParams {
	return param.Override[SolanaSignTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

type SolanaSignTransactionRpcInputParamsEncoding string

const (
	SolanaSignTransactionRpcInputParamsEncodingBase64 SolanaSignTransactionRpcInputParamsEncoding = "base64"
)

// Parameters for the SVM `signTransaction` RPC.
//
// The properties Encoding, Transaction are required.
type SolanaSignTransactionRpcInputParams struct {
	// Any of "base64".
	Encoding    SolanaSignTransactionRpcInputParamsEncoding `json:"encoding,omitzero" api:"required"`
	Transaction string                                      `json:"transaction" api:"required"`
	paramObj
}

func (r SolanaSignTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SolanaSignTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SolanaSignTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the SVM `signTransaction` RPC.
type SolanaSignTransactionRpcResponse struct {
	// Data returned by the SVM `signTransaction` RPC.
	Data SolanaSignTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "signTransaction".
	Method SolanaSignTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SolanaSignTransactionRpcResponseMethod string

const (
	SolanaSignTransactionRpcResponseMethodSignTransaction SolanaSignTransactionRpcResponseMethod = "signTransaction"
)

// Data returned by the SVM `signTransaction` RPC.
type SolanaSignTransactionRpcResponseData struct {
	// Any of "base64".
	Encoding          SolanaSignTransactionRpcResponseDataEncoding `json:"encoding" api:"required"`
	SignedTransaction string                                       `json:"signed_transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding          respjson.Field
		SignedTransaction respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SolanaSignTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SolanaSignTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SolanaSignTransactionRpcResponseDataEncoding string

const (
	SolanaSignTransactionRpcResponseDataEncodingBase64 SolanaSignTransactionRpcResponseDataEncoding = "base64"
)

// The balance of a Spark wallet.
type SparkBalance struct {
	Balance       string                       `json:"balance" api:"required"`
	TokenBalances map[string]SparkTokenBalance `json:"token_balances" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Balance       respjson.Field
		TokenBalances respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkBalance) RawJSON() string { return r.JSON.raw }
func (r *SparkBalance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Claims a static deposit into the Spark wallet.
type SparkClaimStaticDepositRpcInputResp struct {
	// Any of "claimStaticDeposit".
	Method SparkClaimStaticDepositRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `claimStaticDeposit` RPC.
	Params SparkClaimStaticDepositRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkClaimStaticDepositRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkClaimStaticDepositRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkClaimStaticDepositRpcInputResp to a
// SparkClaimStaticDepositRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkClaimStaticDepositRpcInput.Overrides()
func (r SparkClaimStaticDepositRpcInputResp) ToParam() SparkClaimStaticDepositRpcInput {
	return param.Override[SparkClaimStaticDepositRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkClaimStaticDepositRpcInputMethod string

const (
	SparkClaimStaticDepositRpcInputMethodClaimStaticDeposit SparkClaimStaticDepositRpcInputMethod = "claimStaticDeposit"
)

// Claims a static deposit into the Spark wallet.
//
// The properties Method, Params are required.
type SparkClaimStaticDepositRpcInput struct {
	// Any of "claimStaticDeposit".
	Method SparkClaimStaticDepositRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `claimStaticDeposit` RPC.
	Params SparkClaimStaticDepositRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkClaimStaticDepositRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkClaimStaticDepositRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkClaimStaticDepositRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `claimStaticDeposit` RPC.
type SparkClaimStaticDepositRpcInputParamsResp struct {
	CreditAmountSats float64 `json:"credit_amount_sats" api:"required"`
	Signature        string  `json:"signature" api:"required"`
	TransactionID    string  `json:"transaction_id" api:"required"`
	OutputIndex      float64 `json:"output_index"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditAmountSats respjson.Field
		Signature        respjson.Field
		TransactionID    respjson.Field
		OutputIndex      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkClaimStaticDepositRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkClaimStaticDepositRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkClaimStaticDepositRpcInputParamsResp to a
// SparkClaimStaticDepositRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkClaimStaticDepositRpcInputParams.Overrides()
func (r SparkClaimStaticDepositRpcInputParamsResp) ToParam() SparkClaimStaticDepositRpcInputParams {
	return param.Override[SparkClaimStaticDepositRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `claimStaticDeposit` RPC.
//
// The properties CreditAmountSats, Signature, TransactionID are required.
type SparkClaimStaticDepositRpcInputParams struct {
	CreditAmountSats float64            `json:"credit_amount_sats" api:"required"`
	Signature        string             `json:"signature" api:"required"`
	TransactionID    string             `json:"transaction_id" api:"required"`
	OutputIndex      param.Opt[float64] `json:"output_index,omitzero"`
	paramObj
}

func (r SparkClaimStaticDepositRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkClaimStaticDepositRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkClaimStaticDepositRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `claimStaticDeposit` RPC.
type SparkClaimStaticDepositRpcResponse struct {
	// Any of "claimStaticDeposit".
	Method SparkClaimStaticDepositRpcResponseMethod `json:"method" api:"required"`
	// Data returned by the Spark `claimStaticDeposit` RPC.
	Data SparkClaimStaticDepositRpcResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkClaimStaticDepositRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkClaimStaticDepositRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkClaimStaticDepositRpcResponseMethod string

const (
	SparkClaimStaticDepositRpcResponseMethodClaimStaticDeposit SparkClaimStaticDepositRpcResponseMethod = "claimStaticDeposit"
)

// Data returned by the Spark `claimStaticDeposit` RPC.
type SparkClaimStaticDepositRpcResponseData struct {
	TransferID string `json:"transfer_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TransferID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkClaimStaticDepositRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SparkClaimStaticDepositRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A fee quote for a cooperative exit from Spark to Bitcoin L1.
type SparkCoopExitFeeQuote struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"created_at" api:"required"`
	ExpiresAt string `json:"expires_at" api:"required"`
	// A currency amount with its original value and unit.
	L1BroadcastFeeFast SparkCurrencyAmount `json:"l1_broadcast_fee_fast" api:"required"`
	// A currency amount with its original value and unit.
	L1BroadcastFeeMedium SparkCurrencyAmount `json:"l1_broadcast_fee_medium" api:"required"`
	// A currency amount with its original value and unit.
	L1BroadcastFeeSlow SparkCurrencyAmount `json:"l1_broadcast_fee_slow" api:"required"`
	Network            string              `json:"network" api:"required"`
	// A currency amount with its original value and unit.
	TotalAmount SparkCurrencyAmount `json:"total_amount" api:"required"`
	UpdatedAt   string              `json:"updated_at" api:"required"`
	// A currency amount with its original value and unit.
	UserFeeFast SparkCurrencyAmount `json:"user_fee_fast" api:"required"`
	// A currency amount with its original value and unit.
	UserFeeMedium SparkCurrencyAmount `json:"user_fee_medium" api:"required"`
	// A currency amount with its original value and unit.
	UserFeeSlow SparkCurrencyAmount `json:"user_fee_slow" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		CreatedAt            respjson.Field
		ExpiresAt            respjson.Field
		L1BroadcastFeeFast   respjson.Field
		L1BroadcastFeeMedium respjson.Field
		L1BroadcastFeeSlow   respjson.Field
		Network              respjson.Field
		TotalAmount          respjson.Field
		UpdatedAt            respjson.Field
		UserFeeFast          respjson.Field
		UserFeeMedium        respjson.Field
		UserFeeSlow          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkCoopExitFeeQuote) RawJSON() string { return r.JSON.raw }
func (r *SparkCoopExitFeeQuote) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A cooperative exit request from Spark to Bitcoin L1.
type SparkCoopExitRequest struct {
	ID           string `json:"id" api:"required"`
	CoopExitTxid string `json:"coop_exit_txid" api:"required"`
	CreatedAt    string `json:"created_at" api:"required"`
	ExpiresAt    string `json:"expires_at" api:"required"`
	// A currency amount with its original value and unit.
	Fee SparkCurrencyAmount `json:"fee" api:"required"`
	// A currency amount with its original value and unit.
	L1BroadcastFee SparkCurrencyAmount `json:"l1_broadcast_fee" api:"required"`
	Network        string              `json:"network" api:"required"`
	Status         string              `json:"status" api:"required"`
	UpdatedAt      string              `json:"updated_at" api:"required"`
	// The exit speed for a cooperative withdrawal from Spark to L1.
	//
	// Any of "FAST", "MEDIUM", "SLOW".
	ExitSpeed  SparkExitSpeed `json:"exit_speed"`
	FeeQuoteID string         `json:"fee_quote_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CoopExitTxid   respjson.Field
		CreatedAt      respjson.Field
		ExpiresAt      respjson.Field
		Fee            respjson.Field
		L1BroadcastFee respjson.Field
		Network        respjson.Field
		Status         respjson.Field
		UpdatedAt      respjson.Field
		ExitSpeed      respjson.Field
		FeeQuoteID     respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkCoopExitRequest) RawJSON() string { return r.JSON.raw }
func (r *SparkCoopExitRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Creates a Lightning invoice for the Spark wallet.
type SparkCreateLightningInvoiceRpcInputResp struct {
	// Any of "createLightningInvoice".
	Method SparkCreateLightningInvoiceRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `createLightningInvoice` RPC.
	Params SparkCreateLightningInvoiceRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkCreateLightningInvoiceRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkCreateLightningInvoiceRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkCreateLightningInvoiceRpcInputResp to a
// SparkCreateLightningInvoiceRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkCreateLightningInvoiceRpcInput.Overrides()
func (r SparkCreateLightningInvoiceRpcInputResp) ToParam() SparkCreateLightningInvoiceRpcInput {
	return param.Override[SparkCreateLightningInvoiceRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkCreateLightningInvoiceRpcInputMethod string

const (
	SparkCreateLightningInvoiceRpcInputMethodCreateLightningInvoice SparkCreateLightningInvoiceRpcInputMethod = "createLightningInvoice"
)

// Creates a Lightning invoice for the Spark wallet.
//
// The properties Method, Params are required.
type SparkCreateLightningInvoiceRpcInput struct {
	// Any of "createLightningInvoice".
	Method SparkCreateLightningInvoiceRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `createLightningInvoice` RPC.
	Params SparkCreateLightningInvoiceRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkCreateLightningInvoiceRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkCreateLightningInvoiceRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkCreateLightningInvoiceRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `createLightningInvoice` RPC.
type SparkCreateLightningInvoiceRpcInputParamsResp struct {
	AmountSats             float64 `json:"amount_sats" api:"required"`
	DescriptionHash        string  `json:"description_hash"`
	ExpirySeconds          float64 `json:"expiry_seconds"`
	IncludeSparkAddress    bool    `json:"include_spark_address"`
	Memo                   string  `json:"memo"`
	ReceiverIdentityPubkey string  `json:"receiver_identity_pubkey"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AmountSats             respjson.Field
		DescriptionHash        respjson.Field
		ExpirySeconds          respjson.Field
		IncludeSparkAddress    respjson.Field
		Memo                   respjson.Field
		ReceiverIdentityPubkey respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkCreateLightningInvoiceRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkCreateLightningInvoiceRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkCreateLightningInvoiceRpcInputParamsResp to a
// SparkCreateLightningInvoiceRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkCreateLightningInvoiceRpcInputParams.Overrides()
func (r SparkCreateLightningInvoiceRpcInputParamsResp) ToParam() SparkCreateLightningInvoiceRpcInputParams {
	return param.Override[SparkCreateLightningInvoiceRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `createLightningInvoice` RPC.
//
// The property AmountSats is required.
type SparkCreateLightningInvoiceRpcInputParams struct {
	AmountSats             float64            `json:"amount_sats" api:"required"`
	DescriptionHash        param.Opt[string]  `json:"description_hash,omitzero"`
	ExpirySeconds          param.Opt[float64] `json:"expiry_seconds,omitzero"`
	IncludeSparkAddress    param.Opt[bool]    `json:"include_spark_address,omitzero"`
	Memo                   param.Opt[string]  `json:"memo,omitzero"`
	ReceiverIdentityPubkey param.Opt[string]  `json:"receiver_identity_pubkey,omitzero"`
	paramObj
}

func (r SparkCreateLightningInvoiceRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkCreateLightningInvoiceRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkCreateLightningInvoiceRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `createLightningInvoice` RPC.
type SparkCreateLightningInvoiceRpcResponse struct {
	// Any of "createLightningInvoice".
	Method SparkCreateLightningInvoiceRpcResponseMethod `json:"method" api:"required"`
	// A Spark Lightning receive request.
	Data SparkLightningReceiveRequest `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkCreateLightningInvoiceRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkCreateLightningInvoiceRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkCreateLightningInvoiceRpcResponseMethod string

const (
	SparkCreateLightningInvoiceRpcResponseMethodCreateLightningInvoice SparkCreateLightningInvoiceRpcResponseMethod = "createLightningInvoice"
)

// A currency amount with its original value and unit.
type SparkCurrencyAmount struct {
	OriginalUnit  string  `json:"original_unit" api:"required"`
	OriginalValue float64 `json:"original_value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OriginalUnit  respjson.Field
		OriginalValue respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkCurrencyAmount) RawJSON() string { return r.JSON.raw }
func (r *SparkCurrencyAmount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The exit speed for a cooperative withdrawal from Spark to L1.
type SparkExitSpeed string

const (
	SparkExitSpeedFast   SparkExitSpeed = "FAST"
	SparkExitSpeedMedium SparkExitSpeed = "MEDIUM"
	SparkExitSpeedSlow   SparkExitSpeed = "SLOW"
)

// Gets the balance of the Spark wallet.
type SparkGetBalanceRpcInputResp struct {
	// Any of "getBalance".
	Method SparkGetBalanceRpcInputMethod `json:"method" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetBalanceRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkGetBalanceRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkGetBalanceRpcInputResp to a SparkGetBalanceRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkGetBalanceRpcInput.Overrides()
func (r SparkGetBalanceRpcInputResp) ToParam() SparkGetBalanceRpcInput {
	return param.Override[SparkGetBalanceRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkGetBalanceRpcInputMethod string

const (
	SparkGetBalanceRpcInputMethodGetBalance SparkGetBalanceRpcInputMethod = "getBalance"
)

// Gets the balance of the Spark wallet.
//
// The property Method is required.
type SparkGetBalanceRpcInput struct {
	// Any of "getBalance".
	Method SparkGetBalanceRpcInputMethod `json:"method,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkGetBalanceRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkGetBalanceRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkGetBalanceRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `getBalance` RPC.
type SparkGetBalanceRpcResponse struct {
	// Any of "getBalance".
	Method SparkGetBalanceRpcResponseMethod `json:"method" api:"required"`
	// The balance of a Spark wallet.
	Data SparkBalance `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetBalanceRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkGetBalanceRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkGetBalanceRpcResponseMethod string

const (
	SparkGetBalanceRpcResponseMethodGetBalance SparkGetBalanceRpcResponseMethod = "getBalance"
)

// Gets a quote for claiming a static deposit.
type SparkGetClaimStaticDepositQuoteRpcInputResp struct {
	// Any of "getClaimStaticDepositQuote".
	Method SparkGetClaimStaticDepositQuoteRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `getClaimStaticDepositQuote` RPC.
	Params SparkGetClaimStaticDepositQuoteRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetClaimStaticDepositQuoteRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkGetClaimStaticDepositQuoteRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkGetClaimStaticDepositQuoteRpcInputResp to a
// SparkGetClaimStaticDepositQuoteRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkGetClaimStaticDepositQuoteRpcInput.Overrides()
func (r SparkGetClaimStaticDepositQuoteRpcInputResp) ToParam() SparkGetClaimStaticDepositQuoteRpcInput {
	return param.Override[SparkGetClaimStaticDepositQuoteRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkGetClaimStaticDepositQuoteRpcInputMethod string

const (
	SparkGetClaimStaticDepositQuoteRpcInputMethodGetClaimStaticDepositQuote SparkGetClaimStaticDepositQuoteRpcInputMethod = "getClaimStaticDepositQuote"
)

// Gets a quote for claiming a static deposit.
//
// The properties Method, Params are required.
type SparkGetClaimStaticDepositQuoteRpcInput struct {
	// Any of "getClaimStaticDepositQuote".
	Method SparkGetClaimStaticDepositQuoteRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `getClaimStaticDepositQuote` RPC.
	Params SparkGetClaimStaticDepositQuoteRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkGetClaimStaticDepositQuoteRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkGetClaimStaticDepositQuoteRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkGetClaimStaticDepositQuoteRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `getClaimStaticDepositQuote` RPC.
type SparkGetClaimStaticDepositQuoteRpcInputParamsResp struct {
	TransactionID string  `json:"transaction_id" api:"required"`
	OutputIndex   float64 `json:"output_index"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TransactionID respjson.Field
		OutputIndex   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetClaimStaticDepositQuoteRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkGetClaimStaticDepositQuoteRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkGetClaimStaticDepositQuoteRpcInputParamsResp to a
// SparkGetClaimStaticDepositQuoteRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkGetClaimStaticDepositQuoteRpcInputParams.Overrides()
func (r SparkGetClaimStaticDepositQuoteRpcInputParamsResp) ToParam() SparkGetClaimStaticDepositQuoteRpcInputParams {
	return param.Override[SparkGetClaimStaticDepositQuoteRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `getClaimStaticDepositQuote` RPC.
//
// The property TransactionID is required.
type SparkGetClaimStaticDepositQuoteRpcInputParams struct {
	TransactionID string             `json:"transaction_id" api:"required"`
	OutputIndex   param.Opt[float64] `json:"output_index,omitzero"`
	paramObj
}

func (r SparkGetClaimStaticDepositQuoteRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkGetClaimStaticDepositQuoteRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkGetClaimStaticDepositQuoteRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `getClaimStaticDepositQuote` RPC.
type SparkGetClaimStaticDepositQuoteRpcResponse struct {
	// Any of "getClaimStaticDepositQuote".
	Method SparkGetClaimStaticDepositQuoteRpcResponseMethod `json:"method" api:"required"`
	// Data returned by the Spark `getClaimStaticDepositQuote` RPC.
	Data SparkGetClaimStaticDepositQuoteRpcResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetClaimStaticDepositQuoteRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkGetClaimStaticDepositQuoteRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkGetClaimStaticDepositQuoteRpcResponseMethod string

const (
	SparkGetClaimStaticDepositQuoteRpcResponseMethodGetClaimStaticDepositQuote SparkGetClaimStaticDepositQuoteRpcResponseMethod = "getClaimStaticDepositQuote"
)

// Data returned by the Spark `getClaimStaticDepositQuote` RPC.
type SparkGetClaimStaticDepositQuoteRpcResponseData struct {
	CreditAmountSats float64 `json:"credit_amount_sats" api:"required"`
	Network          string  `json:"network" api:"required"`
	OutputIndex      float64 `json:"output_index" api:"required"`
	Signature        string  `json:"signature" api:"required"`
	TransactionID    string  `json:"transaction_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditAmountSats respjson.Field
		Network          respjson.Field
		OutputIndex      respjson.Field
		Signature        respjson.Field
		TransactionID    respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetClaimStaticDepositQuoteRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SparkGetClaimStaticDepositQuoteRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Gets a static deposit address for the Spark wallet.
type SparkGetStaticDepositAddressRpcInputResp struct {
	// Any of "getStaticDepositAddress".
	Method SparkGetStaticDepositAddressRpcInputMethod `json:"method" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetStaticDepositAddressRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkGetStaticDepositAddressRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkGetStaticDepositAddressRpcInputResp to a
// SparkGetStaticDepositAddressRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkGetStaticDepositAddressRpcInput.Overrides()
func (r SparkGetStaticDepositAddressRpcInputResp) ToParam() SparkGetStaticDepositAddressRpcInput {
	return param.Override[SparkGetStaticDepositAddressRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkGetStaticDepositAddressRpcInputMethod string

const (
	SparkGetStaticDepositAddressRpcInputMethodGetStaticDepositAddress SparkGetStaticDepositAddressRpcInputMethod = "getStaticDepositAddress"
)

// Gets a static deposit address for the Spark wallet.
//
// The property Method is required.
type SparkGetStaticDepositAddressRpcInput struct {
	// Any of "getStaticDepositAddress".
	Method SparkGetStaticDepositAddressRpcInputMethod `json:"method,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkGetStaticDepositAddressRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkGetStaticDepositAddressRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkGetStaticDepositAddressRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `getStaticDepositAddress` RPC.
type SparkGetStaticDepositAddressRpcResponse struct {
	// Any of "getStaticDepositAddress".
	Method SparkGetStaticDepositAddressRpcResponseMethod `json:"method" api:"required"`
	// Data returned by the Spark `getStaticDepositAddress` RPC.
	Data SparkGetStaticDepositAddressRpcResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetStaticDepositAddressRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkGetStaticDepositAddressRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkGetStaticDepositAddressRpcResponseMethod string

const (
	SparkGetStaticDepositAddressRpcResponseMethodGetStaticDepositAddress SparkGetStaticDepositAddressRpcResponseMethod = "getStaticDepositAddress"
)

// Data returned by the Spark `getStaticDepositAddress` RPC.
type SparkGetStaticDepositAddressRpcResponseData struct {
	Address string `json:"address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetStaticDepositAddressRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SparkGetStaticDepositAddressRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Gets a fee quote for withdrawing from Spark to a Bitcoin L1 address.
type SparkGetWithdrawalFeeQuoteRpcInputResp struct {
	// Any of "getWithdrawalFeeQuote".
	Method SparkGetWithdrawalFeeQuoteRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `getWithdrawalFeeQuote` RPC.
	Params SparkGetWithdrawalFeeQuoteRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetWithdrawalFeeQuoteRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkGetWithdrawalFeeQuoteRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkGetWithdrawalFeeQuoteRpcInputResp to a
// SparkGetWithdrawalFeeQuoteRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkGetWithdrawalFeeQuoteRpcInput.Overrides()
func (r SparkGetWithdrawalFeeQuoteRpcInputResp) ToParam() SparkGetWithdrawalFeeQuoteRpcInput {
	return param.Override[SparkGetWithdrawalFeeQuoteRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkGetWithdrawalFeeQuoteRpcInputMethod string

const (
	SparkGetWithdrawalFeeQuoteRpcInputMethodGetWithdrawalFeeQuote SparkGetWithdrawalFeeQuoteRpcInputMethod = "getWithdrawalFeeQuote"
)

// Gets a fee quote for withdrawing from Spark to a Bitcoin L1 address.
//
// The properties Method, Params are required.
type SparkGetWithdrawalFeeQuoteRpcInput struct {
	// Any of "getWithdrawalFeeQuote".
	Method SparkGetWithdrawalFeeQuoteRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `getWithdrawalFeeQuote` RPC.
	Params SparkGetWithdrawalFeeQuoteRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkGetWithdrawalFeeQuoteRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkGetWithdrawalFeeQuoteRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkGetWithdrawalFeeQuoteRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `getWithdrawalFeeQuote` RPC.
type SparkGetWithdrawalFeeQuoteRpcInputParamsResp struct {
	AmountSats     float64 `json:"amount_sats" api:"required"`
	OnchainAddress string  `json:"onchain_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AmountSats     respjson.Field
		OnchainAddress respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetWithdrawalFeeQuoteRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkGetWithdrawalFeeQuoteRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkGetWithdrawalFeeQuoteRpcInputParamsResp to a
// SparkGetWithdrawalFeeQuoteRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkGetWithdrawalFeeQuoteRpcInputParams.Overrides()
func (r SparkGetWithdrawalFeeQuoteRpcInputParamsResp) ToParam() SparkGetWithdrawalFeeQuoteRpcInputParams {
	return param.Override[SparkGetWithdrawalFeeQuoteRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `getWithdrawalFeeQuote` RPC.
//
// The properties AmountSats, OnchainAddress are required.
type SparkGetWithdrawalFeeQuoteRpcInputParams struct {
	AmountSats     float64 `json:"amount_sats" api:"required"`
	OnchainAddress string  `json:"onchain_address" api:"required"`
	paramObj
}

func (r SparkGetWithdrawalFeeQuoteRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkGetWithdrawalFeeQuoteRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkGetWithdrawalFeeQuoteRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `getWithdrawalFeeQuote` RPC.
type SparkGetWithdrawalFeeQuoteRpcResponse struct {
	// Any of "getWithdrawalFeeQuote".
	Method SparkGetWithdrawalFeeQuoteRpcResponseMethod `json:"method" api:"required"`
	// A fee quote for a cooperative exit from Spark to Bitcoin L1.
	Data SparkCoopExitFeeQuote `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkGetWithdrawalFeeQuoteRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkGetWithdrawalFeeQuoteRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkGetWithdrawalFeeQuoteRpcResponseMethod string

const (
	SparkGetWithdrawalFeeQuoteRpcResponseMethodGetWithdrawalFeeQuote SparkGetWithdrawalFeeQuoteRpcResponseMethod = "getWithdrawalFeeQuote"
)

// The fee for a Spark Lightning payment.
type SparkLightningFee struct {
	OriginalUnit  string  `json:"original_unit" api:"required"`
	OriginalValue float64 `json:"original_value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OriginalUnit  respjson.Field
		OriginalValue respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkLightningFee) RawJSON() string { return r.JSON.raw }
func (r *SparkLightningFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Spark Lightning receive request.
type SparkLightningReceiveRequest struct {
	ID                        string `json:"id" api:"required"`
	CreatedAt                 string `json:"created_at" api:"required"`
	Network                   string `json:"network" api:"required"`
	Status                    string `json:"status" api:"required"`
	Typename                  string `json:"typename" api:"required"`
	UpdatedAt                 string `json:"updated_at" api:"required"`
	Invoice                   any    `json:"invoice"`
	PaymentPreimage           string `json:"payment_preimage"`
	ReceiverIdentityPublicKey string `json:"receiver_identity_public_key"`
	Transfer                  any    `json:"transfer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		CreatedAt                 respjson.Field
		Network                   respjson.Field
		Status                    respjson.Field
		Typename                  respjson.Field
		UpdatedAt                 respjson.Field
		Invoice                   respjson.Field
		PaymentPreimage           respjson.Field
		ReceiverIdentityPublicKey respjson.Field
		Transfer                  respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkLightningReceiveRequest) RawJSON() string { return r.JSON.raw }
func (r *SparkLightningReceiveRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Spark Lightning send request.
type SparkLightningSendRequest struct {
	ID             string `json:"id" api:"required"`
	CreatedAt      string `json:"created_at" api:"required"`
	EncodedInvoice string `json:"encoded_invoice" api:"required"`
	// The fee for a Spark Lightning payment.
	Fee             SparkLightningFee `json:"fee" api:"required"`
	IdempotencyKey  string            `json:"idempotency_key" api:"required"`
	Network         string            `json:"network" api:"required"`
	Status          string            `json:"status" api:"required"`
	Typename        string            `json:"typename" api:"required"`
	UpdatedAt       string            `json:"updated_at" api:"required"`
	PaymentPreimage string            `json:"payment_preimage"`
	Transfer        any               `json:"transfer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		CreatedAt       respjson.Field
		EncodedInvoice  respjson.Field
		Fee             respjson.Field
		IdempotencyKey  respjson.Field
		Network         respjson.Field
		Status          respjson.Field
		Typename        respjson.Field
		UpdatedAt       respjson.Field
		PaymentPreimage respjson.Field
		Transfer        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkLightningSendRequest) RawJSON() string { return r.JSON.raw }
func (r *SparkLightningSendRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Spark network.
type SparkNetwork string

const (
	SparkNetworkMainnet SparkNetwork = "MAINNET"
	SparkNetworkRegtest SparkNetwork = "REGTEST"
)

// Strategy for selecting outputs in a Spark token transfer.
type SparkOutputSelectionStrategy string

const (
	SparkOutputSelectionStrategySmallFirst SparkOutputSelectionStrategy = "SMALL_FIRST"
	SparkOutputSelectionStrategyLargeFirst SparkOutputSelectionStrategy = "LARGE_FIRST"
)

// Pays a Lightning invoice from the Spark wallet.
type SparkPayLightningInvoiceRpcInputResp struct {
	// Any of "payLightningInvoice".
	Method SparkPayLightningInvoiceRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `payLightningInvoice` RPC.
	Params SparkPayLightningInvoiceRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkPayLightningInvoiceRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkPayLightningInvoiceRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkPayLightningInvoiceRpcInputResp to a
// SparkPayLightningInvoiceRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkPayLightningInvoiceRpcInput.Overrides()
func (r SparkPayLightningInvoiceRpcInputResp) ToParam() SparkPayLightningInvoiceRpcInput {
	return param.Override[SparkPayLightningInvoiceRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkPayLightningInvoiceRpcInputMethod string

const (
	SparkPayLightningInvoiceRpcInputMethodPayLightningInvoice SparkPayLightningInvoiceRpcInputMethod = "payLightningInvoice"
)

// Pays a Lightning invoice from the Spark wallet.
//
// The properties Method, Params are required.
type SparkPayLightningInvoiceRpcInput struct {
	// Any of "payLightningInvoice".
	Method SparkPayLightningInvoiceRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `payLightningInvoice` RPC.
	Params SparkPayLightningInvoiceRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkPayLightningInvoiceRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkPayLightningInvoiceRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkPayLightningInvoiceRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `payLightningInvoice` RPC.
type SparkPayLightningInvoiceRpcInputParamsResp struct {
	Invoice          string  `json:"invoice" api:"required"`
	MaxFeeSats       float64 `json:"max_fee_sats" api:"required"`
	AmountSatsToSend float64 `json:"amount_sats_to_send"`
	PreferSpark      bool    `json:"prefer_spark"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Invoice          respjson.Field
		MaxFeeSats       respjson.Field
		AmountSatsToSend respjson.Field
		PreferSpark      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkPayLightningInvoiceRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkPayLightningInvoiceRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkPayLightningInvoiceRpcInputParamsResp to a
// SparkPayLightningInvoiceRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkPayLightningInvoiceRpcInputParams.Overrides()
func (r SparkPayLightningInvoiceRpcInputParamsResp) ToParam() SparkPayLightningInvoiceRpcInputParams {
	return param.Override[SparkPayLightningInvoiceRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `payLightningInvoice` RPC.
//
// The properties Invoice, MaxFeeSats are required.
type SparkPayLightningInvoiceRpcInputParams struct {
	Invoice          string             `json:"invoice" api:"required"`
	MaxFeeSats       float64            `json:"max_fee_sats" api:"required"`
	AmountSatsToSend param.Opt[float64] `json:"amount_sats_to_send,omitzero"`
	PreferSpark      param.Opt[bool]    `json:"prefer_spark,omitzero"`
	paramObj
}

func (r SparkPayLightningInvoiceRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkPayLightningInvoiceRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkPayLightningInvoiceRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `payLightningInvoice` RPC.
type SparkPayLightningInvoiceRpcResponse struct {
	// Any of "payLightningInvoice".
	Method SparkPayLightningInvoiceRpcResponseMethod `json:"method" api:"required"`
	// A Spark transfer.
	Data SparkPayLightningInvoiceRpcResponseDataUnion `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkPayLightningInvoiceRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkPayLightningInvoiceRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkPayLightningInvoiceRpcResponseMethod string

const (
	SparkPayLightningInvoiceRpcResponseMethodPayLightningInvoice SparkPayLightningInvoiceRpcResponseMethod = "payLightningInvoice"
)

// SparkPayLightningInvoiceRpcResponseDataUnion contains all possible properties
// and values from [SparkTransfer], [SparkLightningSendRequest].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SparkPayLightningInvoiceRpcResponseDataUnion struct {
	ID string `json:"id"`
	// This field is from variant [SparkTransfer].
	Leaves []SparkTransferLeaf `json:"leaves"`
	// This field is from variant [SparkTransfer].
	ReceiverIdentityPublicKey string `json:"receiver_identity_public_key"`
	// This field is from variant [SparkTransfer].
	SenderIdentityPublicKey string `json:"sender_identity_public_key"`
	Status                  string `json:"status"`
	// This field is from variant [SparkTransfer].
	TotalValue float64 `json:"total_value"`
	// This field is from variant [SparkTransfer].
	TransferDirection string `json:"transfer_direction"`
	// This field is from variant [SparkTransfer].
	Type string `json:"type"`
	// This field is from variant [SparkTransfer].
	CreatedTime string `json:"created_time"`
	// This field is from variant [SparkTransfer].
	ExpiryTime string `json:"expiry_time"`
	// This field is from variant [SparkTransfer].
	UpdatedTime string `json:"updated_time"`
	// This field is from variant [SparkLightningSendRequest].
	CreatedAt string `json:"created_at"`
	// This field is from variant [SparkLightningSendRequest].
	EncodedInvoice string `json:"encoded_invoice"`
	// This field is from variant [SparkLightningSendRequest].
	Fee SparkLightningFee `json:"fee"`
	// This field is from variant [SparkLightningSendRequest].
	IdempotencyKey string `json:"idempotency_key"`
	// This field is from variant [SparkLightningSendRequest].
	Network string `json:"network"`
	// This field is from variant [SparkLightningSendRequest].
	Typename string `json:"typename"`
	// This field is from variant [SparkLightningSendRequest].
	UpdatedAt string `json:"updated_at"`
	// This field is from variant [SparkLightningSendRequest].
	PaymentPreimage string `json:"payment_preimage"`
	// This field is from variant [SparkLightningSendRequest].
	Transfer any `json:"transfer"`
	JSON     struct {
		ID                        respjson.Field
		Leaves                    respjson.Field
		ReceiverIdentityPublicKey respjson.Field
		SenderIdentityPublicKey   respjson.Field
		Status                    respjson.Field
		TotalValue                respjson.Field
		TransferDirection         respjson.Field
		Type                      respjson.Field
		CreatedTime               respjson.Field
		ExpiryTime                respjson.Field
		UpdatedTime               respjson.Field
		CreatedAt                 respjson.Field
		EncodedInvoice            respjson.Field
		Fee                       respjson.Field
		IdempotencyKey            respjson.Field
		Network                   respjson.Field
		Typename                  respjson.Field
		UpdatedAt                 respjson.Field
		PaymentPreimage           respjson.Field
		Transfer                  respjson.Field
		raw                       string
	} `json:"-"`
}

func (u SparkPayLightningInvoiceRpcResponseDataUnion) AsSparkTransfer() (v SparkTransfer) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SparkPayLightningInvoiceRpcResponseDataUnion) AsSparkLightningSendRequest() (v SparkLightningSendRequest) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SparkPayLightningInvoiceRpcResponseDataUnion) RawJSON() string { return u.JSON.raw }

func (r *SparkPayLightningInvoiceRpcResponseDataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Signs a message with the Spark identity key.
type SparkSignMessageWithIdentityKeyRpcInputResp struct {
	// Any of "signMessageWithIdentityKey".
	Method SparkSignMessageWithIdentityKeyRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `signMessageWithIdentityKey` RPC.
	Params SparkSignMessageWithIdentityKeyRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkSignMessageWithIdentityKeyRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkSignMessageWithIdentityKeyRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkSignMessageWithIdentityKeyRpcInputResp to a
// SparkSignMessageWithIdentityKeyRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkSignMessageWithIdentityKeyRpcInput.Overrides()
func (r SparkSignMessageWithIdentityKeyRpcInputResp) ToParam() SparkSignMessageWithIdentityKeyRpcInput {
	return param.Override[SparkSignMessageWithIdentityKeyRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkSignMessageWithIdentityKeyRpcInputMethod string

const (
	SparkSignMessageWithIdentityKeyRpcInputMethodSignMessageWithIdentityKey SparkSignMessageWithIdentityKeyRpcInputMethod = "signMessageWithIdentityKey"
)

// Signs a message with the Spark identity key.
//
// The properties Method, Params are required.
type SparkSignMessageWithIdentityKeyRpcInput struct {
	// Any of "signMessageWithIdentityKey".
	Method SparkSignMessageWithIdentityKeyRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `signMessageWithIdentityKey` RPC.
	Params SparkSignMessageWithIdentityKeyRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkSignMessageWithIdentityKeyRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkSignMessageWithIdentityKeyRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkSignMessageWithIdentityKeyRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `signMessageWithIdentityKey` RPC.
type SparkSignMessageWithIdentityKeyRpcInputParamsResp struct {
	Message string `json:"message" api:"required"`
	Compact bool   `json:"compact"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Compact     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkSignMessageWithIdentityKeyRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkSignMessageWithIdentityKeyRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkSignMessageWithIdentityKeyRpcInputParamsResp to a
// SparkSignMessageWithIdentityKeyRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkSignMessageWithIdentityKeyRpcInputParams.Overrides()
func (r SparkSignMessageWithIdentityKeyRpcInputParamsResp) ToParam() SparkSignMessageWithIdentityKeyRpcInputParams {
	return param.Override[SparkSignMessageWithIdentityKeyRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `signMessageWithIdentityKey` RPC.
//
// The property Message is required.
type SparkSignMessageWithIdentityKeyRpcInputParams struct {
	Message string          `json:"message" api:"required"`
	Compact param.Opt[bool] `json:"compact,omitzero"`
	paramObj
}

func (r SparkSignMessageWithIdentityKeyRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkSignMessageWithIdentityKeyRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkSignMessageWithIdentityKeyRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `signMessageWithIdentityKey` RPC.
type SparkSignMessageWithIdentityKeyRpcResponse struct {
	// Any of "signMessageWithIdentityKey".
	Method SparkSignMessageWithIdentityKeyRpcResponseMethod `json:"method" api:"required"`
	// Data returned by the Spark `signMessageWithIdentityKey` RPC.
	Data SparkSignMessageWithIdentityKeyRpcResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkSignMessageWithIdentityKeyRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkSignMessageWithIdentityKeyRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkSignMessageWithIdentityKeyRpcResponseMethod string

const (
	SparkSignMessageWithIdentityKeyRpcResponseMethodSignMessageWithIdentityKey SparkSignMessageWithIdentityKeyRpcResponseMethod = "signMessageWithIdentityKey"
)

// Data returned by the Spark `signMessageWithIdentityKey` RPC.
type SparkSignMessageWithIdentityKeyRpcResponseData struct {
	Signature string `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkSignMessageWithIdentityKeyRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SparkSignMessageWithIdentityKeyRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Spark signing keyshare.
type SparkSigningKeyshare struct {
	OwnerIdentifiers []string          `json:"owner_identifiers" api:"required"`
	PublicKey        string            `json:"public_key" api:"required"`
	PublicShares     map[string]string `json:"public_shares" api:"required"`
	Threshold        float64           `json:"threshold" api:"required"`
	UpdatedTime      string            `json:"updated_time" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OwnerIdentifiers respjson.Field
		PublicKey        respjson.Field
		PublicShares     respjson.Field
		Threshold        respjson.Field
		UpdatedTime      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkSigningKeyshare) RawJSON() string { return r.JSON.raw }
func (r *SparkSigningKeyshare) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Balance of a Spark token.
type SparkTokenBalance struct {
	Balance string `json:"balance" api:"required"`
	// Metadata for a Spark user token.
	TokenMetadata SparkUserTokenMetadata `json:"token_metadata" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Balance       respjson.Field
		TokenMetadata respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTokenBalance) RawJSON() string { return r.JSON.raw }
func (r *SparkTokenBalance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Spark transfer.
type SparkTransfer struct {
	ID                        string              `json:"id" api:"required"`
	Leaves                    []SparkTransferLeaf `json:"leaves" api:"required"`
	ReceiverIdentityPublicKey string              `json:"receiver_identity_public_key" api:"required"`
	SenderIdentityPublicKey   string              `json:"sender_identity_public_key" api:"required"`
	Status                    string              `json:"status" api:"required"`
	TotalValue                float64             `json:"total_value" api:"required"`
	TransferDirection         string              `json:"transfer_direction" api:"required"`
	Type                      string              `json:"type" api:"required"`
	CreatedTime               string              `json:"created_time"`
	ExpiryTime                string              `json:"expiry_time"`
	UpdatedTime               string              `json:"updated_time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		Leaves                    respjson.Field
		ReceiverIdentityPublicKey respjson.Field
		SenderIdentityPublicKey   respjson.Field
		Status                    respjson.Field
		TotalValue                respjson.Field
		TransferDirection         respjson.Field
		Type                      respjson.Field
		CreatedTime               respjson.Field
		ExpiryTime                respjson.Field
		UpdatedTime               respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransfer) RawJSON() string { return r.JSON.raw }
func (r *SparkTransfer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Spark transfer leaf.
type SparkTransferLeaf struct {
	IntermediateRefundTx string `json:"intermediate_refund_tx" api:"required"`
	SecretCipher         string `json:"secret_cipher" api:"required"`
	Signature            string `json:"signature" api:"required"`
	// A Spark wallet leaf node.
	Leaf SparkWalletLeaf `json:"leaf"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntermediateRefundTx respjson.Field
		SecretCipher         respjson.Field
		Signature            respjson.Field
		Leaf                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferLeaf) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferLeaf) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Transfers satoshis to a Spark address.
type SparkTransferRpcInputResp struct {
	// Any of "transfer".
	Method SparkTransferRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `transfer` RPC.
	Params SparkTransferRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkTransferRpcInputResp to a SparkTransferRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkTransferRpcInput.Overrides()
func (r SparkTransferRpcInputResp) ToParam() SparkTransferRpcInput {
	return param.Override[SparkTransferRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkTransferRpcInputMethod string

const (
	SparkTransferRpcInputMethodTransfer SparkTransferRpcInputMethod = "transfer"
)

// Transfers satoshis to a Spark address.
//
// The properties Method, Params are required.
type SparkTransferRpcInput struct {
	// Any of "transfer".
	Method SparkTransferRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `transfer` RPC.
	Params SparkTransferRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkTransferRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkTransferRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkTransferRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `transfer` RPC.
type SparkTransferRpcInputParamsResp struct {
	AmountSats           float64 `json:"amount_sats" api:"required"`
	ReceiverSparkAddress string  `json:"receiver_spark_address" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AmountSats           respjson.Field
		ReceiverSparkAddress respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkTransferRpcInputParamsResp to a
// SparkTransferRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkTransferRpcInputParams.Overrides()
func (r SparkTransferRpcInputParamsResp) ToParam() SparkTransferRpcInputParams {
	return param.Override[SparkTransferRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `transfer` RPC.
//
// The properties AmountSats, ReceiverSparkAddress are required.
type SparkTransferRpcInputParams struct {
	AmountSats           float64 `json:"amount_sats" api:"required"`
	ReceiverSparkAddress string  `json:"receiver_spark_address" api:"required"`
	paramObj
}

func (r SparkTransferRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkTransferRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkTransferRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `transfer` RPC.
type SparkTransferRpcResponse struct {
	// Any of "transfer".
	Method SparkTransferRpcResponseMethod `json:"method" api:"required"`
	// A Spark transfer.
	Data SparkTransfer `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkTransferRpcResponseMethod string

const (
	SparkTransferRpcResponseMethodTransfer SparkTransferRpcResponseMethod = "transfer"
)

// Transfers tokens to a Spark address.
type SparkTransferTokensRpcInputResp struct {
	// Any of "transferTokens".
	Method SparkTransferTokensRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `transferTokens` RPC.
	Params SparkTransferTokensRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferTokensRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferTokensRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkTransferTokensRpcInputResp to a
// SparkTransferTokensRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkTransferTokensRpcInput.Overrides()
func (r SparkTransferTokensRpcInputResp) ToParam() SparkTransferTokensRpcInput {
	return param.Override[SparkTransferTokensRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkTransferTokensRpcInputMethod string

const (
	SparkTransferTokensRpcInputMethodTransferTokens SparkTransferTokensRpcInputMethod = "transferTokens"
)

// Transfers tokens to a Spark address.
//
// The properties Method, Params are required.
type SparkTransferTokensRpcInput struct {
	// Any of "transferTokens".
	Method SparkTransferTokensRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `transferTokens` RPC.
	Params SparkTransferTokensRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkTransferTokensRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkTransferTokensRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkTransferTokensRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `transferTokens` RPC.
type SparkTransferTokensRpcInputParamsResp struct {
	ReceiverSparkAddress string  `json:"receiver_spark_address" api:"required"`
	TokenAmount          float64 `json:"token_amount" api:"required"`
	TokenIdentifier      string  `json:"token_identifier" api:"required"`
	// Strategy for selecting outputs in a Spark token transfer.
	//
	// Any of "SMALL_FIRST", "LARGE_FIRST".
	OutputSelectionStrategy SparkOutputSelectionStrategy            `json:"output_selection_strategy"`
	SelectedOutputs         []OutputWithPreviousTransactionDataResp `json:"selected_outputs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ReceiverSparkAddress    respjson.Field
		TokenAmount             respjson.Field
		TokenIdentifier         respjson.Field
		OutputSelectionStrategy respjson.Field
		SelectedOutputs         respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferTokensRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferTokensRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkTransferTokensRpcInputParamsResp to a
// SparkTransferTokensRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkTransferTokensRpcInputParams.Overrides()
func (r SparkTransferTokensRpcInputParamsResp) ToParam() SparkTransferTokensRpcInputParams {
	return param.Override[SparkTransferTokensRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `transferTokens` RPC.
//
// The properties ReceiverSparkAddress, TokenAmount, TokenIdentifier are required.
type SparkTransferTokensRpcInputParams struct {
	ReceiverSparkAddress string  `json:"receiver_spark_address" api:"required"`
	TokenAmount          float64 `json:"token_amount" api:"required"`
	TokenIdentifier      string  `json:"token_identifier" api:"required"`
	// Strategy for selecting outputs in a Spark token transfer.
	//
	// Any of "SMALL_FIRST", "LARGE_FIRST".
	OutputSelectionStrategy SparkOutputSelectionStrategy        `json:"output_selection_strategy,omitzero"`
	SelectedOutputs         []OutputWithPreviousTransactionData `json:"selected_outputs,omitzero"`
	paramObj
}

func (r SparkTransferTokensRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkTransferTokensRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkTransferTokensRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `transferTokens` RPC.
type SparkTransferTokensRpcResponse struct {
	// Any of "transferTokens".
	Method SparkTransferTokensRpcResponseMethod `json:"method" api:"required"`
	// Data returned by the Spark `transferTokens` RPC.
	Data SparkTransferTokensRpcResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferTokensRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferTokensRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkTransferTokensRpcResponseMethod string

const (
	SparkTransferTokensRpcResponseMethodTransferTokens SparkTransferTokensRpcResponseMethod = "transferTokens"
)

// Data returned by the Spark `transferTokens` RPC.
type SparkTransferTokensRpcResponseData struct {
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkTransferTokensRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *SparkTransferTokensRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata for a Spark user token.
type SparkUserTokenMetadata struct {
	Decimals           float64 `json:"decimals" api:"required"`
	MaxSupply          string  `json:"max_supply" api:"required"`
	RawTokenIdentifier string  `json:"raw_token_identifier" api:"required"`
	TokenName          string  `json:"token_name" api:"required"`
	TokenPublicKey     string  `json:"token_public_key" api:"required"`
	TokenTicker        string  `json:"token_ticker" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Decimals           respjson.Field
		MaxSupply          respjson.Field
		RawTokenIdentifier respjson.Field
		TokenName          respjson.Field
		TokenPublicKey     respjson.Field
		TokenTicker        respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkUserTokenMetadata) RawJSON() string { return r.JSON.raw }
func (r *SparkUserTokenMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Spark wallet leaf node.
type SparkWalletLeaf struct {
	ID string `json:"id" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network                SparkNetwork `json:"network" api:"required"`
	NodeTx                 string       `json:"node_tx" api:"required"`
	OwnerIdentityPublicKey string       `json:"owner_identity_public_key" api:"required"`
	RefundTx               string       `json:"refund_tx" api:"required"`
	Status                 string       `json:"status" api:"required"`
	TreeID                 string       `json:"tree_id" api:"required"`
	Value                  float64      `json:"value" api:"required"`
	VerifyingPublicKey     string       `json:"verifying_public_key" api:"required"`
	Vout                   float64      `json:"vout" api:"required"`
	ParentNodeID           string       `json:"parent_node_id"`
	// A Spark signing keyshare.
	SigningKeyshare SparkSigningKeyshare `json:"signing_keyshare"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		Network                respjson.Field
		NodeTx                 respjson.Field
		OwnerIdentityPublicKey respjson.Field
		RefundTx               respjson.Field
		Status                 respjson.Field
		TreeID                 respjson.Field
		Value                  respjson.Field
		VerifyingPublicKey     respjson.Field
		Vout                   respjson.Field
		ParentNodeID           respjson.Field
		SigningKeyshare        respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkWalletLeaf) RawJSON() string { return r.JSON.raw }
func (r *SparkWalletLeaf) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Withdraws from Spark to a Bitcoin L1 address (cooperative exit).
type SparkWithdrawRpcInputResp struct {
	// Any of "withdraw".
	Method SparkWithdrawRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Spark `withdraw` RPC.
	Params SparkWithdrawRpcInputParamsResp `json:"params" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Network     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkWithdrawRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *SparkWithdrawRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkWithdrawRpcInputResp to a SparkWithdrawRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkWithdrawRpcInput.Overrides()
func (r SparkWithdrawRpcInputResp) ToParam() SparkWithdrawRpcInput {
	return param.Override[SparkWithdrawRpcInput](json.RawMessage(r.RawJSON()))
}

type SparkWithdrawRpcInputMethod string

const (
	SparkWithdrawRpcInputMethodWithdraw SparkWithdrawRpcInputMethod = "withdraw"
)

// Withdraws from Spark to a Bitcoin L1 address (cooperative exit).
//
// The properties Method, Params are required.
type SparkWithdrawRpcInput struct {
	// Any of "withdraw".
	Method SparkWithdrawRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Spark `withdraw` RPC.
	Params SparkWithdrawRpcInputParams `json:"params,omitzero" api:"required"`
	// The Spark network.
	//
	// Any of "MAINNET", "REGTEST".
	Network SparkNetwork `json:"network,omitzero"`
	paramObj
}

func (r SparkWithdrawRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow SparkWithdrawRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkWithdrawRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Spark `withdraw` RPC.
type SparkWithdrawRpcInputParamsResp struct {
	// The exit speed for a cooperative withdrawal from Spark to L1.
	//
	// Any of "FAST", "MEDIUM", "SLOW".
	ExitSpeed                     SparkExitSpeed `json:"exit_speed" api:"required"`
	OnchainAddress                string         `json:"onchain_address" api:"required"`
	AmountSats                    float64        `json:"amount_sats"`
	DeductFeeFromWithdrawalAmount bool           `json:"deduct_fee_from_withdrawal_amount"`
	FeeAmountSats                 float64        `json:"fee_amount_sats"`
	FeeQuoteID                    string         `json:"fee_quote_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExitSpeed                     respjson.Field
		OnchainAddress                respjson.Field
		AmountSats                    respjson.Field
		DeductFeeFromWithdrawalAmount respjson.Field
		FeeAmountSats                 respjson.Field
		FeeQuoteID                    respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkWithdrawRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *SparkWithdrawRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SparkWithdrawRpcInputParamsResp to a
// SparkWithdrawRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SparkWithdrawRpcInputParams.Overrides()
func (r SparkWithdrawRpcInputParamsResp) ToParam() SparkWithdrawRpcInputParams {
	return param.Override[SparkWithdrawRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Spark `withdraw` RPC.
//
// The properties ExitSpeed, OnchainAddress are required.
type SparkWithdrawRpcInputParams struct {
	// The exit speed for a cooperative withdrawal from Spark to L1.
	//
	// Any of "FAST", "MEDIUM", "SLOW".
	ExitSpeed                     SparkExitSpeed     `json:"exit_speed,omitzero" api:"required"`
	OnchainAddress                string             `json:"onchain_address" api:"required"`
	AmountSats                    param.Opt[float64] `json:"amount_sats,omitzero"`
	DeductFeeFromWithdrawalAmount param.Opt[bool]    `json:"deduct_fee_from_withdrawal_amount,omitzero"`
	FeeAmountSats                 param.Opt[float64] `json:"fee_amount_sats,omitzero"`
	FeeQuoteID                    param.Opt[string]  `json:"fee_quote_id,omitzero"`
	paramObj
}

func (r SparkWithdrawRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow SparkWithdrawRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SparkWithdrawRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Spark `withdraw` RPC.
type SparkWithdrawRpcResponse struct {
	// Any of "withdraw".
	Method SparkWithdrawRpcResponseMethod `json:"method" api:"required"`
	// A cooperative exit request from Spark to Bitcoin L1.
	Data SparkCoopExitRequest `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SparkWithdrawRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *SparkWithdrawRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SparkWithdrawRpcResponseMethod string

const (
	SparkWithdrawRpcResponseMethodWithdraw SparkWithdrawRpcResponseMethod = "withdraw"
)

// SUI transaction commands allowlist for raw_sign endpoint policy evaluation
type SuiCommandName string

const (
	SuiCommandNameTransferObjects SuiCommandName = "TransferObjects"
	SuiCommandNameSplitCoins      SuiCommandName = "SplitCoins"
	SuiCommandNameMergeCoins      SuiCommandName = "MergeCoins"
)

// An AA authorization for Tempo transactions with P256/WebAuthn signatures.
type TempoAaAuthorizationResp struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnionResp `json:"chain_id" api:"required"`
	Contract string            `json:"contract" api:"required"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnionResp `json:"nonce" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Signature Hex `json:"signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChainID     respjson.Field
		Contract    respjson.Field
		Nonce       respjson.Field
		Signature   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TempoAaAuthorizationResp) RawJSON() string { return r.JSON.raw }
func (r *TempoAaAuthorizationResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TempoAaAuthorizationResp to a TempoAaAuthorization.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TempoAaAuthorization.Overrides()
func (r TempoAaAuthorizationResp) ToParam() TempoAaAuthorization {
	return param.Override[TempoAaAuthorization](json.RawMessage(r.RawJSON()))
}

// An AA authorization for Tempo transactions with P256/WebAuthn signatures.
//
// The properties ChainID, Contract, Nonce, Signature are required.
type TempoAaAuthorization struct {
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID  QuantityUnion `json:"chain_id,omitzero" api:"required"`
	Contract string        `json:"contract" api:"required"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnion `json:"nonce,omitzero" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Signature Hex `json:"signature" api:"required"`
	paramObj
}

func (r TempoAaAuthorization) MarshalJSON() (data []byte, err error) {
	type shadow TempoAaAuthorization
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TempoAaAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single call within a Tempo batched transaction.
type TempoCallResp struct {
	To string `json:"to" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Data Hex `json:"data"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Value QuantityUnionResp `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		To          respjson.Field
		Data        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TempoCallResp) RawJSON() string { return r.JSON.raw }
func (r *TempoCallResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TempoCallResp to a TempoCall.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TempoCall.Overrides()
func (r TempoCallResp) ToParam() TempoCall {
	return param.Override[TempoCall](json.RawMessage(r.RawJSON()))
}

// A single call within a Tempo batched transaction.
//
// The property To is required.
type TempoCall struct {
	To string `json:"to" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Data param.Opt[Hex] `json:"data,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Value QuantityUnion `json:"value,omitzero"`
	paramObj
}

func (r TempoCall) MarshalJSON() (data []byte, err error) {
	type shadow TempoCall
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TempoCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A fee payer signature for sponsored Tempo transactions (secp256k1 only).
type TempoFeePayerSignatureResp struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	R Hex `json:"r" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	S Hex `json:"s" api:"required"`
	// Any of 0, 1.
	YParity float64 `json:"y_parity" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		R           respjson.Field
		S           respjson.Field
		YParity     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TempoFeePayerSignatureResp) RawJSON() string { return r.JSON.raw }
func (r *TempoFeePayerSignatureResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TempoFeePayerSignatureResp to a TempoFeePayerSignature.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TempoFeePayerSignature.Overrides()
func (r TempoFeePayerSignatureResp) ToParam() TempoFeePayerSignature {
	return param.Override[TempoFeePayerSignature](json.RawMessage(r.RawJSON()))
}

// A fee payer signature for sponsored Tempo transactions (secp256k1 only).
//
// The properties R, S, YParity are required.
type TempoFeePayerSignature struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	R Hex `json:"r" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	S Hex `json:"s" api:"required"`
	// Any of 0, 1.
	YParity float64 `json:"y_parity,omitzero" api:"required"`
	paramObj
}

func (r TempoFeePayerSignature) MarshalJSON() (data []byte, err error) {
	type shadow TempoFeePayerSignature
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TempoFeePayerSignature) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TempoFeePayerSignature](
		"y_parity", 0, 1,
	)
}

// A Spark token output.
type TokenOutputResp struct {
	OwnerPublicKey                string  `json:"owner_public_key" api:"required"`
	TokenAmount                   string  `json:"token_amount" api:"required"`
	ID                            string  `json:"id"`
	RevocationCommitment          string  `json:"revocation_commitment"`
	TokenIdentifier               string  `json:"token_identifier"`
	TokenPublicKey                string  `json:"token_public_key"`
	WithdrawBondSats              float64 `json:"withdraw_bond_sats"`
	WithdrawRelativeBlockLocktime float64 `json:"withdraw_relative_block_locktime"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OwnerPublicKey                respjson.Field
		TokenAmount                   respjson.Field
		ID                            respjson.Field
		RevocationCommitment          respjson.Field
		TokenIdentifier               respjson.Field
		TokenPublicKey                respjson.Field
		WithdrawBondSats              respjson.Field
		WithdrawRelativeBlockLocktime respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TokenOutputResp) RawJSON() string { return r.JSON.raw }
func (r *TokenOutputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TokenOutputResp to a TokenOutput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TokenOutput.Overrides()
func (r TokenOutputResp) ToParam() TokenOutput {
	return param.Override[TokenOutput](json.RawMessage(r.RawJSON()))
}

// A Spark token output.
//
// The properties OwnerPublicKey, TokenAmount are required.
type TokenOutput struct {
	OwnerPublicKey                string             `json:"owner_public_key" api:"required"`
	TokenAmount                   string             `json:"token_amount" api:"required"`
	ID                            param.Opt[string]  `json:"id,omitzero"`
	RevocationCommitment          param.Opt[string]  `json:"revocation_commitment,omitzero"`
	TokenIdentifier               param.Opt[string]  `json:"token_identifier,omitzero"`
	TokenPublicKey                param.Opt[string]  `json:"token_public_key,omitzero"`
	WithdrawBondSats              param.Opt[float64] `json:"withdraw_bond_sats,omitzero"`
	WithdrawRelativeBlockLocktime param.Opt[float64] `json:"withdraw_relative_block_locktime,omitzero"`
	paramObj
}

func (r TokenOutput) MarshalJSON() (data []byte, err error) {
	type shadow TokenOutput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TokenOutput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The destination address for a token transfer. Optionally specify a different
// asset or chain for cross-asset or cross-chain transfers.
type TokenTransferDestinationResp struct {
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	Address StellarAddress `json:"address" api:"required"`
	// The destination asset. Required for cross-asset transfers (e.g., source 'usdt'
	// to destination 'usdc').
	Asset string `json:"asset"`
	// The destination blockchain network. Required for cross-chain transfers (e.g.,
	// source 'tempo' to destination 'base').
	Chain string `json:"chain"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Asset       respjson.Field
		Chain       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TokenTransferDestinationResp) RawJSON() string { return r.JSON.raw }
func (r *TokenTransferDestinationResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TokenTransferDestinationResp to a
// TokenTransferDestination.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TokenTransferDestination.Overrides()
func (r TokenTransferDestinationResp) ToParam() TokenTransferDestination {
	return param.Override[TokenTransferDestination](json.RawMessage(r.RawJSON()))
}

// The destination address for a token transfer. Optionally specify a different
// asset or chain for cross-asset or cross-chain transfers.
//
// The property Address is required.
type TokenTransferDestination struct {
	// Stellar account address: an ed25519 public key in StrKey encoding, starting with
	// G.
	Address StellarAddress `json:"address" api:"required"`
	// The destination asset. Required for cross-asset transfers (e.g., source 'usdt'
	// to destination 'usdc').
	Asset param.Opt[string] `json:"asset,omitzero"`
	// The destination blockchain network. Required for cross-chain transfers (e.g.,
	// source 'tempo' to destination 'base').
	Chain param.Opt[string] `json:"chain,omitzero"`
	paramObj
}

func (r TokenTransferDestination) MarshalJSON() (data []byte, err error) {
	type shadow TokenTransferDestination
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TokenTransferDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TokenTransferSourceUnionResp contains all possible properties and values from
// [NamedTokenTransferSourceResp], [CustomTokenTransferSourceResp].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TokenTransferSourceUnionResp struct {
	// This field is from variant [NamedTokenTransferSourceResp].
	Asset  string `json:"asset"`
	Chain  string `json:"chain"`
	Amount string `json:"amount"`
	// This field is from variant [CustomTokenTransferSourceResp].
	AssetAddress StellarAddress `json:"asset_address"`
	JSON         struct {
		Asset        respjson.Field
		Chain        respjson.Field
		Amount       respjson.Field
		AssetAddress respjson.Field
		raw          string
	} `json:"-"`
}

func (u TokenTransferSourceUnionResp) AsNamedTokenTransferSource() (v NamedTokenTransferSourceResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TokenTransferSourceUnionResp) AsCustomTokenTransferSource() (v CustomTokenTransferSourceResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TokenTransferSourceUnionResp) RawJSON() string { return u.JSON.raw }

func (r *TokenTransferSourceUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TokenTransferSourceUnionResp to a
// TokenTransferSourceUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TokenTransferSourceUnion.Overrides()
func (r TokenTransferSourceUnionResp) ToParam() TokenTransferSourceUnion {
	return param.Override[TokenTransferSourceUnion](json.RawMessage(r.RawJSON()))
}

func TokenTransferSourceOfNamedTokenTransferSource(asset string, chain string) TokenTransferSourceUnion {
	var variant NamedTokenTransferSource
	variant.Asset = asset
	variant.Chain = chain
	return TokenTransferSourceUnion{OfNamedTokenTransferSource: &variant}
}

func TokenTransferSourceOfCustomTokenTransferSource(assetAddress StellarAddress, chain string) TokenTransferSourceUnion {
	var variant CustomTokenTransferSource
	variant.AssetAddress = assetAddress
	variant.Chain = chain
	return TokenTransferSourceUnion{OfCustomTokenTransferSource: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TokenTransferSourceUnion struct {
	OfNamedTokenTransferSource  *NamedTokenTransferSource  `json:",omitzero,inline"`
	OfCustomTokenTransferSource *CustomTokenTransferSource `json:",omitzero,inline"`
	paramUnion
}

func (u TokenTransferSourceUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfNamedTokenTransferSource, u.OfCustomTokenTransferSource)
}
func (u *TokenTransferSourceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Chains supported for transaction history queries.
type TransactionChainNameInput string

const (
	TransactionChainNameInputEthereum    TransactionChainNameInput = "ethereum"
	TransactionChainNameInputArbitrum    TransactionChainNameInput = "arbitrum"
	TransactionChainNameInputAvalanche   TransactionChainNameInput = "avalanche"
	TransactionChainNameInputBase        TransactionChainNameInput = "base"
	TransactionChainNameInputBaseSepolia TransactionChainNameInput = "base_sepolia"
	TransactionChainNameInputBsc         TransactionChainNameInput = "bsc"
	TransactionChainNameInputTempo       TransactionChainNameInput = "tempo"
	TransactionChainNameInputLinea       TransactionChainNameInput = "linea"
	TransactionChainNameInputOptimism    TransactionChainNameInput = "optimism"
	TransactionChainNameInputPolygon     TransactionChainNameInput = "polygon"
	TransactionChainNameInputSolana      TransactionChainNameInput = "solana"
	TransactionChainNameInputSepolia     TransactionChainNameInput = "sepolia"
	TransactionChainNameInputArc         TransactionChainNameInput = "arc"
	TransactionChainNameInputMonad       TransactionChainNameInput = "monad"
)

// TransactionDetailUnion contains all possible properties and values from
// [TransferSentTransactionDetail], [TransferReceivedTransactionDetail].
//
// Use the [TransactionDetailUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TransactionDetailUnion struct {
	Asset string `json:"asset"`
	// This field is from variant [TransferSentTransactionDetail].
	Chain                WalletAssetChainNameInput `json:"chain"`
	DisplayValues        string                    `json:"display_values"`
	RawValue             string                    `json:"raw_value"`
	RawValueDecimals     float64                   `json:"raw_value_decimals"`
	Recipient            string                    `json:"recipient"`
	RecipientPrivyUserID string                    `json:"recipient_privy_user_id"`
	Sender               string                    `json:"sender"`
	SenderPrivyUserID    string                    `json:"sender_privy_user_id"`
	// Any of "transfer_sent", "transfer_received".
	Type string `json:"type"`
	JSON struct {
		Asset                respjson.Field
		Chain                respjson.Field
		DisplayValues        respjson.Field
		RawValue             respjson.Field
		RawValueDecimals     respjson.Field
		Recipient            respjson.Field
		RecipientPrivyUserID respjson.Field
		Sender               respjson.Field
		SenderPrivyUserID    respjson.Field
		Type                 respjson.Field
		raw                  string
	} `json:"-"`
}

// anyTransactionDetail is implemented by each variant of [TransactionDetailUnion]
// to add type safety for the return type of [TransactionDetailUnion.AsAny]
type anyTransactionDetail interface {
	implTransactionDetailUnion()
}

func (TransferSentTransactionDetail) implTransactionDetailUnion()     {}
func (TransferReceivedTransactionDetail) implTransactionDetailUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TransactionDetailUnion.AsAny().(type) {
//	case privyclient.TransferSentTransactionDetail:
//	case privyclient.TransferReceivedTransactionDetail:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TransactionDetailUnion) AsAny() anyTransactionDetail {
	switch u.Type {
	case "transfer_sent":
		return u.AsTransferSent()
	case "transfer_received":
		return u.AsTransferReceived()
	}
	return nil
}

func (u TransactionDetailUnion) AsTransferSent() (v TransferSentTransactionDetail) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TransactionDetailUnion) AsTransferReceived() (v TransferReceivedTransactionDetail) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TransactionDetailUnion) RawJSON() string { return u.JSON.raw }

func (r *TransactionDetailUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransactionTokenAddressInput = string

// Options for a transfer from a custodial wallet.
type TransferCustodyOptionsResp struct {
	// Payment initiation context for transfers sourced from wallets that require
	// initiation data. Captures how the payment was initiated (channel and subchannel)
	// and whether Strong Customer Authentication was applied or which SCA exemption
	// was used.
	Initiation TransferInitiationResp `json:"initiation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Initiation  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferCustodyOptionsResp) RawJSON() string { return r.JSON.raw }
func (r *TransferCustodyOptionsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TransferCustodyOptionsResp to a TransferCustodyOptions.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TransferCustodyOptions.Overrides()
func (r TransferCustodyOptionsResp) ToParam() TransferCustodyOptions {
	return param.Override[TransferCustodyOptions](json.RawMessage(r.RawJSON()))
}

// Options for a transfer from a custodial wallet.
//
// The property Initiation is required.
type TransferCustodyOptions struct {
	// Payment initiation context for transfers sourced from wallets that require
	// initiation data. Captures how the payment was initiated (channel and subchannel)
	// and whether Strong Customer Authentication was applied or which SCA exemption
	// was used.
	Initiation TransferInitiation `json:"initiation,omitzero" api:"required"`
	paramObj
}

func (r TransferCustodyOptions) MarshalJSON() (data []byte, err error) {
	type shadow TransferCustodyOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferCustodyOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Payment initiation context for transfers sourced from wallets that require
// initiation data. Captures how the payment was initiated (channel and subchannel)
// and whether Strong Customer Authentication was applied or which SCA exemption
// was used.
type TransferInitiationResp struct {
	// Payment initiation attestations for a transfer.
	Attestations TransferInitiationAttestationsResp `json:"attestations" api:"required"`
	// How the payment was initiated. Use `p2p_mobile_payment` for peer-to-peer
	// transfers initiated on a mobile device; `other_mobile_payment` for non-P2P
	// mobile-initiated payments (e.g. a merchant payment via a mobile app); `other`
	// for payments not relying on a mobile device.
	Channel TransferInitiationChannel `json:"channel" api:"required"`
	// Whether the payment was made remotely or in person. Use `remote` for payments
	// initiated from a distance (mobile app, online banking, or e-commerce checkout);
	// `non_remote` for payments made in person (physical card, payment terminal, or
	// contactless tap).
	Subchannel TransferInitiationSubchannel `json:"subchannel" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attestations respjson.Field
		Channel      respjson.Field
		Subchannel   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferInitiationResp) RawJSON() string { return r.JSON.raw }
func (r *TransferInitiationResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TransferInitiationResp to a TransferInitiation.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TransferInitiation.Overrides()
func (r TransferInitiationResp) ToParam() TransferInitiation {
	return param.Override[TransferInitiation](json.RawMessage(r.RawJSON()))
}

// Payment initiation context for transfers sourced from wallets that require
// initiation data. Captures how the payment was initiated (channel and subchannel)
// and whether Strong Customer Authentication was applied or which SCA exemption
// was used.
//
// The properties Attestations, Channel, Subchannel are required.
type TransferInitiation struct {
	// Payment initiation attestations for a transfer.
	Attestations TransferInitiationAttestations `json:"attestations,omitzero" api:"required"`
	// How the payment was initiated. Use `p2p_mobile_payment` for peer-to-peer
	// transfers initiated on a mobile device; `other_mobile_payment` for non-P2P
	// mobile-initiated payments (e.g. a merchant payment via a mobile app); `other`
	// for payments not relying on a mobile device.
	Channel TransferInitiationChannel `json:"channel,omitzero" api:"required"`
	// Whether the payment was made remotely or in person. Use `remote` for payments
	// initiated from a distance (mobile app, online banking, or e-commerce checkout);
	// `non_remote` for payments made in person (physical card, payment terminal, or
	// contactless tap).
	Subchannel TransferInitiationSubchannel `json:"subchannel,omitzero" api:"required"`
	paramObj
}

func (r TransferInitiation) MarshalJSON() (data []byte, err error) {
	type shadow TransferInitiation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferInitiation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Payment initiation attestations for a transfer.
type TransferInitiationAttestationsResp struct {
	// Strong Customer Authentication attestation for a transfer.
	Sca TransferScaAttestationResp `json:"sca" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sca         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferInitiationAttestationsResp) RawJSON() string { return r.JSON.raw }
func (r *TransferInitiationAttestationsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TransferInitiationAttestationsResp to a
// TransferInitiationAttestations.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TransferInitiationAttestations.Overrides()
func (r TransferInitiationAttestationsResp) ToParam() TransferInitiationAttestations {
	return param.Override[TransferInitiationAttestations](json.RawMessage(r.RawJSON()))
}

// Payment initiation attestations for a transfer.
//
// The property Sca is required.
type TransferInitiationAttestations struct {
	// Strong Customer Authentication attestation for a transfer.
	Sca TransferScaAttestation `json:"sca,omitzero" api:"required"`
	paramObj
}

func (r TransferInitiationAttestations) MarshalJSON() (data []byte, err error) {
	type shadow TransferInitiationAttestations
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferInitiationAttestations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the payment was initiated. Use `p2p_mobile_payment` for peer-to-peer
// transfers initiated on a mobile device; `other_mobile_payment` for non-P2P
// mobile-initiated payments (e.g. a merchant payment via a mobile app); `other`
// for payments not relying on a mobile device.
type TransferInitiationChannel string

const (
	TransferInitiationChannelP2pMobilePayment   TransferInitiationChannel = "p2p_mobile_payment"
	TransferInitiationChannelOtherMobilePayment TransferInitiationChannel = "other_mobile_payment"
	TransferInitiationChannelOther              TransferInitiationChannel = "other"
)

// Whether the payment was made remotely or in person. Use `remote` for payments
// initiated from a distance (mobile app, online banking, or e-commerce checkout);
// `non_remote` for payments made in person (physical card, payment terminal, or
// contactless tap).
type TransferInitiationSubchannel string

const (
	TransferInitiationSubchannelRemote    TransferInitiationSubchannel = "remote"
	TransferInitiationSubchannelNonRemote TransferInitiationSubchannel = "non_remote"
)

// Details for a received transfer transaction.
type TransferReceivedTransactionDetail struct {
	Asset TransferReceivedTransactionDetailAsset `json:"asset" api:"required"`
	// Supported blockchain network names for wallet balance and transaction queries.
	Chain                WalletAssetChainNameInput `json:"chain" api:"required"`
	DisplayValues        map[string]string         `json:"display_values" api:"required"`
	RawValue             string                    `json:"raw_value" api:"required"`
	RawValueDecimals     float64                   `json:"raw_value_decimals" api:"required"`
	Recipient            string                    `json:"recipient" api:"required"`
	RecipientPrivyUserID string                    `json:"recipient_privy_user_id" api:"required"`
	Sender               string                    `json:"sender" api:"required"`
	SenderPrivyUserID    string                    `json:"sender_privy_user_id" api:"required"`
	// Any of "transfer_received".
	Type TransferReceivedTransactionDetailType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asset                respjson.Field
		Chain                respjson.Field
		DisplayValues        respjson.Field
		RawValue             respjson.Field
		RawValueDecimals     respjson.Field
		Recipient            respjson.Field
		RecipientPrivyUserID respjson.Field
		Sender               respjson.Field
		SenderPrivyUserID    respjson.Field
		Type                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferReceivedTransactionDetail) RawJSON() string { return r.JSON.raw }
func (r *TransferReceivedTransactionDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransferReceivedTransactionDetailAsset string

const (
	TransferReceivedTransactionDetailAssetUsdc    TransferReceivedTransactionDetailAsset = "usdc"
	TransferReceivedTransactionDetailAssetUsdcE   TransferReceivedTransactionDetailAsset = "usdc.e"
	TransferReceivedTransactionDetailAssetEth     TransferReceivedTransactionDetailAsset = "eth"
	TransferReceivedTransactionDetailAssetAvax    TransferReceivedTransactionDetailAsset = "avax"
	TransferReceivedTransactionDetailAssetPol     TransferReceivedTransactionDetailAsset = "pol"
	TransferReceivedTransactionDetailAssetBnb     TransferReceivedTransactionDetailAsset = "bnb"
	TransferReceivedTransactionDetailAssetMon     TransferReceivedTransactionDetailAsset = "mon"
	TransferReceivedTransactionDetailAssetUsdt    TransferReceivedTransactionDetailAsset = "usdt"
	TransferReceivedTransactionDetailAssetEurc    TransferReceivedTransactionDetailAsset = "eurc"
	TransferReceivedTransactionDetailAssetUsdb    TransferReceivedTransactionDetailAsset = "usdb"
	TransferReceivedTransactionDetailAssetOusd    TransferReceivedTransactionDetailAsset = "ousd"
	TransferReceivedTransactionDetailAssetPathusd TransferReceivedTransactionDetailAsset = "pathusd"
	TransferReceivedTransactionDetailAssetSol     TransferReceivedTransactionDetailAsset = "sol"
	TransferReceivedTransactionDetailAssetTrx     TransferReceivedTransactionDetailAsset = "trx"
)

type TransferReceivedTransactionDetailType string

const (
	TransferReceivedTransactionDetailTypeTransferReceived TransferReceivedTransactionDetailType = "transfer_received"
)

// Request body for initiating a sponsored token transfer from an embedded wallet.
type TransferRequestBodyResp struct {
	// The destination address for a token transfer. Optionally specify a different
	// asset or chain for cross-asset or cross-chain transfers.
	Destination TokenTransferDestinationResp `json:"destination" api:"required"`
	// The source asset, amount, and chain for a token transfer. Specify either `asset`
	// (named) or `asset_address` (custom), not both.
	Source TokenTransferSourceUnionResp `json:"source" api:"required"`
	// Amount as a decimal string in the token's standard unit (e.g. "1.5" for 1.5
	// USDC). For exact_input, the amount to send. For exact_output, the exact amount
	// to receive. Takes precedence over source.amount when both are provided.
	Amount string `json:"amount"`
	// Whether the amount refers to the input token or output token.
	//
	// Any of "exact_input", "exact_output".
	AmountType AmountType `json:"amount_type"`
	// Options for a transfer from a custodial wallet.
	CustodyOptions TransferCustodyOptionsResp `json:"custody_options"`
	// Total fees assessed on a transfer, in BPS
	FeeConfiguration FeeConfigurationResp `json:"fee_configuration"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce WalletActionNonce `json:"nonce"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID string `json:"reference_id"`
	// Maximum allowed slippage in basis points (1 bps = 0.01%). Only applicable for
	// cross-chain or cross-asset transfers; omit to use the provider default.
	SlippageBps int64 `json:"slippage_bps"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Destination      respjson.Field
		Source           respjson.Field
		Amount           respjson.Field
		AmountType       respjson.Field
		CustodyOptions   respjson.Field
		FeeConfiguration respjson.Field
		Nonce            respjson.Field
		ReferenceID      respjson.Field
		SlippageBps      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferRequestBodyResp) RawJSON() string { return r.JSON.raw }
func (r *TransferRequestBodyResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TransferRequestBodyResp to a TransferRequestBody.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TransferRequestBody.Overrides()
func (r TransferRequestBodyResp) ToParam() TransferRequestBody {
	return param.Override[TransferRequestBody](json.RawMessage(r.RawJSON()))
}

// Request body for initiating a sponsored token transfer from an embedded wallet.
//
// The properties Destination, Source are required.
type TransferRequestBody struct {
	// The destination address for a token transfer. Optionally specify a different
	// asset or chain for cross-asset or cross-chain transfers.
	Destination TokenTransferDestination `json:"destination,omitzero" api:"required"`
	// The source asset, amount, and chain for a token transfer. Specify either `asset`
	// (named) or `asset_address` (custom), not both.
	Source TokenTransferSourceUnion `json:"source,omitzero" api:"required"`
	// Amount as a decimal string in the token's standard unit (e.g. "1.5" for 1.5
	// USDC). For exact_input, the amount to send. For exact_output, the exact amount
	// to receive. Takes precedence over source.amount when both are provided.
	Amount param.Opt[string] `json:"amount,omitzero"`
	// Unique caller-generated nonce used to prevent replaying a signed wallet action
	// request. Must be at least 24 characters (e.g. a cuid2 or UUID).
	Nonce param.Opt[WalletActionNonce] `json:"nonce,omitzero"`
	// Developer-provided identifier for this request. Must be unique per app.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	// Maximum allowed slippage in basis points (1 bps = 0.01%). Only applicable for
	// cross-chain or cross-asset transfers; omit to use the provider default.
	SlippageBps param.Opt[int64] `json:"slippage_bps,omitzero"`
	// Whether the amount refers to the input token or output token.
	//
	// Any of "exact_input", "exact_output".
	AmountType AmountType `json:"amount_type,omitzero"`
	// Options for a transfer from a custodial wallet.
	CustodyOptions TransferCustodyOptions `json:"custody_options,omitzero"`
	// Total fees assessed on a transfer, in BPS
	FeeConfiguration FeeConfiguration `json:"fee_configuration,omitzero"`
	paramObj
}

func (r TransferRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow TransferRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Strong Customer Authentication attestation for a transfer.
type TransferScaAttestationResp struct {
	// Whether Strong Customer Authentication (SCA) was applied or which regulatory
	// exemption or non-applicability reason covers this payment. Use `sca_used` when
	// the user authenticated with SCA. Otherwise, choose the value that applies:
	// `payment_to_self` — payer and payee are the same person (remote only);
	// `trusted_beneficiaries` — payee is on the user's pre-approved list;
	// `recurring_transaction` — amount and payee match a previously SCA-authorized
	// recurring series; `contactless_low_value` — contactless card payment below the
	// low-value threshold (non-remote only); `unattended_terminal_for_transport` —
	// automated terminal for transport fares or parking (non-remote only); `low_value`
	// — remote payment below the low-value threshold (remote only);
	// `secure_corporate_payment` — dedicated corporate payment process with controls
	// equivalent to SCA (remote only); `transaction_risk_analysis` — PSP has performed
	// real-time risk analysis and the transaction falls within permitted thresholds
	// (remote only); `merchant_initiated_transaction` — payment triggered by the
	// merchant without the payer present, on a pre-authorized mandate (remote only);
	// `not_applicable` — this flow requires initiation context but SCA and SCA
	// exemptions do not apply; `other` — another recognized exemption not listed
	// above.
	Outcome TransferScaOutcome `json:"outcome" api:"required"`
	// Authentication factor metadata. Optional when `outcome` is `sca_used`; if
	// provided, it must contain at least two entries from different `category` values
	// (e.g. one `possession` factor and one `knowledge` factor). Omit this field for
	// any other outcome.
	AuthFactors []TransferScaAuthFactorResp `json:"auth_factors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Outcome     respjson.Field
		AuthFactors respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferScaAttestationResp) RawJSON() string { return r.JSON.raw }
func (r *TransferScaAttestationResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TransferScaAttestationResp to a TransferScaAttestation.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TransferScaAttestation.Overrides()
func (r TransferScaAttestationResp) ToParam() TransferScaAttestation {
	return param.Override[TransferScaAttestation](json.RawMessage(r.RawJSON()))
}

// Strong Customer Authentication attestation for a transfer.
//
// The property Outcome is required.
type TransferScaAttestation struct {
	// Whether Strong Customer Authentication (SCA) was applied or which regulatory
	// exemption or non-applicability reason covers this payment. Use `sca_used` when
	// the user authenticated with SCA. Otherwise, choose the value that applies:
	// `payment_to_self` — payer and payee are the same person (remote only);
	// `trusted_beneficiaries` — payee is on the user's pre-approved list;
	// `recurring_transaction` — amount and payee match a previously SCA-authorized
	// recurring series; `contactless_low_value` — contactless card payment below the
	// low-value threshold (non-remote only); `unattended_terminal_for_transport` —
	// automated terminal for transport fares or parking (non-remote only); `low_value`
	// — remote payment below the low-value threshold (remote only);
	// `secure_corporate_payment` — dedicated corporate payment process with controls
	// equivalent to SCA (remote only); `transaction_risk_analysis` — PSP has performed
	// real-time risk analysis and the transaction falls within permitted thresholds
	// (remote only); `merchant_initiated_transaction` — payment triggered by the
	// merchant without the payer present, on a pre-authorized mandate (remote only);
	// `not_applicable` — this flow requires initiation context but SCA and SCA
	// exemptions do not apply; `other` — another recognized exemption not listed
	// above.
	Outcome TransferScaOutcome `json:"outcome,omitzero" api:"required"`
	// Authentication factor metadata. Optional when `outcome` is `sca_used`; if
	// provided, it must contain at least two entries from different `category` values
	// (e.g. one `possession` factor and one `knowledge` factor). Omit this field for
	// any other outcome.
	AuthFactors []TransferScaAuthFactor `json:"auth_factors,omitzero"`
	paramObj
}

func (r TransferScaAttestation) MarshalJSON() (data []byte, err error) {
	type shadow TransferScaAttestation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferScaAttestation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Authentication factor metadata for a transfer.
type TransferScaAuthFactorResp struct {
	// The ISO 8601 timestamp when this factor was authenticated.
	AuthenticatedAt time.Time `json:"authenticated_at" api:"required" format:"date-time"`
	// The type of authentication factor used. Known values are: `knowledge` (something
	// only the user knows, e.g. a PIN or password), `possession` (something only the
	// user has, e.g. a phone receiving an OTP or a hardware token), and `inherence`
	// (something the user is, e.g. a fingerprint or face scan). When `outcome` is
	// `sca_used`, the two factors in `auth_factors` must belong to two different
	// categories.
	Category TransferScaAuthFactorCategory `json:"category" api:"required"`
	// Your internal identifier for this authentication event (e.g. a session ID,
	// transaction ID, or audit log reference). Used for reconciliation.
	Reference string `json:"reference" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthenticatedAt respjson.Field
		Category        respjson.Field
		Reference       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferScaAuthFactorResp) RawJSON() string { return r.JSON.raw }
func (r *TransferScaAuthFactorResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TransferScaAuthFactorResp to a TransferScaAuthFactor.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TransferScaAuthFactor.Overrides()
func (r TransferScaAuthFactorResp) ToParam() TransferScaAuthFactor {
	return param.Override[TransferScaAuthFactor](json.RawMessage(r.RawJSON()))
}

// Authentication factor metadata for a transfer.
//
// The properties AuthenticatedAt, Category, Reference are required.
type TransferScaAuthFactor struct {
	// The ISO 8601 timestamp when this factor was authenticated.
	AuthenticatedAt time.Time `json:"authenticated_at" api:"required" format:"date-time"`
	// The type of authentication factor used. Known values are: `knowledge` (something
	// only the user knows, e.g. a PIN or password), `possession` (something only the
	// user has, e.g. a phone receiving an OTP or a hardware token), and `inherence`
	// (something the user is, e.g. a fingerprint or face scan). When `outcome` is
	// `sca_used`, the two factors in `auth_factors` must belong to two different
	// categories.
	Category TransferScaAuthFactorCategory `json:"category,omitzero" api:"required"`
	// Your internal identifier for this authentication event (e.g. a session ID,
	// transaction ID, or audit log reference). Used for reconciliation.
	Reference string `json:"reference" api:"required"`
	paramObj
}

func (r TransferScaAuthFactor) MarshalJSON() (data []byte, err error) {
	type shadow TransferScaAuthFactor
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferScaAuthFactor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of authentication factor used. Known values are: `knowledge` (something
// only the user knows, e.g. a PIN or password), `possession` (something only the
// user has, e.g. a phone receiving an OTP or a hardware token), and `inherence`
// (something the user is, e.g. a fingerprint or face scan). When `outcome` is
// `sca_used`, the two factors in `auth_factors` must belong to two different
// categories.
type TransferScaAuthFactorCategory string

const (
	TransferScaAuthFactorCategoryKnowledge  TransferScaAuthFactorCategory = "knowledge"
	TransferScaAuthFactorCategoryPossession TransferScaAuthFactorCategory = "possession"
	TransferScaAuthFactorCategoryInherence  TransferScaAuthFactorCategory = "inherence"
)

// Whether Strong Customer Authentication (SCA) was applied or which regulatory
// exemption or non-applicability reason covers this payment. Use `sca_used` when
// the user authenticated with SCA. Otherwise, choose the value that applies:
// `payment_to_self` — payer and payee are the same person (remote only);
// `trusted_beneficiaries` — payee is on the user's pre-approved list;
// `recurring_transaction` — amount and payee match a previously SCA-authorized
// recurring series; `contactless_low_value` — contactless card payment below the
// low-value threshold (non-remote only); `unattended_terminal_for_transport` —
// automated terminal for transport fares or parking (non-remote only); `low_value`
// — remote payment below the low-value threshold (remote only);
// `secure_corporate_payment` — dedicated corporate payment process with controls
// equivalent to SCA (remote only); `transaction_risk_analysis` — PSP has performed
// real-time risk analysis and the transaction falls within permitted thresholds
// (remote only); `merchant_initiated_transaction` — payment triggered by the
// merchant without the payer present, on a pre-authorized mandate (remote only);
// `not_applicable` — this flow requires initiation context but SCA and SCA
// exemptions do not apply; `other` — another recognized exemption not listed
// above.
type TransferScaOutcome string

const (
	TransferScaOutcomeScaUsed                        TransferScaOutcome = "sca_used"
	TransferScaOutcomePaymentToSelf                  TransferScaOutcome = "payment_to_self"
	TransferScaOutcomeTrustedBeneficiaries           TransferScaOutcome = "trusted_beneficiaries"
	TransferScaOutcomeRecurringTransaction           TransferScaOutcome = "recurring_transaction"
	TransferScaOutcomeContactlessLowValue            TransferScaOutcome = "contactless_low_value"
	TransferScaOutcomeUnattendedTerminalForTransport TransferScaOutcome = "unattended_terminal_for_transport"
	TransferScaOutcomeLowValue                       TransferScaOutcome = "low_value"
	TransferScaOutcomeSecureCorporatePayment         TransferScaOutcome = "secure_corporate_payment"
	TransferScaOutcomeTransactionRiskAnalysis        TransferScaOutcome = "transaction_risk_analysis"
	TransferScaOutcomeMerchantInitiatedTransaction   TransferScaOutcome = "merchant_initiated_transaction"
	TransferScaOutcomeNotApplicable                  TransferScaOutcome = "not_applicable"
	TransferScaOutcomeOther                          TransferScaOutcome = "other"
)

// Details for a sent transfer transaction.
type TransferSentTransactionDetail struct {
	Asset TransferSentTransactionDetailAsset `json:"asset" api:"required"`
	// Supported blockchain network names for wallet balance and transaction queries.
	Chain                WalletAssetChainNameInput `json:"chain" api:"required"`
	DisplayValues        map[string]string         `json:"display_values" api:"required"`
	RawValue             string                    `json:"raw_value" api:"required"`
	RawValueDecimals     float64                   `json:"raw_value_decimals" api:"required"`
	Recipient            string                    `json:"recipient" api:"required"`
	RecipientPrivyUserID string                    `json:"recipient_privy_user_id" api:"required"`
	Sender               string                    `json:"sender" api:"required"`
	SenderPrivyUserID    string                    `json:"sender_privy_user_id" api:"required"`
	// Any of "transfer_sent".
	Type TransferSentTransactionDetailType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Asset                respjson.Field
		Chain                respjson.Field
		DisplayValues        respjson.Field
		RawValue             respjson.Field
		RawValueDecimals     respjson.Field
		Recipient            respjson.Field
		RecipientPrivyUserID respjson.Field
		Sender               respjson.Field
		SenderPrivyUserID    respjson.Field
		Type                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferSentTransactionDetail) RawJSON() string { return r.JSON.raw }
func (r *TransferSentTransactionDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransferSentTransactionDetailAsset string

const (
	TransferSentTransactionDetailAssetUsdc    TransferSentTransactionDetailAsset = "usdc"
	TransferSentTransactionDetailAssetUsdcE   TransferSentTransactionDetailAsset = "usdc.e"
	TransferSentTransactionDetailAssetEth     TransferSentTransactionDetailAsset = "eth"
	TransferSentTransactionDetailAssetAvax    TransferSentTransactionDetailAsset = "avax"
	TransferSentTransactionDetailAssetPol     TransferSentTransactionDetailAsset = "pol"
	TransferSentTransactionDetailAssetBnb     TransferSentTransactionDetailAsset = "bnb"
	TransferSentTransactionDetailAssetMon     TransferSentTransactionDetailAsset = "mon"
	TransferSentTransactionDetailAssetUsdt    TransferSentTransactionDetailAsset = "usdt"
	TransferSentTransactionDetailAssetEurc    TransferSentTransactionDetailAsset = "eurc"
	TransferSentTransactionDetailAssetUsdb    TransferSentTransactionDetailAsset = "usdb"
	TransferSentTransactionDetailAssetOusd    TransferSentTransactionDetailAsset = "ousd"
	TransferSentTransactionDetailAssetPathusd TransferSentTransactionDetailAsset = "pathusd"
	TransferSentTransactionDetailAssetSol     TransferSentTransactionDetailAsset = "sol"
	TransferSentTransactionDetailAssetTrx     TransferSentTransactionDetailAsset = "trx"
)

type TransferSentTransactionDetailType string

const (
	TransferSentTransactionDetailTypeTransferSent TransferSentTransactionDetailType = "transfer_sent"
)

// TronContractUnionResp contains all possible properties and values from
// [TronTransferContractResp], [TronTriggerSmartContractResp].
//
// Use the [TronContractUnionResp.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TronContractUnionResp struct {
	// This field is from variant [TronTransferContractResp].
	Amount int64 `json:"amount"`
	// This field is from variant [TronTransferContractResp].
	OwnerAddress TronHexAddress `json:"owner_address"`
	// This field is from variant [TronTransferContractResp].
	ToAddress TronHexAddress `json:"to_address"`
	// Any of "TransferContract", "TriggerSmartContract".
	Type string `json:"type"`
	// This field is from variant [TronTriggerSmartContractResp].
	ContractAddress TronHexAddress `json:"contract_address"`
	// This field is from variant [TronTriggerSmartContractResp].
	CallTokenValue int64 `json:"call_token_value"`
	// This field is from variant [TronTriggerSmartContractResp].
	CallValue int64 `json:"call_value"`
	// This field is from variant [TronTriggerSmartContractResp].
	Data string `json:"data"`
	// This field is from variant [TronTriggerSmartContractResp].
	TokenID int64 `json:"token_id"`
	JSON    struct {
		Amount          respjson.Field
		OwnerAddress    respjson.Field
		ToAddress       respjson.Field
		Type            respjson.Field
		ContractAddress respjson.Field
		CallTokenValue  respjson.Field
		CallValue       respjson.Field
		Data            respjson.Field
		TokenID         respjson.Field
		raw             string
	} `json:"-"`
}

// anyTronContractResp is implemented by each variant of [TronContractUnionResp] to
// add type safety for the return type of [TronContractUnionResp.AsAny]
type anyTronContractResp interface {
	implTronContractUnionResp()
}

func (TronTransferContractResp) implTronContractUnionResp()     {}
func (TronTriggerSmartContractResp) implTronContractUnionResp() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TronContractUnionResp.AsAny().(type) {
//	case privyclient.TronTransferContractResp:
//	case privyclient.TronTriggerSmartContractResp:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TronContractUnionResp) AsAny() anyTronContractResp {
	switch u.Type {
	case "TransferContract":
		return u.AsTransferContract()
	case "TriggerSmartContract":
		return u.AsTriggerSmartContract()
	}
	return nil
}

func (u TronContractUnionResp) AsTransferContract() (v TronTransferContractResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TronContractUnionResp) AsTriggerSmartContract() (v TronTriggerSmartContractResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TronContractUnionResp) RawJSON() string { return u.JSON.raw }

func (r *TronContractUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronContractUnionResp to a TronContractUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronContractUnion.Overrides()
func (r TronContractUnionResp) ToParam() TronContractUnion {
	return param.Override[TronContractUnion](json.RawMessage(r.RawJSON()))
}

func TronContractOfTriggerSmartContract(contractAddress TronHexAddress, ownerAddress TronHexAddress, type_ TronTriggerSmartContractType) TronContractUnion {
	var triggerSmartContract TronTriggerSmartContract
	triggerSmartContract.ContractAddress = contractAddress
	triggerSmartContract.OwnerAddress = ownerAddress
	triggerSmartContract.Type = type_
	return TronContractUnion{OfTriggerSmartContract: &triggerSmartContract}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TronContractUnion struct {
	OfTransferContract     *TronTransferContract     `json:",omitzero,inline"`
	OfTriggerSmartContract *TronTriggerSmartContract `json:",omitzero,inline"`
	paramUnion
}

func (u TronContractUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTransferContract, u.OfTriggerSmartContract)
}
func (u *TronContractUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[TronContractUnion](
		"type",
		apijson.Discriminator[TronTransferContract]("TransferContract"),
		apijson.Discriminator[TronTriggerSmartContract]("TriggerSmartContract"),
	)
}

// Tron raw_data for tron_sendTransaction. Block reference fields are optional;
// Privy fetches fresh values if omitted.
type TronRawDataForSendResp struct {
	Contract      []TronContractUnionResp `json:"contract" api:"required"`
	Data          string                  `json:"data"`
	Expiration    int64                   `json:"expiration"`
	FeeLimit      int64                   `json:"fee_limit"`
	RefBlockBytes string                  `json:"ref_block_bytes"`
	RefBlockHash  string                  `json:"ref_block_hash"`
	Timestamp     int64                   `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Contract      respjson.Field
		Data          respjson.Field
		Expiration    respjson.Field
		FeeLimit      respjson.Field
		RefBlockBytes respjson.Field
		RefBlockHash  respjson.Field
		Timestamp     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronRawDataForSendResp) RawJSON() string { return r.JSON.raw }
func (r *TronRawDataForSendResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronRawDataForSendResp to a TronRawDataForSend.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronRawDataForSend.Overrides()
func (r TronRawDataForSendResp) ToParam() TronRawDataForSend {
	return param.Override[TronRawDataForSend](json.RawMessage(r.RawJSON()))
}

// Tron raw_data for tron_sendTransaction. Block reference fields are optional;
// Privy fetches fresh values if omitted.
//
// The property Contract is required.
type TronRawDataForSend struct {
	Contract      []TronContractUnion `json:"contract,omitzero" api:"required"`
	Data          param.Opt[string]   `json:"data,omitzero"`
	Expiration    param.Opt[int64]    `json:"expiration,omitzero"`
	FeeLimit      param.Opt[int64]    `json:"fee_limit,omitzero"`
	RefBlockBytes param.Opt[string]   `json:"ref_block_bytes,omitzero"`
	RefBlockHash  param.Opt[string]   `json:"ref_block_hash,omitzero"`
	Timestamp     param.Opt[int64]    `json:"timestamp,omitzero"`
	paramObj
}

func (r TronRawDataForSend) MarshalJSON() (data []byte, err error) {
	type shadow TronRawDataForSend
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronRawDataForSend) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Tron raw_data for tron_signTransaction. Block reference fields are required;
// caller is responsible for fetching them.
type TronRawDataForSignResp struct {
	Contract      []TronContractUnionResp `json:"contract" api:"required"`
	Expiration    int64                   `json:"expiration" api:"required"`
	RefBlockBytes string                  `json:"ref_block_bytes" api:"required"`
	RefBlockHash  string                  `json:"ref_block_hash" api:"required"`
	Data          string                  `json:"data"`
	FeeLimit      int64                   `json:"fee_limit"`
	Timestamp     int64                   `json:"timestamp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Contract      respjson.Field
		Expiration    respjson.Field
		RefBlockBytes respjson.Field
		RefBlockHash  respjson.Field
		Data          respjson.Field
		FeeLimit      respjson.Field
		Timestamp     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronRawDataForSignResp) RawJSON() string { return r.JSON.raw }
func (r *TronRawDataForSignResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronRawDataForSignResp to a TronRawDataForSign.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronRawDataForSign.Overrides()
func (r TronRawDataForSignResp) ToParam() TronRawDataForSign {
	return param.Override[TronRawDataForSign](json.RawMessage(r.RawJSON()))
}

// Tron raw_data for tron_signTransaction. Block reference fields are required;
// caller is responsible for fetching them.
//
// The properties Contract, Expiration, RefBlockBytes, RefBlockHash are required.
type TronRawDataForSign struct {
	Contract      []TronContractUnion `json:"contract,omitzero" api:"required"`
	Expiration    int64               `json:"expiration" api:"required"`
	RefBlockBytes string              `json:"ref_block_bytes" api:"required"`
	RefBlockHash  string              `json:"ref_block_hash" api:"required"`
	Data          param.Opt[string]   `json:"data,omitzero"`
	FeeLimit      param.Opt[int64]    `json:"fee_limit,omitzero"`
	Timestamp     param.Opt[int64]    `json:"timestamp,omitzero"`
	paramObj
}

func (r TronRawDataForSign) MarshalJSON() (data []byte, err error) {
	type shadow TronRawDataForSign
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronRawDataForSign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the Tron `tron_sendTransaction` RPC to sign and broadcast a
// transaction.
type TronSendTransactionRpcInputResp struct {
	// Any of "tron_sendTransaction".
	Method TronSendTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Tron `tron_sendTransaction` RPC.
	Params TronSendTransactionRpcInputParamsResp `json:"params" api:"required"`
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 Caip2 `json:"caip2"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		Caip2       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSendTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *TronSendTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronSendTransactionRpcInputResp to a
// TronSendTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronSendTransactionRpcInput.Overrides()
func (r TronSendTransactionRpcInputResp) ToParam() TronSendTransactionRpcInput {
	return param.Override[TronSendTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type TronSendTransactionRpcInputMethod string

const (
	TronSendTransactionRpcInputMethodTronSendTransaction TronSendTransactionRpcInputMethod = "tron_sendTransaction"
)

// Executes the Tron `tron_sendTransaction` RPC to sign and broadcast a
// transaction.
//
// The properties Method, Params are required.
type TronSendTransactionRpcInput struct {
	// Any of "tron_sendTransaction".
	Method TronSendTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Tron `tron_sendTransaction` RPC.
	Params TronSendTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2 param.Opt[Caip2] `json:"caip2,omitzero"`
	paramObj
}

func (r TronSendTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow TronSendTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronSendTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Tron `tron_sendTransaction` RPC.
type TronSendTransactionRpcInputParamsResp struct {
	// Tron raw_data for tron_sendTransaction. Block reference fields are optional;
	// Privy fetches fresh values if omitted.
	RawData     TronRawDataForSendResp `json:"raw_data" api:"required"`
	ReferenceID string                 `json:"reference_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RawData     respjson.Field
		ReferenceID respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSendTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *TronSendTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronSendTransactionRpcInputParamsResp to a
// TronSendTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronSendTransactionRpcInputParams.Overrides()
func (r TronSendTransactionRpcInputParamsResp) ToParam() TronSendTransactionRpcInputParams {
	return param.Override[TronSendTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Tron `tron_sendTransaction` RPC.
//
// The property RawData is required.
type TronSendTransactionRpcInputParams struct {
	// Tron raw_data for tron_sendTransaction. Block reference fields are optional;
	// Privy fetches fresh values if omitted.
	RawData     TronRawDataForSend `json:"raw_data,omitzero" api:"required"`
	ReferenceID param.Opt[string]  `json:"reference_id,omitzero"`
	paramObj
}

func (r TronSendTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow TronSendTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronSendTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Tron `tron_sendTransaction` RPC.
type TronSendTransactionRpcResponse struct {
	// Data returned by the Tron `tron_sendTransaction` RPC.
	Data TronSendTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "tron_sendTransaction".
	Method TronSendTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSendTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *TronSendTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TronSendTransactionRpcResponseMethod string

const (
	TronSendTransactionRpcResponseMethodTronSendTransaction TronSendTransactionRpcResponseMethod = "tron_sendTransaction"
)

// Data returned by the Tron `tron_sendTransaction` RPC.
type TronSendTransactionRpcResponseData struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Caip2         Caip2  `json:"caip2" api:"required"`
	Hash          string `json:"hash" api:"required"`
	TransactionID string `json:"transaction_id" api:"required"`
	ReferenceID   string `json:"reference_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caip2         respjson.Field
		Hash          respjson.Field
		TransactionID respjson.Field
		ReferenceID   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSendTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *TronSendTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the Tron `tron_signTransaction` RPC to sign a transaction. The caller
// is responsible for broadcasting.
type TronSignTransactionRpcInputResp struct {
	// Any of "tron_signTransaction".
	Method TronSignTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the Tron `tron_signTransaction` RPC.
	Params TronSignTransactionRpcInputParamsResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSignTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *TronSignTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronSignTransactionRpcInputResp to a
// TronSignTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronSignTransactionRpcInput.Overrides()
func (r TronSignTransactionRpcInputResp) ToParam() TronSignTransactionRpcInput {
	return param.Override[TronSignTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type TronSignTransactionRpcInputMethod string

const (
	TronSignTransactionRpcInputMethodTronSignTransaction TronSignTransactionRpcInputMethod = "tron_signTransaction"
)

// Executes the Tron `tron_signTransaction` RPC to sign a transaction. The caller
// is responsible for broadcasting.
//
// The properties Method, Params are required.
type TronSignTransactionRpcInput struct {
	// Any of "tron_signTransaction".
	Method TronSignTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the Tron `tron_signTransaction` RPC.
	Params TronSignTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	paramObj
}

func (r TronSignTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow TronSignTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronSignTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the Tron `tron_signTransaction` RPC.
type TronSignTransactionRpcInputParamsResp struct {
	// Tron raw_data for tron_signTransaction. Block reference fields are required;
	// caller is responsible for fetching them.
	RawData TronRawDataForSignResp `json:"raw_data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RawData     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSignTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *TronSignTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronSignTransactionRpcInputParamsResp to a
// TronSignTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronSignTransactionRpcInputParams.Overrides()
func (r TronSignTransactionRpcInputParamsResp) ToParam() TronSignTransactionRpcInputParams {
	return param.Override[TronSignTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

// Parameters for the Tron `tron_signTransaction` RPC.
//
// The property RawData is required.
type TronSignTransactionRpcInputParams struct {
	// Tron raw_data for tron_signTransaction. Block reference fields are required;
	// caller is responsible for fetching them.
	RawData TronRawDataForSign `json:"raw_data,omitzero" api:"required"`
	paramObj
}

func (r TronSignTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow TronSignTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronSignTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the Tron `tron_signTransaction` RPC.
type TronSignTransactionRpcResponse struct {
	// Data returned by the Tron `tron_signTransaction` RPC.
	Data TronSignTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "tron_signTransaction".
	Method TronSignTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSignTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *TronSignTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TronSignTransactionRpcResponseMethod string

const (
	TronSignTransactionRpcResponseMethodTronSignTransaction TronSignTransactionRpcResponseMethod = "tron_signTransaction"
)

// Data returned by the Tron `tron_signTransaction` RPC.
type TronSignTransactionRpcResponseData struct {
	// Any of "hex".
	Encoding          TronSignTransactionRpcResponseDataEncoding `json:"encoding" api:"required"`
	SignedTransaction string                                     `json:"signed_transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding          respjson.Field
		SignedTransaction respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronSignTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *TronSignTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TronSignTransactionRpcResponseDataEncoding string

const (
	TronSignTransactionRpcResponseDataEncodingHex TronSignTransactionRpcResponseDataEncoding = "hex"
)

// Tron native TRX transfer contract.
type TronTransferContractResp struct {
	Amount int64 `json:"amount" api:"required"`
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	OwnerAddress TronHexAddress `json:"owner_address" api:"required"`
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	ToAddress TronHexAddress `json:"to_address" api:"required"`
	// Any of "TransferContract".
	Type TronTransferContractType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount       respjson.Field
		OwnerAddress respjson.Field
		ToAddress    respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronTransferContractResp) RawJSON() string { return r.JSON.raw }
func (r *TronTransferContractResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronTransferContractResp to a TronTransferContract.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronTransferContract.Overrides()
func (r TronTransferContractResp) ToParam() TronTransferContract {
	return param.Override[TronTransferContract](json.RawMessage(r.RawJSON()))
}

type TronTransferContractType string

const (
	TronTransferContractTypeTransferContract TronTransferContractType = "TransferContract"
)

// Tron native TRX transfer contract.
//
// The properties Amount, OwnerAddress, ToAddress, Type are required.
type TronTransferContract struct {
	Amount int64 `json:"amount" api:"required"`
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	OwnerAddress TronHexAddress `json:"owner_address" api:"required"`
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	ToAddress TronHexAddress `json:"to_address" api:"required"`
	// Any of "TransferContract".
	Type TronTransferContractType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r TronTransferContract) MarshalJSON() (data []byte, err error) {
	type shadow TronTransferContract
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronTransferContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Tron smart contract call (TRC-20 transfers and general contract interactions).
type TronTriggerSmartContractResp struct {
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	ContractAddress TronHexAddress `json:"contract_address" api:"required"`
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	OwnerAddress TronHexAddress `json:"owner_address" api:"required"`
	// Any of "TriggerSmartContract".
	Type           TronTriggerSmartContractType `json:"type" api:"required"`
	CallTokenValue int64                        `json:"call_token_value"`
	CallValue      int64                        `json:"call_value"`
	Data           string                       `json:"data"`
	TokenID        int64                        `json:"token_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContractAddress respjson.Field
		OwnerAddress    respjson.Field
		Type            respjson.Field
		CallTokenValue  respjson.Field
		CallValue       respjson.Field
		Data            respjson.Field
		TokenID         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TronTriggerSmartContractResp) RawJSON() string { return r.JSON.raw }
func (r *TronTriggerSmartContractResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TronTriggerSmartContractResp to a
// TronTriggerSmartContract.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TronTriggerSmartContract.Overrides()
func (r TronTriggerSmartContractResp) ToParam() TronTriggerSmartContract {
	return param.Override[TronTriggerSmartContract](json.RawMessage(r.RawJSON()))
}

type TronTriggerSmartContractType string

const (
	TronTriggerSmartContractTypeTriggerSmartContract TronTriggerSmartContractType = "TriggerSmartContract"
)

// Tron smart contract call (TRC-20 transfers and general contract interactions).
//
// The properties ContractAddress, OwnerAddress, Type are required.
type TronTriggerSmartContract struct {
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	ContractAddress TronHexAddress `json:"contract_address" api:"required"`
	// Tron address in hex format: 41-prefixed, 42 hex characters (21 bytes), no 0x
	// prefix.
	OwnerAddress TronHexAddress `json:"owner_address" api:"required"`
	// Any of "TriggerSmartContract".
	Type           TronTriggerSmartContractType `json:"type,omitzero" api:"required"`
	CallTokenValue param.Opt[int64]             `json:"call_token_value,omitzero"`
	CallValue      param.Opt[int64]             `json:"call_value,omitzero"`
	Data           param.Opt[string]            `json:"data,omitzero"`
	TokenID        param.Opt[int64]             `json:"token_id,omitzero"`
	paramObj
}

func (r TronTriggerSmartContract) MarshalJSON() (data []byte, err error) {
	type shadow TronTriggerSmartContract
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TronTriggerSmartContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TypedDataDomainInputParams map[string]any

// A single field definition in an EIP-712 typed data type.
type TypedDataTypeFieldInputResp struct {
	Name string `json:"name" api:"required"`
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TypedDataTypeFieldInputResp) RawJSON() string { return r.JSON.raw }
func (r *TypedDataTypeFieldInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TypedDataTypeFieldInputResp to a TypedDataTypeFieldInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TypedDataTypeFieldInput.Overrides()
func (r TypedDataTypeFieldInputResp) ToParam() TypedDataTypeFieldInput {
	return param.Override[TypedDataTypeFieldInput](json.RawMessage(r.RawJSON()))
}

// A single field definition in an EIP-712 typed data type.
//
// The properties Name, Type are required.
type TypedDataTypeFieldInput struct {
	Name string `json:"name" api:"required"`
	Type string `json:"type" api:"required"`
	paramObj
}

func (r TypedDataTypeFieldInput) MarshalJSON() (data []byte, err error) {
	type shadow TypedDataTypeFieldInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TypedDataTypeFieldInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TypedDataTypesInputParamsResp map[string][]TypedDataTypeFieldInputResp

type TypedDataTypesInputParams map[string][]TypedDataTypeFieldInput

// UnsignedEthereumTransactionUnionResp contains all possible properties and values
// from [UnsignedStandardEthereumTransactionResp], [UnsignedTempoTransactionResp].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type UnsignedEthereumTransactionUnionResp struct {
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	AuthorizationList []EthereumSign7702AuthorizationResp `json:"authorization_list"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	ChainID QuantityUnionResp `json:"chain_id"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	Data Hex    `json:"data"`
	From string `json:"from"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	GasLimit QuantityUnionResp `json:"gas_limit"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	GasPrice QuantityUnionResp `json:"gas_price"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	MaxFeePerGas QuantityUnionResp `json:"max_fee_per_gas"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	MaxPriorityFeePerGas QuantityUnionResp `json:"max_priority_fee_per_gas"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	Nonce QuantityUnionResp `json:"nonce"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	To   string  `json:"to"`
	Type float64 `json:"type"`
	// This field is from variant [UnsignedStandardEthereumTransactionResp].
	Value QuantityUnionResp `json:"value"`
	// This field is from variant [UnsignedTempoTransactionResp].
	Calls []TempoCallResp `json:"calls"`
	// This field is from variant [UnsignedTempoTransactionResp].
	AaAuthorizationList []TempoAaAuthorizationResp `json:"aa_authorization_list"`
	// This field is from variant [UnsignedTempoTransactionResp].
	AccessList []AccessListEntryResp `json:"access_list"`
	// This field is from variant [UnsignedTempoTransactionResp].
	FeePayerSignature TempoFeePayerSignatureResp `json:"fee_payer_signature"`
	// This field is from variant [UnsignedTempoTransactionResp].
	FeeToken string `json:"fee_token"`
	// This field is from variant [UnsignedTempoTransactionResp].
	NonceKey QuantityUnionResp `json:"nonce_key"`
	// This field is from variant [UnsignedTempoTransactionResp].
	ValidAfter QuantityUnionResp `json:"valid_after"`
	// This field is from variant [UnsignedTempoTransactionResp].
	ValidBefore QuantityUnionResp `json:"valid_before"`
	JSON        struct {
		AuthorizationList    respjson.Field
		ChainID              respjson.Field
		Data                 respjson.Field
		From                 respjson.Field
		GasLimit             respjson.Field
		GasPrice             respjson.Field
		MaxFeePerGas         respjson.Field
		MaxPriorityFeePerGas respjson.Field
		Nonce                respjson.Field
		To                   respjson.Field
		Type                 respjson.Field
		Value                respjson.Field
		Calls                respjson.Field
		AaAuthorizationList  respjson.Field
		AccessList           respjson.Field
		FeePayerSignature    respjson.Field
		FeeToken             respjson.Field
		NonceKey             respjson.Field
		ValidAfter           respjson.Field
		ValidBefore          respjson.Field
		raw                  string
	} `json:"-"`
}

func (u UnsignedEthereumTransactionUnionResp) AsUnsignedStandardEthereumTransaction() (v UnsignedStandardEthereumTransactionResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsignedEthereumTransactionUnionResp) AsUnsignedTempoTransaction() (v UnsignedTempoTransactionResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u UnsignedEthereumTransactionUnionResp) RawJSON() string { return u.JSON.raw }

func (r *UnsignedEthereumTransactionUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this UnsignedEthereumTransactionUnionResp to a
// UnsignedEthereumTransactionUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// UnsignedEthereumTransactionUnion.Overrides()
func (r UnsignedEthereumTransactionUnionResp) ToParam() UnsignedEthereumTransactionUnion {
	return param.Override[UnsignedEthereumTransactionUnion](json.RawMessage(r.RawJSON()))
}

func UnsignedEthereumTransactionOfUnsignedTempoTransaction(calls []TempoCall, type_ float64) UnsignedEthereumTransactionUnion {
	var variant UnsignedTempoTransaction
	variant.Calls = calls
	variant.Type = type_
	return UnsignedEthereumTransactionUnion{OfUnsignedTempoTransaction: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type UnsignedEthereumTransactionUnion struct {
	OfUnsignedStandardEthereumTransaction *UnsignedStandardEthereumTransaction `json:",omitzero,inline"`
	OfUnsignedTempoTransaction            *UnsignedTempoTransaction            `json:",omitzero,inline"`
	paramUnion
}

func (u UnsignedEthereumTransactionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfUnsignedStandardEthereumTransaction, u.OfUnsignedTempoTransaction)
}
func (u *UnsignedEthereumTransactionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// An unsigned standard Ethereum transaction object. Supports EVM transaction types
// 0, 2, and 4.
type UnsignedStandardEthereumTransactionResp struct {
	AuthorizationList []EthereumSign7702AuthorizationResp `json:"authorization_list"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID QuantityUnionResp `json:"chain_id"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Data Hex    `json:"data"`
	From string `json:"from"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	GasLimit QuantityUnionResp `json:"gas_limit"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	GasPrice QuantityUnionResp `json:"gas_price"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxFeePerGas QuantityUnionResp `json:"max_fee_per_gas"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxPriorityFeePerGas QuantityUnionResp `json:"max_priority_fee_per_gas"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnionResp `json:"nonce"`
	To    string            `json:"to"`
	// Any of 0, 2, 4.
	Type float64 `json:"type"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Value QuantityUnionResp `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthorizationList    respjson.Field
		ChainID              respjson.Field
		Data                 respjson.Field
		From                 respjson.Field
		GasLimit             respjson.Field
		GasPrice             respjson.Field
		MaxFeePerGas         respjson.Field
		MaxPriorityFeePerGas respjson.Field
		Nonce                respjson.Field
		To                   respjson.Field
		Type                 respjson.Field
		Value                respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UnsignedStandardEthereumTransactionResp) RawJSON() string { return r.JSON.raw }
func (r *UnsignedStandardEthereumTransactionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this UnsignedStandardEthereumTransactionResp to a
// UnsignedStandardEthereumTransaction.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// UnsignedStandardEthereumTransaction.Overrides()
func (r UnsignedStandardEthereumTransactionResp) ToParam() UnsignedStandardEthereumTransaction {
	return param.Override[UnsignedStandardEthereumTransaction](json.RawMessage(r.RawJSON()))
}

// An unsigned standard Ethereum transaction object. Supports EVM transaction types
// 0, 2, and 4.
type UnsignedStandardEthereumTransaction struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Data              param.Opt[Hex]                  `json:"data,omitzero"`
	From              param.Opt[string]               `json:"from,omitzero"`
	To                param.Opt[string]               `json:"to,omitzero"`
	AuthorizationList []EthereumSign7702Authorization `json:"authorization_list,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID QuantityUnion `json:"chain_id,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	GasLimit QuantityUnion `json:"gas_limit,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	GasPrice QuantityUnion `json:"gas_price,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxFeePerGas QuantityUnion `json:"max_fee_per_gas,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxPriorityFeePerGas QuantityUnion `json:"max_priority_fee_per_gas,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnion `json:"nonce,omitzero"`
	// Any of 0, 2, 4.
	Type float64 `json:"type,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Value QuantityUnion `json:"value,omitzero"`
	paramObj
}

func (r UnsignedStandardEthereumTransaction) MarshalJSON() (data []byte, err error) {
	type shadow UnsignedStandardEthereumTransaction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UnsignedStandardEthereumTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[UnsignedStandardEthereumTransaction](
		"type", 0, 2, 4,
	)
}

// An unsigned Tempo transaction (type 118) with batched calls.
type UnsignedTempoTransactionResp struct {
	Calls []TempoCallResp `json:"calls" api:"required"`
	// Any of 118.
	Type                float64                    `json:"type" api:"required"`
	AaAuthorizationList []TempoAaAuthorizationResp `json:"aa_authorization_list"`
	AccessList          []AccessListEntryResp      `json:"access_list"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID QuantityUnionResp `json:"chain_id"`
	// A fee payer signature for sponsored Tempo transactions (secp256k1 only).
	FeePayerSignature TempoFeePayerSignatureResp `json:"fee_payer_signature"`
	FeeToken          string                     `json:"fee_token"`
	From              string                     `json:"from"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	GasLimit QuantityUnionResp `json:"gas_limit"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxFeePerGas QuantityUnionResp `json:"max_fee_per_gas"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxPriorityFeePerGas QuantityUnionResp `json:"max_priority_fee_per_gas"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnionResp `json:"nonce"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	NonceKey QuantityUnionResp `json:"nonce_key"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ValidAfter QuantityUnionResp `json:"valid_after"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ValidBefore QuantityUnionResp `json:"valid_before"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Calls                respjson.Field
		Type                 respjson.Field
		AaAuthorizationList  respjson.Field
		AccessList           respjson.Field
		ChainID              respjson.Field
		FeePayerSignature    respjson.Field
		FeeToken             respjson.Field
		From                 respjson.Field
		GasLimit             respjson.Field
		MaxFeePerGas         respjson.Field
		MaxPriorityFeePerGas respjson.Field
		Nonce                respjson.Field
		NonceKey             respjson.Field
		ValidAfter           respjson.Field
		ValidBefore          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UnsignedTempoTransactionResp) RawJSON() string { return r.JSON.raw }
func (r *UnsignedTempoTransactionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this UnsignedTempoTransactionResp to a
// UnsignedTempoTransaction.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// UnsignedTempoTransaction.Overrides()
func (r UnsignedTempoTransactionResp) ToParam() UnsignedTempoTransaction {
	return param.Override[UnsignedTempoTransaction](json.RawMessage(r.RawJSON()))
}

// An unsigned Tempo transaction (type 118) with batched calls.
//
// The properties Calls, Type are required.
type UnsignedTempoTransaction struct {
	Calls []TempoCall `json:"calls,omitzero" api:"required"`
	// Any of 118.
	Type                float64                `json:"type,omitzero" api:"required"`
	FeeToken            param.Opt[string]      `json:"fee_token,omitzero"`
	From                param.Opt[string]      `json:"from,omitzero"`
	AaAuthorizationList []TempoAaAuthorization `json:"aa_authorization_list,omitzero"`
	AccessList          []AccessListEntry      `json:"access_list,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ChainID QuantityUnion `json:"chain_id,omitzero"`
	// A fee payer signature for sponsored Tempo transactions (secp256k1 only).
	FeePayerSignature TempoFeePayerSignature `json:"fee_payer_signature,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	GasLimit QuantityUnion `json:"gas_limit,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxFeePerGas QuantityUnion `json:"max_fee_per_gas,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	MaxPriorityFeePerGas QuantityUnion `json:"max_priority_fee_per_gas,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	Nonce QuantityUnion `json:"nonce,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	NonceKey QuantityUnion `json:"nonce_key,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ValidAfter QuantityUnion `json:"valid_after,omitzero"`
	// A quantity value that can be either a hex string starting with '0x' or a
	// non-negative integer.
	ValidBefore QuantityUnion `json:"valid_before,omitzero"`
	paramObj
}

func (r UnsignedTempoTransaction) MarshalJSON() (data []byte, err error) {
	type shadow UnsignedTempoTransaction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UnsignedTempoTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[UnsignedTempoTransaction](
		"type", 118,
	)
}

// An ERC-4337 user operation.
type UserOperationInputResp struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	CallData Hex `json:"call_data" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	CallGasLimit Hex `json:"call_gas_limit" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	MaxFeePerGas Hex `json:"max_fee_per_gas" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	MaxPriorityFeePerGas Hex `json:"max_priority_fee_per_gas" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Nonce Hex `json:"nonce" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PreVerificationGas Hex    `json:"pre_verification_gas" api:"required"`
	Sender             string `json:"sender" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	VerificationGasLimit Hex    `json:"verification_gas_limit" api:"required"`
	Factory              string `json:"factory"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	FactoryData Hex    `json:"factory_data"`
	Paymaster   string `json:"paymaster"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PaymasterData Hex `json:"paymaster_data"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PaymasterPostOpGasLimit Hex `json:"paymaster_post_op_gas_limit"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PaymasterVerificationGasLimit Hex `json:"paymaster_verification_gas_limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallData                      respjson.Field
		CallGasLimit                  respjson.Field
		MaxFeePerGas                  respjson.Field
		MaxPriorityFeePerGas          respjson.Field
		Nonce                         respjson.Field
		PreVerificationGas            respjson.Field
		Sender                        respjson.Field
		VerificationGasLimit          respjson.Field
		Factory                       respjson.Field
		FactoryData                   respjson.Field
		Paymaster                     respjson.Field
		PaymasterData                 respjson.Field
		PaymasterPostOpGasLimit       respjson.Field
		PaymasterVerificationGasLimit respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UserOperationInputResp) RawJSON() string { return r.JSON.raw }
func (r *UserOperationInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this UserOperationInputResp to a UserOperationInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// UserOperationInput.Overrides()
func (r UserOperationInputResp) ToParam() UserOperationInput {
	return param.Override[UserOperationInput](json.RawMessage(r.RawJSON()))
}

// An ERC-4337 user operation.
//
// The properties CallData, CallGasLimit, MaxFeePerGas, MaxPriorityFeePerGas,
// Nonce, PreVerificationGas, Sender, VerificationGasLimit are required.
type UserOperationInput struct {
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	CallData Hex `json:"call_data" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	CallGasLimit Hex `json:"call_gas_limit" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	MaxFeePerGas Hex `json:"max_fee_per_gas" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	MaxPriorityFeePerGas Hex `json:"max_priority_fee_per_gas" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	Nonce Hex `json:"nonce" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PreVerificationGas Hex    `json:"pre_verification_gas" api:"required"`
	Sender             string `json:"sender" api:"required"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	VerificationGasLimit Hex               `json:"verification_gas_limit" api:"required"`
	Factory              param.Opt[string] `json:"factory,omitzero"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	FactoryData param.Opt[Hex]    `json:"factory_data,omitzero"`
	Paymaster   param.Opt[string] `json:"paymaster,omitzero"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PaymasterData param.Opt[Hex] `json:"paymaster_data,omitzero"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PaymasterPostOpGasLimit param.Opt[Hex] `json:"paymaster_post_op_gas_limit,omitzero"`
	// A hex-encoded string prefixed with '0x', capped at 300002 characters (150,000
	// bytes).
	PaymasterVerificationGasLimit param.Opt[Hex] `json:"paymaster_verification_gas_limit,omitzero"`
	paramObj
}

func (r UserOperationInput) MarshalJSON() (data []byte, err error) {
	type shadow UserOperationInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UserOperationInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A wallet managed by Privy's wallet infrastructure.
type Wallet struct {
	// Unique ID of the wallet. This will be the primary identifier when using the
	// wallet in the future.
	ID string `json:"id" api:"required"`
	// Additional signers for the wallet.
	AdditionalSigners WalletAdditionalSigner `json:"additional_signers" api:"required"`
	// Address of the wallet.
	Address string `json:"address" api:"required"`
	// The wallet chain types.
	//
	// Any of "ethereum", "solana", "cosmos", "stellar", "sui", "aptos", "movement",
	// "tron", "bitcoin-segwit", "bitcoin-taproot", "pearl", "near", "ton", "starknet",
	// "xrpl", "canton", "spark".
	ChainType WalletChainType `json:"chain_type" api:"required"`
	// Unix timestamp of when the wallet was created in milliseconds.
	CreatedAt float64 `json:"created_at" api:"required"`
	// Unix timestamp of when the wallet was exported in milliseconds, if the wallet
	// was exported.
	ExportedAt float64 `json:"exported_at" api:"required"`
	// Unix timestamp of when the wallet was imported in milliseconds, if the wallet
	// was imported.
	ImportedAt float64 `json:"imported_at" api:"required"`
	// The key quorum ID of the owner of the wallet.
	OwnerID string `json:"owner_id" api:"required" format:"cuid2"`
	// List of policy IDs for policies that are enforced on the wallet.
	PolicyIDs []string `json:"policy_ids" api:"required"`
	// Unix timestamp of when the wallet was archived in milliseconds, or null if the
	// wallet is active.
	ArchivedAt float64 `json:"archived_at" api:"nullable"`
	// The number of keys that must sign for an action to be valid.
	AuthorizationThreshold float64 `json:"authorization_threshold"`
	// Automations attached to the wallet, including disabled ones.
	Automations []AttachedWalletAutomation `json:"automations"`
	// The chain of the custodial wallet.
	//
	// Any of "base", "solana", "tempo".
	Chain CustodialWalletChain `json:"chain"`
	// Information about the custodian managing this wallet.
	Custody WalletCustodian `json:"custody"`
	// A human-readable label for the wallet.
	DisplayName string `json:"display_name"`
	// The entity a wallet is attributed to.
	Entity WalletEntity `json:"entity" api:"nullable"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// once set.
	ExternalID string `json:"external_id"`
	// ID of the HD root wallet this wallet was derived from, or null if it was not
	// derived from another wallet.
	ParentWalletID string `json:"parent_wallet_id" api:"nullable"`
	// The compressed, raw public key for the wallet along the chain cryptographic
	// curve.
	PublicKey string `json:"public_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		AdditionalSigners      respjson.Field
		Address                respjson.Field
		ChainType              respjson.Field
		CreatedAt              respjson.Field
		ExportedAt             respjson.Field
		ImportedAt             respjson.Field
		OwnerID                respjson.Field
		PolicyIDs              respjson.Field
		ArchivedAt             respjson.Field
		AuthorizationThreshold respjson.Field
		Automations            respjson.Field
		Chain                  respjson.Field
		Custody                respjson.Field
		DisplayName            respjson.Field
		Entity                 respjson.Field
		ExternalID             respjson.Field
		ParentWalletID         respjson.Field
		PublicKey              respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Wallet) RawJSON() string { return r.JSON.raw }
func (r *Wallet) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletActionNonce = string

type WalletAdditionalSigner []WalletAdditionalSignerItem

// A single additional signer on a wallet, with an optional policy override.
type WalletAdditionalSignerItem struct {
	// A unique identifier for a key quorum.
	SignerID KeyQuorumID `json:"signer_id" api:"required" format:"cuid2"`
	// An optional list of up to one policy ID to enforce on the wallet.
	OverridePolicyIDs PolicyInput `json:"override_policy_ids" format:"cuid2"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SignerID          respjson.Field
		OverridePolicyIDs respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletAdditionalSignerItem) RawJSON() string { return r.JSON.raw }
func (r *WalletAdditionalSignerItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A named asset supported across all chains.
type WalletAsset string

const (
	WalletAssetUsdc    WalletAsset = "usdc"
	WalletAssetUsdcE   WalletAsset = "usdc.e"
	WalletAssetEth     WalletAsset = "eth"
	WalletAssetAvax    WalletAsset = "avax"
	WalletAssetPol     WalletAsset = "pol"
	WalletAssetBnb     WalletAsset = "bnb"
	WalletAssetMon     WalletAsset = "mon"
	WalletAssetUsdt    WalletAsset = "usdt"
	WalletAssetEurc    WalletAsset = "eurc"
	WalletAssetUsdb    WalletAsset = "usdb"
	WalletAssetOusd    WalletAsset = "ousd"
	WalletAssetPathusd WalletAsset = "pathusd"
	WalletAssetSol     WalletAsset = "sol"
	WalletAssetTrx     WalletAsset = "trx"
)

// Supported blockchain network names for wallet balance and transaction queries.
type WalletAssetChainNameInput string

const (
	WalletAssetChainNameInputEthereum         WalletAssetChainNameInput = "ethereum"
	WalletAssetChainNameInputArbitrum         WalletAssetChainNameInput = "arbitrum"
	WalletAssetChainNameInputAvalanche        WalletAssetChainNameInput = "avalanche"
	WalletAssetChainNameInputBase             WalletAssetChainNameInput = "base"
	WalletAssetChainNameInputTempo            WalletAssetChainNameInput = "tempo"
	WalletAssetChainNameInputLinea            WalletAssetChainNameInput = "linea"
	WalletAssetChainNameInputOptimism         WalletAssetChainNameInput = "optimism"
	WalletAssetChainNameInputPolygon          WalletAssetChainNameInput = "polygon"
	WalletAssetChainNameInputBsc              WalletAssetChainNameInput = "bsc"
	WalletAssetChainNameInputSolana           WalletAssetChainNameInput = "solana"
	WalletAssetChainNameInputTron             WalletAssetChainNameInput = "tron"
	WalletAssetChainNameInputZksyncEra        WalletAssetChainNameInput = "zksync_era"
	WalletAssetChainNameInputRobinhood        WalletAssetChainNameInput = "robinhood"
	WalletAssetChainNameInputUnichain         WalletAssetChainNameInput = "unichain"
	WalletAssetChainNameInputWorldchain       WalletAssetChainNameInput = "worldchain"
	WalletAssetChainNameInputInk              WalletAssetChainNameInput = "ink"
	WalletAssetChainNameInputSoneium          WalletAssetChainNameInput = "soneium"
	WalletAssetChainNameInputMegaeth          WalletAssetChainNameInput = "megaeth"
	WalletAssetChainNameInputHyperevm         WalletAssetChainNameInput = "hyperevm"
	WalletAssetChainNameInputHypercore        WalletAssetChainNameInput = "hypercore"
	WalletAssetChainNameInputArc              WalletAssetChainNameInput = "arc"
	WalletAssetChainNameInputMonad            WalletAssetChainNameInput = "monad"
	WalletAssetChainNameInputTempoTestnet     WalletAssetChainNameInput = "tempo_testnet"
	WalletAssetChainNameInputHoodi            WalletAssetChainNameInput = "hoodi"
	WalletAssetChainNameInputSepolia          WalletAssetChainNameInput = "sepolia"
	WalletAssetChainNameInputArbitrumSepolia  WalletAssetChainNameInput = "arbitrum_sepolia"
	WalletAssetChainNameInputAvalancheFuji    WalletAssetChainNameInput = "avalanche_fuji"
	WalletAssetChainNameInputBaseSepolia      WalletAssetChainNameInput = "base_sepolia"
	WalletAssetChainNameInputLineaTestnet     WalletAssetChainNameInput = "linea_testnet"
	WalletAssetChainNameInputOptimismSepolia  WalletAssetChainNameInput = "optimism_sepolia"
	WalletAssetChainNameInputPolygonAmoy      WalletAssetChainNameInput = "polygon_amoy"
	WalletAssetChainNameInputBscTestnet       WalletAssetChainNameInput = "bsc_testnet"
	WalletAssetChainNameInputSolanaDevnet     WalletAssetChainNameInput = "solana_devnet"
	WalletAssetChainNameInputSolanaTestnet    WalletAssetChainNameInput = "solana_testnet"
	WalletAssetChainNameInputTronNile         WalletAssetChainNameInput = "tron_nile"
	WalletAssetChainNameInputRobinhoodTestnet WalletAssetChainNameInput = "robinhood_testnet"
	WalletAssetChainNameInputInkSepolia       WalletAssetChainNameInput = "ink_sepolia"
)

// Request body for wallet authentication with HPKE-encrypted response.
//
// The properties EncryptionType, RecipientPublicKey, UserJwt are required.
type WalletAuthenticateRequestBody struct {
	// The encryption type for the authentication response. Currently only supports
	// HPKE.
	//
	// Any of "HPKE".
	EncryptionType WalletAuthenticateRequestBodyEncryptionType `json:"encryption_type,omitzero" api:"required"`
	// The public key of your ECDH keypair, in base64-encoded, SPKI-format, whose
	// private key will be able to decrypt the session key.
	RecipientPublicKey string `json:"recipient_public_key" api:"required"`
	// The user's JWT, to be used to authenticate the user.
	UserJwt string `json:"user_jwt" api:"required"`
	paramObj
}

func (r WalletAuthenticateRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow WalletAuthenticateRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletAuthenticateRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The encryption type for the authentication response. Currently only supports
// HPKE.
type WalletAuthenticateRequestBodyEncryptionType string

const (
	WalletAuthenticateRequestBodyEncryptionTypeHpke WalletAuthenticateRequestBodyEncryptionType = "HPKE"
)

// WalletAuthenticateWithJwtResponseUnion contains all possible properties and
// values from [EncryptedWalletAuthenticateResponse],
// [RawWalletAuthenticateResponse].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletAuthenticateWithJwtResponseUnion struct {
	// This field is from variant [EncryptedWalletAuthenticateResponse].
	EncryptedAuthorizationKey EncryptedAuthorizationKey `json:"encrypted_authorization_key"`
	ExpiresAt                 float64                   `json:"expires_at"`
	Wallets                   []Wallet                  `json:"wallets"`
	// This field is from variant [RawWalletAuthenticateResponse].
	AuthorizationKey string `json:"authorization_key"`
	JSON             struct {
		EncryptedAuthorizationKey respjson.Field
		ExpiresAt                 respjson.Field
		Wallets                   respjson.Field
		AuthorizationKey          respjson.Field
		raw                       string
	} `json:"-"`
}

func (u WalletAuthenticateWithJwtResponseUnion) AsEncryptedWalletAuthenticateResponse() (v EncryptedWalletAuthenticateResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletAuthenticateWithJwtResponseUnion) AsRawWalletAuthenticateResponse() (v RawWalletAuthenticateResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletAuthenticateWithJwtResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletAuthenticateWithJwtResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// List of wallet automation attachments.
type WalletAutomationAttachmentListResponse struct {
	Data []WalletAutomationAttachmentResponse `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletAutomationAttachmentListResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletAutomationAttachmentListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A wallet automation attachment linking an automation to a specific wallet.
type WalletAutomationAttachmentResponse struct {
	ID           string `json:"id" api:"required"`
	AutomationID string `json:"automation_id" api:"required"`
	CreatedAt    string `json:"created_at" api:"required"`
	// Per-attachment parameters for swap automations.
	Params SwapAttachmentParamsResp `json:"params" api:"required"`
	// Automation lifecycle state: 'enabled' = running, 'disabled' = not running.
	//
	// Any of "enabled", "disabled".
	Status    WalletAutomationStatus `json:"status" api:"required"`
	UpdatedAt string                 `json:"updated_at" api:"required"`
	WalletID  string                 `json:"wallet_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AutomationID respjson.Field
		CreatedAt    respjson.Field
		Params       respjson.Field
		Status       respjson.Field
		UpdatedAt    respjson.Field
		WalletID     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletAutomationAttachmentResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletAutomationAttachmentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for batch wallet creation.
//
// The property Wallets is required.
type WalletBatchCreateInput struct {
	// Array of wallet creation requests. Minimum 1, maximum 100.
	Wallets []WalletBatchItemInput `json:"wallets,omitzero" api:"required"`
	paramObj
}

func (r WalletBatchCreateInput) MarshalJSON() (data []byte, err error) {
	type shadow WalletBatchCreateInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletBatchCreateInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a batch wallet creation request.
type WalletBatchCreateResponse struct {
	// Array of results for each wallet creation request, in the same order as input.
	Results []WalletBatchCreateResultUnion `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletBatchCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletBatchCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletBatchCreateResultUnion contains all possible properties and values from
// [WalletBatchCreateResultWalletBatchCreateSuccess],
// [WalletBatchCreateResultWalletBatchCreateFailure].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletBatchCreateResultUnion struct {
	Index   float64 `json:"index"`
	Success bool    `json:"success"`
	// This field is from variant [WalletBatchCreateResultWalletBatchCreateSuccess].
	Wallet Wallet `json:"wallet"`
	// This field is from variant [WalletBatchCreateResultWalletBatchCreateFailure].
	Code string `json:"code"`
	// This field is from variant [WalletBatchCreateResultWalletBatchCreateFailure].
	Error string `json:"error"`
	JSON  struct {
		Index   respjson.Field
		Success respjson.Field
		Wallet  respjson.Field
		Code    respjson.Field
		Error   respjson.Field
		raw     string
	} `json:"-"`
}

func (u WalletBatchCreateResultUnion) AsWalletBatchCreateSuccess() (v WalletBatchCreateResultWalletBatchCreateSuccess) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletBatchCreateResultUnion) AsWalletBatchCreateFailure() (v WalletBatchCreateResultWalletBatchCreateFailure) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletBatchCreateResultUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletBatchCreateResultUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A successful wallet creation result within a batch operation.
type WalletBatchCreateResultWalletBatchCreateSuccess struct {
	// The index of the wallet in the original request array.
	Index float64 `json:"index" api:"required"`
	// Any of true.
	Success bool `json:"success" api:"required"`
	// A wallet managed by Privy's wallet infrastructure.
	Wallet Wallet `json:"wallet" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		Success     respjson.Field
		Wallet      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletBatchCreateResultWalletBatchCreateSuccess) RawJSON() string { return r.JSON.raw }
func (r *WalletBatchCreateResultWalletBatchCreateSuccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A failed wallet creation result within a batch operation.
type WalletBatchCreateResultWalletBatchCreateFailure struct {
	// A PrivyErrorCode string identifying the error type (e.g., "invalid_data",
	// "resource_conflict").
	Code string `json:"code" api:"required"`
	// A human-readable error message with details about what went wrong.
	Error string `json:"error" api:"required"`
	// The index of the wallet in the original request array.
	Index float64 `json:"index" api:"required"`
	// Any of false.
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Error       respjson.Field
		Index       respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletBatchCreateResultWalletBatchCreateFailure) RawJSON() string { return r.JSON.raw }
func (r *WalletBatchCreateResultWalletBatchCreateFailure) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Input for a single wallet in a batch creation request.
//
// The property ChainType is required.
type WalletBatchItemInput struct {
	// The wallet chain types.
	//
	// Any of "ethereum", "solana", "cosmos", "stellar", "sui", "aptos", "movement",
	// "tron", "bitcoin-segwit", "bitcoin-taproot", "pearl", "near", "ton", "starknet",
	// "xrpl", "canton", "spark".
	ChainType WalletChainType `json:"chain_type,omitzero" api:"required"`
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID param.Opt[OwnerIDInput] `json:"owner_id,omitzero" format:"cuid2"`
	// A human-readable label for the wallet.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// after creation.
	ExternalID param.Opt[string] `json:"external_id,omitzero"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnion `json:"owner,omitzero"`
	// Additional signers for the wallet.
	AdditionalSigners AdditionalSignerInput `json:"additional_signers,omitzero"`
	// Derives the new wallet from an existing HD root wallet so both share one seed
	// phrase.
	Derivation DerivationInput `json:"derivation,omitzero"`
	// Request body for assigning an entity to a wallet.
	Entity WalletEntityAssignmentRequestBody `json:"entity,omitzero"`
	// List of policy IDs for policies that should be enforced on the wallet.
	// Currently, only one policy is supported per wallet.
	PolicyIDs []PolicyID `json:"policy_ids,omitzero" format:"cuid2"`
	paramObj
}

func (r WalletBatchItemInput) MarshalJSON() (data []byte, err error) {
	type shadow WalletBatchItemInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletBatchItemInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The wallet chain types.
type WalletChainType string

const (
	WalletChainTypeEthereum       WalletChainType = "ethereum"
	WalletChainTypeSolana         WalletChainType = "solana"
	WalletChainTypeCosmos         WalletChainType = "cosmos"
	WalletChainTypeStellar        WalletChainType = "stellar"
	WalletChainTypeSui            WalletChainType = "sui"
	WalletChainTypeAptos          WalletChainType = "aptos"
	WalletChainTypeMovement       WalletChainType = "movement"
	WalletChainTypeTron           WalletChainType = "tron"
	WalletChainTypeBitcoinSegwit  WalletChainType = "bitcoin-segwit"
	WalletChainTypeBitcoinTaproot WalletChainType = "bitcoin-taproot"
	WalletChainTypePearl          WalletChainType = "pearl"
	WalletChainTypeNear           WalletChainType = "near"
	WalletChainTypeTon            WalletChainType = "ton"
	WalletChainTypeStarknet       WalletChainType = "starknet"
	WalletChainTypeXrpl           WalletChainType = "xrpl"
	WalletChainTypeCanton         WalletChainType = "canton"
	WalletChainTypeSpark          WalletChainType = "spark"
)

// The response from creating wallets with an associated recovery user.
type WalletCreateWalletsWithRecoveryResponse struct {
	// The ID of the created user.
	RecoveryUserID string `json:"recovery_user_id" api:"required"`
	// The wallets that were created.
	Wallets []Wallet `json:"wallets" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RecoveryUserID respjson.Field
		Wallets        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletCreateWalletsWithRecoveryResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletCreateWalletsWithRecoveryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Information about the custodian managing this wallet.
type WalletCustodian struct {
	// The custodian responsible for the wallet.
	Provider string `json:"provider" api:"required"`
	// The resource ID of the beneficiary of the custodial wallet.
	ProviderUserID string `json:"provider_user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Provider       respjson.Field
		ProviderUserID respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletCustodian) RawJSON() string { return r.JSON.raw }
func (r *WalletCustodian) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The entity a wallet is attributed to.
type WalletEntity struct {
	// A Privy entity ID.
	ID EntityID `json:"id" api:"required"`
	// The type of entity a wallet is attributed to.
	//
	// Any of "user", "organization".
	Type WalletEntityType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletEntity) RawJSON() string { return r.JSON.raw }
func (r *WalletEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for assigning an entity to a wallet.
//
// The properties ID, Type are required.
type WalletEntityAssignmentRequestBody struct {
	// A Privy entity ID.
	ID EntityID `json:"id" api:"required"`
	// The type of entity a wallet is attributed to.
	//
	// Any of "user", "organization".
	Type WalletEntityType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r WalletEntityAssignmentRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow WalletEntityAssignmentRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletEntityAssignmentRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The entity assignment for a wallet.
type WalletEntityAssignmentResponse struct {
	// Unique wallet entity assignment identifier.
	ID string `json:"id" api:"required"`
	// Unix timestamp when the assignment was created.
	CreatedAt float64 `json:"created_at" api:"required"`
	// The entity a wallet is attributed to.
	Entity WalletEntity `json:"entity" api:"required"`
	// Unix timestamp when the assignment was last updated.
	UpdatedAt float64 `json:"updated_at" api:"required"`
	// ID of the assigned wallet.
	WalletID string `json:"wallet_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Entity      respjson.Field
		UpdatedAt   respjson.Field
		WalletID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletEntityAssignmentResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletEntityAssignmentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of entity a wallet is attributed to.
type WalletEntityType string

const (
	WalletEntityTypeUser         WalletEntityType = "user"
	WalletEntityTypeOrganization WalletEntityType = "organization"
)

// Request body for exporting a wallet private key.
//
// The properties EncryptionType, RecipientPublicKey are required.
type WalletExportRequestBody struct {
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type,omitzero" api:"required"`
	// The base64-encoded encryption public key to encrypt the wallet private key with.
	RecipientPublicKey string          `json:"recipient_public_key" api:"required"`
	ExportSeedPhrase   param.Opt[bool] `json:"export_seed_phrase,omitzero"`
	paramObj
}

func (r WalletExportRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow WalletExportRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletExportRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response body containing the encrypted wallet private key.
type WalletExportResponseBody struct {
	// The encrypted private key.
	Ciphertext string `json:"ciphertext" api:"required"`
	// The base64-encoded encapsulated key that was generated during encryption, for
	// use during decryption.
	EncapsulatedKey string `json:"encapsulated_key" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ciphertext      respjson.Field
		EncapsulatedKey respjson.Field
		EncryptionType  respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletExportResponseBody) RawJSON() string { return r.JSON.raw }
func (r *WalletExportResponseBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The chain type of the wallet to import. Supports `ethereum`, `solana`,
// `stellar`, `tron`, `sui`, `aptos`, and `xrpl`.
type WalletImportSupportedChains string

const (
	WalletImportSupportedChainsEthereum WalletImportSupportedChains = "ethereum"
	WalletImportSupportedChainsSolana   WalletImportSupportedChains = "solana"
	WalletImportSupportedChainsStellar  WalletImportSupportedChains = "stellar"
	WalletImportSupportedChainsTron     WalletImportSupportedChains = "tron"
	WalletImportSupportedChainsSui      WalletImportSupportedChains = "sui"
	WalletImportSupportedChainsAptos    WalletImportSupportedChains = "aptos"
	WalletImportSupportedChainsXrpl     WalletImportSupportedChains = "xrpl"
)

// WalletRpcRequestBodyUnionResp contains all possible properties and values from
// [EthereumSignTransactionRpcInputResp], [EthereumSendTransactionRpcInputResp],
// [EthereumPersonalSignRpcInputResp], [EthereumSignTypedDataRpcInputResp],
// [EthereumSecp256k1SignRpcInputResp],
// [EthereumSign7702AuthorizationRpcInputResp],
// [EthereumSignUserOperationRpcInputResp], [EthereumSendCallsRpcInputResp],
// [AptosSignTransactionRpcInputResp], [SolanaSignTransactionRpcInputResp],
// [SolanaSignAndSendTransactionRpcInputResp], [SolanaSignMessageRpcInputResp],
// [SparkTransferRpcInputResp], [SparkGetBalanceRpcInputResp],
// [SparkTransferTokensRpcInputResp], [SparkGetStaticDepositAddressRpcInputResp],
// [SparkGetClaimStaticDepositQuoteRpcInputResp],
// [SparkClaimStaticDepositRpcInputResp],
// [SparkCreateLightningInvoiceRpcInputResp],
// [SparkPayLightningInvoiceRpcInputResp],
// [SparkSignMessageWithIdentityKeyRpcInputResp], [SparkWithdrawRpcInputResp],
// [SparkGetWithdrawalFeeQuoteRpcInputResp], [TronSignTransactionRpcInputResp],
// [TronSendTransactionRpcInputResp], [XrplSignTransactionRpcInputResp],
// [NearSignTransactionRpcRequestBodyResp], [ExportPrivateKeyRpcInputResp],
// [ExportSeedPhraseRpcInputResp].
//
// Use the [WalletRpcRequestBodyUnionResp.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletRpcRequestBodyUnionResp struct {
	// Any of "eth_signTransaction", "eth_sendTransaction", "personal_sign",
	// "eth_signTypedData_v4", "secp256k1_sign", "eth_sign7702Authorization",
	// "eth_signUserOperation", "wallet_sendCalls", "aptos_signTransaction",
	// "signTransaction", "signAndSendTransaction", "signMessage", "transfer",
	// "getBalance", "transferTokens", "getStaticDepositAddress",
	// "getClaimStaticDepositQuote", "claimStaticDeposit", "createLightningInvoice",
	// "payLightningInvoice", "signMessageWithIdentityKey", "withdraw",
	// "getWithdrawalFeeQuote", "tron_signTransaction", "tron_sendTransaction",
	// "xrpl_signTransaction", "near_signTransaction", "exportPrivateKey",
	// "exportSeedPhrase".
	Method string `json:"method"`
	// This field is a union of [EthereumSignTransactionRpcInputParamsResp],
	// [EthereumSendTransactionRpcInputParamsResp],
	// [EthereumPersonalSignRpcInputParamsResp],
	// [EthereumSignTypedDataRpcInputParamsResp],
	// [EthereumSecp256k1SignRpcInputParamsResp],
	// [EthereumSign7702AuthorizationRpcInputParamsResp],
	// [EthereumSignUserOperationRpcInputParamsResp],
	// [EthereumSendCallsRpcInputParamsResp], [AptosSignTransactionRpcInputParamsResp],
	// [SolanaSignTransactionRpcInputParamsResp],
	// [SolanaSignAndSendTransactionRpcInputParamsResp],
	// [SolanaSignMessageRpcInputParamsResp], [SparkTransferRpcInputParamsResp],
	// [SparkTransferTokensRpcInputParamsResp],
	// [SparkGetClaimStaticDepositQuoteRpcInputParamsResp],
	// [SparkClaimStaticDepositRpcInputParamsResp],
	// [SparkCreateLightningInvoiceRpcInputParamsResp],
	// [SparkPayLightningInvoiceRpcInputParamsResp],
	// [SparkSignMessageWithIdentityKeyRpcInputParamsResp],
	// [SparkWithdrawRpcInputParamsResp],
	// [SparkGetWithdrawalFeeQuoteRpcInputParamsResp],
	// [TronSignTransactionRpcInputParamsResp],
	// [TronSendTransactionRpcInputParamsResp],
	// [XrplSignTransactionRpcInputParamsResp],
	// [NearSignTransactionRpcRequestBodyParamsResp], [PrivateKeyExportInputResp],
	// [SeedPhraseExportInputResp]
	Params    WalletRpcRequestBodyUnionRespParams `json:"params"`
	Address   string                              `json:"address"`
	ChainType string                              `json:"chain_type"`
	WalletID  string                              `json:"wallet_id"`
	// This field is from variant [EthereumSendTransactionRpcInputResp].
	Caip2 Caip2 `json:"caip2"`
	// This field is from variant [EthereumSendTransactionRpcInputResp].
	ExperimentalDataSuffix Hex    `json:"experimental_data_suffix"`
	ReferenceID            string `json:"reference_id"`
	Sponsor                bool   `json:"sponsor"`
	// This field is from variant [EthereumSendTransactionRpcInputResp].
	SponsorOptions RpcSponsorOptionsResp `json:"sponsor_options"`
	// This field is from variant [EthereumPersonalSignRpcInputResp].
	SignatureOptions SignatureOptionsResp `json:"signature_options"`
	// This field is from variant [SolanaSignAndSendTransactionRpcInputResp].
	OptimisticBroadcast bool `json:"optimistic_broadcast"`
	// This field is from variant [SparkTransferRpcInputResp].
	Network SparkNetwork `json:"network"`
	JSON    struct {
		Method                 respjson.Field
		Params                 respjson.Field
		Address                respjson.Field
		ChainType              respjson.Field
		WalletID               respjson.Field
		Caip2                  respjson.Field
		ExperimentalDataSuffix respjson.Field
		ReferenceID            respjson.Field
		Sponsor                respjson.Field
		SponsorOptions         respjson.Field
		SignatureOptions       respjson.Field
		OptimisticBroadcast    respjson.Field
		Network                respjson.Field
		raw                    string
	} `json:"-"`
}

// anyWalletRpcRequestBodyResp is implemented by each variant of
// [WalletRpcRequestBodyUnionResp] to add type safety for the return type of
// [WalletRpcRequestBodyUnionResp.AsAny]
type anyWalletRpcRequestBodyResp interface {
	implWalletRpcRequestBodyUnionResp()
}

func (EthereumSignTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()         {}
func (EthereumSendTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()         {}
func (EthereumPersonalSignRpcInputResp) implWalletRpcRequestBodyUnionResp()            {}
func (EthereumSignTypedDataRpcInputResp) implWalletRpcRequestBodyUnionResp()           {}
func (EthereumSecp256k1SignRpcInputResp) implWalletRpcRequestBodyUnionResp()           {}
func (EthereumSign7702AuthorizationRpcInputResp) implWalletRpcRequestBodyUnionResp()   {}
func (EthereumSignUserOperationRpcInputResp) implWalletRpcRequestBodyUnionResp()       {}
func (EthereumSendCallsRpcInputResp) implWalletRpcRequestBodyUnionResp()               {}
func (AptosSignTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()            {}
func (SolanaSignTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()           {}
func (SolanaSignAndSendTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()    {}
func (SolanaSignMessageRpcInputResp) implWalletRpcRequestBodyUnionResp()               {}
func (SparkTransferRpcInputResp) implWalletRpcRequestBodyUnionResp()                   {}
func (SparkGetBalanceRpcInputResp) implWalletRpcRequestBodyUnionResp()                 {}
func (SparkTransferTokensRpcInputResp) implWalletRpcRequestBodyUnionResp()             {}
func (SparkGetStaticDepositAddressRpcInputResp) implWalletRpcRequestBodyUnionResp()    {}
func (SparkGetClaimStaticDepositQuoteRpcInputResp) implWalletRpcRequestBodyUnionResp() {}
func (SparkClaimStaticDepositRpcInputResp) implWalletRpcRequestBodyUnionResp()         {}
func (SparkCreateLightningInvoiceRpcInputResp) implWalletRpcRequestBodyUnionResp()     {}
func (SparkPayLightningInvoiceRpcInputResp) implWalletRpcRequestBodyUnionResp()        {}
func (SparkSignMessageWithIdentityKeyRpcInputResp) implWalletRpcRequestBodyUnionResp() {}
func (SparkWithdrawRpcInputResp) implWalletRpcRequestBodyUnionResp()                   {}
func (SparkGetWithdrawalFeeQuoteRpcInputResp) implWalletRpcRequestBodyUnionResp()      {}
func (TronSignTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()             {}
func (TronSendTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()             {}
func (XrplSignTransactionRpcInputResp) implWalletRpcRequestBodyUnionResp()             {}
func (NearSignTransactionRpcRequestBodyResp) implWalletRpcRequestBodyUnionResp()       {}
func (ExportPrivateKeyRpcInputResp) implWalletRpcRequestBodyUnionResp()                {}
func (ExportSeedPhraseRpcInputResp) implWalletRpcRequestBodyUnionResp()                {}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletRpcRequestBodyUnionResp.AsAny().(type) {
//	case privyclient.EthereumSignTransactionRpcInputResp:
//	case privyclient.EthereumSendTransactionRpcInputResp:
//	case privyclient.EthereumPersonalSignRpcInputResp:
//	case privyclient.EthereumSignTypedDataRpcInputResp:
//	case privyclient.EthereumSecp256k1SignRpcInputResp:
//	case privyclient.EthereumSign7702AuthorizationRpcInputResp:
//	case privyclient.EthereumSignUserOperationRpcInputResp:
//	case privyclient.EthereumSendCallsRpcInputResp:
//	case privyclient.AptosSignTransactionRpcInputResp:
//	case privyclient.SolanaSignTransactionRpcInputResp:
//	case privyclient.SolanaSignAndSendTransactionRpcInputResp:
//	case privyclient.SolanaSignMessageRpcInputResp:
//	case privyclient.SparkTransferRpcInputResp:
//	case privyclient.SparkGetBalanceRpcInputResp:
//	case privyclient.SparkTransferTokensRpcInputResp:
//	case privyclient.SparkGetStaticDepositAddressRpcInputResp:
//	case privyclient.SparkGetClaimStaticDepositQuoteRpcInputResp:
//	case privyclient.SparkClaimStaticDepositRpcInputResp:
//	case privyclient.SparkCreateLightningInvoiceRpcInputResp:
//	case privyclient.SparkPayLightningInvoiceRpcInputResp:
//	case privyclient.SparkSignMessageWithIdentityKeyRpcInputResp:
//	case privyclient.SparkWithdrawRpcInputResp:
//	case privyclient.SparkGetWithdrawalFeeQuoteRpcInputResp:
//	case privyclient.TronSignTransactionRpcInputResp:
//	case privyclient.TronSendTransactionRpcInputResp:
//	case privyclient.XrplSignTransactionRpcInputResp:
//	case privyclient.NearSignTransactionRpcRequestBodyResp:
//	case privyclient.ExportPrivateKeyRpcInputResp:
//	case privyclient.ExportSeedPhraseRpcInputResp:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletRpcRequestBodyUnionResp) AsAny() anyWalletRpcRequestBodyResp {
	switch u.Method {
	case "eth_signTransaction":
		return u.AsEthSignTransaction()
	case "eth_sendTransaction":
		return u.AsEthSendTransaction()
	case "personal_sign":
		return u.AsPersonalSign()
	case "eth_signTypedData_v4":
		return u.AsEthSignTypedDataV4()
	case "secp256k1_sign":
		return u.AsSecp256k1Sign()
	case "eth_sign7702Authorization":
		return u.AsEthSign7702Authorization()
	case "eth_signUserOperation":
		return u.AsEthSignUserOperation()
	case "wallet_sendCalls":
		return u.AsWalletSendCalls()
	case "aptos_signTransaction":
		return u.AsAptosSignTransaction()
	case "signTransaction":
		return u.AsSignTransaction()
	case "signAndSendTransaction":
		return u.AsSignAndSendTransaction()
	case "signMessage":
		return u.AsSignMessage()
	case "transfer":
		return u.AsTransfer()
	case "getBalance":
		return u.AsGetBalance()
	case "transferTokens":
		return u.AsTransferTokens()
	case "getStaticDepositAddress":
		return u.AsGetStaticDepositAddress()
	case "getClaimStaticDepositQuote":
		return u.AsGetClaimStaticDepositQuote()
	case "claimStaticDeposit":
		return u.AsClaimStaticDeposit()
	case "createLightningInvoice":
		return u.AsCreateLightningInvoice()
	case "payLightningInvoice":
		return u.AsPayLightningInvoice()
	case "signMessageWithIdentityKey":
		return u.AsSignMessageWithIdentityKey()
	case "withdraw":
		return u.AsWithdraw()
	case "getWithdrawalFeeQuote":
		return u.AsGetWithdrawalFeeQuote()
	case "tron_signTransaction":
		return u.AsTronSignTransaction()
	case "tron_sendTransaction":
		return u.AsTronSendTransaction()
	case "xrpl_signTransaction":
		return u.AsXrplSignTransaction()
	case "near_signTransaction":
		return u.AsNearSignTransaction()
	case "exportPrivateKey":
		return u.AsExportPrivateKey()
	case "exportSeedPhrase":
		return u.AsExportSeedPhrase()
	}
	return nil
}

func (u WalletRpcRequestBodyUnionResp) AsEthSignTransaction() (v EthereumSignTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsEthSendTransaction() (v EthereumSendTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsPersonalSign() (v EthereumPersonalSignRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsEthSignTypedDataV4() (v EthereumSignTypedDataRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsSecp256k1Sign() (v EthereumSecp256k1SignRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsEthSign7702Authorization() (v EthereumSign7702AuthorizationRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsEthSignUserOperation() (v EthereumSignUserOperationRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsWalletSendCalls() (v EthereumSendCallsRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsAptosSignTransaction() (v AptosSignTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsSignTransaction() (v SolanaSignTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsSignAndSendTransaction() (v SolanaSignAndSendTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsSignMessage() (v SolanaSignMessageRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsTransfer() (v SparkTransferRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsGetBalance() (v SparkGetBalanceRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsTransferTokens() (v SparkTransferTokensRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsGetStaticDepositAddress() (v SparkGetStaticDepositAddressRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsGetClaimStaticDepositQuote() (v SparkGetClaimStaticDepositQuoteRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsClaimStaticDeposit() (v SparkClaimStaticDepositRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsCreateLightningInvoice() (v SparkCreateLightningInvoiceRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsPayLightningInvoice() (v SparkPayLightningInvoiceRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsSignMessageWithIdentityKey() (v SparkSignMessageWithIdentityKeyRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsWithdraw() (v SparkWithdrawRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsGetWithdrawalFeeQuote() (v SparkGetWithdrawalFeeQuoteRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsTronSignTransaction() (v TronSignTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsTronSendTransaction() (v TronSendTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsXrplSignTransaction() (v XrplSignTransactionRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsNearSignTransaction() (v NearSignTransactionRpcRequestBodyResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsExportPrivateKey() (v ExportPrivateKeyRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcRequestBodyUnionResp) AsExportSeedPhrase() (v ExportSeedPhraseRpcInputResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletRpcRequestBodyUnionResp) RawJSON() string { return u.JSON.raw }

func (r *WalletRpcRequestBodyUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletRpcRequestBodyUnionRespParams is an implicit subunion of
// [WalletRpcRequestBodyUnionResp]. WalletRpcRequestBodyUnionRespParams provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletRpcRequestBodyUnionResp].
type WalletRpcRequestBodyUnionRespParams struct {
	// This field is a union of [UnsignedEthereumTransactionUnionResp], [AptosBcsHex],
	// [string], [string], [string], [NearUnsignedTransactionBorshBase64]
	Transaction WalletRpcRequestBodyUnionRespParamsTransaction `json:"transaction"`
	Encoding    string                                         `json:"encoding"`
	Message     string                                         `json:"message"`
	// This field is from variant [EthereumSignTypedDataRpcInputParamsResp].
	TypedData EthereumTypedDataInputResp `json:"typed_data"`
	// This field is from variant [EthereumSecp256k1SignRpcInputParamsResp].
	Hash Hex `json:"hash"`
	// This field is from variant [EthereumSign7702AuthorizationRpcInputParamsResp].
	ChainID  QuantityUnionResp `json:"chain_id"`
	Contract string            `json:"contract"`
	// This field is from variant [EthereumSign7702AuthorizationRpcInputParamsResp].
	Executor EthereumSign7702AuthorizationRpcInputParamsExecutor `json:"executor"`
	// This field is from variant [EthereumSign7702AuthorizationRpcInputParamsResp].
	Nonce QuantityUnionResp `json:"nonce"`
	// This field is from variant [EthereumSignUserOperationRpcInputParamsResp].
	UserOperation UserOperationInputResp `json:"user_operation"`
	// This field is from variant [EthereumSendCallsRpcInputParamsResp].
	Calls                []EthereumSendCallsCallResp `json:"calls"`
	AmountSats           float64                     `json:"amount_sats"`
	ReceiverSparkAddress string                      `json:"receiver_spark_address"`
	// This field is from variant [SparkTransferTokensRpcInputParamsResp].
	TokenAmount float64 `json:"token_amount"`
	// This field is from variant [SparkTransferTokensRpcInputParamsResp].
	TokenIdentifier string `json:"token_identifier"`
	// This field is from variant [SparkTransferTokensRpcInputParamsResp].
	OutputSelectionStrategy SparkOutputSelectionStrategy `json:"output_selection_strategy"`
	// This field is from variant [SparkTransferTokensRpcInputParamsResp].
	SelectedOutputs []OutputWithPreviousTransactionDataResp `json:"selected_outputs"`
	TransactionID   string                                  `json:"transaction_id"`
	OutputIndex     float64                                 `json:"output_index"`
	// This field is from variant [SparkClaimStaticDepositRpcInputParamsResp].
	CreditAmountSats float64 `json:"credit_amount_sats"`
	// This field is from variant [SparkClaimStaticDepositRpcInputParamsResp].
	Signature string `json:"signature"`
	// This field is from variant [SparkCreateLightningInvoiceRpcInputParamsResp].
	DescriptionHash string `json:"description_hash"`
	// This field is from variant [SparkCreateLightningInvoiceRpcInputParamsResp].
	ExpirySeconds float64 `json:"expiry_seconds"`
	// This field is from variant [SparkCreateLightningInvoiceRpcInputParamsResp].
	IncludeSparkAddress bool `json:"include_spark_address"`
	// This field is from variant [SparkCreateLightningInvoiceRpcInputParamsResp].
	Memo string `json:"memo"`
	// This field is from variant [SparkCreateLightningInvoiceRpcInputParamsResp].
	ReceiverIdentityPubkey string `json:"receiver_identity_pubkey"`
	// This field is from variant [SparkPayLightningInvoiceRpcInputParamsResp].
	Invoice string `json:"invoice"`
	// This field is from variant [SparkPayLightningInvoiceRpcInputParamsResp].
	MaxFeeSats float64 `json:"max_fee_sats"`
	// This field is from variant [SparkPayLightningInvoiceRpcInputParamsResp].
	AmountSatsToSend float64 `json:"amount_sats_to_send"`
	// This field is from variant [SparkPayLightningInvoiceRpcInputParamsResp].
	PreferSpark bool `json:"prefer_spark"`
	// This field is from variant [SparkSignMessageWithIdentityKeyRpcInputParamsResp].
	Compact bool `json:"compact"`
	// This field is from variant [SparkWithdrawRpcInputParamsResp].
	ExitSpeed      SparkExitSpeed `json:"exit_speed"`
	OnchainAddress string         `json:"onchain_address"`
	// This field is from variant [SparkWithdrawRpcInputParamsResp].
	DeductFeeFromWithdrawalAmount bool `json:"deduct_fee_from_withdrawal_amount"`
	// This field is from variant [SparkWithdrawRpcInputParamsResp].
	FeeAmountSats float64 `json:"fee_amount_sats"`
	// This field is from variant [SparkWithdrawRpcInputParamsResp].
	FeeQuoteID string `json:"fee_quote_id"`
	// This field is a union of [TronRawDataForSignResp], [TronRawDataForSendResp]
	RawData WalletRpcRequestBodyUnionRespParamsRawData `json:"raw_data"`
	// This field is from variant [TronSendTransactionRpcInputParamsResp].
	ReferenceID string `json:"reference_id"`
	// This field is from variant [PrivateKeyExportInputResp].
	EncryptionType HpkeEncryption `json:"encryption_type"`
	// This field is from variant [PrivateKeyExportInputResp].
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key"`
	ExportSeedPhrase   bool               `json:"export_seed_phrase"`
	// This field is from variant [PrivateKeyExportInputResp].
	ExportType ExportType `json:"export_type"`
	JSON       struct {
		Transaction                   respjson.Field
		Encoding                      respjson.Field
		Message                       respjson.Field
		TypedData                     respjson.Field
		Hash                          respjson.Field
		ChainID                       respjson.Field
		Contract                      respjson.Field
		Executor                      respjson.Field
		Nonce                         respjson.Field
		UserOperation                 respjson.Field
		Calls                         respjson.Field
		AmountSats                    respjson.Field
		ReceiverSparkAddress          respjson.Field
		TokenAmount                   respjson.Field
		TokenIdentifier               respjson.Field
		OutputSelectionStrategy       respjson.Field
		SelectedOutputs               respjson.Field
		TransactionID                 respjson.Field
		OutputIndex                   respjson.Field
		CreditAmountSats              respjson.Field
		Signature                     respjson.Field
		DescriptionHash               respjson.Field
		ExpirySeconds                 respjson.Field
		IncludeSparkAddress           respjson.Field
		Memo                          respjson.Field
		ReceiverIdentityPubkey        respjson.Field
		Invoice                       respjson.Field
		MaxFeeSats                    respjson.Field
		AmountSatsToSend              respjson.Field
		PreferSpark                   respjson.Field
		Compact                       respjson.Field
		ExitSpeed                     respjson.Field
		OnchainAddress                respjson.Field
		DeductFeeFromWithdrawalAmount respjson.Field
		FeeAmountSats                 respjson.Field
		FeeQuoteID                    respjson.Field
		RawData                       respjson.Field
		ReferenceID                   respjson.Field
		EncryptionType                respjson.Field
		RecipientPublicKey            respjson.Field
		ExportSeedPhrase              respjson.Field
		ExportType                    respjson.Field
		raw                           string
	} `json:"-"`
}

func (r *WalletRpcRequestBodyUnionRespParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletRpcRequestBodyUnionRespParamsTransaction is an implicit subunion of
// [WalletRpcRequestBodyUnionResp]. WalletRpcRequestBodyUnionRespParamsTransaction
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletRpcRequestBodyUnionResp].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type WalletRpcRequestBodyUnionRespParamsTransaction struct {
	// This field will be present if the value is a [AptosBcsHex] instead of an object.
	OfString AptosBcsHex `json:",inline"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	AuthorizationList []EthereumSign7702AuthorizationResp `json:"authorization_list"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	ChainID QuantityUnionResp `json:"chain_id"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	Data Hex    `json:"data"`
	From string `json:"from"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	GasLimit QuantityUnionResp `json:"gas_limit"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	GasPrice QuantityUnionResp `json:"gas_price"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	MaxFeePerGas QuantityUnionResp `json:"max_fee_per_gas"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	MaxPriorityFeePerGas QuantityUnionResp `json:"max_priority_fee_per_gas"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	Nonce QuantityUnionResp `json:"nonce"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	To   string  `json:"to"`
	Type float64 `json:"type"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	Value QuantityUnionResp `json:"value"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	Calls []TempoCallResp `json:"calls"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	AaAuthorizationList []TempoAaAuthorizationResp `json:"aa_authorization_list"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	AccessList []AccessListEntryResp `json:"access_list"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	FeePayerSignature TempoFeePayerSignatureResp `json:"fee_payer_signature"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	FeeToken string `json:"fee_token"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	NonceKey QuantityUnionResp `json:"nonce_key"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	ValidAfter QuantityUnionResp `json:"valid_after"`
	// This field is from variant [UnsignedEthereumTransactionUnionResp].
	ValidBefore QuantityUnionResp `json:"valid_before"`
	JSON        struct {
		OfString             respjson.Field
		AuthorizationList    respjson.Field
		ChainID              respjson.Field
		Data                 respjson.Field
		From                 respjson.Field
		GasLimit             respjson.Field
		GasPrice             respjson.Field
		MaxFeePerGas         respjson.Field
		MaxPriorityFeePerGas respjson.Field
		Nonce                respjson.Field
		To                   respjson.Field
		Type                 respjson.Field
		Value                respjson.Field
		Calls                respjson.Field
		AaAuthorizationList  respjson.Field
		AccessList           respjson.Field
		FeePayerSignature    respjson.Field
		FeeToken             respjson.Field
		NonceKey             respjson.Field
		ValidAfter           respjson.Field
		ValidBefore          respjson.Field
		raw                  string
	} `json:"-"`
}

func (r *WalletRpcRequestBodyUnionRespParamsTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletRpcRequestBodyUnionRespParamsRawData is an implicit subunion of
// [WalletRpcRequestBodyUnionResp]. WalletRpcRequestBodyUnionRespParamsRawData
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletRpcRequestBodyUnionResp].
type WalletRpcRequestBodyUnionRespParamsRawData struct {
	Contract      []TronContractUnionResp `json:"contract"`
	Expiration    int64                   `json:"expiration"`
	RefBlockBytes string                  `json:"ref_block_bytes"`
	RefBlockHash  string                  `json:"ref_block_hash"`
	Data          string                  `json:"data"`
	FeeLimit      int64                   `json:"fee_limit"`
	Timestamp     int64                   `json:"timestamp"`
	JSON          struct {
		Contract      respjson.Field
		Expiration    respjson.Field
		RefBlockBytes respjson.Field
		RefBlockHash  respjson.Field
		Data          respjson.Field
		FeeLimit      respjson.Field
		Timestamp     respjson.Field
		raw           string
	} `json:"-"`
}

func (r *WalletRpcRequestBodyUnionRespParamsRawData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WalletRpcRequestBodyUnionResp to a
// WalletRpcRequestBodyUnion.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WalletRpcRequestBodyUnion.Overrides()
func (r WalletRpcRequestBodyUnionResp) ToParam() WalletRpcRequestBodyUnion {
	return param.Override[WalletRpcRequestBodyUnion](json.RawMessage(r.RawJSON()))
}

func WalletRpcRequestBodyOfEthSignTransaction(params EthereumSignTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var ethSignTransaction EthereumSignTransactionRpcInput
	ethSignTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfEthSignTransaction: &ethSignTransaction}
}

func WalletRpcRequestBodyOfEthSendTransaction(caip2 Caip2, method EthereumSendTransactionRpcInputMethod, params EthereumSendTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var ethSendTransaction EthereumSendTransactionRpcInput
	ethSendTransaction.Caip2 = caip2
	ethSendTransaction.Method = method
	ethSendTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfEthSendTransaction: &ethSendTransaction}
}

func WalletRpcRequestBodyOfPersonalSign(params EthereumPersonalSignRpcInputParams) WalletRpcRequestBodyUnion {
	var personalSign EthereumPersonalSignRpcInput
	personalSign.Params = params
	return WalletRpcRequestBodyUnion{OfPersonalSign: &personalSign}
}

func WalletRpcRequestBodyOfEthSignTypedDataV4(params EthereumSignTypedDataRpcInputParams) WalletRpcRequestBodyUnion {
	var ethSignTypedDataV4 EthereumSignTypedDataRpcInput
	ethSignTypedDataV4.Params = params
	return WalletRpcRequestBodyUnion{OfEthSignTypedDataV4: &ethSignTypedDataV4}
}

func WalletRpcRequestBodyOfSecp256k1Sign(params EthereumSecp256k1SignRpcInputParams) WalletRpcRequestBodyUnion {
	var secp256k1Sign EthereumSecp256k1SignRpcInput
	secp256k1Sign.Params = params
	return WalletRpcRequestBodyUnion{OfSecp256k1Sign: &secp256k1Sign}
}

func WalletRpcRequestBodyOfEthSign7702Authorization(params EthereumSign7702AuthorizationRpcInputParams) WalletRpcRequestBodyUnion {
	var ethSign7702Authorization EthereumSign7702AuthorizationRpcInput
	ethSign7702Authorization.Params = params
	return WalletRpcRequestBodyUnion{OfEthSign7702Authorization: &ethSign7702Authorization}
}

func WalletRpcRequestBodyOfEthSignUserOperation(params EthereumSignUserOperationRpcInputParams) WalletRpcRequestBodyUnion {
	var ethSignUserOperation EthereumSignUserOperationRpcInput
	ethSignUserOperation.Params = params
	return WalletRpcRequestBodyUnion{OfEthSignUserOperation: &ethSignUserOperation}
}

func WalletRpcRequestBodyOfWalletSendCalls(caip2 Caip2, method EthereumSendCallsRpcInputMethod, params EthereumSendCallsRpcInputParams) WalletRpcRequestBodyUnion {
	var walletSendCalls EthereumSendCallsRpcInput
	walletSendCalls.Caip2 = caip2
	walletSendCalls.Method = method
	walletSendCalls.Params = params
	return WalletRpcRequestBodyUnion{OfWalletSendCalls: &walletSendCalls}
}

func WalletRpcRequestBodyOfAptosSignTransaction(params AptosSignTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var aptosSignTransaction AptosSignTransactionRpcInput
	aptosSignTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfAptosSignTransaction: &aptosSignTransaction}
}

func WalletRpcRequestBodyOfSignTransaction(params SolanaSignTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var signTransaction SolanaSignTransactionRpcInput
	signTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfSignTransaction: &signTransaction}
}

func WalletRpcRequestBodyOfSignAndSendTransaction(caip2 Caip2, method SolanaSignAndSendTransactionRpcInputMethod, params SolanaSignAndSendTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var signAndSendTransaction SolanaSignAndSendTransactionRpcInput
	signAndSendTransaction.Caip2 = caip2
	signAndSendTransaction.Method = method
	signAndSendTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfSignAndSendTransaction: &signAndSendTransaction}
}

func WalletRpcRequestBodyOfSignMessage(params SolanaSignMessageRpcInputParams) WalletRpcRequestBodyUnion {
	var signMessage SolanaSignMessageRpcInput
	signMessage.Params = params
	return WalletRpcRequestBodyUnion{OfSignMessage: &signMessage}
}

func WalletRpcRequestBodyOfTransfer(params SparkTransferRpcInputParams) WalletRpcRequestBodyUnion {
	var transfer SparkTransferRpcInput
	transfer.Params = params
	return WalletRpcRequestBodyUnion{OfTransfer: &transfer}
}

func WalletRpcRequestBodyOfGetBalance(method SparkGetBalanceRpcInputMethod) WalletRpcRequestBodyUnion {
	var getBalance SparkGetBalanceRpcInput
	getBalance.Method = method
	return WalletRpcRequestBodyUnion{OfGetBalance: &getBalance}
}

func WalletRpcRequestBodyOfTransferTokens(params SparkTransferTokensRpcInputParams) WalletRpcRequestBodyUnion {
	var transferTokens SparkTransferTokensRpcInput
	transferTokens.Params = params
	return WalletRpcRequestBodyUnion{OfTransferTokens: &transferTokens}
}

func WalletRpcRequestBodyOfGetStaticDepositAddress(method SparkGetStaticDepositAddressRpcInputMethod) WalletRpcRequestBodyUnion {
	var getStaticDepositAddress SparkGetStaticDepositAddressRpcInput
	getStaticDepositAddress.Method = method
	return WalletRpcRequestBodyUnion{OfGetStaticDepositAddress: &getStaticDepositAddress}
}

func WalletRpcRequestBodyOfGetClaimStaticDepositQuote(params SparkGetClaimStaticDepositQuoteRpcInputParams) WalletRpcRequestBodyUnion {
	var getClaimStaticDepositQuote SparkGetClaimStaticDepositQuoteRpcInput
	getClaimStaticDepositQuote.Params = params
	return WalletRpcRequestBodyUnion{OfGetClaimStaticDepositQuote: &getClaimStaticDepositQuote}
}

func WalletRpcRequestBodyOfClaimStaticDeposit(params SparkClaimStaticDepositRpcInputParams) WalletRpcRequestBodyUnion {
	var claimStaticDeposit SparkClaimStaticDepositRpcInput
	claimStaticDeposit.Params = params
	return WalletRpcRequestBodyUnion{OfClaimStaticDeposit: &claimStaticDeposit}
}

func WalletRpcRequestBodyOfCreateLightningInvoice(params SparkCreateLightningInvoiceRpcInputParams) WalletRpcRequestBodyUnion {
	var createLightningInvoice SparkCreateLightningInvoiceRpcInput
	createLightningInvoice.Params = params
	return WalletRpcRequestBodyUnion{OfCreateLightningInvoice: &createLightningInvoice}
}

func WalletRpcRequestBodyOfPayLightningInvoice(params SparkPayLightningInvoiceRpcInputParams) WalletRpcRequestBodyUnion {
	var payLightningInvoice SparkPayLightningInvoiceRpcInput
	payLightningInvoice.Params = params
	return WalletRpcRequestBodyUnion{OfPayLightningInvoice: &payLightningInvoice}
}

func WalletRpcRequestBodyOfSignMessageWithIdentityKey(params SparkSignMessageWithIdentityKeyRpcInputParams) WalletRpcRequestBodyUnion {
	var signMessageWithIdentityKey SparkSignMessageWithIdentityKeyRpcInput
	signMessageWithIdentityKey.Params = params
	return WalletRpcRequestBodyUnion{OfSignMessageWithIdentityKey: &signMessageWithIdentityKey}
}

func WalletRpcRequestBodyOfWithdraw(params SparkWithdrawRpcInputParams) WalletRpcRequestBodyUnion {
	var withdraw SparkWithdrawRpcInput
	withdraw.Params = params
	return WalletRpcRequestBodyUnion{OfWithdraw: &withdraw}
}

func WalletRpcRequestBodyOfGetWithdrawalFeeQuote(params SparkGetWithdrawalFeeQuoteRpcInputParams) WalletRpcRequestBodyUnion {
	var getWithdrawalFeeQuote SparkGetWithdrawalFeeQuoteRpcInput
	getWithdrawalFeeQuote.Params = params
	return WalletRpcRequestBodyUnion{OfGetWithdrawalFeeQuote: &getWithdrawalFeeQuote}
}

func WalletRpcRequestBodyOfTronSignTransaction(params TronSignTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var tronSignTransaction TronSignTransactionRpcInput
	tronSignTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfTronSignTransaction: &tronSignTransaction}
}

func WalletRpcRequestBodyOfTronSendTransaction(params TronSendTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var tronSendTransaction TronSendTransactionRpcInput
	tronSendTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfTronSendTransaction: &tronSendTransaction}
}

func WalletRpcRequestBodyOfXrplSignTransaction(params XrplSignTransactionRpcInputParams) WalletRpcRequestBodyUnion {
	var xrplSignTransaction XrplSignTransactionRpcInput
	xrplSignTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfXrplSignTransaction: &xrplSignTransaction}
}

func WalletRpcRequestBodyOfNearSignTransaction(params NearSignTransactionRpcRequestBodyParams) WalletRpcRequestBodyUnion {
	var nearSignTransaction NearSignTransactionRpcRequestBody
	nearSignTransaction.Params = params
	return WalletRpcRequestBodyUnion{OfNearSignTransaction: &nearSignTransaction}
}

func WalletRpcRequestBodyOfExportPrivateKey(address string, method ExportPrivateKeyRpcInputMethod, params PrivateKeyExportInput) WalletRpcRequestBodyUnion {
	var exportPrivateKey ExportPrivateKeyRpcInput
	exportPrivateKey.Address = address
	exportPrivateKey.Method = method
	exportPrivateKey.Params = params
	return WalletRpcRequestBodyUnion{OfExportPrivateKey: &exportPrivateKey}
}

func WalletRpcRequestBodyOfExportSeedPhrase(address string, method ExportSeedPhraseRpcInputMethod, params SeedPhraseExportInput) WalletRpcRequestBodyUnion {
	var exportSeedPhrase ExportSeedPhraseRpcInput
	exportSeedPhrase.Address = address
	exportSeedPhrase.Method = method
	exportSeedPhrase.Params = params
	return WalletRpcRequestBodyUnion{OfExportSeedPhrase: &exportSeedPhrase}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type WalletRpcRequestBodyUnion struct {
	OfEthSignTransaction         *EthereumSignTransactionRpcInput         `json:",omitzero,inline"`
	OfEthSendTransaction         *EthereumSendTransactionRpcInput         `json:",omitzero,inline"`
	OfPersonalSign               *EthereumPersonalSignRpcInput            `json:",omitzero,inline"`
	OfEthSignTypedDataV4         *EthereumSignTypedDataRpcInput           `json:",omitzero,inline"`
	OfSecp256k1Sign              *EthereumSecp256k1SignRpcInput           `json:",omitzero,inline"`
	OfEthSign7702Authorization   *EthereumSign7702AuthorizationRpcInput   `json:",omitzero,inline"`
	OfEthSignUserOperation       *EthereumSignUserOperationRpcInput       `json:",omitzero,inline"`
	OfWalletSendCalls            *EthereumSendCallsRpcInput               `json:",omitzero,inline"`
	OfAptosSignTransaction       *AptosSignTransactionRpcInput            `json:",omitzero,inline"`
	OfSignTransaction            *SolanaSignTransactionRpcInput           `json:",omitzero,inline"`
	OfSignAndSendTransaction     *SolanaSignAndSendTransactionRpcInput    `json:",omitzero,inline"`
	OfSignMessage                *SolanaSignMessageRpcInput               `json:",omitzero,inline"`
	OfTransfer                   *SparkTransferRpcInput                   `json:",omitzero,inline"`
	OfGetBalance                 *SparkGetBalanceRpcInput                 `json:",omitzero,inline"`
	OfTransferTokens             *SparkTransferTokensRpcInput             `json:",omitzero,inline"`
	OfGetStaticDepositAddress    *SparkGetStaticDepositAddressRpcInput    `json:",omitzero,inline"`
	OfGetClaimStaticDepositQuote *SparkGetClaimStaticDepositQuoteRpcInput `json:",omitzero,inline"`
	OfClaimStaticDeposit         *SparkClaimStaticDepositRpcInput         `json:",omitzero,inline"`
	OfCreateLightningInvoice     *SparkCreateLightningInvoiceRpcInput     `json:",omitzero,inline"`
	OfPayLightningInvoice        *SparkPayLightningInvoiceRpcInput        `json:",omitzero,inline"`
	OfSignMessageWithIdentityKey *SparkSignMessageWithIdentityKeyRpcInput `json:",omitzero,inline"`
	OfWithdraw                   *SparkWithdrawRpcInput                   `json:",omitzero,inline"`
	OfGetWithdrawalFeeQuote      *SparkGetWithdrawalFeeQuoteRpcInput      `json:",omitzero,inline"`
	OfTronSignTransaction        *TronSignTransactionRpcInput             `json:",omitzero,inline"`
	OfTronSendTransaction        *TronSendTransactionRpcInput             `json:",omitzero,inline"`
	OfXrplSignTransaction        *XrplSignTransactionRpcInput             `json:",omitzero,inline"`
	OfNearSignTransaction        *NearSignTransactionRpcRequestBody       `json:",omitzero,inline"`
	OfExportPrivateKey           *ExportPrivateKeyRpcInput                `json:",omitzero,inline"`
	OfExportSeedPhrase           *ExportSeedPhraseRpcInput                `json:",omitzero,inline"`
	paramUnion
}

func (u WalletRpcRequestBodyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfEthSignTransaction,
		u.OfEthSendTransaction,
		u.OfPersonalSign,
		u.OfEthSignTypedDataV4,
		u.OfSecp256k1Sign,
		u.OfEthSign7702Authorization,
		u.OfEthSignUserOperation,
		u.OfWalletSendCalls,
		u.OfAptosSignTransaction,
		u.OfSignTransaction,
		u.OfSignAndSendTransaction,
		u.OfSignMessage,
		u.OfTransfer,
		u.OfGetBalance,
		u.OfTransferTokens,
		u.OfGetStaticDepositAddress,
		u.OfGetClaimStaticDepositQuote,
		u.OfClaimStaticDeposit,
		u.OfCreateLightningInvoice,
		u.OfPayLightningInvoice,
		u.OfSignMessageWithIdentityKey,
		u.OfWithdraw,
		u.OfGetWithdrawalFeeQuote,
		u.OfTronSignTransaction,
		u.OfTronSendTransaction,
		u.OfXrplSignTransaction,
		u.OfNearSignTransaction,
		u.OfExportPrivateKey,
		u.OfExportSeedPhrase)
}
func (u *WalletRpcRequestBodyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[WalletRpcRequestBodyUnion](
		"method",
		apijson.Discriminator[EthereumSignTransactionRpcInput]("eth_signTransaction"),
		apijson.Discriminator[EthereumSendTransactionRpcInput]("eth_sendTransaction"),
		apijson.Discriminator[EthereumPersonalSignRpcInput]("personal_sign"),
		apijson.Discriminator[EthereumSignTypedDataRpcInput]("eth_signTypedData_v4"),
		apijson.Discriminator[EthereumSecp256k1SignRpcInput]("secp256k1_sign"),
		apijson.Discriminator[EthereumSign7702AuthorizationRpcInput]("eth_sign7702Authorization"),
		apijson.Discriminator[EthereumSignUserOperationRpcInput]("eth_signUserOperation"),
		apijson.Discriminator[EthereumSendCallsRpcInput]("wallet_sendCalls"),
		apijson.Discriminator[AptosSignTransactionRpcInput]("aptos_signTransaction"),
		apijson.Discriminator[SolanaSignTransactionRpcInput]("signTransaction"),
		apijson.Discriminator[SolanaSignAndSendTransactionRpcInput]("signAndSendTransaction"),
		apijson.Discriminator[SolanaSignMessageRpcInput]("signMessage"),
		apijson.Discriminator[SparkTransferRpcInput]("transfer"),
		apijson.Discriminator[SparkGetBalanceRpcInput]("getBalance"),
		apijson.Discriminator[SparkTransferTokensRpcInput]("transferTokens"),
		apijson.Discriminator[SparkGetStaticDepositAddressRpcInput]("getStaticDepositAddress"),
		apijson.Discriminator[SparkGetClaimStaticDepositQuoteRpcInput]("getClaimStaticDepositQuote"),
		apijson.Discriminator[SparkClaimStaticDepositRpcInput]("claimStaticDeposit"),
		apijson.Discriminator[SparkCreateLightningInvoiceRpcInput]("createLightningInvoice"),
		apijson.Discriminator[SparkPayLightningInvoiceRpcInput]("payLightningInvoice"),
		apijson.Discriminator[SparkSignMessageWithIdentityKeyRpcInput]("signMessageWithIdentityKey"),
		apijson.Discriminator[SparkWithdrawRpcInput]("withdraw"),
		apijson.Discriminator[SparkGetWithdrawalFeeQuoteRpcInput]("getWithdrawalFeeQuote"),
		apijson.Discriminator[TronSignTransactionRpcInput]("tron_signTransaction"),
		apijson.Discriminator[TronSendTransactionRpcInput]("tron_sendTransaction"),
		apijson.Discriminator[XrplSignTransactionRpcInput]("xrpl_signTransaction"),
		apijson.Discriminator[NearSignTransactionRpcRequestBody]("near_signTransaction"),
		apijson.Discriminator[ExportPrivateKeyRpcInput]("exportPrivateKey"),
		apijson.Discriminator[ExportSeedPhraseRpcInput]("exportSeedPhrase"),
	)
}

// WalletRpcResponseUnion contains all possible properties and values from
// [EthereumPersonalSignRpcResponse], [EthereumSignTypedDataRpcResponse],
// [EthereumSignTransactionRpcResponse], [EthereumSendTransactionRpcResponse],
// [EthereumSignUserOperationRpcResponse],
// [EthereumSign7702AuthorizationRpcResponse], [EthereumSecp256k1SignRpcResponse],
// [EthereumSendCallsRpcResponse], [AptosSignTransactionRpcResponse],
// [SolanaSignMessageRpcResponse], [SolanaSignTransactionRpcResponse],
// [SolanaSignAndSendTransactionRpcResponse], [SparkTransferRpcResponse],
// [SparkGetBalanceRpcResponse], [SparkTransferTokensRpcResponse],
// [SparkGetStaticDepositAddressRpcResponse],
// [SparkGetClaimStaticDepositQuoteRpcResponse],
// [SparkClaimStaticDepositRpcResponse], [SparkCreateLightningInvoiceRpcResponse],
// [SparkPayLightningInvoiceRpcResponse],
// [SparkSignMessageWithIdentityKeyRpcResponse], [SparkWithdrawRpcResponse],
// [SparkGetWithdrawalFeeQuoteRpcResponse], [TronSignTransactionRpcResponse],
// [TronSendTransactionRpcResponse], [XrplSignTransactionRpcResponse],
// [NearSignTransactionRpcResponse], [ExportPrivateKeyRpcResponse],
// [ExportSeedPhraseRpcResponse].
//
// Use the [WalletRpcResponseUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WalletRpcResponseUnion struct {
	// This field is a union of [EthereumPersonalSignRpcResponseData],
	// [EthereumSignTypedDataRpcResponseData],
	// [EthereumSignTransactionRpcResponseData],
	// [EthereumSendTransactionRpcResponseData],
	// [EthereumSignUserOperationRpcResponseData],
	// [EthereumSign7702AuthorizationRpcResponseData],
	// [EthereumSecp256k1SignRpcResponseData], [EthereumSendCallsRpcResponseData],
	// [AptosSignTransactionRpcResponseData], [SolanaSignMessageRpcResponseData],
	// [SolanaSignTransactionRpcResponseData],
	// [SolanaSignAndSendTransactionRpcResponseData], [SparkTransfer], [SparkBalance],
	// [SparkTransferTokensRpcResponseData],
	// [SparkGetStaticDepositAddressRpcResponseData],
	// [SparkGetClaimStaticDepositQuoteRpcResponseData],
	// [SparkClaimStaticDepositRpcResponseData], [SparkLightningReceiveRequest],
	// [SparkPayLightningInvoiceRpcResponseDataUnion],
	// [SparkSignMessageWithIdentityKeyRpcResponseData], [SparkCoopExitRequest],
	// [SparkCoopExitFeeQuote], [TronSignTransactionRpcResponseData],
	// [TronSendTransactionRpcResponseData], [XrplSignTransactionRpcResponseData],
	// [NearSignTransactionRpcResponseData], [PrivateKeyExportInputResp],
	// [SeedPhraseExportResponse]
	Data WalletRpcResponseUnionData `json:"data"`
	// Any of "personal_sign", "eth_signTypedData_v4", "eth_signTransaction",
	// "eth_sendTransaction", "eth_signUserOperation", "eth_sign7702Authorization",
	// "secp256k1_sign", "wallet_sendCalls", "aptos_signTransaction", "signMessage",
	// "signTransaction", "signAndSendTransaction", "transfer", "getBalance",
	// "transferTokens", "getStaticDepositAddress", "getClaimStaticDepositQuote",
	// "claimStaticDeposit", "createLightningInvoice", "payLightningInvoice",
	// "signMessageWithIdentityKey", "withdraw", "getWithdrawalFeeQuote",
	// "tron_signTransaction", "tron_sendTransaction", "xrpl_signTransaction",
	// "near_signTransaction", "exportPrivateKey", "exportSeedPhrase".
	Method string `json:"method"`
	JSON   struct {
		Data   respjson.Field
		Method respjson.Field
		raw    string
	} `json:"-"`
}

// anyWalletRpcResponse is implemented by each variant of [WalletRpcResponseUnion]
// to add type safety for the return type of [WalletRpcResponseUnion.AsAny]
type anyWalletRpcResponse interface {
	implWalletRpcResponseUnion()
}

func (EthereumPersonalSignRpcResponse) implWalletRpcResponseUnion()            {}
func (EthereumSignTypedDataRpcResponse) implWalletRpcResponseUnion()           {}
func (EthereumSignTransactionRpcResponse) implWalletRpcResponseUnion()         {}
func (EthereumSendTransactionRpcResponse) implWalletRpcResponseUnion()         {}
func (EthereumSignUserOperationRpcResponse) implWalletRpcResponseUnion()       {}
func (EthereumSign7702AuthorizationRpcResponse) implWalletRpcResponseUnion()   {}
func (EthereumSecp256k1SignRpcResponse) implWalletRpcResponseUnion()           {}
func (EthereumSendCallsRpcResponse) implWalletRpcResponseUnion()               {}
func (AptosSignTransactionRpcResponse) implWalletRpcResponseUnion()            {}
func (SolanaSignMessageRpcResponse) implWalletRpcResponseUnion()               {}
func (SolanaSignTransactionRpcResponse) implWalletRpcResponseUnion()           {}
func (SolanaSignAndSendTransactionRpcResponse) implWalletRpcResponseUnion()    {}
func (SparkTransferRpcResponse) implWalletRpcResponseUnion()                   {}
func (SparkGetBalanceRpcResponse) implWalletRpcResponseUnion()                 {}
func (SparkTransferTokensRpcResponse) implWalletRpcResponseUnion()             {}
func (SparkGetStaticDepositAddressRpcResponse) implWalletRpcResponseUnion()    {}
func (SparkGetClaimStaticDepositQuoteRpcResponse) implWalletRpcResponseUnion() {}
func (SparkClaimStaticDepositRpcResponse) implWalletRpcResponseUnion()         {}
func (SparkCreateLightningInvoiceRpcResponse) implWalletRpcResponseUnion()     {}
func (SparkPayLightningInvoiceRpcResponse) implWalletRpcResponseUnion()        {}
func (SparkSignMessageWithIdentityKeyRpcResponse) implWalletRpcResponseUnion() {}
func (SparkWithdrawRpcResponse) implWalletRpcResponseUnion()                   {}
func (SparkGetWithdrawalFeeQuoteRpcResponse) implWalletRpcResponseUnion()      {}
func (TronSignTransactionRpcResponse) implWalletRpcResponseUnion()             {}
func (TronSendTransactionRpcResponse) implWalletRpcResponseUnion()             {}
func (XrplSignTransactionRpcResponse) implWalletRpcResponseUnion()             {}
func (NearSignTransactionRpcResponse) implWalletRpcResponseUnion()             {}
func (ExportPrivateKeyRpcResponse) implWalletRpcResponseUnion()                {}
func (ExportSeedPhraseRpcResponse) implWalletRpcResponseUnion()                {}

// Use the following switch statement to find the correct variant
//
//	switch variant := WalletRpcResponseUnion.AsAny().(type) {
//	case privyclient.EthereumPersonalSignRpcResponse:
//	case privyclient.EthereumSignTypedDataRpcResponse:
//	case privyclient.EthereumSignTransactionRpcResponse:
//	case privyclient.EthereumSendTransactionRpcResponse:
//	case privyclient.EthereumSignUserOperationRpcResponse:
//	case privyclient.EthereumSign7702AuthorizationRpcResponse:
//	case privyclient.EthereumSecp256k1SignRpcResponse:
//	case privyclient.EthereumSendCallsRpcResponse:
//	case privyclient.AptosSignTransactionRpcResponse:
//	case privyclient.SolanaSignMessageRpcResponse:
//	case privyclient.SolanaSignTransactionRpcResponse:
//	case privyclient.SolanaSignAndSendTransactionRpcResponse:
//	case privyclient.SparkTransferRpcResponse:
//	case privyclient.SparkGetBalanceRpcResponse:
//	case privyclient.SparkTransferTokensRpcResponse:
//	case privyclient.SparkGetStaticDepositAddressRpcResponse:
//	case privyclient.SparkGetClaimStaticDepositQuoteRpcResponse:
//	case privyclient.SparkClaimStaticDepositRpcResponse:
//	case privyclient.SparkCreateLightningInvoiceRpcResponse:
//	case privyclient.SparkPayLightningInvoiceRpcResponse:
//	case privyclient.SparkSignMessageWithIdentityKeyRpcResponse:
//	case privyclient.SparkWithdrawRpcResponse:
//	case privyclient.SparkGetWithdrawalFeeQuoteRpcResponse:
//	case privyclient.TronSignTransactionRpcResponse:
//	case privyclient.TronSendTransactionRpcResponse:
//	case privyclient.XrplSignTransactionRpcResponse:
//	case privyclient.NearSignTransactionRpcResponse:
//	case privyclient.ExportPrivateKeyRpcResponse:
//	case privyclient.ExportSeedPhraseRpcResponse:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u WalletRpcResponseUnion) AsAny() anyWalletRpcResponse {
	switch u.Method {
	case "personal_sign":
		return u.AsPersonalSign()
	case "eth_signTypedData_v4":
		return u.AsEthSignTypedDataV4()
	case "eth_signTransaction":
		return u.AsEthSignTransaction()
	case "eth_sendTransaction":
		return u.AsEthSendTransaction()
	case "eth_signUserOperation":
		return u.AsEthSignUserOperation()
	case "eth_sign7702Authorization":
		return u.AsEthSign7702Authorization()
	case "secp256k1_sign":
		return u.AsSecp256k1Sign()
	case "wallet_sendCalls":
		return u.AsWalletSendCalls()
	case "aptos_signTransaction":
		return u.AsAptosSignTransaction()
	case "signMessage":
		return u.AsSignMessage()
	case "signTransaction":
		return u.AsSignTransaction()
	case "signAndSendTransaction":
		return u.AsSignAndSendTransaction()
	case "transfer":
		return u.AsTransfer()
	case "getBalance":
		return u.AsGetBalance()
	case "transferTokens":
		return u.AsTransferTokens()
	case "getStaticDepositAddress":
		return u.AsGetStaticDepositAddress()
	case "getClaimStaticDepositQuote":
		return u.AsGetClaimStaticDepositQuote()
	case "claimStaticDeposit":
		return u.AsClaimStaticDeposit()
	case "createLightningInvoice":
		return u.AsCreateLightningInvoice()
	case "payLightningInvoice":
		return u.AsPayLightningInvoice()
	case "signMessageWithIdentityKey":
		return u.AsSignMessageWithIdentityKey()
	case "withdraw":
		return u.AsWithdraw()
	case "getWithdrawalFeeQuote":
		return u.AsGetWithdrawalFeeQuote()
	case "tron_signTransaction":
		return u.AsTronSignTransaction()
	case "tron_sendTransaction":
		return u.AsTronSendTransaction()
	case "xrpl_signTransaction":
		return u.AsXrplSignTransaction()
	case "near_signTransaction":
		return u.AsNearSignTransaction()
	case "exportPrivateKey":
		return u.AsExportPrivateKey()
	case "exportSeedPhrase":
		return u.AsExportSeedPhrase()
	}
	return nil
}

func (u WalletRpcResponseUnion) AsPersonalSign() (v EthereumPersonalSignRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsEthSignTypedDataV4() (v EthereumSignTypedDataRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsEthSignTransaction() (v EthereumSignTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsEthSendTransaction() (v EthereumSendTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsEthSignUserOperation() (v EthereumSignUserOperationRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsEthSign7702Authorization() (v EthereumSign7702AuthorizationRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsSecp256k1Sign() (v EthereumSecp256k1SignRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsWalletSendCalls() (v EthereumSendCallsRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsAptosSignTransaction() (v AptosSignTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsSignMessage() (v SolanaSignMessageRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsSignTransaction() (v SolanaSignTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsSignAndSendTransaction() (v SolanaSignAndSendTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsTransfer() (v SparkTransferRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsGetBalance() (v SparkGetBalanceRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsTransferTokens() (v SparkTransferTokensRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsGetStaticDepositAddress() (v SparkGetStaticDepositAddressRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsGetClaimStaticDepositQuote() (v SparkGetClaimStaticDepositQuoteRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsClaimStaticDeposit() (v SparkClaimStaticDepositRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsCreateLightningInvoice() (v SparkCreateLightningInvoiceRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsPayLightningInvoice() (v SparkPayLightningInvoiceRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsSignMessageWithIdentityKey() (v SparkSignMessageWithIdentityKeyRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsWithdraw() (v SparkWithdrawRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsGetWithdrawalFeeQuote() (v SparkGetWithdrawalFeeQuoteRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsTronSignTransaction() (v TronSignTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsTronSendTransaction() (v TronSendTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsXrplSignTransaction() (v XrplSignTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsNearSignTransaction() (v NearSignTransactionRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsExportPrivateKey() (v ExportPrivateKeyRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WalletRpcResponseUnion) AsExportSeedPhrase() (v ExportSeedPhraseRpcResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WalletRpcResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *WalletRpcResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletRpcResponseUnionData is an implicit subunion of [WalletRpcResponseUnion].
// WalletRpcResponseUnionData provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletRpcResponseUnion].
type WalletRpcResponseUnionData struct {
	Encoding          string `json:"encoding"`
	Signature         string `json:"signature"`
	SignedTransaction string `json:"signed_transaction"`
	// This field is from variant [EthereumSendTransactionRpcResponseData].
	Caip2         Caip2  `json:"caip2"`
	Hash          string `json:"hash"`
	ReferenceID   string `json:"reference_id"`
	TransactionID string `json:"transaction_id"`
	// This field is from variant [EthereumSendTransactionRpcResponseData].
	TransactionRequest UnsignedEthereumTransactionUnionResp `json:"transaction_request"`
	// This field is from variant [EthereumSendTransactionRpcResponseData].
	UserOperationHash string `json:"user_operation_hash"`
	// This field is from variant [EthereumSign7702AuthorizationRpcResponseData].
	Authorization EthereumSign7702AuthorizationResp `json:"authorization"`
	ID            string                            `json:"id"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	Leaves                    []SparkTransferLeaf `json:"leaves"`
	ReceiverIdentityPublicKey string              `json:"receiver_identity_public_key"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	SenderIdentityPublicKey string `json:"sender_identity_public_key"`
	Status                  string `json:"status"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	TotalValue float64 `json:"total_value"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	TransferDirection string `json:"transfer_direction"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	Type string `json:"type"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	CreatedTime string `json:"created_time"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	ExpiryTime string `json:"expiry_time"`
	// This field is from variant [SparkTransfer],
	// [SparkPayLightningInvoiceRpcResponseDataUnion].
	UpdatedTime string `json:"updated_time"`
	// This field is from variant [SparkBalance].
	Balance string `json:"balance"`
	// This field is from variant [SparkBalance].
	TokenBalances map[string]SparkTokenBalance `json:"token_balances"`
	// This field is from variant [SparkGetStaticDepositAddressRpcResponseData].
	Address string `json:"address"`
	// This field is from variant [SparkGetClaimStaticDepositQuoteRpcResponseData].
	CreditAmountSats float64 `json:"credit_amount_sats"`
	Network          string  `json:"network"`
	// This field is from variant [SparkGetClaimStaticDepositQuoteRpcResponseData].
	OutputIndex float64 `json:"output_index"`
	// This field is from variant [SparkClaimStaticDepositRpcResponseData].
	TransferID string `json:"transfer_id"`
	CreatedAt  string `json:"created_at"`
	Typename   string `json:"typename"`
	UpdatedAt  string `json:"updated_at"`
	// This field is from variant [SparkLightningReceiveRequest].
	Invoice         any    `json:"invoice"`
	PaymentPreimage string `json:"payment_preimage"`
	Transfer        any    `json:"transfer"`
	// This field is from variant [SparkPayLightningInvoiceRpcResponseDataUnion].
	EncodedInvoice string `json:"encoded_invoice"`
	// This field is a union of [SparkLightningFee], [SparkCurrencyAmount]
	Fee WalletRpcResponseUnionDataFee `json:"fee"`
	// This field is from variant [SparkPayLightningInvoiceRpcResponseDataUnion].
	IdempotencyKey string `json:"idempotency_key"`
	// This field is from variant [SparkCoopExitRequest].
	CoopExitTxid string `json:"coop_exit_txid"`
	ExpiresAt    string `json:"expires_at"`
	// This field is from variant [SparkCoopExitRequest].
	L1BroadcastFee SparkCurrencyAmount `json:"l1_broadcast_fee"`
	// This field is from variant [SparkCoopExitRequest].
	ExitSpeed SparkExitSpeed `json:"exit_speed"`
	// This field is from variant [SparkCoopExitRequest].
	FeeQuoteID string `json:"fee_quote_id"`
	// This field is from variant [SparkCoopExitFeeQuote].
	L1BroadcastFeeFast SparkCurrencyAmount `json:"l1_broadcast_fee_fast"`
	// This field is from variant [SparkCoopExitFeeQuote].
	L1BroadcastFeeMedium SparkCurrencyAmount `json:"l1_broadcast_fee_medium"`
	// This field is from variant [SparkCoopExitFeeQuote].
	L1BroadcastFeeSlow SparkCurrencyAmount `json:"l1_broadcast_fee_slow"`
	// This field is from variant [SparkCoopExitFeeQuote].
	TotalAmount SparkCurrencyAmount `json:"total_amount"`
	// This field is from variant [SparkCoopExitFeeQuote].
	UserFeeFast SparkCurrencyAmount `json:"user_fee_fast"`
	// This field is from variant [SparkCoopExitFeeQuote].
	UserFeeMedium SparkCurrencyAmount `json:"user_fee_medium"`
	// This field is from variant [SparkCoopExitFeeQuote].
	UserFeeSlow SparkCurrencyAmount `json:"user_fee_slow"`
	// This field is from variant [XrplSignTransactionRpcResponseData].
	TxnSignature string `json:"txn_signature"`
	// This field is from variant [PrivateKeyExportInputResp].
	EncryptionType HpkeEncryption `json:"encryption_type"`
	// This field is from variant [PrivateKeyExportInputResp].
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key"`
	// This field is from variant [PrivateKeyExportInputResp].
	ExportSeedPhrase bool `json:"export_seed_phrase"`
	// This field is from variant [PrivateKeyExportInputResp].
	ExportType ExportType `json:"export_type"`
	// This field is from variant [SeedPhraseExportResponse].
	Ciphertext string `json:"ciphertext"`
	// This field is from variant [SeedPhraseExportResponse].
	EncapsulatedKey string `json:"encapsulated_key"`
	JSON            struct {
		Encoding                  respjson.Field
		Signature                 respjson.Field
		SignedTransaction         respjson.Field
		Caip2                     respjson.Field
		Hash                      respjson.Field
		ReferenceID               respjson.Field
		TransactionID             respjson.Field
		TransactionRequest        respjson.Field
		UserOperationHash         respjson.Field
		Authorization             respjson.Field
		ID                        respjson.Field
		Leaves                    respjson.Field
		ReceiverIdentityPublicKey respjson.Field
		SenderIdentityPublicKey   respjson.Field
		Status                    respjson.Field
		TotalValue                respjson.Field
		TransferDirection         respjson.Field
		Type                      respjson.Field
		CreatedTime               respjson.Field
		ExpiryTime                respjson.Field
		UpdatedTime               respjson.Field
		Balance                   respjson.Field
		TokenBalances             respjson.Field
		Address                   respjson.Field
		CreditAmountSats          respjson.Field
		Network                   respjson.Field
		OutputIndex               respjson.Field
		TransferID                respjson.Field
		CreatedAt                 respjson.Field
		Typename                  respjson.Field
		UpdatedAt                 respjson.Field
		Invoice                   respjson.Field
		PaymentPreimage           respjson.Field
		Transfer                  respjson.Field
		EncodedInvoice            respjson.Field
		Fee                       respjson.Field
		IdempotencyKey            respjson.Field
		CoopExitTxid              respjson.Field
		ExpiresAt                 respjson.Field
		L1BroadcastFee            respjson.Field
		ExitSpeed                 respjson.Field
		FeeQuoteID                respjson.Field
		L1BroadcastFeeFast        respjson.Field
		L1BroadcastFeeMedium      respjson.Field
		L1BroadcastFeeSlow        respjson.Field
		TotalAmount               respjson.Field
		UserFeeFast               respjson.Field
		UserFeeMedium             respjson.Field
		UserFeeSlow               respjson.Field
		TxnSignature              respjson.Field
		EncryptionType            respjson.Field
		RecipientPublicKey        respjson.Field
		ExportSeedPhrase          respjson.Field
		ExportType                respjson.Field
		Ciphertext                respjson.Field
		EncapsulatedKey           respjson.Field
		raw                       string
	} `json:"-"`
}

func (r *WalletRpcResponseUnionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WalletRpcResponseUnionDataFee is an implicit subunion of
// [WalletRpcResponseUnion]. WalletRpcResponseUnionDataFee provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WalletRpcResponseUnion].
type WalletRpcResponseUnionDataFee struct {
	OriginalUnit  string  `json:"original_unit"`
	OriginalValue float64 `json:"original_value"`
	JSON          struct {
		OriginalUnit  respjson.Field
		OriginalValue respjson.Field
		raw           string
	} `json:"-"`
}

func (r *WalletRpcResponseUnionDataFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for updating a wallet. `owner` and `owner_id` are mutually
// exclusive.
type WalletUpdateRequestBodyResp struct {
	// Additional signers for the wallet.
	AdditionalSigners AdditionalSignerInputResp `json:"additional_signers"`
	// A human-readable label for the wallet. Set to null to clear.
	DisplayName string `json:"display_name" api:"nullable"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// once set.
	ExternalID string `json:"external_id"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnionResp `json:"owner" api:"nullable"`
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID OwnerIDInput `json:"owner_id" api:"nullable" format:"cuid2"`
	// An optional list of up to one policy ID to enforce on the wallet.
	PolicyIDs PolicyInput `json:"policy_ids" format:"cuid2"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AdditionalSigners respjson.Field
		DisplayName       respjson.Field
		ExternalID        respjson.Field
		Owner             respjson.Field
		OwnerID           respjson.Field
		PolicyIDs         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletUpdateRequestBodyResp) RawJSON() string { return r.JSON.raw }
func (r *WalletUpdateRequestBodyResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WalletUpdateRequestBodyResp to a WalletUpdateRequestBody.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WalletUpdateRequestBody.Overrides()
func (r WalletUpdateRequestBodyResp) ToParam() WalletUpdateRequestBody {
	return param.Override[WalletUpdateRequestBody](json.RawMessage(r.RawJSON()))
}

// Request body for updating a wallet. `owner` and `owner_id` are mutually
// exclusive.
type WalletUpdateRequestBody struct {
	// A human-readable label for the wallet. Set to null to clear.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID param.Opt[OwnerIDInput] `json:"owner_id,omitzero" format:"cuid2"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// once set.
	ExternalID param.Opt[string] `json:"external_id,omitzero"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnion `json:"owner,omitzero"`
	// Additional signers for the wallet.
	AdditionalSigners AdditionalSignerInput `json:"additional_signers,omitzero"`
	// An optional list of up to one policy ID to enforce on the wallet.
	PolicyIDs PolicyInput `json:"policy_ids,omitzero" format:"cuid2"`
	paramObj
}

func (r WalletUpdateRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow WalletUpdateRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletUpdateRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Executes the XRPL `xrpl_signTransaction` RPC to sign a transaction. The caller
// is responsible for broadcasting.
type XrplSignTransactionRpcInputResp struct {
	// Any of "xrpl_signTransaction".
	Method XrplSignTransactionRpcInputMethod `json:"method" api:"required"`
	// Parameters for the XRPL `xrpl_signTransaction` RPC.
	Params XrplSignTransactionRpcInputParamsResp `json:"params" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Params      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XrplSignTransactionRpcInputResp) RawJSON() string { return r.JSON.raw }
func (r *XrplSignTransactionRpcInputResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this XrplSignTransactionRpcInputResp to a
// XrplSignTransactionRpcInput.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// XrplSignTransactionRpcInput.Overrides()
func (r XrplSignTransactionRpcInputResp) ToParam() XrplSignTransactionRpcInput {
	return param.Override[XrplSignTransactionRpcInput](json.RawMessage(r.RawJSON()))
}

type XrplSignTransactionRpcInputMethod string

const (
	XrplSignTransactionRpcInputMethodXrplSignTransaction XrplSignTransactionRpcInputMethod = "xrpl_signTransaction"
)

// Executes the XRPL `xrpl_signTransaction` RPC to sign a transaction. The caller
// is responsible for broadcasting.
//
// The properties Method, Params are required.
type XrplSignTransactionRpcInput struct {
	// Any of "xrpl_signTransaction".
	Method XrplSignTransactionRpcInputMethod `json:"method,omitzero" api:"required"`
	// Parameters for the XRPL `xrpl_signTransaction` RPC.
	Params XrplSignTransactionRpcInputParams `json:"params,omitzero" api:"required"`
	paramObj
}

func (r XrplSignTransactionRpcInput) MarshalJSON() (data []byte, err error) {
	type shadow XrplSignTransactionRpcInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *XrplSignTransactionRpcInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for the XRPL `xrpl_signTransaction` RPC.
type XrplSignTransactionRpcInputParamsResp struct {
	// Any of "hex".
	Encoding    XrplSignTransactionRpcInputParamsEncoding `json:"encoding" api:"required"`
	Transaction string                                    `json:"transaction" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding    respjson.Field
		Transaction respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XrplSignTransactionRpcInputParamsResp) RawJSON() string { return r.JSON.raw }
func (r *XrplSignTransactionRpcInputParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this XrplSignTransactionRpcInputParamsResp to a
// XrplSignTransactionRpcInputParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// XrplSignTransactionRpcInputParams.Overrides()
func (r XrplSignTransactionRpcInputParamsResp) ToParam() XrplSignTransactionRpcInputParams {
	return param.Override[XrplSignTransactionRpcInputParams](json.RawMessage(r.RawJSON()))
}

type XrplSignTransactionRpcInputParamsEncoding string

const (
	XrplSignTransactionRpcInputParamsEncodingHex XrplSignTransactionRpcInputParamsEncoding = "hex"
)

// Parameters for the XRPL `xrpl_signTransaction` RPC.
//
// The properties Encoding, Transaction are required.
type XrplSignTransactionRpcInputParams struct {
	// Any of "hex".
	Encoding    XrplSignTransactionRpcInputParamsEncoding `json:"encoding,omitzero" api:"required"`
	Transaction string                                    `json:"transaction" api:"required"`
	paramObj
}

func (r XrplSignTransactionRpcInputParams) MarshalJSON() (data []byte, err error) {
	type shadow XrplSignTransactionRpcInputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *XrplSignTransactionRpcInputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response to the XRPL `xrpl_signTransaction` RPC.
type XrplSignTransactionRpcResponse struct {
	// Data returned by the XRPL `xrpl_signTransaction` RPC.
	Data XrplSignTransactionRpcResponseData `json:"data" api:"required"`
	// Any of "xrpl_signTransaction".
	Method XrplSignTransactionRpcResponseMethod `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XrplSignTransactionRpcResponse) RawJSON() string { return r.JSON.raw }
func (r *XrplSignTransactionRpcResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XrplSignTransactionRpcResponseMethod string

const (
	XrplSignTransactionRpcResponseMethodXrplSignTransaction XrplSignTransactionRpcResponseMethod = "xrpl_signTransaction"
)

// Data returned by the XRPL `xrpl_signTransaction` RPC.
type XrplSignTransactionRpcResponseData struct {
	// Any of "hex".
	Encoding          XrplSignTransactionRpcResponseDataEncoding `json:"encoding" api:"required"`
	SignedTransaction string                                     `json:"signed_transaction" api:"required"`
	TxnSignature      string                                     `json:"txn_signature" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Encoding          respjson.Field
		SignedTransaction respjson.Field
		TxnSignature      respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r XrplSignTransactionRpcResponseData) RawJSON() string { return r.JSON.raw }
func (r *XrplSignTransactionRpcResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type XrplSignTransactionRpcResponseDataEncoding string

const (
	XrplSignTransactionRpcResponseDataEncodingHex XrplSignTransactionRpcResponseDataEncoding = "hex"
)

type WalletInitImportResponse struct {
	// The base64-encoded encryption public key to encrypt the wallet entropy with.
	EncryptionPublicKey string `json:"encryption_public_key" api:"required"`
	// The encryption type of the wallet to import. Currently only supports `HPKE`.
	//
	// Any of "HPKE".
	EncryptionType HpkeEncryption `json:"encryption_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EncryptionPublicKey respjson.Field
		EncryptionType      respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletInitImportResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletInitImportResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletNewParams struct {
	// The wallet chain types.
	//
	// Any of "ethereum", "solana", "cosmos", "stellar", "sui", "aptos", "movement",
	// "tron", "bitcoin-segwit", "bitcoin-taproot", "pearl", "near", "ton", "starknet",
	// "xrpl", "canton", "spark".
	ChainType WalletChainType `json:"chain_type,omitzero" api:"required"`
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID param.Opt[OwnerIDInput] `json:"owner_id,omitzero" format:"cuid2"`
	// A human-readable label for the wallet.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// after creation.
	ExternalID param.Opt[string] `json:"external_id,omitzero"`
	// Idempotency keys ensure API requests are executed only once within a 24-hour
	// window.
	PrivyIdempotencyKey param.Opt[string] `header:"privy-idempotency-key,omitzero" json:"-"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnion `json:"owner,omitzero"`
	// Additional signers for the wallet.
	AdditionalSigners AdditionalSignerInput `json:"additional_signers,omitzero"`
	// Derives the new wallet from an existing HD root wallet so both share one seed
	// phrase.
	Derivation DerivationInput `json:"derivation,omitzero"`
	// Request body for assigning an entity to a wallet.
	Entity WalletEntityAssignmentRequestBody `json:"entity,omitzero"`
	// An optional list of up to one policy ID to enforce on the wallet.
	PolicyIDs PolicyInput `json:"policy_ids,omitzero" format:"cuid2"`
	paramObj
}

func (r WalletNewParams) MarshalJSON() (data []byte, err error) {
	type shadow WalletNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletUpdateParams struct {
	// Request body for updating a wallet. `owner` and `owner_id` are mutually
	// exclusive.
	WalletUpdateRequestBody WalletUpdateRequestBody
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletUpdateRequestBody)
}
func (r *WalletUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletListParams struct {
	// A blockchain wallet address. Ethereum addresses are normalized to EIP-55
	// checksum format. Solana addresses are validated as base58. All other chain
	// addresses (Stellar, Tron, Sui, Aptos, etc.) are accepted as-is.
	Address param.Opt[Address] `query:"address,omitzero" json:"-"`
	// Filter wallets by authorization public key. Returns wallets owned by key quorums
	// that include the specified P-256 public key (base64-encoded DER format). Cannot
	// be used together with user_id.
	AuthorizationKey param.Opt[string] `query:"authorization_key,omitzero" json:"-"`
	// Cursor returned by the previous page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Filter wallets by the entity ID the wallet is attributed to.
	EntityID param.Opt[string] `query:"entity_id,omitzero" json:"-"`
	// Filter wallets by external ID.
	ExternalID param.Opt[string] `query:"external_id,omitzero" json:"-"`
	// Include archived wallets in lookup. Defaults to false.
	IncludeArchived param.Opt[bool]  `query:"include_archived,omitzero" json:"-"`
	Limit           param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter wallets by user ID. Cannot be used together with authorization_key.
	UserID param.Opt[string] `query:"user_id,omitzero" json:"-"`
	// The wallet chain types.
	//
	// Any of "ethereum", "solana", "cosmos", "stellar", "sui", "aptos", "movement",
	// "tron", "bitcoin-segwit", "bitcoin-taproot", "pearl", "near", "ton", "starknet",
	// "xrpl", "canton", "spark".
	ChainType WalletChainType `query:"chain_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WalletListParams]'s query parameters as `url.Values`.
func (r WalletListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WalletInitImportParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set. The
	// input for HD wallets.
	OfHD *HDInitInput `json:",inline"`
	// This field is a request body variant, only one variant field can be set. The
	// input for private key wallets.
	OfPrivateKey *PrivateKeyInitInput `json:",inline"`

	paramObj
}

func (u WalletInitImportParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfHD, u.OfPrivateKey)
}
func (r *WalletInitImportParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletSubmitImportParams struct {
	// The submission input for importing an HD wallet.
	Wallet WalletSubmitImportParamsWalletUnion `json:"wallet,omitzero" api:"required"`
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID param.Opt[OwnerIDInput] `json:"owner_id,omitzero" format:"cuid2"`
	// A human-readable label for the wallet.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// after creation.
	ExternalID param.Opt[string] `json:"external_id,omitzero"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnion `json:"owner,omitzero"`
	// Additional signers for the wallet.
	AdditionalSigners AdditionalSignerInput `json:"additional_signers,omitzero"`
	// Request body for assigning an entity to a wallet.
	Entity WalletEntityAssignmentRequestBody `json:"entity,omitzero"`
	// An optional list of up to one policy ID to enforce on the wallet.
	PolicyIDs PolicyInput `json:"policy_ids,omitzero" format:"cuid2"`
	paramObj
}

func (r WalletSubmitImportParams) MarshalJSON() (data []byte, err error) {
	type shadow WalletSubmitImportParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletSubmitImportParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type WalletSubmitImportParamsWalletUnion struct {
	OfHD         *HDSubmitInput         `json:",omitzero,inline"`
	OfPrivateKey *PrivateKeySubmitInput `json:",omitzero,inline"`
	paramUnion
}

func (u WalletSubmitImportParamsWalletUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfHD, u.OfPrivateKey)
}
func (u *WalletSubmitImportParamsWalletUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[WalletSubmitImportParamsWalletUnion](
		"entropy_type",
		apijson.Discriminator[HDSubmitInput]("hd"),
		apijson.Discriminator[PrivateKeySubmitInput]("private-key"),
	)
}

type WalletAssignEntityParams struct {
	// Request body for assigning an entity to a wallet.
	WalletEntityAssignmentRequestBody WalletEntityAssignmentRequestBody
	paramObj
}

func (r WalletAssignEntityParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletEntityAssignmentRequestBody)
}
func (r *WalletAssignEntityParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletAttachAutomationsParams struct {
	// Request body for attaching automations to a wallet (wallet ID comes from the
	// URL).
	AttachWalletAutomationRequestBody AttachWalletAutomationRequestBody
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletAttachAutomationsParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.AttachWalletAutomationRequestBody)
}
func (r *WalletAttachAutomationsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletAuthenticateWithJwtParams struct {
	// Request body for wallet authentication with HPKE-encrypted response.
	WalletAuthenticateRequestBody WalletAuthenticateRequestBody
	// MFA token from a completed MFA verification, required on MFA-protected requests
	// for users with MFA enrolled.
	MfaToken param.Opt[string] `header:"privy-mfa-token,omitzero" json:"-"`
	paramObj
}

func (r WalletAuthenticateWithJwtParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletAuthenticateRequestBody)
}
func (r *WalletAuthenticateWithJwtParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletNewBatchParams struct {
	// Request body for batch wallet creation.
	WalletBatchCreateInput WalletBatchCreateInput
	paramObj
}

func (r WalletNewBatchParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletBatchCreateInput)
}
func (r *WalletNewBatchParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletNewWalletsWithRecoveryParams struct {
	PrimarySigner WalletNewWalletsWithRecoveryParamsPrimarySigner `json:"primary_signer,omitzero" api:"required"`
	RecoveryUser  WalletNewWalletsWithRecoveryParamsRecoveryUser  `json:"recovery_user,omitzero" api:"required"`
	Wallets       []WalletNewWalletsWithRecoveryParamsWallet      `json:"wallets,omitzero" api:"required"`
	paramObj
}

func (r WalletNewWalletsWithRecoveryParams) MarshalJSON() (data []byte, err error) {
	type shadow WalletNewWalletsWithRecoveryParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletNewWalletsWithRecoveryParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property SubjectID is required.
type WalletNewWalletsWithRecoveryParamsPrimarySigner struct {
	// The JWT subject ID of the user.
	SubjectID string `json:"subject_id" api:"required"`
	paramObj
}

func (r WalletNewWalletsWithRecoveryParamsPrimarySigner) MarshalJSON() (data []byte, err error) {
	type shadow WalletNewWalletsWithRecoveryParamsPrimarySigner
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletNewWalletsWithRecoveryParamsPrimarySigner) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property LinkedAccounts is required.
type WalletNewWalletsWithRecoveryParamsRecoveryUser struct {
	LinkedAccounts []WalletNewWalletsWithRecoveryParamsRecoveryUserLinkedAccountUnion `json:"linked_accounts,omitzero" api:"required"`
	paramObj
}

func (r WalletNewWalletsWithRecoveryParamsRecoveryUser) MarshalJSON() (data []byte, err error) {
	type shadow WalletNewWalletsWithRecoveryParamsRecoveryUser
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletNewWalletsWithRecoveryParamsRecoveryUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type WalletNewWalletsWithRecoveryParamsRecoveryUserLinkedAccountUnion struct {
	OfEmail      *LinkedAccountEmailInput     `json:",omitzero,inline"`
	OfCustomAuth *LinkedAccountCustomJwtInput `json:",omitzero,inline"`
	paramUnion
}

func (u WalletNewWalletsWithRecoveryParamsRecoveryUserLinkedAccountUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfEmail, u.OfCustomAuth)
}
func (u *WalletNewWalletsWithRecoveryParamsRecoveryUserLinkedAccountUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[WalletNewWalletsWithRecoveryParamsRecoveryUserLinkedAccountUnion](
		"type",
		apijson.Discriminator[LinkedAccountEmailInput]("email"),
		apijson.Discriminator[LinkedAccountCustomJwtInput]("custom_auth"),
	)
}

// The property ChainType is required.
type WalletNewWalletsWithRecoveryParamsWallet struct {
	// The wallet chain types.
	//
	// Any of "ethereum", "solana", "cosmos", "stellar", "sui", "aptos", "movement",
	// "tron", "bitcoin-segwit", "bitcoin-taproot", "pearl", "near", "ton", "starknet",
	// "xrpl", "canton", "spark".
	ChainType WalletChainType `json:"chain_type,omitzero" api:"required"`
	// A human-readable label for the wallet.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// A customer-provided identifier for mapping to external systems. URL-safe
	// characters only ([a-zA-Z0-9_-]), max 64 chars. Write-once: cannot be changed
	// after creation.
	ExternalID param.Opt[string] `json:"external_id,omitzero"`
	// Derives the new wallet from an existing HD root wallet so both share one seed
	// phrase.
	Derivation DerivationInput `json:"derivation,omitzero"`
	// An optional list of up to one policy ID to enforce on the wallet.
	PolicyIDs PolicyInput `json:"policy_ids,omitzero" format:"cuid2"`
	paramObj
}

func (r WalletNewWalletsWithRecoveryParamsWallet) MarshalJSON() (data []byte, err error) {
	type shadow WalletNewWalletsWithRecoveryParamsWallet
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletNewWalletsWithRecoveryParamsWallet) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletDetachAutomationsParams struct {
	// Request body for detaching automations from a wallet (wallet ID comes from the
	// URL).
	DetachWalletAutomationRequestBody DetachWalletAutomationRequestBody
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletDetachAutomationsParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.DetachWalletAutomationRequestBody)
}
func (r *WalletDetachAutomationsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletExportParams struct {
	// Request body for exporting a wallet private key.
	WalletExportRequestBody WalletExportRequestBody
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletExportParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletExportRequestBody)
}
func (r *WalletExportParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletGetParams struct {
	// Include archived wallets in lookup. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"include_archived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WalletGetParams]'s query parameters as `url.Values`.
func (r WalletGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WalletGetWalletByAddressParams struct {
	// Request body for looking up a wallet by its blockchain address.
	GetByWalletAddressRequestBody GetByWalletAddressRequestBody
	paramObj
}

func (r WalletGetWalletByAddressParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.GetByWalletAddressRequestBody)
}
func (r *WalletGetWalletByAddressParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletRawSignParams struct {
	// Provide either `hash` (to sign a pre-computed hash) OR `bytes`, `encoding`, and
	// `hash_function` (to hash and then sign). These options are mutually exclusive.
	RawSignInput RawSignInput
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Idempotency keys ensure API requests are executed only once within a 24-hour
	// window.
	PrivyIdempotencyKey param.Opt[string] `header:"privy-idempotency-key,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletRawSignParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.RawSignInput)
}
func (r *WalletRawSignParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletRpcParams struct {
	// Request body for wallet RPC operations, discriminated by method.
	WalletRpcRequestBody WalletRpcRequestBodyUnion
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Idempotency keys ensure API requests are executed only once within a 24-hour
	// window.
	PrivyIdempotencyKey param.Opt[string] `header:"privy-idempotency-key,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletRpcParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletRpcRequestBody)
}
func (r *WalletRpcParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletTransferParams struct {
	// Request body for initiating a sponsored token transfer from an embedded wallet.
	TransferRequestBody TransferRequestBody
	// Request authorization signature. If multiple signatures are required, they
	// should be comma separated.
	PrivyAuthorizationSignature param.Opt[string] `header:"privy-authorization-signature,omitzero" json:"-"`
	// Idempotency keys ensure API requests are executed only once within a 24-hour
	// window.
	PrivyIdempotencyKey param.Opt[string] `header:"privy-idempotency-key,omitzero" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r WalletTransferParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.TransferRequestBody)
}
func (r *WalletTransferParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
