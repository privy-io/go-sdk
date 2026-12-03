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

	"github.com/privy-io/go-sdk/internal/apijson"
	"github.com/privy-io/go-sdk/internal/apiquery"
	shimjson "github.com/privy-io/go-sdk/internal/encoding/json"
	"github.com/privy-io/go-sdk/internal/requestconfig"
	"github.com/privy-io/go-sdk/option"
	"github.com/privy-io/go-sdk/packages/pagination"
	"github.com/privy-io/go-sdk/packages/param"
	"github.com/privy-io/go-sdk/packages/respjson"
)

// Operations related to authorization intents for wallet actions
//
// IntentService contains methods and other services that help with interacting
// with the Privy API API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIntentService] method instead.
type IntentService struct {
	options []option.RequestOption
}

// NewIntentService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewIntentService(opts ...option.RequestOption) (r IntentService) {
	r = IntentService{}
	r.options = opts
	return
}

// List intents for an app. Returns a paginated list with each intent's current
// status and details. Requests authenticated with an app secret can retrieve all
// intents for the app. Requests authenticated with a user token return only
// intents that the authenticated user created, must approve, or has signed. Query
// parameters only narrow this scoped result set.
func (r *IntentService) List(ctx context.Context, query IntentListParams, opts ...option.RequestOption) (res *pagination.Cursor[IntentResponseUnion], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/intents"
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

// List intents for an app. Returns a paginated list with each intent's current
// status and details. Requests authenticated with an app secret can retrieve all
// intents for the app. Requests authenticated with a user token return only
// intents that the authenticated user created, must approve, or has signed. Query
// parameters only narrow this scoped result set.
func (r *IntentService) ListAutoPaging(ctx context.Context, query IntentListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[IntentResponseUnion] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Authorize a pending intent by providing a signature. Can be called by the wallet
// owner (via user token) or with the app secret.
func (r *IntentService) Authorize(ctx context.Context, intentID string, body IntentAuthorizeParams, opts ...option.RequestOption) (res *IntentResponseUnion, err error) {
	opts = slices.Concat(r.options, opts)
	if intentID == "" {
		err = errors.New("missing required intent_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/%s/authorize", url.PathEscape(intentID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Create an intent to add items to a condition set. The intent must be authorized
// by the condition set owner before it can be executed.
func (r *IntentService) NewConditionSetItems(ctx context.Context, conditionSetID string, params IntentNewConditionSetItemsParams, opts ...option.RequestOption) (res *ConditionSetItemMutateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if conditionSetID == "" {
		err = errors.New("missing required condition_set_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/condition_sets/%s/condition_set_items", url.PathEscape(conditionSetID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Create an intent to add a rule to a policy. The intent must be authorized by the
// policy owner before it can be executed.
func (r *IntentService) NewPolicyRule(ctx context.Context, policyID string, params IntentNewPolicyRuleParams, opts ...option.RequestOption) (res *RuleMutateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/policies/%s/rules", url.PathEscape(policyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Create an intent to delete a condition set. The intent must be authorized by the
// condition set owner before it can be executed.
func (r *IntentService) DeleteConditionSet(ctx context.Context, conditionSetID string, body IntentDeleteConditionSetParams, opts ...option.RequestOption) (res *ConditionSetDeleteIntentResponse, err error) {
	if !param.IsOmitted(body.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", body.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if conditionSetID == "" {
		err = errors.New("missing required condition_set_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/condition_sets/%s", url.PathEscape(conditionSetID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Create an intent to delete an item from a condition set. The intent must be
// authorized by the condition set owner before it can be executed.
func (r *IntentService) DeleteConditionSetItem(ctx context.Context, conditionSetItemID string, params IntentDeleteConditionSetItemParams, opts ...option.RequestOption) (res *ConditionSetItemDeleteIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if params.ConditionSetID == "" {
		err = errors.New("missing required condition_set_id parameter")
		return nil, err
	}
	if conditionSetItemID == "" {
		err = errors.New("missing required condition_set_item_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/condition_sets/%s/condition_set_items/%s", url.PathEscape(params.ConditionSetID), url.PathEscape(conditionSetItemID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Create an intent to delete a key quorum. The intent must be authorized by the
// key quorum members before it can be executed.
func (r *IntentService) DeleteKeyQuorum(ctx context.Context, keyQuorumID string, body IntentDeleteKeyQuorumParams, opts ...option.RequestOption) (res *KeyQuorumDeleteIntentResponse, err error) {
	if !param.IsOmitted(body.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", body.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if keyQuorumID == "" {
		err = errors.New("missing required key_quorum_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/key_quorums/%s", url.PathEscape(keyQuorumID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Create an intent to delete a policy. The intent must be authorized by the policy
// owner before it can be executed.
func (r *IntentService) DeletePolicy(ctx context.Context, policyID string, body IntentDeletePolicyParams, opts ...option.RequestOption) (res *PolicyDeleteIntentResponse, err error) {
	if !param.IsOmitted(body.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", body.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/policies/%s", url.PathEscape(policyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Create an intent to delete a rule from a policy. The intent must be authorized
// by the policy owner before it can be executed.
func (r *IntentService) DeletePolicyRule(ctx context.Context, ruleID string, params IntentDeletePolicyRuleParams, opts ...option.RequestOption) (res *RuleDeleteIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if params.PolicyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	if ruleID == "" {
		err = errors.New("missing required rule_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/policies/%s/rules/%s", url.PathEscape(params.PolicyID), url.PathEscape(ruleID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Retrieve an intent by ID. Returns its current status, authorization details, and
// execution result when applicable. Requests authenticated with an app secret can
// retrieve any intent for the app. Requests authenticated with a user token can
// retrieve only intents that the authenticated user created, must approve, or has
// signed. Unrelated intents return a 404 response.
func (r *IntentService) Get(ctx context.Context, intentID string, opts ...option.RequestOption) (res *IntentResponseUnion, err error) {
	opts = slices.Concat(r.options, opts)
	if intentID == "" {
		err = errors.New("missing required intent_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/%s", url.PathEscape(intentID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Create an intent to sign a raw hash or bytes with a wallet. The intent must be
// authorized by either the wallet owner or signers before it can be executed.
func (r *IntentService) RawSign(ctx context.Context, walletID string, params IntentRawSignParams, opts ...option.RequestOption) (res *RawSignIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/wallets/%s/raw_sign", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Reject a pending intent, preventing it from being executed. Can be called by the
// intent creator (via user token) or with the app secret.
func (r *IntentService) Reject(ctx context.Context, intentID string, opts ...option.RequestOption) (res *IntentResponseUnion, err error) {
	opts = slices.Concat(r.options, opts)
	if intentID == "" {
		err = errors.New("missing required intent_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/%s/reject", url.PathEscape(intentID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Create an intent to execute an RPC method on a wallet. The intent must be
// authorized by either the wallet owner or signers before it can be executed.
func (r *IntentService) Rpc(ctx context.Context, walletID string, params IntentRpcParams, opts ...option.RequestOption) (res *RpcIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/wallets/%s/rpc", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Create an intent to execute a token transfer via a wallet. The intent must be
// authorized by either the wallet owner or signers before it can be executed.
func (r *IntentService) Transfer(ctx context.Context, walletID string, params IntentTransferParams, opts ...option.RequestOption) (res *TransferIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/wallets/%s/transfer", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Create an intent to update the value or name of a condition set item in place.
// The intent must be authorized by the condition set owner before it can be
// executed.
func (r *IntentService) UpdateConditionSetItem(ctx context.Context, conditionSetItemID string, params IntentUpdateConditionSetItemParams, opts ...option.RequestOption) (res *ConditionSetItemUpdateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if params.ConditionSetID == "" {
		err = errors.New("missing required condition_set_id parameter")
		return nil, err
	}
	if conditionSetItemID == "" {
		err = errors.New("missing required condition_set_item_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/condition_sets/%s/condition_set_items/%s", url.PathEscape(params.ConditionSetID), url.PathEscape(conditionSetItemID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Create an intent to replace all items in a condition set. The intent must be
// authorized by the condition set owner before it can be executed.
func (r *IntentService) UpdateConditionSetItems(ctx context.Context, conditionSetID string, params IntentUpdateConditionSetItemsParams, opts ...option.RequestOption) (res *ConditionSetItemMutateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if conditionSetID == "" {
		err = errors.New("missing required condition_set_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/condition_sets/%s/condition_set_items", url.PathEscape(conditionSetID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Create an intent to update a key quorum. The intent must be authorized by the
// key quorum members before it can be executed.
func (r *IntentService) UpdateKeyQuorum(ctx context.Context, keyQuorumID string, params IntentUpdateKeyQuorumParams, opts ...option.RequestOption) (res *KeyQuorumUpdateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if keyQuorumID == "" {
		err = errors.New("missing required key_quorum_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/key_quorums/%s", url.PathEscape(keyQuorumID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Create an intent to update a policy. The intent must be authorized by the policy
// owner before it can be executed.
func (r *IntentService) UpdatePolicy(ctx context.Context, policyID string, params IntentUpdatePolicyParams, opts ...option.RequestOption) (res *PolicyUpdateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/policies/%s", url.PathEscape(policyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Create an intent to update a rule on a policy. The intent must be authorized by
// the policy owner before it can be executed.
func (r *IntentService) UpdatePolicyRule(ctx context.Context, ruleID string, params IntentUpdatePolicyRuleParams, opts ...option.RequestOption) (res *RuleMutateIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if params.PolicyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	if ruleID == "" {
		err = errors.New("missing required rule_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/policies/%s/rules/%s", url.PathEscape(params.PolicyID), url.PathEscape(ruleID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Create an intent to update a wallet. The intent must be authorized by the wallet
// owner before it can be executed.
func (r *IntentService) UpdateWallet(ctx context.Context, walletID string, params IntentUpdateWalletParams, opts ...option.RequestOption) (res *WalletIntentResponse, err error) {
	if !param.IsOmitted(params.PrivyRequestExpiry) {
		opts = append(opts, option.WithHeader("privy-request-expiry", fmt.Sprintf("%v", params.PrivyRequestExpiry.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if walletID == "" {
		err = errors.New("missing required wallet_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/intents/wallets/%s", url.PathEscape(walletID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Common fields for intent action execution results.
type BaseActionResult struct {
	// Unix timestamp when the action was executed
	ExecutedAt float64 `json:"executed_at" api:"required"`
	// HTTP status code from the action execution
	StatusCode float64 `json:"status_code" api:"required"`
	// Display name of the key quorum that authorized execution
	AuthorizedByDisplayName string `json:"authorized_by_display_name"`
	// ID of the key quorum that authorized execution
	AuthorizedByID string `json:"authorized_by_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExecutedAt              respjson.Field
		StatusCode              respjson.Field
		AuthorizedByDisplayName respjson.Field
		AuthorizedByID          respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseActionResult) RawJSON() string { return r.JSON.raw }
func (r *BaseActionResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Common fields shared by all intent response types.
type BaseIntentResponse struct {
	// Detailed authorization information including key quorum members, thresholds, and
	// signature status
	AuthorizationDetails []IntentAuthorization `json:"authorization_details" api:"required"`
	// Unix timestamp when the intent was created
	CreatedAt float64 `json:"created_at" api:"required"`
	// Display name of the user who created the intent
	CreatedByDisplayName string `json:"created_by_display_name" api:"required"`
	// Whether this intent has a custom expiry time set by the client. If false, the
	// intent expires after a default duration.
	CustomExpiry bool `json:"custom_expiry" api:"required"`
	// Unix timestamp when the intent expires
	ExpiresAt float64 `json:"expires_at" api:"required"`
	// Unique ID for the intent
	IntentID string `json:"intent_id" api:"required"`
	// ID of the resource being modified (wallet_id, policy_id, etc)
	ResourceID string `json:"resource_id" api:"required"`
	// Current status of an intent.
	//
	// Any of "pending", "processing", "executed", "failed", "expired", "rejected",
	// "dismissed".
	Status IntentStatus `json:"status" api:"required"`
	// ID of the user who created the intent. If undefined, the intent was created
	// using the app secret
	CreatedByID string `json:"created_by_id"`
	// Human-readable reason for dismissal, present when status is 'dismissed'
	DismissalReason string `json:"dismissal_reason"`
	// Unix timestamp when the intent was dismissed, present when status is 'dismissed'
	DismissedAt float64 `json:"dismissed_at"`
	// Unix timestamp when the intent was rejected, present when status is 'rejected'
	RejectedAt float64 `json:"rejected_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthorizationDetails respjson.Field
		CreatedAt            respjson.Field
		CreatedByDisplayName respjson.Field
		CustomExpiry         respjson.Field
		ExpiresAt            respjson.Field
		IntentID             respjson.Field
		ResourceID           respjson.Field
		Status               respjson.Field
		CreatedByID          respjson.Field
		DismissalReason      respjson.Field
		DismissedAt          respjson.Field
		RejectedAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *BaseIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a condition set delete intent
type ConditionSetDeleteIntentResponse struct {
	// Any of "CONDITION_SET".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for deleting a condition set via intent.
	RequestDetails ConditionSetIntentDeleteRequestDetails `json:"request_details" api:"required"`
	// Result of condition set execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A condition set for grouping related condition values.
	CurrentResourceData ConditionSet `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r ConditionSetDeleteIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetDeleteIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Empty request body for a condition set delete intent.
type ConditionSetIntentDeleteRequestBody struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetIntentDeleteRequestBody) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetIntentDeleteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for deleting a condition set via intent.
type ConditionSetIntentDeleteRequestDetails struct {
	// Any of "DELETE".
	Method ConditionSetIntentDeleteRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                       `json:"url" api:"required"`
	// Empty request body for a condition set delete intent.
	Body ConditionSetIntentDeleteRequestBody `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		URL         respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetIntentDeleteRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetIntentDeleteRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConditionSetIntentDeleteRequestDetailsMethod string

const (
	ConditionSetIntentDeleteRequestDetailsMethodDelete ConditionSetIntentDeleteRequestDetailsMethod = "DELETE"
)

// Response for a condition set intent
type ConditionSetIntentResponse struct {
	// Any of "CONDITION_SET".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for deleting a condition set via intent.
	RequestDetails ConditionSetIntentDeleteRequestDetails `json:"request_details" api:"required"`
	// Result of condition set execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A condition set for grouping related condition values.
	CurrentResourceData ConditionSet `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r ConditionSetIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for an intent that deletes a condition set item
type ConditionSetItemDeleteIntentResponse struct {
	// Any of "CONDITION_SET_ITEM".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for deleting a condition set item via intent.
	RequestDetails ConditionSetItemIntentDeleteRequestDetails `json:"request_details" api:"required"`
	// Result of condition set item execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A condition set for grouping related condition values.
	ConditionSet ConditionSet `json:"condition_set"`
	// A single item in a condition set.
	CurrentResourceData ConditionSetItem `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		ConditionSet        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemDeleteIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemDeleteIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for adding items to a condition set via intent.
type ConditionSetItemIntentCreateRequestDetails struct {
	// Array of values to add to the condition set. Maximum 100 items per request.
	Body ConditionSetItemsRequestBodyResp `json:"body" api:"required"`
	// Any of "POST".
	Method ConditionSetItemIntentCreateRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                           `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemIntentCreateRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemIntentCreateRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConditionSetItemIntentCreateRequestDetailsMethod string

const (
	ConditionSetItemIntentCreateRequestDetailsMethodPost ConditionSetItemIntentCreateRequestDetailsMethod = "POST"
)

// Empty request body for a condition set item delete intent.
type ConditionSetItemIntentDeleteRequestBody struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemIntentDeleteRequestBody) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemIntentDeleteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for deleting a condition set item via intent.
type ConditionSetItemIntentDeleteRequestDetails struct {
	// Any of "DELETE".
	Method ConditionSetItemIntentDeleteRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                           `json:"url" api:"required"`
	// Empty request body for a condition set item delete intent.
	Body ConditionSetItemIntentDeleteRequestBody `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		URL         respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemIntentDeleteRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemIntentDeleteRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConditionSetItemIntentDeleteRequestDetailsMethod string

const (
	ConditionSetItemIntentDeleteRequestDetailsMethodDelete ConditionSetItemIntentDeleteRequestDetailsMethod = "DELETE"
)

// Request details for updating a single condition set item in place via intent.
type ConditionSetItemIntentPatchRequestDetails struct {
	// Fields to update on a condition set item; at least one is required.
	Body UpdateConditionSetItemRequestBodyResp `json:"body" api:"required"`
	// Any of "PATCH".
	Method ConditionSetItemIntentPatchRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                          `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemIntentPatchRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemIntentPatchRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConditionSetItemIntentPatchRequestDetailsMethod string

const (
	ConditionSetItemIntentPatchRequestDetailsMethodPatch ConditionSetItemIntentPatchRequestDetailsMethod = "PATCH"
)

// ConditionSetItemIntentRequestDetailsUnion contains all possible properties and
// values from [ConditionSetItemIntentCreateRequestDetails],
// [ConditionSetItemIntentUpdateRequestDetails],
// [ConditionSetItemIntentPatchRequestDetails],
// [ConditionSetItemIntentDeleteRequestDetails].
//
// Use the [ConditionSetItemIntentRequestDetailsUnion.AsAny] method to switch on
// the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ConditionSetItemIntentRequestDetailsUnion struct {
	// This field is a union of [ConditionSetItemsRequestBodyResp],
	// [UpdateConditionSetItemRequestBodyResp],
	// [ConditionSetItemIntentDeleteRequestBody]
	Body ConditionSetItemIntentRequestDetailsUnionBody `json:"body"`
	// Any of "POST", "PUT", "PATCH", "DELETE".
	Method string `json:"method"`
	URL    string `json:"url"`
	JSON   struct {
		Body   respjson.Field
		Method respjson.Field
		URL    respjson.Field
		raw    string
	} `json:"-"`
}

// anyConditionSetItemIntentRequestDetails is implemented by each variant of
// [ConditionSetItemIntentRequestDetailsUnion] to add type safety for the return
// type of [ConditionSetItemIntentRequestDetailsUnion.AsAny]
type anyConditionSetItemIntentRequestDetails interface {
	implConditionSetItemIntentRequestDetailsUnion()
}

func (ConditionSetItemIntentCreateRequestDetails) implConditionSetItemIntentRequestDetailsUnion() {}
func (ConditionSetItemIntentUpdateRequestDetails) implConditionSetItemIntentRequestDetailsUnion() {}
func (ConditionSetItemIntentPatchRequestDetails) implConditionSetItemIntentRequestDetailsUnion()  {}
func (ConditionSetItemIntentDeleteRequestDetails) implConditionSetItemIntentRequestDetailsUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := ConditionSetItemIntentRequestDetailsUnion.AsAny().(type) {
//	case privyclient.ConditionSetItemIntentCreateRequestDetails:
//	case privyclient.ConditionSetItemIntentUpdateRequestDetails:
//	case privyclient.ConditionSetItemIntentPatchRequestDetails:
//	case privyclient.ConditionSetItemIntentDeleteRequestDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ConditionSetItemIntentRequestDetailsUnion) AsAny() anyConditionSetItemIntentRequestDetails {
	switch u.Method {
	case "POST":
		return u.AsPost()
	case "PUT":
		return u.AsPut()
	case "PATCH":
		return u.AsPatch()
	case "DELETE":
		return u.AsDelete()
	}
	return nil
}

func (u ConditionSetItemIntentRequestDetailsUnion) AsPost() (v ConditionSetItemIntentCreateRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ConditionSetItemIntentRequestDetailsUnion) AsPut() (v ConditionSetItemIntentUpdateRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ConditionSetItemIntentRequestDetailsUnion) AsPatch() (v ConditionSetItemIntentPatchRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ConditionSetItemIntentRequestDetailsUnion) AsDelete() (v ConditionSetItemIntentDeleteRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ConditionSetItemIntentRequestDetailsUnion) RawJSON() string { return u.JSON.raw }

func (r *ConditionSetItemIntentRequestDetailsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ConditionSetItemIntentRequestDetailsUnionBody is an implicit subunion of
// [ConditionSetItemIntentRequestDetailsUnion].
// ConditionSetItemIntentRequestDetailsUnionBody provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [ConditionSetItemIntentRequestDetailsUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfConditionSetItemsRequestBody]
type ConditionSetItemIntentRequestDetailsUnionBody struct {
	// This field will be present if the value is a [ConditionSetItemsRequestBodyResp]
	// instead of an object.
	OfConditionSetItemsRequestBody ConditionSetItemsRequestBodyResp `json:",inline"`
	// This field is from variant [UpdateConditionSetItemRequestBodyResp].
	Name string `json:"name"`
	// This field is from variant [UpdateConditionSetItemRequestBodyResp].
	Value string `json:"value"`
	JSON  struct {
		OfConditionSetItemsRequestBody respjson.Field
		Name                           respjson.Field
		Value                          respjson.Field
		raw                            string
	} `json:"-"`
}

func (r *ConditionSetItemIntentRequestDetailsUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a condition set item intent
type ConditionSetItemIntentResponse struct {
	// Any of "CONDITION_SET_ITEM".
	IntentType string `json:"intent_type" api:"required"`
	// The original condition set item request. Method is POST (add items), PUT
	// (replace items), PATCH (update an item), or DELETE (delete an item)
	RequestDetails ConditionSetItemIntentRequestDetailsUnion `json:"request_details" api:"required"`
	// Result of condition set item execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A condition set for grouping related condition values.
	ConditionSet ConditionSet `json:"condition_set"`
	// A single item in a condition set.
	CurrentResourceData ConditionSetItem `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		ConditionSet        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for replacing the items of a condition set via intent.
type ConditionSetItemIntentUpdateRequestDetails struct {
	// Array of values to add to the condition set. Maximum 100 items per request.
	Body ConditionSetItemsRequestBodyResp `json:"body" api:"required"`
	// Any of "PUT".
	Method ConditionSetItemIntentUpdateRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                           `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemIntentUpdateRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemIntentUpdateRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConditionSetItemIntentUpdateRequestDetailsMethod string

const (
	ConditionSetItemIntentUpdateRequestDetailsMethodPut ConditionSetItemIntentUpdateRequestDetailsMethod = "PUT"
)

// Response for an intent that adds or replaces condition set items
type ConditionSetItemMutateIntentResponse struct {
	// Any of "CONDITION_SET_ITEM".
	IntentType string `json:"intent_type" api:"required"`
	// The original condition set item request. Method is POST (add items), PUT
	// (replace items), PATCH (update an item), or DELETE (delete an item)
	RequestDetails ConditionSetItemIntentRequestDetailsUnion `json:"request_details" api:"required"`
	// Result of condition set item execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A condition set for grouping related condition values.
	ConditionSet ConditionSet `json:"condition_set"`
	// A single item in a condition set.
	CurrentResourceData ConditionSetItem `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		ConditionSet        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemMutateIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemMutateIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for an intent that updates a single condition set item in place
type ConditionSetItemUpdateIntentResponse struct {
	// Any of "CONDITION_SET_ITEM".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for updating a single condition set item in place via intent.
	RequestDetails ConditionSetItemIntentPatchRequestDetails `json:"request_details" api:"required"`
	// Result of condition set item execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A condition set for grouping related condition values.
	ConditionSet ConditionSet `json:"condition_set"`
	// A single item in a condition set.
	CurrentResourceData ConditionSetItem `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		ConditionSet        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r ConditionSetItemUpdateIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *ConditionSetItemUpdateIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Authorization quorum for an intent
type IntentAuthorization struct {
	// Members in this authorization quorum
	Members []IntentAuthorizationMemberUnion `json:"members" api:"required"`
	// Number of signatures required to satisfy this quorum
	Threshold float64 `json:"threshold" api:"required"`
	// Display name of the key quorum
	DisplayName string `json:"display_name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Members     respjson.Field
		Threshold   respjson.Field
		DisplayName respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IntentAuthorization) RawJSON() string { return r.JSON.raw }
func (r *IntentAuthorization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A key member of an intent authorization quorum.
type IntentAuthorizationKeyMember struct {
	// Public key of the key quorum member
	PublicKey string `json:"public_key" api:"required"`
	// Unix timestamp when this member signed, or null if not yet signed.
	SignedAt float64 `json:"signed_at" api:"required"`
	// Any of "key".
	Type IntentAuthorizationKeyMemberType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PublicKey   respjson.Field
		SignedAt    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IntentAuthorizationKeyMember) RawJSON() string { return r.JSON.raw }
func (r *IntentAuthorizationKeyMember) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentAuthorizationKeyMemberType string

const (
	IntentAuthorizationKeyMemberTypeKey IntentAuthorizationKeyMemberType = "key"
)

// A nested key quorum member of an intent authorization quorum.
type IntentAuthorizationKeyQuorum struct {
	// ID of the child key quorum member
	KeyQuorumID string `json:"key_quorum_id" api:"required"`
	// Members of this child quorum
	Members []IntentAuthorizationKeyQuorumMemberUnion `json:"members" api:"required"`
	// Number of signatures required from this child quorum
	Threshold float64 `json:"threshold" api:"required"`
	// Whether this child key quorum has met its signature threshold
	ThresholdMet bool `json:"threshold_met" api:"required"`
	// Any of "key_quorum".
	Type IntentAuthorizationKeyQuorumType `json:"type" api:"required"`
	// Display name for the child key quorum (if any)
	DisplayName string `json:"display_name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		KeyQuorumID  respjson.Field
		Members      respjson.Field
		Threshold    respjson.Field
		ThresholdMet respjson.Field
		Type         respjson.Field
		DisplayName  respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IntentAuthorizationKeyQuorum) RawJSON() string { return r.JSON.raw }
func (r *IntentAuthorizationKeyQuorum) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentAuthorizationKeyQuorumType string

const (
	IntentAuthorizationKeyQuorumTypeKeyQuorum IntentAuthorizationKeyQuorumType = "key_quorum"
)

// IntentAuthorizationKeyQuorumMemberUnion contains all possible properties and
// values from [IntentAuthorizationUserMember], [IntentAuthorizationKeyMember].
//
// Use the [IntentAuthorizationKeyQuorumMemberUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type IntentAuthorizationKeyQuorumMemberUnion struct {
	SignedAt float64 `json:"signed_at"`
	// Any of "user", "key".
	Type string `json:"type"`
	// This field is from variant [IntentAuthorizationUserMember].
	UserID string `json:"user_id"`
	// This field is from variant [IntentAuthorizationKeyMember].
	PublicKey string `json:"public_key"`
	JSON      struct {
		SignedAt  respjson.Field
		Type      respjson.Field
		UserID    respjson.Field
		PublicKey respjson.Field
		raw       string
	} `json:"-"`
}

// anyIntentAuthorizationKeyQuorumMember is implemented by each variant of
// [IntentAuthorizationKeyQuorumMemberUnion] to add type safety for the return type
// of [IntentAuthorizationKeyQuorumMemberUnion.AsAny]
type anyIntentAuthorizationKeyQuorumMember interface {
	implIntentAuthorizationKeyQuorumMemberUnion()
}

func (IntentAuthorizationUserMember) implIntentAuthorizationKeyQuorumMemberUnion() {}
func (IntentAuthorizationKeyMember) implIntentAuthorizationKeyQuorumMemberUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := IntentAuthorizationKeyQuorumMemberUnion.AsAny().(type) {
//	case privyclient.IntentAuthorizationUserMember:
//	case privyclient.IntentAuthorizationKeyMember:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u IntentAuthorizationKeyQuorumMemberUnion) AsAny() anyIntentAuthorizationKeyQuorumMember {
	switch u.Type {
	case "user":
		return u.AsUser()
	case "key":
		return u.AsKey()
	}
	return nil
}

func (u IntentAuthorizationKeyQuorumMemberUnion) AsUser() (v IntentAuthorizationUserMember) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentAuthorizationKeyQuorumMemberUnion) AsKey() (v IntentAuthorizationKeyMember) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IntentAuthorizationKeyQuorumMemberUnion) RawJSON() string { return u.JSON.raw }

func (r *IntentAuthorizationKeyQuorumMemberUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentAuthorizationMemberUnion contains all possible properties and values from
// [IntentAuthorizationUserMember], [IntentAuthorizationKeyMember],
// [IntentAuthorizationKeyQuorum].
//
// Use the [IntentAuthorizationMemberUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type IntentAuthorizationMemberUnion struct {
	SignedAt float64 `json:"signed_at"`
	// Any of "user", "key", "key_quorum".
	Type string `json:"type"`
	// This field is from variant [IntentAuthorizationUserMember].
	UserID string `json:"user_id"`
	// This field is from variant [IntentAuthorizationKeyMember].
	PublicKey string `json:"public_key"`
	// This field is from variant [IntentAuthorizationKeyQuorum].
	KeyQuorumID string `json:"key_quorum_id"`
	// This field is from variant [IntentAuthorizationKeyQuorum].
	Members []IntentAuthorizationKeyQuorumMemberUnion `json:"members"`
	// This field is from variant [IntentAuthorizationKeyQuorum].
	Threshold float64 `json:"threshold"`
	// This field is from variant [IntentAuthorizationKeyQuorum].
	ThresholdMet bool `json:"threshold_met"`
	// This field is from variant [IntentAuthorizationKeyQuorum].
	DisplayName string `json:"display_name"`
	JSON        struct {
		SignedAt     respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		PublicKey    respjson.Field
		KeyQuorumID  respjson.Field
		Members      respjson.Field
		Threshold    respjson.Field
		ThresholdMet respjson.Field
		DisplayName  respjson.Field
		raw          string
	} `json:"-"`
}

// anyIntentAuthorizationMember is implemented by each variant of
// [IntentAuthorizationMemberUnion] to add type safety for the return type of
// [IntentAuthorizationMemberUnion.AsAny]
type anyIntentAuthorizationMember interface {
	implIntentAuthorizationMemberUnion()
}

func (IntentAuthorizationUserMember) implIntentAuthorizationMemberUnion() {}
func (IntentAuthorizationKeyMember) implIntentAuthorizationMemberUnion()  {}
func (IntentAuthorizationKeyQuorum) implIntentAuthorizationMemberUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := IntentAuthorizationMemberUnion.AsAny().(type) {
//	case privyclient.IntentAuthorizationUserMember:
//	case privyclient.IntentAuthorizationKeyMember:
//	case privyclient.IntentAuthorizationKeyQuorum:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u IntentAuthorizationMemberUnion) AsAny() anyIntentAuthorizationMember {
	switch u.Type {
	case "user":
		return u.AsUser()
	case "key":
		return u.AsKey()
	case "key_quorum":
		return u.AsKeyQuorum()
	}
	return nil
}

func (u IntentAuthorizationMemberUnion) AsUser() (v IntentAuthorizationUserMember) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentAuthorizationMemberUnion) AsKey() (v IntentAuthorizationKeyMember) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentAuthorizationMemberUnion) AsKeyQuorum() (v IntentAuthorizationKeyQuorum) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IntentAuthorizationMemberUnion) RawJSON() string { return u.JSON.raw }

func (r *IntentAuthorizationMemberUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A user member of an intent authorization quorum.
type IntentAuthorizationUserMember struct {
	// Unix timestamp when this member signed, or null if not yet signed.
	SignedAt float64 `json:"signed_at" api:"required"`
	// Any of "user".
	Type IntentAuthorizationUserMemberType `json:"type" api:"required"`
	// User ID of the key quorum member
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SignedAt    respjson.Field
		Type        respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IntentAuthorizationUserMember) RawJSON() string { return r.JSON.raw }
func (r *IntentAuthorizationUserMember) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentAuthorizationUserMemberType string

const (
	IntentAuthorizationUserMemberTypeUser IntentAuthorizationUserMemberType = "user"
)

// Request body for authorizing an intent.
//
// The properties Signature, Timestamp are required.
type IntentAuthorizeInput struct {
	// Signature authorizing the intent.
	Signature string `json:"signature" api:"required"`
	// Unix timestamp (in milliseconds) when the signature was created. Used to verify
	// the signature was created when the signing key was valid.
	Timestamp float64 `json:"timestamp" api:"required"`
	paramObj
}

func (r IntentAuthorizeInput) MarshalJSON() (data []byte, err error) {
	type shadow IntentAuthorizeInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IntentAuthorizeInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnion contains all possible properties and values from
// [RpcIntentResponse], [TransferIntentResponse], [RawSignIntentResponse],
// [WalletIntentResponse], [PolicyIntentResponse], [RuleIntentResponse],
// [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
// [ConditionSetItemIntentResponse].
//
// Use the [IntentResponseUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type IntentResponseUnion struct {
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	AuthorizationDetails []IntentAuthorization `json:"authorization_details"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	CreatedAt float64 `json:"created_at"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	CreatedByDisplayName string `json:"created_by_display_name"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	CustomExpiry bool `json:"custom_expiry"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	ExpiresAt float64 `json:"expires_at"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	IntentID string `json:"intent_id"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	ResourceID string `json:"resource_id"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	Status IntentStatus `json:"status"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	CreatedByID string `json:"created_by_id"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	DismissalReason string `json:"dismissal_reason"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	DismissedAt float64 `json:"dismissed_at"`
	// This field is from variant [RpcIntentResponse], [TransferIntentResponse],
	// [RawSignIntentResponse], [WalletIntentResponse], [PolicyIntentResponse],
	// [RuleIntentResponse], [KeyQuorumIntentResponse], [ConditionSetIntentResponse],
	// [ConditionSetItemIntentResponse].
	RejectedAt float64 `json:"rejected_at"`
	// Any of "RPC", "TRANSFER", "RAW_SIGN", "WALLET", "POLICY", "RULE", "KEY_QUORUM",
	// "CONDITION_SET", "CONDITION_SET_ITEM".
	IntentType string `json:"intent_type"`
	// This field is a union of [RpcIntentResponseRequestDetails],
	// [TransferIntentResponseRequestDetails], [RawSignIntentResponseRequestDetails],
	// [WalletIntentResponseRequestDetails], [PolicyIntentRequestDetailsUnion],
	// [RuleIntentRequestDetailsUnion], [KeyQuorumIntentRequestDetailsUnion],
	// [ConditionSetIntentDeleteRequestDetails],
	// [ConditionSetItemIntentRequestDetailsUnion]
	RequestDetails IntentResponseUnionRequestDetails `json:"request_details"`
	// This field is from variant [RpcIntentResponse].
	ActionResult BaseActionResult `json:"action_result"`
	// This field is a union of [Wallet], [Policy], [PolicyRuleResponse], [KeyQuorum],
	// [ConditionSet], [ConditionSetItem]
	CurrentResourceData IntentResponseUnionCurrentResourceData `json:"current_resource_data"`
	// This field is from variant [RuleIntentResponse].
	Policy Policy `json:"policy"`
	// This field is from variant [ConditionSetItemIntentResponse].
	ConditionSet ConditionSet `json:"condition_set"`
	JSON         struct {
		AuthorizationDetails respjson.Field
		CreatedAt            respjson.Field
		CreatedByDisplayName respjson.Field
		CustomExpiry         respjson.Field
		ExpiresAt            respjson.Field
		IntentID             respjson.Field
		ResourceID           respjson.Field
		Status               respjson.Field
		CreatedByID          respjson.Field
		DismissalReason      respjson.Field
		DismissedAt          respjson.Field
		RejectedAt           respjson.Field
		IntentType           respjson.Field
		RequestDetails       respjson.Field
		ActionResult         respjson.Field
		CurrentResourceData  respjson.Field
		Policy               respjson.Field
		ConditionSet         respjson.Field
		raw                  string
	} `json:"-"`
}

// anyIntentResponse is implemented by each variant of [IntentResponseUnion] to add
// type safety for the return type of [IntentResponseUnion.AsAny]
type anyIntentResponse interface {
	implIntentResponseUnion()
}

func (RpcIntentResponse) implIntentResponseUnion()              {}
func (TransferIntentResponse) implIntentResponseUnion()         {}
func (RawSignIntentResponse) implIntentResponseUnion()          {}
func (WalletIntentResponse) implIntentResponseUnion()           {}
func (PolicyIntentResponse) implIntentResponseUnion()           {}
func (RuleIntentResponse) implIntentResponseUnion()             {}
func (KeyQuorumIntentResponse) implIntentResponseUnion()        {}
func (ConditionSetIntentResponse) implIntentResponseUnion()     {}
func (ConditionSetItemIntentResponse) implIntentResponseUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := IntentResponseUnion.AsAny().(type) {
//	case privyclient.RpcIntentResponse:
//	case privyclient.TransferIntentResponse:
//	case privyclient.RawSignIntentResponse:
//	case privyclient.WalletIntentResponse:
//	case privyclient.PolicyIntentResponse:
//	case privyclient.RuleIntentResponse:
//	case privyclient.KeyQuorumIntentResponse:
//	case privyclient.ConditionSetIntentResponse:
//	case privyclient.ConditionSetItemIntentResponse:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u IntentResponseUnion) AsAny() anyIntentResponse {
	switch u.IntentType {
	case "RPC":
		return u.AsRpc()
	case "TRANSFER":
		return u.AsTransfer()
	case "RAW_SIGN":
		return u.AsRawSign()
	case "WALLET":
		return u.AsWallet()
	case "POLICY":
		return u.AsPolicy()
	case "RULE":
		return u.AsRule()
	case "KEY_QUORUM":
		return u.AsKeyQuorum()
	case "CONDITION_SET":
		return u.AsConditionSet()
	case "CONDITION_SET_ITEM":
		return u.AsConditionSetItem()
	}
	return nil
}

func (u IntentResponseUnion) AsRpc() (v RpcIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsTransfer() (v TransferIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsRawSign() (v RawSignIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsWallet() (v WalletIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsPolicy() (v PolicyIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsRule() (v RuleIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsKeyQuorum() (v KeyQuorumIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsConditionSet() (v ConditionSetIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IntentResponseUnion) AsConditionSetItem() (v ConditionSetItemIntentResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IntentResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *IntentResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnionRequestDetails is an implicit subunion of
// [IntentResponseUnion]. IntentResponseUnionRequestDetails provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [IntentResponseUnion].
type IntentResponseUnionRequestDetails struct {
	// This field is a union of [WalletRpcRequestBodyUnionResp],
	// [TransferRequestBodyResp], [RawSignInputResp], [WalletUpdateRequestBodyResp],
	// [PolicyIntentRequestDetailsBody], [PolicyIntentDeleteRequestBody],
	// [PolicyRuleRequestBodyResp], [RuleIntentDeleteRequestBody],
	// [KeyQuorumUpdateRequestBodyResp], [KeyQuorumIntentDeleteRequestBody],
	// [ConditionSetIntentDeleteRequestBody], [ConditionSetItemsRequestBodyResp],
	// [UpdateConditionSetItemRequestBodyResp],
	// [ConditionSetItemIntentDeleteRequestBody]
	Body   IntentResponseUnionRequestDetailsBody `json:"body"`
	Method string                                `json:"method"`
	URL    string                                `json:"url"`
	JSON   struct {
		Body   respjson.Field
		Method respjson.Field
		URL    respjson.Field
		raw    string
	} `json:"-"`
}

func (r *IntentResponseUnionRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnionRequestDetailsBody is an implicit subunion of
// [IntentResponseUnion]. IntentResponseUnionRequestDetailsBody provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [IntentResponseUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfConditionSetItemsRequestBody]
type IntentResponseUnionRequestDetailsBody struct {
	// This field will be present if the value is a [ConditionSetItemsRequestBodyResp]
	// instead of an object.
	OfConditionSetItemsRequestBody ConditionSetItemsRequestBodyResp `json:",inline"`
	Method                         string                           `json:"method"`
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
	// [SeedPhraseExportInputResp], [RawSignInputParamsUnionResp]
	Params    IntentResponseUnionRequestDetailsBodyParams `json:"params"`
	Address   string                                      `json:"address"`
	ChainType string                                      `json:"chain_type"`
	WalletID  string                                      `json:"wallet_id"`
	// This field is from variant [WalletRpcRequestBodyUnionResp].
	Caip2 Caip2 `json:"caip2"`
	// This field is from variant [WalletRpcRequestBodyUnionResp].
	ExperimentalDataSuffix Hex    `json:"experimental_data_suffix"`
	ReferenceID            string `json:"reference_id"`
	Sponsor                bool   `json:"sponsor"`
	// This field is from variant [WalletRpcRequestBodyUnionResp].
	SponsorOptions RpcSponsorOptionsResp `json:"sponsor_options"`
	// This field is from variant [WalletRpcRequestBodyUnionResp].
	SignatureOptions SignatureOptionsResp `json:"signature_options"`
	// This field is from variant [WalletRpcRequestBodyUnionResp].
	OptimisticBroadcast bool `json:"optimistic_broadcast"`
	// This field is from variant [WalletRpcRequestBodyUnionResp].
	Network SparkNetwork `json:"network"`
	// This field is from variant [TransferRequestBodyResp].
	Destination TokenTransferDestinationResp `json:"destination"`
	// This field is from variant [TransferRequestBodyResp].
	Source TokenTransferSourceUnionResp `json:"source"`
	// This field is from variant [TransferRequestBodyResp].
	Amount string `json:"amount"`
	// This field is from variant [TransferRequestBodyResp].
	AmountType AmountType `json:"amount_type"`
	// This field is from variant [TransferRequestBodyResp].
	CustodyOptions TransferCustodyOptionsResp `json:"custody_options"`
	// This field is from variant [TransferRequestBodyResp].
	FeeConfiguration FeeConfigurationResp `json:"fee_configuration"`
	// This field is from variant [TransferRequestBodyResp].
	Nonce WalletActionNonce `json:"nonce"`
	// This field is from variant [TransferRequestBodyResp].
	SlippageBps int64 `json:"slippage_bps"`
	// This field is from variant [WalletUpdateRequestBodyResp].
	AdditionalSigners AdditionalSignerInputResp `json:"additional_signers"`
	DisplayName       string                    `json:"display_name"`
	// This field is from variant [WalletUpdateRequestBodyResp].
	ExternalID string `json:"external_id"`
	// This field is from variant [WalletUpdateRequestBodyResp].
	Owner OwnerInputUnionResp `json:"owner"`
	// This field is from variant [WalletUpdateRequestBodyResp].
	OwnerID OwnerIDInput `json:"owner_id"`
	// This field is from variant [WalletUpdateRequestBodyResp].
	PolicyIDs PolicyInput `json:"policy_ids"`
	Name      string      `json:"name"`
	// This field is from variant [PolicyIntentRequestDetailsBody].
	Rules []PolicyRuleRequestBodyResp `json:"rules"`
	// This field is from variant [PolicyRuleRequestBodyResp].
	Action PolicyAction `json:"action"`
	// This field is from variant [PolicyRuleRequestBodyResp].
	Conditions []PolicyConditionUnionResp `json:"conditions"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	AuthorizationThreshold int64 `json:"authorization_threshold"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	KeyQuorumIDs []string `json:"key_quorum_ids"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	PublicKeys []string `json:"public_keys"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	UserIDs []string `json:"user_ids"`
	// This field is from variant [UpdateConditionSetItemRequestBodyResp].
	Value string `json:"value"`
	JSON  struct {
		OfConditionSetItemsRequestBody respjson.Field
		Method                         respjson.Field
		Params                         respjson.Field
		Address                        respjson.Field
		ChainType                      respjson.Field
		WalletID                       respjson.Field
		Caip2                          respjson.Field
		ExperimentalDataSuffix         respjson.Field
		ReferenceID                    respjson.Field
		Sponsor                        respjson.Field
		SponsorOptions                 respjson.Field
		SignatureOptions               respjson.Field
		OptimisticBroadcast            respjson.Field
		Network                        respjson.Field
		Destination                    respjson.Field
		Source                         respjson.Field
		Amount                         respjson.Field
		AmountType                     respjson.Field
		CustodyOptions                 respjson.Field
		FeeConfiguration               respjson.Field
		Nonce                          respjson.Field
		SlippageBps                    respjson.Field
		AdditionalSigners              respjson.Field
		DisplayName                    respjson.Field
		ExternalID                     respjson.Field
		Owner                          respjson.Field
		OwnerID                        respjson.Field
		PolicyIDs                      respjson.Field
		Name                           respjson.Field
		Rules                          respjson.Field
		Action                         respjson.Field
		Conditions                     respjson.Field
		AuthorizationThreshold         respjson.Field
		KeyQuorumIDs                   respjson.Field
		PublicKeys                     respjson.Field
		UserIDs                        respjson.Field
		Value                          respjson.Field
		raw                            string
	} `json:"-"`
}

func (r *IntentResponseUnionRequestDetailsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnionRequestDetailsBodyParams is an implicit subunion of
// [IntentResponseUnion]. IntentResponseUnionRequestDetailsBodyParams provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [IntentResponseUnion].
type IntentResponseUnionRequestDetailsBodyParams struct {
	// This field is a union of [UnsignedEthereumTransactionUnionResp], [AptosBcsHex],
	// [string], [string], [string], [NearUnsignedTransactionBorshBase64]
	Transaction IntentResponseUnionRequestDetailsBodyParamsTransaction `json:"transaction"`
	Encoding    string                                                 `json:"encoding"`
	Message     string                                                 `json:"message"`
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
	RawData IntentResponseUnionRequestDetailsBodyParamsRawData `json:"raw_data"`
	// This field is from variant [TronSendTransactionRpcInputParamsResp].
	ReferenceID string `json:"reference_id"`
	// This field is from variant [PrivateKeyExportInputResp].
	EncryptionType HpkeEncryption `json:"encryption_type"`
	// This field is from variant [PrivateKeyExportInputResp].
	RecipientPublicKey RecipientPublicKey `json:"recipient_public_key"`
	ExportSeedPhrase   bool               `json:"export_seed_phrase"`
	// This field is from variant [PrivateKeyExportInputResp].
	ExportType ExportType `json:"export_type"`
	// This field is from variant [RawSignInputParamsUnionResp].
	Bytes string `json:"bytes"`
	// This field is from variant [RawSignInputParamsUnionResp].
	HashFunction RawSignBytesHashFunction `json:"hash_function"`
	JSON         struct {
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
		Bytes                         respjson.Field
		HashFunction                  respjson.Field
		raw                           string
	} `json:"-"`
}

func (r *IntentResponseUnionRequestDetailsBodyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnionRequestDetailsBodyParamsTransaction is an implicit subunion
// of [IntentResponseUnion]. IntentResponseUnionRequestDetailsBodyParamsTransaction
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [IntentResponseUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type IntentResponseUnionRequestDetailsBodyParamsTransaction struct {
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

func (r *IntentResponseUnionRequestDetailsBodyParamsTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnionRequestDetailsBodyParamsRawData is an implicit subunion of
// [IntentResponseUnion]. IntentResponseUnionRequestDetailsBodyParamsRawData
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [IntentResponseUnion].
type IntentResponseUnionRequestDetailsBodyParamsRawData struct {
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

func (r *IntentResponseUnionRequestDetailsBodyParamsRawData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// IntentResponseUnionCurrentResourceData is an implicit subunion of
// [IntentResponseUnion]. IntentResponseUnionCurrentResourceData provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [IntentResponseUnion].
type IntentResponseUnionCurrentResourceData struct {
	ID string `json:"id"`
	// This field is from variant [Wallet].
	AdditionalSigners WalletAdditionalSigner `json:"additional_signers"`
	// This field is from variant [Wallet].
	Address string `json:"address"`
	// This field is from variant [Wallet].
	ChainType WalletChainType `json:"chain_type"`
	CreatedAt float64         `json:"created_at"`
	// This field is from variant [Wallet].
	ExportedAt float64 `json:"exported_at"`
	// This field is from variant [Wallet].
	ImportedAt float64 `json:"imported_at"`
	OwnerID    string  `json:"owner_id"`
	// This field is from variant [Wallet].
	PolicyIDs []string `json:"policy_ids"`
	// This field is from variant [Wallet].
	ArchivedAt             float64 `json:"archived_at"`
	AuthorizationThreshold float64 `json:"authorization_threshold"`
	// This field is from variant [Wallet].
	Automations []AttachedWalletAutomation `json:"automations"`
	// This field is from variant [Wallet].
	Chain CustodialWalletChain `json:"chain"`
	// This field is from variant [Wallet].
	Custody     WalletCustodian `json:"custody"`
	DisplayName string          `json:"display_name"`
	// This field is from variant [Wallet].
	Entity WalletEntity `json:"entity"`
	// This field is from variant [Wallet].
	ExternalID string `json:"external_id"`
	// This field is from variant [Wallet].
	ParentWalletID string `json:"parent_wallet_id"`
	// This field is from variant [Wallet].
	PublicKey string `json:"public_key"`
	Name      string `json:"name"`
	// This field is from variant [Policy].
	Rules []PolicyRuleResponse `json:"rules"`
	// This field is from variant [Policy].
	Version PolicyVersion `json:"version"`
	// This field is from variant [PolicyRuleResponse].
	Action PolicyAction `json:"action"`
	// This field is from variant [PolicyRuleResponse].
	Conditions []PolicyConditionUnionResp `json:"conditions"`
	// This field is from variant [PolicyRuleResponse].
	Method PolicyMethod `json:"method"`
	// This field is from variant [KeyQuorum].
	AuthorizationKeys []AuthorizationKey `json:"authorization_keys"`
	// This field is from variant [KeyQuorum].
	UserIDs []string `json:"user_ids"`
	// This field is from variant [KeyQuorum].
	KeyQuorumIDs []string `json:"key_quorum_ids"`
	// This field is from variant [ConditionSetItem].
	ConditionSetID string `json:"condition_set_id"`
	// This field is from variant [ConditionSetItem].
	Value string `json:"value"`
	JSON  struct {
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
		Name                   respjson.Field
		Rules                  respjson.Field
		Version                respjson.Field
		Action                 respjson.Field
		Conditions             respjson.Field
		Method                 respjson.Field
		AuthorizationKeys      respjson.Field
		UserIDs                respjson.Field
		KeyQuorumIDs           respjson.Field
		ConditionSetID         respjson.Field
		Value                  respjson.Field
		raw                    string
	} `json:"-"`
}

func (r *IntentResponseUnionCurrentResourceData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current status of an intent.
type IntentStatus string

const (
	IntentStatusPending    IntentStatus = "pending"
	IntentStatusProcessing IntentStatus = "processing"
	IntentStatusExecuted   IntentStatus = "executed"
	IntentStatusFailed     IntentStatus = "failed"
	IntentStatusExpired    IntentStatus = "expired"
	IntentStatusRejected   IntentStatus = "rejected"
	IntentStatusDismissed  IntentStatus = "dismissed"
)

// Type of intent.
type IntentType string

const (
	IntentTypeConditionSet     IntentType = "CONDITION_SET"
	IntentTypeConditionSetItem IntentType = "CONDITION_SET_ITEM"
	IntentTypeKeyQuorum        IntentType = "KEY_QUORUM"
	IntentTypePolicy           IntentType = "POLICY"
	IntentTypeRawSign          IntentType = "RAW_SIGN"
	IntentTypeRule             IntentType = "RULE"
	IntentTypeRpc              IntentType = "RPC"
	IntentTypeTransfer         IntentType = "TRANSFER"
	IntentTypeWallet           IntentType = "WALLET"
)

// Response for a key quorum delete intent
type KeyQuorumDeleteIntentResponse struct {
	// Any of "KEY_QUORUM".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for deleting a key quorum via intent.
	RequestDetails KeyQuorumIntentDeleteRequestDetails `json:"request_details" api:"required"`
	// Result of key quorum delete execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A key quorum for authorizing wallet operations.
	CurrentResourceData KeyQuorum `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r KeyQuorumDeleteIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *KeyQuorumDeleteIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Empty request body for a key quorum delete intent.
type KeyQuorumIntentDeleteRequestBody struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KeyQuorumIntentDeleteRequestBody) RawJSON() string { return r.JSON.raw }
func (r *KeyQuorumIntentDeleteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for deleting a key quorum via intent.
type KeyQuorumIntentDeleteRequestDetails struct {
	// Any of "DELETE".
	Method KeyQuorumIntentDeleteRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                    `json:"url" api:"required"`
	// Empty request body for a key quorum delete intent.
	Body KeyQuorumIntentDeleteRequestBody `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		URL         respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KeyQuorumIntentDeleteRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *KeyQuorumIntentDeleteRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KeyQuorumIntentDeleteRequestDetailsMethod string

const (
	KeyQuorumIntentDeleteRequestDetailsMethodDelete KeyQuorumIntentDeleteRequestDetailsMethod = "DELETE"
)

// Request details for a key quorum intent.
type KeyQuorumIntentRequestDetails struct {
	// Request input for updating an existing key quorum. At least one field must be
	// provided.
	Body KeyQuorumUpdateRequestBodyResp `json:"body" api:"required"`
	// Any of "PATCH".
	Method KeyQuorumIntentRequestDetailsMethod `json:"method" api:"required"`
	URL    string                              `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r KeyQuorumIntentRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *KeyQuorumIntentRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type KeyQuorumIntentRequestDetailsMethod string

const (
	KeyQuorumIntentRequestDetailsMethodPatch KeyQuorumIntentRequestDetailsMethod = "PATCH"
)

// KeyQuorumIntentRequestDetailsUnion contains all possible properties and values
// from [KeyQuorumIntentRequestDetails], [KeyQuorumIntentDeleteRequestDetails].
//
// Use the [KeyQuorumIntentRequestDetailsUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type KeyQuorumIntentRequestDetailsUnion struct {
	// This field is a union of [KeyQuorumUpdateRequestBodyResp],
	// [KeyQuorumIntentDeleteRequestBody]
	Body KeyQuorumIntentRequestDetailsUnionBody `json:"body"`
	// Any of "PATCH", "DELETE".
	Method string `json:"method"`
	URL    string `json:"url"`
	JSON   struct {
		Body   respjson.Field
		Method respjson.Field
		URL    respjson.Field
		raw    string
	} `json:"-"`
}

// anyKeyQuorumIntentRequestDetailsUnion is implemented by each variant of
// [KeyQuorumIntentRequestDetailsUnion] to add type safety for the return type of
// [KeyQuorumIntentRequestDetailsUnion.AsAny]
type anyKeyQuorumIntentRequestDetailsUnion interface {
	implKeyQuorumIntentRequestDetailsUnion()
}

func (KeyQuorumIntentRequestDetails) implKeyQuorumIntentRequestDetailsUnion()       {}
func (KeyQuorumIntentDeleteRequestDetails) implKeyQuorumIntentRequestDetailsUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := KeyQuorumIntentRequestDetailsUnion.AsAny().(type) {
//	case privyclient.KeyQuorumIntentRequestDetails:
//	case privyclient.KeyQuorumIntentDeleteRequestDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u KeyQuorumIntentRequestDetailsUnion) AsAny() anyKeyQuorumIntentRequestDetailsUnion {
	switch u.Method {
	case "PATCH":
		return u.AsPatch()
	case "DELETE":
		return u.AsDelete()
	}
	return nil
}

func (u KeyQuorumIntentRequestDetailsUnion) AsPatch() (v KeyQuorumIntentRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u KeyQuorumIntentRequestDetailsUnion) AsDelete() (v KeyQuorumIntentDeleteRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u KeyQuorumIntentRequestDetailsUnion) RawJSON() string { return u.JSON.raw }

func (r *KeyQuorumIntentRequestDetailsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// KeyQuorumIntentRequestDetailsUnionBody is an implicit subunion of
// [KeyQuorumIntentRequestDetailsUnion]. KeyQuorumIntentRequestDetailsUnionBody
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [KeyQuorumIntentRequestDetailsUnion].
type KeyQuorumIntentRequestDetailsUnionBody struct {
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	AuthorizationThreshold int64 `json:"authorization_threshold"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	DisplayName string `json:"display_name"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	KeyQuorumIDs []string `json:"key_quorum_ids"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	PublicKeys []string `json:"public_keys"`
	// This field is from variant [KeyQuorumUpdateRequestBodyResp].
	UserIDs []string `json:"user_ids"`
	JSON    struct {
		AuthorizationThreshold respjson.Field
		DisplayName            respjson.Field
		KeyQuorumIDs           respjson.Field
		PublicKeys             respjson.Field
		UserIDs                respjson.Field
		raw                    string
	} `json:"-"`
}

func (r *KeyQuorumIntentRequestDetailsUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a key quorum intent
type KeyQuorumIntentResponse struct {
	// Any of "KEY_QUORUM".
	IntentType string `json:"intent_type" api:"required"`
	// The original key quorum request. Method is PATCH (update) or DELETE (delete).
	RequestDetails KeyQuorumIntentRequestDetailsUnion `json:"request_details" api:"required"`
	// Result of key quorum execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A key quorum for authorizing wallet operations.
	CurrentResourceData KeyQuorum `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r KeyQuorumIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *KeyQuorumIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a key quorum update intent
type KeyQuorumUpdateIntentResponse struct {
	// Any of "KEY_QUORUM".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for a key quorum intent.
	RequestDetails KeyQuorumIntentRequestDetails `json:"request_details" api:"required"`
	// Result of key quorum update execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A key quorum for authorizing wallet operations.
	CurrentResourceData KeyQuorum `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r KeyQuorumUpdateIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *KeyQuorumUpdateIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a policy delete intent
type PolicyDeleteIntentResponse struct {
	// Any of "POLICY".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for deleting a policy via intent.
	RequestDetails PolicyIntentDeleteRequestDetails `json:"request_details" api:"required"`
	// Result of policy delete execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A policy for controlling wallet operations.
	CurrentResourceData Policy `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r PolicyDeleteIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *PolicyDeleteIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Empty request body for a policy delete intent.
type PolicyIntentDeleteRequestBody struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicyIntentDeleteRequestBody) RawJSON() string { return r.JSON.raw }
func (r *PolicyIntentDeleteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for deleting a policy via intent.
type PolicyIntentDeleteRequestDetails struct {
	// Any of "DELETE".
	Method PolicyIntentDeleteRequestDetailsMethod `json:"method" api:"required"`
	URL    string                                 `json:"url" api:"required"`
	// Empty request body for a policy delete intent.
	Body PolicyIntentDeleteRequestBody `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		URL         respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicyIntentDeleteRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *PolicyIntentDeleteRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PolicyIntentDeleteRequestDetailsMethod string

const (
	PolicyIntentDeleteRequestDetailsMethodDelete PolicyIntentDeleteRequestDetailsMethod = "DELETE"
)

// Request details for a policy intent.
type PolicyIntentRequestDetails struct {
	Body PolicyIntentRequestDetailsBody `json:"body" api:"required"`
	// Any of "PATCH".
	Method PolicyIntentRequestDetailsMethod `json:"method" api:"required"`
	URL    string                           `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicyIntentRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *PolicyIntentRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PolicyIntentRequestDetailsBody struct {
	// Name to assign to the policy, up to 100 characters.
	Name string `json:"name"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnionResp `json:"owner" api:"nullable"`
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID OwnerIDInput                `json:"owner_id" api:"nullable" format:"cuid2"`
	Rules   []PolicyRuleRequestBodyResp `json:"rules"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Owner       respjson.Field
		OwnerID     respjson.Field
		Rules       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PolicyIntentRequestDetailsBody) RawJSON() string { return r.JSON.raw }
func (r *PolicyIntentRequestDetailsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PolicyIntentRequestDetailsMethod string

const (
	PolicyIntentRequestDetailsMethodPatch PolicyIntentRequestDetailsMethod = "PATCH"
)

// PolicyIntentRequestDetailsUnion contains all possible properties and values from
// [PolicyIntentRequestDetails], [PolicyIntentDeleteRequestDetails].
//
// Use the [PolicyIntentRequestDetailsUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PolicyIntentRequestDetailsUnion struct {
	// This field is a union of [PolicyIntentRequestDetailsBody],
	// [PolicyIntentDeleteRequestBody]
	Body PolicyIntentRequestDetailsUnionBody `json:"body"`
	// Any of "PATCH", "DELETE".
	Method string `json:"method"`
	URL    string `json:"url"`
	JSON   struct {
		Body   respjson.Field
		Method respjson.Field
		URL    respjson.Field
		raw    string
	} `json:"-"`
}

// anyPolicyIntentRequestDetailsUnion is implemented by each variant of
// [PolicyIntentRequestDetailsUnion] to add type safety for the return type of
// [PolicyIntentRequestDetailsUnion.AsAny]
type anyPolicyIntentRequestDetailsUnion interface {
	implPolicyIntentRequestDetailsUnion()
}

func (PolicyIntentRequestDetails) implPolicyIntentRequestDetailsUnion()       {}
func (PolicyIntentDeleteRequestDetails) implPolicyIntentRequestDetailsUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PolicyIntentRequestDetailsUnion.AsAny().(type) {
//	case privyclient.PolicyIntentRequestDetails:
//	case privyclient.PolicyIntentDeleteRequestDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PolicyIntentRequestDetailsUnion) AsAny() anyPolicyIntentRequestDetailsUnion {
	switch u.Method {
	case "PATCH":
		return u.AsPatch()
	case "DELETE":
		return u.AsDelete()
	}
	return nil
}

func (u PolicyIntentRequestDetailsUnion) AsPatch() (v PolicyIntentRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PolicyIntentRequestDetailsUnion) AsDelete() (v PolicyIntentDeleteRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PolicyIntentRequestDetailsUnion) RawJSON() string { return u.JSON.raw }

func (r *PolicyIntentRequestDetailsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// PolicyIntentRequestDetailsUnionBody is an implicit subunion of
// [PolicyIntentRequestDetailsUnion]. PolicyIntentRequestDetailsUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [PolicyIntentRequestDetailsUnion].
type PolicyIntentRequestDetailsUnionBody struct {
	// This field is from variant [PolicyIntentRequestDetailsBody].
	Name string `json:"name"`
	// This field is from variant [PolicyIntentRequestDetailsBody].
	Owner OwnerInputUnionResp `json:"owner"`
	// This field is from variant [PolicyIntentRequestDetailsBody].
	OwnerID OwnerIDInput `json:"owner_id"`
	// This field is from variant [PolicyIntentRequestDetailsBody].
	Rules []PolicyRuleRequestBodyResp `json:"rules"`
	JSON  struct {
		Name    respjson.Field
		Owner   respjson.Field
		OwnerID respjson.Field
		Rules   respjson.Field
		raw     string
	} `json:"-"`
}

func (r *PolicyIntentRequestDetailsUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a policy intent
type PolicyIntentResponse struct {
	// Any of "POLICY".
	IntentType string `json:"intent_type" api:"required"`
	// The original policy request. Method is PATCH (update) or DELETE (delete).
	RequestDetails PolicyIntentRequestDetailsUnion `json:"request_details" api:"required"`
	// Result of policy execution (only present if status is 'executed' or 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A policy for controlling wallet operations.
	CurrentResourceData Policy `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r PolicyIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *PolicyIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a policy update intent
type PolicyUpdateIntentResponse struct {
	// Any of "POLICY".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for a policy intent.
	RequestDetails PolicyIntentRequestDetails `json:"request_details" api:"required"`
	// Result of policy update execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A policy for controlling wallet operations.
	CurrentResourceData Policy `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r PolicyUpdateIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *PolicyUpdateIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a raw sign intent
type RawSignIntentResponse struct {
	// Any of "RAW_SIGN".
	IntentType string `json:"intent_type" api:"required"`
	// The original raw sign request that would be sent to the wallet endpoint
	RequestDetails RawSignIntentResponseRequestDetails `json:"request_details" api:"required"`
	// Result of raw sign execution (only present if status is 'executed' or 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A wallet managed by Privy's wallet infrastructure.
	CurrentResourceData Wallet `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r RawSignIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *RawSignIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The original raw sign request that would be sent to the wallet endpoint
type RawSignIntentResponseRequestDetails struct {
	// Provide either `hash` (to sign a pre-computed hash) OR `bytes`, `encoding`, and
	// `hash_function` (to hash and then sign). These options are mutually exclusive.
	Body RawSignInputResp `json:"body" api:"required"`
	// Any of "POST".
	Method string `json:"method" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RawSignIntentResponseRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *RawSignIntentResponseRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for an RPC intent
type RpcIntentResponse struct {
	// Any of "RPC".
	IntentType string `json:"intent_type" api:"required"`
	// The original RPC request that would be sent to the wallet endpoint
	RequestDetails RpcIntentResponseRequestDetails `json:"request_details" api:"required"`
	// Result of RPC execution (only present if status is 'executed' or 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A wallet managed by Privy's wallet infrastructure.
	CurrentResourceData Wallet `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r RpcIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *RpcIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The original RPC request that would be sent to the wallet endpoint
type RpcIntentResponseRequestDetails struct {
	// Request body for wallet RPC operations, discriminated by method.
	Body WalletRpcRequestBodyUnionResp `json:"body" api:"required"`
	// Any of "POST".
	Method string `json:"method" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RpcIntentResponseRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *RpcIntentResponseRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a delete rule intent
type RuleDeleteIntentResponse struct {
	// Any of "RULE".
	IntentType string `json:"intent_type" api:"required"`
	// Request details for deleting a rule via intent.
	RequestDetails RuleIntentDeleteRequestDetails `json:"request_details" api:"required"`
	// Result of rule execution (only present if status is 'executed' or 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A rule that defines the conditions and action to take if the conditions are
	// true.
	CurrentResourceData PolicyRuleResponse `json:"current_resource_data"`
	// A policy for controlling wallet operations.
	Policy Policy `json:"policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		Policy              respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r RuleDeleteIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *RuleDeleteIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for creating a rule via intent.
type RuleIntentCreateRequestDetails struct {
	// The rules that apply to each method the policy covers.
	Body PolicyRuleRequestBodyResp `json:"body" api:"required"`
	// Any of "POST".
	Method RuleIntentCreateRequestDetailsMethod `json:"method" api:"required"`
	URL    string                               `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RuleIntentCreateRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *RuleIntentCreateRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RuleIntentCreateRequestDetailsMethod string

const (
	RuleIntentCreateRequestDetailsMethodPost RuleIntentCreateRequestDetailsMethod = "POST"
)

// Empty request body for a rule delete intent.
type RuleIntentDeleteRequestBody struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RuleIntentDeleteRequestBody) RawJSON() string { return r.JSON.raw }
func (r *RuleIntentDeleteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for deleting a rule via intent.
type RuleIntentDeleteRequestDetails struct {
	// Any of "DELETE".
	Method RuleIntentDeleteRequestDetailsMethod `json:"method" api:"required"`
	URL    string                               `json:"url" api:"required"`
	// Empty request body for a rule delete intent.
	Body RuleIntentDeleteRequestBody `json:"body"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		URL         respjson.Field
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RuleIntentDeleteRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *RuleIntentDeleteRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RuleIntentDeleteRequestDetailsMethod string

const (
	RuleIntentDeleteRequestDetailsMethodDelete RuleIntentDeleteRequestDetailsMethod = "DELETE"
)

// RuleIntentRequestDetailsUnion contains all possible properties and values from
// [RuleIntentCreateRequestDetails], [RuleIntentUpdateRequestDetails],
// [RuleIntentDeleteRequestDetails].
//
// Use the [RuleIntentRequestDetailsUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type RuleIntentRequestDetailsUnion struct {
	// This field is a union of [PolicyRuleRequestBodyResp],
	// [RuleIntentDeleteRequestBody]
	Body RuleIntentRequestDetailsUnionBody `json:"body"`
	// Any of "POST", "PATCH", "DELETE".
	Method string `json:"method"`
	URL    string `json:"url"`
	JSON   struct {
		Body   respjson.Field
		Method respjson.Field
		URL    respjson.Field
		raw    string
	} `json:"-"`
}

// anyRuleIntentRequestDetails is implemented by each variant of
// [RuleIntentRequestDetailsUnion] to add type safety for the return type of
// [RuleIntentRequestDetailsUnion.AsAny]
type anyRuleIntentRequestDetails interface {
	implRuleIntentRequestDetailsUnion()
}

func (RuleIntentCreateRequestDetails) implRuleIntentRequestDetailsUnion() {}
func (RuleIntentUpdateRequestDetails) implRuleIntentRequestDetailsUnion() {}
func (RuleIntentDeleteRequestDetails) implRuleIntentRequestDetailsUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := RuleIntentRequestDetailsUnion.AsAny().(type) {
//	case privyclient.RuleIntentCreateRequestDetails:
//	case privyclient.RuleIntentUpdateRequestDetails:
//	case privyclient.RuleIntentDeleteRequestDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u RuleIntentRequestDetailsUnion) AsAny() anyRuleIntentRequestDetails {
	switch u.Method {
	case "POST":
		return u.AsPost()
	case "PATCH":
		return u.AsPatch()
	case "DELETE":
		return u.AsDelete()
	}
	return nil
}

func (u RuleIntentRequestDetailsUnion) AsPost() (v RuleIntentCreateRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u RuleIntentRequestDetailsUnion) AsPatch() (v RuleIntentUpdateRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u RuleIntentRequestDetailsUnion) AsDelete() (v RuleIntentDeleteRequestDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u RuleIntentRequestDetailsUnion) RawJSON() string { return u.JSON.raw }

func (r *RuleIntentRequestDetailsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// RuleIntentRequestDetailsUnionBody is an implicit subunion of
// [RuleIntentRequestDetailsUnion]. RuleIntentRequestDetailsUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [RuleIntentRequestDetailsUnion].
type RuleIntentRequestDetailsUnionBody struct {
	// This field is from variant [PolicyRuleRequestBodyResp].
	Action PolicyAction `json:"action"`
	// This field is from variant [PolicyRuleRequestBodyResp].
	Conditions []PolicyConditionUnionResp `json:"conditions"`
	// This field is from variant [PolicyRuleRequestBodyResp].
	Method PolicyMethod `json:"method"`
	// This field is from variant [PolicyRuleRequestBodyResp].
	Name string `json:"name"`
	JSON struct {
		Action     respjson.Field
		Conditions respjson.Field
		Method     respjson.Field
		Name       respjson.Field
		raw        string
	} `json:"-"`
}

func (r *RuleIntentRequestDetailsUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a rule intent
type RuleIntentResponse struct {
	// Any of "RULE".
	IntentType string `json:"intent_type" api:"required"`
	// The original rule request. Method is POST (create), PATCH (update), or DELETE
	// (delete)
	RequestDetails RuleIntentRequestDetailsUnion `json:"request_details" api:"required"`
	// Result of rule execution (only present if status is 'executed' or 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A rule that defines the conditions and action to take if the conditions are
	// true.
	CurrentResourceData PolicyRuleResponse `json:"current_resource_data"`
	// A policy for controlling wallet operations.
	Policy Policy `json:"policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		Policy              respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r RuleIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *RuleIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request details for updating a rule via intent.
type RuleIntentUpdateRequestDetails struct {
	// The rules that apply to each method the policy covers.
	Body PolicyRuleRequestBodyResp `json:"body" api:"required"`
	// Any of "PATCH".
	Method RuleIntentUpdateRequestDetailsMethod `json:"method" api:"required"`
	URL    string                               `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RuleIntentUpdateRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *RuleIntentUpdateRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RuleIntentUpdateRequestDetailsMethod string

const (
	RuleIntentUpdateRequestDetailsMethodPatch RuleIntentUpdateRequestDetailsMethod = "PATCH"
)

// Response for a create or update rule intent
type RuleMutateIntentResponse struct {
	// Any of "RULE".
	IntentType string `json:"intent_type" api:"required"`
	// The original rule request. Method is POST (create), PATCH (update), or DELETE
	// (delete)
	RequestDetails RuleIntentRequestDetailsUnion `json:"request_details" api:"required"`
	// Result of rule execution (only present if status is 'executed' or 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A rule that defines the conditions and action to take if the conditions are
	// true.
	CurrentResourceData PolicyRuleResponse `json:"current_resource_data"`
	// A policy for controlling wallet operations.
	Policy Policy `json:"policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		Policy              respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r RuleMutateIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *RuleMutateIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a transfer intent
type TransferIntentResponse struct {
	// Any of "TRANSFER".
	IntentType string `json:"intent_type" api:"required"`
	// The original transfer request that would be sent to the wallet transfer endpoint
	RequestDetails TransferIntentResponseRequestDetails `json:"request_details" api:"required"`
	// Result of transfer execution (only present if intent status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A wallet managed by Privy's wallet infrastructure.
	CurrentResourceData Wallet `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r TransferIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *TransferIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The original transfer request that would be sent to the wallet transfer endpoint
type TransferIntentResponseRequestDetails struct {
	// Request body for initiating a sponsored token transfer from an embedded wallet.
	Body TransferRequestBodyResp `json:"body" api:"required"`
	// Any of "POST".
	Method string `json:"method" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransferIntentResponseRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *TransferIntentResponseRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a wallet intent
type WalletIntentResponse struct {
	// Any of "WALLET".
	IntentType string `json:"intent_type" api:"required"`
	// The original wallet update request that would be sent to the wallet endpoint
	RequestDetails WalletIntentResponseRequestDetails `json:"request_details" api:"required"`
	// Result of wallet update execution (only present if status is 'executed' or
	// 'failed')
	ActionResult BaseActionResult `json:"action_result"`
	// A wallet managed by Privy's wallet infrastructure.
	CurrentResourceData Wallet `json:"current_resource_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntentType          respjson.Field
		RequestDetails      respjson.Field
		ActionResult        respjson.Field
		CurrentResourceData respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
	BaseIntentResponse
}

// Returns the unmodified JSON received from the API
func (r WalletIntentResponse) RawJSON() string { return r.JSON.raw }
func (r *WalletIntentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The original wallet update request that would be sent to the wallet endpoint
type WalletIntentResponseRequestDetails struct {
	// Request body for updating a wallet. `owner` and `owner_id` are mutually
	// exclusive.
	Body WalletUpdateRequestBodyResp `json:"body" api:"required"`
	// Any of "PATCH".
	Method string `json:"method" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WalletIntentResponseRequestDetails) RawJSON() string { return r.JSON.raw }
func (r *WalletIntentResponseRequestDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentListParams struct {
	// Filter by creator user ID. For user-token requests, Privy uses the authenticated
	// user ID to scope intent visibility. This filter only narrows that scoped result.
	CreatedByID param.Opt[string] `query:"created_by_id,omitzero" json:"-"`
	// Cursor returned by the previous page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	Limit  param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	// Filter by a user whose approval is still pending. For user-token requests, Privy
	// uses the authenticated user ID to scope intent visibility. This filter only
	// narrows that scoped result.
	PendingMemberID param.Opt[string] `query:"pending_member_id,omitzero" json:"-"`
	ResourceID      param.Opt[string] `query:"resource_id,omitzero" json:"-"`
	// Any of "true", "false".
	CurrentUserHasSigned IntentListParamsCurrentUserHasSigned `query:"current_user_has_signed,omitzero" json:"-"`
	// Type of intent.
	IntentType IntentType `query:"intent_type,omitzero" json:"-"`
	// Any of "created_at_desc", "expires_at_asc", "updated_at_desc".
	SortBy IntentListParamsSortBy `query:"sort_by,omitzero" json:"-"`
	// Current status of an intent.
	//
	// Any of "pending", "processing", "executed", "failed", "expired", "rejected",
	// "dismissed".
	Status IntentStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IntentListParams]'s query parameters as `url.Values`.
func (r IntentListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type IntentListParamsCurrentUserHasSigned string

const (
	IntentListParamsCurrentUserHasSignedTrue  IntentListParamsCurrentUserHasSigned = "true"
	IntentListParamsCurrentUserHasSignedFalse IntentListParamsCurrentUserHasSigned = "false"
)

type IntentListParamsSortBy string

const (
	IntentListParamsSortByCreatedAtDesc IntentListParamsSortBy = "created_at_desc"
	IntentListParamsSortByExpiresAtAsc  IntentListParamsSortBy = "expires_at_asc"
	IntentListParamsSortByUpdatedAtDesc IntentListParamsSortBy = "updated_at_desc"
)

type IntentAuthorizeParams struct {
	// Request body for authorizing an intent.
	IntentAuthorizeInput IntentAuthorizeInput
	paramObj
}

func (r IntentAuthorizeParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.IntentAuthorizeInput)
}
func (r *IntentAuthorizeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentNewConditionSetItemsParams struct {
	// Array of values to add to the condition set. Maximum 100 items per request.
	ConditionSetItemsRequestBody ConditionSetItemsRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentNewConditionSetItemsParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.ConditionSetItemsRequestBody)
}
func (r *IntentNewConditionSetItemsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentNewPolicyRuleParams struct {
	// The rules that apply to each method the policy covers.
	PolicyRuleRequestBody PolicyRuleRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentNewPolicyRuleParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.PolicyRuleRequestBody)
}
func (r *IntentNewPolicyRuleParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentDeleteConditionSetParams struct {
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

type IntentDeleteConditionSetItemParams struct {
	ConditionSetID string `path:"condition_set_id" api:"required" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

type IntentDeleteKeyQuorumParams struct {
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

type IntentDeletePolicyParams struct {
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

type IntentDeletePolicyRuleParams struct {
	// ID of the policy.
	PolicyID string `path:"policy_id" api:"required" json:"-"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

type IntentRawSignParams struct {
	// Provide either `hash` (to sign a pre-computed hash) OR `bytes`, `encoding`, and
	// `hash_function` (to hash and then sign). These options are mutually exclusive.
	RawSignInput RawSignInput
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentRawSignParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.RawSignInput)
}
func (r *IntentRawSignParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentRpcParams struct {
	// Request body for wallet RPC operations, discriminated by method.
	WalletRpcRequestBody WalletRpcRequestBodyUnion
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentRpcParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletRpcRequestBody)
}
func (r *IntentRpcParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentTransferParams struct {
	// Request body for initiating a sponsored token transfer from an embedded wallet.
	TransferRequestBody TransferRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentTransferParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.TransferRequestBody)
}
func (r *IntentTransferParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentUpdateConditionSetItemParams struct {
	ConditionSetID string `path:"condition_set_id" api:"required" json:"-"`
	// Fields to update on a condition set item; at least one is required.
	UpdateConditionSetItemRequestBody UpdateConditionSetItemRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentUpdateConditionSetItemParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.UpdateConditionSetItemRequestBody)
}
func (r *IntentUpdateConditionSetItemParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentUpdateConditionSetItemsParams struct {
	// Array of values to add to the condition set. Maximum 100 items per request.
	ConditionSetItemsRequestBody ConditionSetItemsRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentUpdateConditionSetItemsParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.ConditionSetItemsRequestBody)
}
func (r *IntentUpdateConditionSetItemsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentUpdateKeyQuorumParams struct {
	// Request input for updating an existing key quorum. At least one field must be
	// provided.
	KeyQuorumUpdateRequestBody KeyQuorumUpdateRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentUpdateKeyQuorumParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.KeyQuorumUpdateRequestBody)
}
func (r *IntentUpdateKeyQuorumParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentUpdatePolicyParams struct {
	// The key quorum ID to set as the owner of the resource. If you provide this, do
	// not specify an owner.
	OwnerID param.Opt[OwnerIDInput] `json:"owner_id,omitzero" format:"cuid2"`
	// Name to assign to the policy, up to 100 characters.
	Name param.Opt[string] `json:"name,omitzero"`
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	// The owner of the resource, specified as a Privy user ID, a P-256 public key, or
	// null to remove the current owner.
	Owner OwnerInputUnion         `json:"owner,omitzero"`
	Rules []PolicyRuleRequestBody `json:"rules,omitzero"`
	paramObj
}

func (r IntentUpdatePolicyParams) MarshalJSON() (data []byte, err error) {
	type shadow IntentUpdatePolicyParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IntentUpdatePolicyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentUpdatePolicyRuleParams struct {
	// ID of the policy.
	PolicyID string `path:"policy_id" api:"required" json:"-"`
	// The rules that apply to each method the policy covers.
	PolicyRuleRequestBody PolicyRuleRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentUpdatePolicyRuleParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.PolicyRuleRequestBody)
}
func (r *IntentUpdatePolicyRuleParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IntentUpdateWalletParams struct {
	// Request body for updating a wallet. `owner` and `owner_id` are mutually
	// exclusive.
	WalletUpdateRequestBody WalletUpdateRequestBody
	// Request expiry. Value is a Unix timestamp in milliseconds representing the
	// deadline by which the request must be processed.
	PrivyRequestExpiry param.Opt[string] `header:"privy-request-expiry,omitzero" json:"-"`
	paramObj
}

func (r IntentUpdateWalletParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.WalletUpdateRequestBody)
}
func (r *IntentUpdateWalletParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
