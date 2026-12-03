// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package privyclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/privy-io/go-sdk/internal/apijson"
	"github.com/privy-io/go-sdk/internal/apiquery"
	"github.com/privy-io/go-sdk/internal/requestconfig"
	"github.com/privy-io/go-sdk/option"
	"github.com/privy-io/go-sdk/packages/param"
	"github.com/privy-io/go-sdk/packages/respjson"
)

// Operations related to app settings and allowlist management
//
// AppService contains methods and other services that help with interacting with
// the Privy API API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAppService] method instead.
type AppService struct {
	options []option.RequestOption
	// Operations related to app settings and allowlist management
	Allowlist AppAllowlistService
	// Operations related to app settings and allowlist management
	Denylist AppDenylistService
}

// NewAppService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAppService(opts ...option.RequestOption) (r AppService) {
	r = AppService{}
	r.options = opts
	r.Allowlist = NewAppAllowlistService(opts...)
	r.Denylist = NewAppDenylistService(opts...)
	return
}

// Get the settings and configuration for an app.
func (r *AppService) Get(ctx context.Context, appID string, opts ...option.RequestOption) (res *AppResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/apps/%s", url.PathEscape(appID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Get aggregated Privy gas credits charged for a set of wallets over a time range.
// Maximum 100 wallet IDs and 30-day range per request.
func (r *AppService) GetGasSpend(ctx context.Context, query AppGetGasSpendParams, opts ...option.RequestOption) (res *GasSpendResponseBody, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v1/apps/gas_spend"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Get the test accounts and credentials for an app.
func (r *AppService) GetTestCredentials(ctx context.Context, appID string, opts ...option.RequestOption) (res *TestAccountsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if appID == "" {
		err = errors.New("missing required app_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/apps/%s/test_credentials", url.PathEscape(appID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Confirmation response for deleting an allowlist entry.
type AllowlistDeletionResponse struct {
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowlistDeletionResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowlistDeletionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An allowlist entry for an app.
type AllowlistEntry struct {
	ID         string  `json:"id" api:"required"`
	AcceptedAt float64 `json:"acceptedAt" api:"required"`
	AppID      string  `json:"appId" api:"required"`
	Type       string  `json:"type" api:"required"`
	Value      string  `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AcceptedAt  respjson.Field
		AppID       respjson.Field
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowlistEntry) RawJSON() string { return r.JSON.raw }
func (r *AllowlistEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for the allowlist error page shown to users not on the allowlist.
type AppAllowlistConfig struct {
	CtaLink     string `json:"cta_link" api:"required"`
	CtaText     string `json:"cta_text" api:"required"`
	ErrorDetail string `json:"error_detail" api:"required"`
	ErrorTitle  string `json:"error_title" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CtaLink     respjson.Field
		CtaText     respjson.Field
		ErrorDetail respjson.Field
		ErrorTitle  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AppAllowlistConfig) RawJSON() string { return r.JSON.raw }
func (r *AppAllowlistConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A custom OAuth provider configured for an app.
type AppCustomOAuthProvider struct {
	Enabled bool `json:"enabled" api:"required"`
	// The ID of a custom OAuth provider, set up for this app. Must start with
	// "custom:".
	Provider            CustomOAuthProviderID `json:"provider" api:"required"`
	ProviderDisplayName string                `json:"provider_display_name" api:"required"`
	ProviderIconURL     string                `json:"provider_icon_url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled             respjson.Field
		Provider            respjson.Field
		ProviderDisplayName respjson.Field
		ProviderIconURL     respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AppCustomOAuthProvider) RawJSON() string { return r.JSON.raw }
func (r *AppCustomOAuthProvider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response for getting an app.
type AppResponse struct {
	ID                         string   `json:"id" api:"required"`
	AccentColor                string   `json:"accent_color" api:"required"`
	AllowedDomains             []string `json:"allowed_domains" api:"required"`
	AllowedNativeAppIDs        []string `json:"allowed_native_app_ids" api:"required"`
	AllowedNativeAppURLSchemes []string `json:"allowed_native_app_url_schemes" api:"required"`
	// Configuration for the allowlist error page shown to users not on the allowlist.
	AllowlistConfig      AppAllowlistConfig       `json:"allowlist_config" api:"required"`
	AllowlistEnabled     bool                     `json:"allowlist_enabled" api:"required"`
	AppleOAuth           bool                     `json:"apple_oauth" api:"required"`
	CaptchaEnabled       bool                     `json:"captcha_enabled" api:"required"`
	CustomAPIURL         string                   `json:"custom_api_url" api:"required"`
	CustomJwtAuth        bool                     `json:"custom_jwt_auth" api:"required"`
	CustomOAuthProviders []AppCustomOAuthProvider `json:"custom_oauth_providers" api:"required"`
	// Indicates that this response contains only publicly accessible data, not a
	// privileged resource
	//
	// Any of "public".
	DataClassification AppResponseDataClassification `json:"data_classification" api:"required"`
	DisablePlusEmails  bool                          `json:"disable_plus_emails" api:"required"`
	DiscordOAuth       bool                          `json:"discord_oauth" api:"required"`
	EmailAuth          bool                          `json:"email_auth" api:"required"`
	// Configuration for embedded wallets including the mode.
	EmbeddedWalletConfig EmbeddedWalletConfigSchema `json:"embedded_wallet_config" api:"required"`
	// The captcha provider enabled for an app.
	//
	// Any of "turnstile", "hcaptcha".
	EnabledCaptchaProvider          CaptchaProvider `json:"enabled_captcha_provider" api:"required"`
	EnforceWalletUis                bool            `json:"enforce_wallet_uis" api:"required"`
	ExternalWalletsForSignupEnabled bool            `json:"external_wallets_for_signup_enabled" api:"required"`
	FarcasterAuth                   bool            `json:"farcaster_auth" api:"required"`
	FarcasterLinkWalletsEnabled     bool            `json:"farcaster_link_wallets_enabled" api:"required"`
	FiatOnRampEnabled               bool            `json:"fiat_on_ramp_enabled" api:"required"`
	GitHubOAuth                     bool            `json:"github_oauth" api:"required"`
	GoogleOAuth                     bool            `json:"google_oauth" api:"required"`
	GuestAuth                       bool            `json:"guest_auth" api:"required"`
	IconURL                         string          `json:"icon_url" api:"required"`
	InstagramOAuth                  bool            `json:"instagram_oauth" api:"required"`
	LegacyWalletUiConfig            bool            `json:"legacy_wallet_ui_config" api:"required"`
	// The legal name of the company that operates the app.
	LegalName                string      `json:"legal_name" api:"required"`
	LineOAuth                bool        `json:"line_oauth" api:"required"`
	LinkedinOAuth            bool        `json:"linkedin_oauth" api:"required"`
	LogoURL                  string      `json:"logo_url" api:"required"`
	MaxLinkedWalletsPerUser  float64     `json:"max_linked_wallets_per_user" api:"required"`
	MergeAccountsByEmail     bool        `json:"merge_accounts_by_email" api:"required"`
	MfaMethods               []MfaMethod `json:"mfa_methods" api:"required"`
	Name                     string      `json:"name" api:"required"`
	PasskeyAuth              bool        `json:"passkey_auth" api:"required"`
	PasskeysForSignupEnabled bool        `json:"passkeys_for_signup_enabled" api:"required"`
	PrivacyPolicyURL         string      `json:"privacy_policy_url" api:"required"`
	RequireUsersAcceptTerms  bool        `json:"require_users_accept_terms" api:"required"`
	ShowWalletLoginFirst     bool        `json:"show_wallet_login_first" api:"required"`
	// The configuration object for smart wallets.
	SmartWalletConfig           SmartWalletConfigurationUnion `json:"smart_wallet_config" api:"required"`
	SMSAuth                     bool                          `json:"sms_auth" api:"required"`
	SolanaWalletAuth            bool                          `json:"solana_wallet_auth" api:"required"`
	SpotifyOAuth                bool                          `json:"spotify_oauth" api:"required"`
	TelegramAuth                bool                          `json:"telegram_auth" api:"required"`
	TelegramOAuth               bool                          `json:"telegram_oauth" api:"required"`
	TermsAndConditionsURL       string                        `json:"terms_and_conditions_url" api:"required"`
	Theme                       string                        `json:"theme" api:"required"`
	TiktokOAuth                 bool                          `json:"tiktok_oauth" api:"required"`
	TwitchOAuth                 bool                          `json:"twitch_oauth" api:"required"`
	TwitterOAuth                bool                          `json:"twitter_oauth" api:"required"`
	TwitterOAuthOnMobileEnabled bool                          `json:"twitter_oauth_on_mobile_enabled" api:"required"`
	VerificationKey             string                        `json:"verification_key" api:"required"`
	WalletAuth                  bool                          `json:"wallet_auth" api:"required"`
	WalletConnectCloudProjectID string                        `json:"wallet_connect_cloud_project_id" api:"required"`
	WhatsappEnabled             bool                          `json:"whatsapp_enabled" api:"required"`
	CaptchaSiteKey              string                        `json:"captcha_site_key"`
	// Configuration for funding and on-ramp options.
	FundingConfig FundingConfigResponseSchema `json:"funding_config"`
	// How the app enforces multi-factor authentication for wallet operations.
	MfaEnforcementMode TransactionMfaEnforcementMode `json:"mfa_enforcement_mode"`
	// Configuration for Telegram authentication.
	TelegramAuthConfig          TelegramAuthConfigSchema `json:"telegram_auth_config"`
	TelegramSeamlessAuthEnabled bool                     `json:"telegram_seamless_auth_enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                              respjson.Field
		AccentColor                     respjson.Field
		AllowedDomains                  respjson.Field
		AllowedNativeAppIDs             respjson.Field
		AllowedNativeAppURLSchemes      respjson.Field
		AllowlistConfig                 respjson.Field
		AllowlistEnabled                respjson.Field
		AppleOAuth                      respjson.Field
		CaptchaEnabled                  respjson.Field
		CustomAPIURL                    respjson.Field
		CustomJwtAuth                   respjson.Field
		CustomOAuthProviders            respjson.Field
		DataClassification              respjson.Field
		DisablePlusEmails               respjson.Field
		DiscordOAuth                    respjson.Field
		EmailAuth                       respjson.Field
		EmbeddedWalletConfig            respjson.Field
		EnabledCaptchaProvider          respjson.Field
		EnforceWalletUis                respjson.Field
		ExternalWalletsForSignupEnabled respjson.Field
		FarcasterAuth                   respjson.Field
		FarcasterLinkWalletsEnabled     respjson.Field
		FiatOnRampEnabled               respjson.Field
		GitHubOAuth                     respjson.Field
		GoogleOAuth                     respjson.Field
		GuestAuth                       respjson.Field
		IconURL                         respjson.Field
		InstagramOAuth                  respjson.Field
		LegacyWalletUiConfig            respjson.Field
		LegalName                       respjson.Field
		LineOAuth                       respjson.Field
		LinkedinOAuth                   respjson.Field
		LogoURL                         respjson.Field
		MaxLinkedWalletsPerUser         respjson.Field
		MergeAccountsByEmail            respjson.Field
		MfaMethods                      respjson.Field
		Name                            respjson.Field
		PasskeyAuth                     respjson.Field
		PasskeysForSignupEnabled        respjson.Field
		PrivacyPolicyURL                respjson.Field
		RequireUsersAcceptTerms         respjson.Field
		ShowWalletLoginFirst            respjson.Field
		SmartWalletConfig               respjson.Field
		SMSAuth                         respjson.Field
		SolanaWalletAuth                respjson.Field
		SpotifyOAuth                    respjson.Field
		TelegramAuth                    respjson.Field
		TelegramOAuth                   respjson.Field
		TermsAndConditionsURL           respjson.Field
		Theme                           respjson.Field
		TiktokOAuth                     respjson.Field
		TwitchOAuth                     respjson.Field
		TwitterOAuth                    respjson.Field
		TwitterOAuthOnMobileEnabled     respjson.Field
		VerificationKey                 respjson.Field
		WalletAuth                      respjson.Field
		WalletConnectCloudProjectID     respjson.Field
		WhatsappEnabled                 respjson.Field
		CaptchaSiteKey                  respjson.Field
		FundingConfig                   respjson.Field
		MfaEnforcementMode              respjson.Field
		TelegramAuthConfig              respjson.Field
		TelegramSeamlessAuthEnabled     respjson.Field
		ExtraFields                     map[string]respjson.Field
		raw                             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AppResponse) RawJSON() string { return r.JSON.raw }
func (r *AppResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates that this response contains only publicly accessible data, not a
// privileged resource
type AppResponseDataClassification string

const (
	AppResponseDataClassificationPublic AppResponseDataClassification = "public"
)

type Caip2 = string

// The captcha provider enabled for an app.
type CaptchaProvider string

const (
	CaptchaProviderTurnstile CaptchaProvider = "turnstile"
	CaptchaProviderHcaptcha  CaptchaProvider = "hcaptcha"
)

// A crypto currency identified by a CAIP-2 chain ID and optional asset.
type Currency struct {
	// A valid CAIP-2 chain ID (e.g. 'eip155:4217' for Tempo, 'eip155:1' for Ethereum).
	Chain Caip2 `json:"chain" api:"required"`
	// A currency asset type.
	//
	// Any of "native-currency", "USDC".
	Asset CurrencyAsset `json:"asset"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chain       respjson.Field
		Asset       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Currency) RawJSON() string { return r.JSON.raw }
func (r *Currency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A currency asset type.
type CurrencyAsset string

const (
	CurrencyAssetNativeCurrency CurrencyAsset = "native-currency"
	CurrencyAssetUsdc           CurrencyAsset = "USDC"
)

// Denylist input for an email domain, which blocks every email address on the
// domain.
//
// The properties Type, Value are required.
type DenylistEmailDomainInput struct {
	// Any of "emailDomain".
	Type DenylistEmailDomainInputType `json:"type,omitzero" api:"required"`
	// An email domain.
	Value EmailDomain `json:"value" api:"required"`
	paramObj
}

func (r DenylistEmailDomainInput) MarshalJSON() (data []byte, err error) {
	type shadow DenylistEmailDomainInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DenylistEmailDomainInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DenylistEmailDomainInputType string

const (
	DenylistEmailDomainInputTypeEmailDomain DenylistEmailDomainInputType = "emailDomain"
)

// Denylist input for an email address, which also blocks its `+` and `.` variants.
//
// The properties Type, Value are required.
type DenylistEmailInput struct {
	// Any of "email".
	Type  DenylistEmailInputType `json:"type,omitzero" api:"required"`
	Value string                 `json:"value" api:"required" format:"email"`
	paramObj
}

func (r DenylistEmailInput) MarshalJSON() (data []byte, err error) {
	type shadow DenylistEmailInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DenylistEmailInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DenylistEmailInputType string

const (
	DenylistEmailInputTypeEmail DenylistEmailInputType = "email"
)

// A denylist entry for an app.
type DenylistEntry struct {
	// The ID of the denylist entry.
	ID string `json:"id" api:"required"`
	// The type of identifier a denylist rule blocks.
	RuleType DenylistRuleType `json:"rule_type" api:"required"`
	// The blocked identifier.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		RuleType    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DenylistEntry) RawJSON() string { return r.JSON.raw }
func (r *DenylistEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func DenylistEntryCreateRequestBodyOfEmail(value string) DenylistEntryCreateRequestBodyUnion {
	var email DenylistEmailInput
	email.Value = value
	return DenylistEntryCreateRequestBodyUnion{OfEmail: &email}
}

func DenylistEntryCreateRequestBodyOfEmailDomain(value EmailDomain) DenylistEntryCreateRequestBodyUnion {
	var emailDomain DenylistEmailDomainInput
	emailDomain.Value = value
	return DenylistEntryCreateRequestBodyUnion{OfEmailDomain: &emailDomain}
}

func DenylistEntryCreateRequestBodyOfPhone(value string) DenylistEntryCreateRequestBodyUnion {
	var phone DenylistPhoneInput
	phone.Value = value
	return DenylistEntryCreateRequestBodyUnion{OfPhone: &phone}
}

func DenylistEntryCreateRequestBodyOfEthereumAddress(value string) DenylistEntryCreateRequestBodyUnion {
	var ethereumAddress DenylistEthereumAddressInput
	ethereumAddress.Value = value
	return DenylistEntryCreateRequestBodyUnion{OfEthereumAddress: &ethereumAddress}
}

func DenylistEntryCreateRequestBodyOfSolanaAddress(value string) DenylistEntryCreateRequestBodyUnion {
	var solanaAddress DenylistSolanaAddressInput
	solanaAddress.Value = value
	return DenylistEntryCreateRequestBodyUnion{OfSolanaAddress: &solanaAddress}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type DenylistEntryCreateRequestBodyUnion struct {
	OfEmail           *DenylistEmailInput           `json:",omitzero,inline"`
	OfEmailDomain     *DenylistEmailDomainInput     `json:",omitzero,inline"`
	OfPhone           *DenylistPhoneInput           `json:",omitzero,inline"`
	OfEthereumAddress *DenylistEthereumAddressInput `json:",omitzero,inline"`
	OfSolanaAddress   *DenylistSolanaAddressInput   `json:",omitzero,inline"`
	paramUnion
}

func (u DenylistEntryCreateRequestBodyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfEmail,
		u.OfEmailDomain,
		u.OfPhone,
		u.OfEthereumAddress,
		u.OfSolanaAddress)
}
func (u *DenylistEntryCreateRequestBodyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[DenylistEntryCreateRequestBodyUnion](
		"type",
		apijson.Discriminator[DenylistEmailInput]("email"),
		apijson.Discriminator[DenylistEmailDomainInput]("emailDomain"),
		apijson.Discriminator[DenylistPhoneInput]("phone"),
		apijson.Discriminator[DenylistEthereumAddressInput]("ethereumAddress"),
		apijson.Discriminator[DenylistSolanaAddressInput]("solanaAddress"),
	)
}

// Input for removing a denylist entry.
//
// The property ID is required.
type DenylistEntryDeleteRequestBody struct {
	// The ID of the denylist entry to remove.
	ID string `json:"id" api:"required"`
	paramObj
}

func (r DenylistEntryDeleteRequestBody) MarshalJSON() (data []byte, err error) {
	type shadow DenylistEntryDeleteRequestBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DenylistEntryDeleteRequestBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Denylist input for an Ethereum wallet address, which blocks SIWE logins.
//
// The properties Type, Value are required.
type DenylistEthereumAddressInput struct {
	// Any of "ethereumAddress".
	Type  DenylistEthereumAddressInputType `json:"type,omitzero" api:"required"`
	Value string                           `json:"value" api:"required"`
	paramObj
}

func (r DenylistEthereumAddressInput) MarshalJSON() (data []byte, err error) {
	type shadow DenylistEthereumAddressInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DenylistEthereumAddressInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DenylistEthereumAddressInputType string

const (
	DenylistEthereumAddressInputTypeEthereumAddress DenylistEthereumAddressInputType = "ethereumAddress"
)

// A page of denylist entries for an app.
type DenylistListResponse struct {
	// Denylist entries in this page.
	Data []DenylistEntry `json:"data" api:"required"`
	// Cursor for the next page, which is null only when this page is empty, so keep
	// paging until `data` is empty.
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
func (r DenylistListResponse) RawJSON() string { return r.JSON.raw }
func (r *DenylistListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Denylist input for a phone number.
//
// The properties Type, Value are required.
type DenylistPhoneInput struct {
	// Any of "phone".
	Type  DenylistPhoneInputType `json:"type,omitzero" api:"required"`
	Value string                 `json:"value" api:"required"`
	paramObj
}

func (r DenylistPhoneInput) MarshalJSON() (data []byte, err error) {
	type shadow DenylistPhoneInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DenylistPhoneInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DenylistPhoneInputType string

const (
	DenylistPhoneInputTypePhone DenylistPhoneInputType = "phone"
)

// The type of identifier a denylist rule blocks.
type DenylistRuleType string

const (
	DenylistRuleTypeEmail           DenylistRuleType = "email"
	DenylistRuleTypeEmailDomain     DenylistRuleType = "emailDomain"
	DenylistRuleTypePhone           DenylistRuleType = "phone"
	DenylistRuleTypeEthereumAddress DenylistRuleType = "ethereumAddress"
	DenylistRuleTypeSolanaAddress   DenylistRuleType = "solanaAddress"
)

// Denylist input for a Solana wallet address, which blocks SIWS logins.
//
// The properties Type, Value are required.
type DenylistSolanaAddressInput struct {
	// Any of "solanaAddress".
	Type  DenylistSolanaAddressInputType `json:"type,omitzero" api:"required"`
	Value string                         `json:"value" api:"required"`
	paramObj
}

func (r DenylistSolanaAddressInput) MarshalJSON() (data []byte, err error) {
	type shadow DenylistSolanaAddressInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DenylistSolanaAddressInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DenylistSolanaAddressInputType string

const (
	DenylistSolanaAddressInputTypeSolanaAddress DenylistSolanaAddressInputType = "solanaAddress"
)

type EmailDomain = string

// Allowlist invite input for an email domain.
//
// The properties Type, Value are required.
type EmailDomainInviteInput struct {
	// Any of "emailDomain".
	Type EmailDomainInviteInputType `json:"type,omitzero" api:"required"`
	// An email domain.
	Value EmailDomain `json:"value" api:"required"`
	paramObj
}

func (r EmailDomainInviteInput) MarshalJSON() (data []byte, err error) {
	type shadow EmailDomainInviteInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EmailDomainInviteInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EmailDomainInviteInputType string

const (
	EmailDomainInviteInputTypeEmailDomain EmailDomainInviteInputType = "emailDomain"
)

// Allowlist invite input for an email address.
//
// The properties Type, Value are required.
type EmailInviteInput struct {
	// Any of "email".
	Type  EmailInviteInputType `json:"type,omitzero" api:"required"`
	Value string               `json:"value" api:"required" format:"email"`
	paramObj
}

func (r EmailInviteInput) MarshalJSON() (data []byte, err error) {
	type shadow EmailInviteInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EmailInviteInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EmailInviteInputType string

const (
	EmailInviteInputTypeEmail EmailInviteInputType = "email"
)

// Chain-specific configuration for embedded wallets.
type EmbeddedWalletChainConfig struct {
	// Whether to create embedded wallets on login.
	//
	// Any of "users-without-wallets", "all-users", "off".
	CreateOnLogin EmbeddedWalletCreateOnLogin `json:"create_on_login" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreateOnLogin respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EmbeddedWalletChainConfig) RawJSON() string { return r.JSON.raw }
func (r *EmbeddedWalletChainConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for embedded wallets including the mode.
type EmbeddedWalletConfigSchema struct {
	// The mode for embedded wallets.
	//
	// Any of "legacy-embedded-wallets-only", "user-controlled-server-wallets-only".
	Mode EmbeddedWalletMode `json:"mode" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mode        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	EmbeddedWalletInputSchema
}

// Returns the unmodified JSON received from the API
func (r EmbeddedWalletConfigSchema) RawJSON() string { return r.JSON.raw }
func (r *EmbeddedWalletConfigSchema) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether to create embedded wallets on login.
type EmbeddedWalletCreateOnLogin string

const (
	EmbeddedWalletCreateOnLoginUsersWithoutWallets EmbeddedWalletCreateOnLogin = "users-without-wallets"
	EmbeddedWalletCreateOnLoginAllUsers            EmbeddedWalletCreateOnLogin = "all-users"
	EmbeddedWalletCreateOnLoginOff                 EmbeddedWalletCreateOnLogin = "off"
)

// Input configuration for embedded wallets.
type EmbeddedWalletInputSchema struct {
	// Whether to create embedded wallets on login.
	//
	// Any of "users-without-wallets", "all-users", "off".
	CreateOnLogin EmbeddedWalletCreateOnLogin `json:"create_on_login" api:"required"`
	// Chain-specific configuration for embedded wallets.
	Ethereum EmbeddedWalletChainConfig `json:"ethereum" api:"required"`
	// Chain-specific configuration for embedded wallets.
	Solana                           EmbeddedWalletChainConfig `json:"solana" api:"required"`
	UserOwnedRecoveryOptions         []UserOwnedRecoveryOption `json:"user_owned_recovery_options" api:"required"`
	RequireUserOwnedRecoveryOnCreate bool                      `json:"require_user_owned_recovery_on_create"`
	RequireUserPasswordOnCreate      bool                      `json:"require_user_password_on_create"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreateOnLogin                    respjson.Field
		Ethereum                         respjson.Field
		Solana                           respjson.Field
		UserOwnedRecoveryOptions         respjson.Field
		RequireUserOwnedRecoveryOnCreate respjson.Field
		RequireUserPasswordOnCreate      respjson.Field
		ExtraFields                      map[string]respjson.Field
		raw                              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EmbeddedWalletInputSchema) RawJSON() string { return r.JSON.raw }
func (r *EmbeddedWalletInputSchema) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The mode for embedded wallets.
type EmbeddedWalletMode string

const (
	EmbeddedWalletModeLegacyEmbeddedWalletsOnly       EmbeddedWalletMode = "legacy-embedded-wallets-only"
	EmbeddedWalletModeUserControlledServerWalletsOnly EmbeddedWalletMode = "user-controlled-server-wallets-only"
)

// Configuration for funding and on-ramp options.
type FundingConfigResponseSchema struct {
	CrossChainBridgingEnabled bool   `json:"cross_chain_bridging_enabled" api:"required"`
	DefaultRecommendedAmount  string `json:"default_recommended_amount" api:"required"`
	// A crypto currency identified by a CAIP-2 chain ID and optional asset.
	DefaultRecommendedCurrency    Currency            `json:"default_recommended_currency" api:"required"`
	Methods                       []FundingMethodEnum `json:"methods" api:"required"`
	Options                       []FundingOption     `json:"options" api:"required"`
	PromptFundingOnWalletCreation bool                `json:"prompt_funding_on_wallet_creation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CrossChainBridgingEnabled     respjson.Field
		DefaultRecommendedAmount      respjson.Field
		DefaultRecommendedCurrency    respjson.Field
		Methods                       respjson.Field
		Options                       respjson.Field
		PromptFundingOnWalletCreation respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FundingConfigResponseSchema) RawJSON() string { return r.JSON.raw }
func (r *FundingConfigResponseSchema) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A funding method for on-ramp.
type FundingMethodEnum string

const (
	FundingMethodEnumMoonpay        FundingMethodEnum = "moonpay"
	FundingMethodEnumCoinbaseOnramp FundingMethodEnum = "coinbase-onramp"
	FundingMethodEnumExternal       FundingMethodEnum = "external"
)

// A funding option with method and provider.
type FundingOption struct {
	Method   string `json:"method" api:"required"`
	Provider string `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Provider    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FundingOption) RawJSON() string { return r.JSON.raw }
func (r *FundingOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Currency for gas spend values.
type GasSpendCurrency string

const (
	GasSpendCurrencyUsd GasSpendCurrency = "usd"
)

// Aggregated Privy gas credits charged for a set of wallets over a time range.
type GasSpendResponseBody struct {
	// Currency for gas spend values.
	//
	// Any of "usd".
	Currency GasSpendCurrency `json:"currency" api:"required"`
	// Total Privy credits charged as a decimal string.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Currency    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GasSpendResponseBody) RawJSON() string { return r.JSON.raw }
func (r *GasSpendResponseBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A multi-factor authentication method supported by the app.
type MfaMethod string

const (
	MfaMethodSMS     MfaMethod = "sms"
	MfaMethodTotp    MfaMethod = "totp"
	MfaMethodPasskey MfaMethod = "passkey"
	MfaMethodEmail   MfaMethod = "email"
)

// Allowlist invite input for a phone number.
//
// The properties Type, Value are required.
type PhoneInviteInput struct {
	// Any of "phone".
	Type  PhoneInviteInputType `json:"type,omitzero" api:"required"`
	Value string               `json:"value" api:"required"`
	paramObj
}

func (r PhoneInviteInput) MarshalJSON() (data []byte, err error) {
	type shadow PhoneInviteInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PhoneInviteInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PhoneInviteInputType string

const (
	PhoneInviteInputTypePhone PhoneInviteInputType = "phone"
)

// Configuration for Telegram authentication.
type TelegramAuthConfigSchema struct {
	BotID               string `json:"bot_id" api:"required"`
	BotName             string `json:"bot_name" api:"required"`
	LinkEnabled         bool   `json:"link_enabled" api:"required"`
	SeamlessAuthEnabled bool   `json:"seamless_auth_enabled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BotID               respjson.Field
		BotName             respjson.Field
		LinkEnabled         respjson.Field
		SeamlessAuthEnabled respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelegramAuthConfigSchema) RawJSON() string { return r.JSON.raw }
func (r *TelegramAuthConfigSchema) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A test account for an app.
type TestAccount struct {
	ID          string `json:"id" api:"required"`
	CreatedAt   string `json:"created_at" api:"required"`
	Email       string `json:"email" api:"required"`
	OtpCode     string `json:"otp_code" api:"required"`
	PhoneNumber string `json:"phone_number" api:"required"`
	UpdatedAt   string `json:"updated_at" api:"required"`
	Name        string `json:"name" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Email       respjson.Field
		OtpCode     respjson.Field
		PhoneNumber respjson.Field
		UpdatedAt   respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestAccount) RawJSON() string { return r.JSON.raw }
func (r *TestAccount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for listing test accounts for an app.
type TestAccountsResponse struct {
	Data []TestAccount `json:"data" api:"required"`
	// Maximum number of test accounts the app can create.
	MaxTestAccounts int64 `json:"max_test_accounts" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data            respjson.Field
		MaxTestAccounts respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestAccountsResponse) RawJSON() string { return r.JSON.raw }
func (r *TestAccountsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the app enforces multi-factor authentication for wallet operations.
type TransactionMfaEnforcementMode string

const (
	TransactionMfaEnforcementModePolicyBased         TransactionMfaEnforcementMode = "POLICY_BASED"
	TransactionMfaEnforcementModeAllWalletOperations TransactionMfaEnforcementMode = "ALL_WALLET_OPERATIONS"
)

func UserInviteInputOfEmail(value string) UserInviteInputUnion {
	var email EmailInviteInput
	email.Value = value
	return UserInviteInputUnion{OfEmail: &email}
}

func UserInviteInputOfEmailDomain(value EmailDomain) UserInviteInputUnion {
	var emailDomain EmailDomainInviteInput
	emailDomain.Value = value
	return UserInviteInputUnion{OfEmailDomain: &emailDomain}
}

func UserInviteInputOfWallet(value string) UserInviteInputUnion {
	var wallet WalletInviteInput
	wallet.Value = value
	return UserInviteInputUnion{OfWallet: &wallet}
}

func UserInviteInputOfPhone(value string) UserInviteInputUnion {
	var phone PhoneInviteInput
	phone.Value = value
	return UserInviteInputUnion{OfPhone: &phone}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type UserInviteInputUnion struct {
	OfEmail       *EmailInviteInput       `json:",omitzero,inline"`
	OfEmailDomain *EmailDomainInviteInput `json:",omitzero,inline"`
	OfWallet      *WalletInviteInput      `json:",omitzero,inline"`
	OfPhone       *PhoneInviteInput       `json:",omitzero,inline"`
	paramUnion
}

func (u UserInviteInputUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfEmail, u.OfEmailDomain, u.OfWallet, u.OfPhone)
}
func (u *UserInviteInputUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[UserInviteInputUnion](
		"type",
		apijson.Discriminator[EmailInviteInput]("email"),
		apijson.Discriminator[EmailDomainInviteInput]("emailDomain"),
		apijson.Discriminator[WalletInviteInput]("wallet"),
		apijson.Discriminator[PhoneInviteInput]("phone"),
	)
}

// A user-owned recovery option for embedded wallets.
type UserOwnedRecoveryOption string

const (
	UserOwnedRecoveryOptionUserPasscode UserOwnedRecoveryOption = "user-passcode"
	UserOwnedRecoveryOptionGoogleDrive  UserOwnedRecoveryOption = "google-drive"
	UserOwnedRecoveryOptionICloud       UserOwnedRecoveryOption = "icloud"
)

// Allowlist invite input for a wallet address.
//
// The properties Type, Value are required.
type WalletInviteInput struct {
	// Any of "wallet".
	Type  WalletInviteInputType `json:"type,omitzero" api:"required"`
	Value string                `json:"value" api:"required"`
	paramObj
}

func (r WalletInviteInput) MarshalJSON() (data []byte, err error) {
	type shadow WalletInviteInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WalletInviteInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WalletInviteInputType string

const (
	WalletInviteInputTypeWallet WalletInviteInputType = "wallet"
)

type AppGetGasSpendParams struct {
	// Unix timestamp in milliseconds, exclusive. Must be greater than or equal to
	// `start_timestamp`, and the range from `start_timestamp` to `end_timestamp` must
	// not exceed 30 days.
	EndTimestamp float64 `query:"end_timestamp" api:"required" json:"-"`
	// Unix timestamp in milliseconds, inclusive. Must be less than or equal to
	// `end_timestamp`, and the range from `start_timestamp` to `end_timestamp` must
	// not exceed 30 days.
	StartTimestamp float64 `query:"start_timestamp" api:"required" json:"-"`
	// List of wallet IDs to query gas spend for. Maximum 100.
	WalletIDs []string `query:"wallet_ids,omitzero" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [AppGetGasSpendParams]'s query parameters as `url.Values`.
func (r AppGetGasSpendParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
