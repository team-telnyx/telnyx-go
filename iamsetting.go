// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Whether the organization has enabled IAM.
//
// IamSettingService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamSettingService] method instead.
type IamSettingService struct {
	Options []option.RequestOption
	// Whether the organization has enabled IAM.
	Actions IamSettingActionService
}

// NewIamSettingService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamSettingService(opts ...option.RequestOption) (r IamSettingService) {
	r = IamSettingService{}
	r.Options = opts
	r.Actions = NewIamSettingActionService(opts...)
	return
}

// Returns IAM enablement and the organization's API-key and service account token
// rules. An organization starts with IAM disabled, and `updated_at` is `null`
// until its settings are first changed.
//
// Rules apply when IAM is enabled and enforcement is active. API-key lifetime caps
// apply on creation and user updates; service account token lifetime caps apply on
// creation only. Existing credentials are not rewritten.
//
// Its action is `iam_settings.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamSettingService) List(ctx context.Context, opts ...option.RequestOption) (res *IamSettingsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates IAM enablement and the organization's API-key and service account token
// rules.
//
// Once IAM is enabled, the roles granted to each user, group, and service account
// decide what it may do, and a user or a service account without a grant is
// refused every action. A user signed in with a session or an OAuth token always
// keeps seven actions that no role can remove: `account_levels.read`,
// `in_app_notification.read`, `organization.read`, `self.read`, `self.update`,
// `whoami.read`, and `workspace.read`. The organization owner holds no roles and
// is never refused for a missing grant. Once IAM is on, a scope on one of the
// owner's own API keys still narrows that key.
//
// While IAM is disabled, grants, API key scopes, and credential rules change
// nothing, and users and service accounts keep their existing permissions. Roles,
// grants, scopes, and rules stay as they are, so IAM can be enabled again without
// rewriting them. Omitted fields keep their current values; setting a lifetime cap
// to `null` clears it. Existing credentials are not rewritten. A change applies to
// new requests within five seconds.
//
// Its action is `iam_settings.update`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamSettingService) PatchAll(ctx context.Context, body IamSettingPatchAllParams, opts ...option.RequestOption) (res *IamSettingsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

type IamServiceAccountTokenRules struct {
	// Maximum lifetime in days from creation. Null clears the cap; omission preserves
	// it. Requires an explicit expires_at when enforced.
	MaxLifetimeDays int64 `json:"max_lifetime_days" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MaxLifetimeDays respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountTokenRules) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountTokenRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this IamServiceAccountTokenRules to a
// IamServiceAccountTokenRulesParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IamServiceAccountTokenRulesParam.Overrides()
func (r IamServiceAccountTokenRules) ToParam() IamServiceAccountTokenRulesParam {
	return param.Override[IamServiceAccountTokenRulesParam](json.RawMessage(r.RawJSON()))
}

type IamServiceAccountTokenRulesParam struct {
	// Maximum lifetime in days from creation. Null clears the cap; omission preserves
	// it. Requires an explicit expires_at when enforced.
	MaxLifetimeDays param.Opt[int64] `json:"max_lifetime_days,omitzero"`
	paramObj
}

func (r IamServiceAccountTokenRulesParam) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountTokenRulesParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountTokenRulesParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettings struct {
	// Whether IAM is enabled, so that granted roles decide what the organization's
	// users and service accounts may do.
	Enabled bool `json:"enabled" api:"required"`
	// The organization the settings belong to.
	OrganizationID string `json:"organization_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_settings".
	RecordType               IamSettingsRecordType       `json:"record_type" api:"required"`
	ServiceAccountTokenRules IamServiceAccountTokenRules `json:"service_account_token_rules" api:"required"`
	// When the settings were last changed. `null` until they are first changed.
	UpdatedAt     time.Time        `json:"updated_at" api:"required" format:"date-time"`
	V2APIKeyRules IamV2APIKeyRules `json:"v2_api_key_rules" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled                  respjson.Field
		OrganizationID           respjson.Field
		RecordType               respjson.Field
		ServiceAccountTokenRules respjson.Field
		UpdatedAt                respjson.Field
		V2APIKeyRules            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettings) RawJSON() string { return r.JSON.raw }
func (r *IamSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamSettingsRecordType string

const (
	IamSettingsRecordTypeIamSettings IamSettingsRecordType = "iam_settings"
)

type IamSettingsResponse struct {
	Data IamSettings `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettingsResponse) RawJSON() string { return r.JSON.raw }
func (r *IamSettingsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamV2APIKeyRules struct {
	// Maximum lifetime in days from creation. Null clears the cap; omission preserves
	// it. Requires an explicit expires_at when enforced.
	MaxLifetimeDays int64 `json:"max_lifetime_days" api:"nullable"`
	// Require an explicit scope when using an API key, including on IAM-exempt
	// requests.
	RequireScope bool `json:"require_scope"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MaxLifetimeDays respjson.Field
		RequireScope    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamV2APIKeyRules) RawJSON() string { return r.JSON.raw }
func (r *IamV2APIKeyRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this IamV2APIKeyRules to a IamV2APIKeyRulesParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IamV2APIKeyRulesParam.Overrides()
func (r IamV2APIKeyRules) ToParam() IamV2APIKeyRulesParam {
	return param.Override[IamV2APIKeyRulesParam](json.RawMessage(r.RawJSON()))
}

type IamV2APIKeyRulesParam struct {
	// Maximum lifetime in days from creation. Null clears the cap; omission preserves
	// it. Requires an explicit expires_at when enforced.
	MaxLifetimeDays param.Opt[int64] `json:"max_lifetime_days,omitzero"`
	// Require an explicit scope when using an API key, including on IAM-exempt
	// requests.
	RequireScope param.Opt[bool] `json:"require_scope,omitzero"`
	paramObj
}

func (r IamV2APIKeyRulesParam) MarshalJSON() (data []byte, err error) {
	type shadow IamV2APIKeyRulesParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamV2APIKeyRulesParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingPatchAllParams struct {
	// `true` enables IAM for the organization, and `false` disables it.
	Enabled                  param.Opt[bool]                  `json:"enabled,omitzero"`
	ServiceAccountTokenRules IamServiceAccountTokenRulesParam `json:"service_account_token_rules,omitzero"`
	V2APIKeyRules            IamV2APIKeyRulesParam            `json:"v2_api_key_rules,omitzero"`
	paramObj
}

func (r IamSettingPatchAllParams) MarshalJSON() (data []byte, err error) {
	type shadow IamSettingPatchAllParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamSettingPatchAllParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
