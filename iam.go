// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// IamService contains methods and other services that help with interacting with
// the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamService] method instead.
type IamService struct {
	Options []option.RequestOption
	// The catalog of actions that routes declare and statements allow or deny.
	Actions IamActionService
	// The API keys of every user of the organization, the owner's included.
	APIKeys IamAPIKeyService
	// Which users and service accounts hold which roles.
	Grants IamGrantService
	// Named sets of statements that the organization gives to users and service
	// accounts with grants.
	Roles IamRoleService
	// Principals for workloads, such as servers, pipelines, and integrations.
	ServiceAccounts IamServiceAccountService
	// Whether the organization has enabled IAM.
	Settings IamSettingService
	// Statements on the whole organization that every request must pass while IAM is
	// enabled, the owner's included.
	Guardrail IamGuardrailService
}

// NewIamService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewIamService(opts ...option.RequestOption) (r IamService) {
	r = IamService{}
	r.Options = opts
	r.Actions = NewIamActionService(opts...)
	r.APIKeys = NewIamAPIKeyService(opts...)
	r.Grants = NewIamGrantService(opts...)
	r.Roles = NewIamRoleService(opts...)
	r.ServiceAccounts = NewIamServiceAccountService(opts...)
	r.Settings = NewIamSettingService(opts...)
	r.Guardrail = NewIamGuardrailService(opts...)
	return
}

// Returns what IAM decides for one action and one user or service account of the
// organization, from the principal's current grants, with the roles behind the
// decision. Nothing is changed.
//
// The action is an exact action ID, and a wildcard or an unknown action answers
// `422`. Explain decides for the principal, not for a credential, so it does not
// apply an API key's scope. While the organization has enabled IAM, explain
// applies the organization's guardrail, to the owner too. For a user other than
// the owner and one of the seven actions a signed-in user always keeps, it answers
// `allow` whether or not IAM is enabled. Explain does not check that the principal
// exists, so an unknown ID is decided like a principal without grants.
//
// Its action is `iam.explain`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamService) Explain(ctx context.Context, body IamExplainParams, opts ...option.RequestOption) (res *IamExplainResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/explain"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Lists the organization's requests that IAM allowed or denied, oldest first, with
// the action each needed, the decision, the reason, and the roles behind it.
// Requests IAM does not decide are not listed. The organization owner's requests
// appear only when IAM refuses them, and an organization that has not enabled IAM
// has entries only for the seven actions a signed-in user always keeps, apart from
// requests sent into it from a manager organization.
//
// A request sent into a managed organization with `X-Managed-Account-Id` is
// decided for its sender but listed in the managed organization's access logs,
// with the managed organization's ID as `user_id`. For such a request, the
// sender's organization lists only a refused `managed_account.impersonate`.
//
// The time range runs from `start_time` to `end_time` and spans at most 14 days.
// `end_time` defaults to now, and `start_time` to 14 days before `end_time`. Pages
// hold up to 500 entries, 249 by default. Pass `metadata.cursors.after` as
// `page[after]` to get the next page.
//
// Its action is `iam_access_logs.read`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamService) GetAccessLogs(ctx context.Context, query IamGetAccessLogsParams, opts ...option.RequestOption) (res *IamGetAccessLogsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/access_logs"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Decides a list of requests for a user or a service account as if it held exactly
// the given roles instead of its current grants, whether or not the organization
// has enabled IAM. Nothing is changed, so this is how a role is tested before it
// is granted. One decision comes back per request, in the same order.
//
// A simulate names 1 to 10 roles of the organization and 1 to 50 requests, each an
// exact action ID. A role of another organization, a wildcard, or an unknown
// action answers `422`. Simulate decides from the given roles only, so it applies
// neither an API key's scope nor the actions a signed-in user always keeps. It
// applies the organization's guardrail whether or not IAM is enabled, to the owner
// too. The organization owner holds no roles, so the given roles do not change the
// owner's decisions.
//
// Its action is `iam.simulate`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamService) Simulate(ctx context.Context, body IamSimulateParams, opts ...option.RequestOption) (res *IamSimulateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/simulate"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type IamDecision struct {
	// The action decided.
	Action string `json:"action" api:"required"`
	// The roles with an allow statement for the action.
	AllowedRoleIDs []string `json:"allowed_role_ids" api:"required" format:"uuid"`
	// `allow` or `deny`, or `not_iam_managed` when IAM does not decide the request:
	// the organization has not enabled IAM, or the principal is the organization
	// owner.
	//
	// Any of "allow", "deny", "not_iam_managed".
	Decision IamDecisionDecision `json:"decision" api:"required"`
	// The roles with a deny statement for the action. A deny wins, so both lists are
	// filled when roles conflict.
	DeniedRoleIDs []string `json:"denied_role_ids" api:"required" format:"uuid"`
	// The reason, in words.
	Detail string `json:"detail" api:"required"`
	// Why, as a code. `action_allowed` when the action is allowed, `action_denied`
	// when a role denies it, and `action_not_granted` when no role allows it.
	// `guardrail_denied` when a statement of the organization's guardrail denies it,
	// and `guardrail_not_allowed` when the guardrail has statements and none allows
	// it. The guardrail applies to the organization owner too. `iam_disabled` when the
	// organization has not enabled IAM, and `organization_owner` when the principal is
	// the organization owner, who holds no roles.
	Reason string `json:"reason" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_decision".
	RecordType IamDecisionRecordType `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action         respjson.Field
		AllowedRoleIDs respjson.Field
		Decision       respjson.Field
		DeniedRoleIDs  respjson.Field
		Detail         respjson.Field
		Reason         respjson.Field
		RecordType     respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamDecision) RawJSON() string { return r.JSON.raw }
func (r *IamDecision) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `allow` or `deny`, or `not_iam_managed` when IAM does not decide the request:
// the organization has not enabled IAM, or the principal is the organization
// owner.
type IamDecisionDecision string

const (
	IamDecisionDecisionAllow         IamDecisionDecision = "allow"
	IamDecisionDecisionDeny          IamDecisionDecision = "deny"
	IamDecisionDecisionNotIamManaged IamDecisionDecision = "not_iam_managed"
)

// Identifies the type of the resource.
type IamDecisionRecordType string

const (
	IamDecisionRecordTypeIamDecision IamDecisionRecordType = "iam_decision"
)

type IamExplainResponse struct {
	Data IamDecision `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamExplainResponse) RawJSON() string { return r.JSON.raw }
func (r *IamExplainResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGetAccessLogsResponse struct {
	Data     []IamGetAccessLogsResponseData   `json:"data" api:"required"`
	Metadata IamGetAccessLogsResponseMetadata `json:"metadata" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Metadata    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGetAccessLogsResponse) RawJSON() string { return r.JSON.raw }
func (r *IamGetAccessLogsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGetAccessLogsResponseData struct {
	// The entry's ID.
	ID string `json:"id" api:"required"`
	// The action the request's route declares.
	Action string `json:"action" api:"required"`
	// The granted roles with an allow statement for the action.
	AllowedRoleIDs []string `json:"allowed_role_ids" api:"required" format:"uuid"`
	// The ID of the credential the request used.
	CredID string `json:"cred_id" api:"required"`
	// The kind of credential the request used: `apikey`, `tmptok` for a Mission
	// Control Portal session, `oauth2`, `sat` for a service account token, or `wit`
	// for the token of a workload a service account trusts.
	CredType string `json:"cred_type" api:"required"`
	// Whether the request was allowed or refused.
	//
	// Any of "allow", "deny".
	Decision string `json:"decision" api:"required"`
	// Why, as a code, such as `action_allowed`, `action_denied`, `action_not_granted`,
	// `credential_scope_required`, `credential_scope_denied`,
	// `credential_scope_not_allowed`, `guardrail_denied`, or `guardrail_not_allowed`.
	DecisionReason string `json:"decision_reason" api:"required"`
	// The granted roles with a deny statement for the action.
	DeniedRoleIDs []string `json:"denied_role_ids" api:"required" format:"uuid"`
	// The client address Telnyx saw.
	IPIngress string `json:"ip_ingress" api:"required"`
	// The HTTP method of the request.
	Method string `json:"method" api:"required"`
	// The path of the request.
	Path string `json:"path" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_access_log".
	RecordType string `json:"record_type" api:"required"`
	// The request's `x-request-id`.
	RequestID string `json:"request_id" api:"required"`
	// The service account that sent the request, if any.
	ServiceAccountID string `json:"service_account_id" api:"required"`
	// When the request was decided.
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// The user who sent the request. For a request with a service account token, or
	// one sent into a managed organization, this is an organization's ID.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Action           respjson.Field
		AllowedRoleIDs   respjson.Field
		CredID           respjson.Field
		CredType         respjson.Field
		Decision         respjson.Field
		DecisionReason   respjson.Field
		DeniedRoleIDs    respjson.Field
		IPIngress        respjson.Field
		Method           respjson.Field
		Path             respjson.Field
		RecordType       respjson.Field
		RequestID        respjson.Field
		ServiceAccountID respjson.Field
		Timestamp        respjson.Field
		UserID           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGetAccessLogsResponseData) RawJSON() string { return r.JSON.raw }
func (r *IamGetAccessLogsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGetAccessLogsResponseMetadata struct {
	Cursors IamGetAccessLogsResponseMetadataCursors `json:"cursors" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cursors     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGetAccessLogsResponseMetadata) RawJSON() string { return r.JSON.raw }
func (r *IamGetAccessLogsResponseMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGetAccessLogsResponseMetadataCursors struct {
	// Pass it as `page[after]` to get the next page. `null` when the page holds fewer
	// entries than `page[size]`.
	After string `json:"after" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		After       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGetAccessLogsResponseMetadataCursors) RawJSON() string { return r.JSON.raw }
func (r *IamGetAccessLogsResponseMetadataCursors) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSimulateResponse struct {
	// One decision per request, in the order of the requests.
	Data []IamDecision `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSimulateResponse) RawJSON() string { return r.JSON.raw }
func (r *IamSimulateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamExplainParams struct {
	// An exact action ID from the catalog. A wildcard is refused.
	Action string `json:"action" api:"required"`
	// Authentication method of the hypothetical request. Actual API-key scopes are not
	// evaluated.
	//
	// Any of "v2_api_key", "oauth2", "service_account_token",
	// "workload_identity_token".
	AuthMethod IamExplainParamsAuthMethod `json:"auth_method,omitzero" api:"required"`
	// The ID of the user or service account to decide for.
	PrincipalID string `json:"principal_id" api:"required"`
	// Whether the principal is a user or a service account.
	//
	// Any of "user", "service_account".
	PrincipalType IamExplainParamsPrincipalType `json:"principal_type,omitzero" api:"required"`
	// The client IPv4 or IPv6 address to decide for, without a CIDR prefix. Without
	// it, a matching statement with an IP condition counts as a deny.
	IP param.Opt[string] `json:"ip,omitzero"`
	paramObj
}

func (r IamExplainParams) MarshalJSON() (data []byte, err error) {
	type shadow IamExplainParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamExplainParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Authentication method of the hypothetical request. Actual API-key scopes are not
// evaluated.
type IamExplainParamsAuthMethod string

const (
	IamExplainParamsAuthMethodV2APIKey              IamExplainParamsAuthMethod = "v2_api_key"
	IamExplainParamsAuthMethodOauth2                IamExplainParamsAuthMethod = "oauth2"
	IamExplainParamsAuthMethodServiceAccountToken   IamExplainParamsAuthMethod = "service_account_token"
	IamExplainParamsAuthMethodWorkloadIdentityToken IamExplainParamsAuthMethod = "workload_identity_token"
)

// Whether the principal is a user or a service account.
type IamExplainParamsPrincipalType string

const (
	IamExplainParamsPrincipalTypeUser           IamExplainParamsPrincipalType = "user"
	IamExplainParamsPrincipalTypeServiceAccount IamExplainParamsPrincipalType = "service_account"
)

type IamGetAccessLogsParams struct {
	// The end of the time range, in ISO 8601. Defaults to now.
	EndTime param.Opt[time.Time] `query:"end_time,omitzero" format:"date-time" json:"-"`
	// The cursor of the next page, from `metadata.cursors.after`.
	PageAfter param.Opt[string] `query:"page[after],omitzero" json:"-"`
	// The number of entries per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// The start of the time range, in ISO 8601. Defaults to 14 days before `end_time`.
	StartTime param.Opt[time.Time] `query:"start_time,omitzero" format:"date-time" json:"-"`
	// Keeps the entries for these actions. One value, or several separated by commas.
	FilterAction []string `query:"filter[action],omitzero" json:"-"`
	// Keeps the requests made with these credentials, such as an API key ID. One
	// value, or several separated by commas.
	FilterCredID []string `query:"filter[cred_id],omitzero" json:"-"`
	// Keeps the entries with these reasons. One value, or several separated by commas.
	FilterDecisionReason []string `query:"filter[decision_reason],omitzero" json:"-"`
	// Keeps the allowed or the refused requests.
	//
	// Any of "allow", "deny".
	FilterDecision IamGetAccessLogsParamsFilterDecision `query:"filter[decision],omitzero" json:"-"`
	// Keeps the entries of these requests. One value, or several separated by commas.
	FilterRequestID []string `query:"filter[request_id],omitzero" json:"-"`
	// Keeps the entries where these roles allowed or denied the request. One value, or
	// several separated by commas.
	FilterRoleID []string `query:"filter[role_id],omitzero" format:"uuid" json:"-"`
	// Keeps the requests of these service accounts. One value, or several separated by
	// commas.
	FilterServiceAccountID []string `query:"filter[service_account_id],omitzero" json:"-"`
	// Keeps the requests of these users. One value, or several separated by commas.
	FilterUserID []string `query:"filter[user_id],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamGetAccessLogsParams]'s query parameters as `url.Values`.
func (r IamGetAccessLogsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Keeps the allowed or the refused requests.
type IamGetAccessLogsParamsFilterDecision string

const (
	IamGetAccessLogsParamsFilterDecisionAllow IamGetAccessLogsParamsFilterDecision = "allow"
	IamGetAccessLogsParamsFilterDecisionDeny  IamGetAccessLogsParamsFilterDecision = "deny"
)

type IamSimulateParams struct {
	// The ID of the user or service account to decide for.
	PrincipalID string `json:"principal_id" api:"required"`
	// Whether the principal is a user or a service account.
	//
	// Any of "user", "service_account".
	PrincipalType IamSimulateParamsPrincipalType `json:"principal_type,omitzero" api:"required"`
	// The requests to decide.
	Requests []IamSimulateParamsRequest `json:"requests,omitzero" api:"required"`
	// The roles of the organization to decide with, in place of the principal's
	// grants. Duplicates are removed.
	WithRoleIDs []string `json:"with_role_ids,omitzero" api:"required" format:"uuid"`
	paramObj
}

func (r IamSimulateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamSimulateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamSimulateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the principal is a user or a service account.
type IamSimulateParamsPrincipalType string

const (
	IamSimulateParamsPrincipalTypeUser           IamSimulateParamsPrincipalType = "user"
	IamSimulateParamsPrincipalTypeServiceAccount IamSimulateParamsPrincipalType = "service_account"
)

// The properties Action, AuthMethod are required.
type IamSimulateParamsRequest struct {
	// An exact action ID from the catalog. A wildcard is refused.
	Action string `json:"action" api:"required"`
	// Authentication method of the hypothetical request. Actual API-key scopes are not
	// evaluated.
	//
	// Any of "v2_api_key", "oauth2", "service_account_token",
	// "workload_identity_token".
	AuthMethod string `json:"auth_method,omitzero" api:"required"`
	// The client IPv4 or IPv6 address to decide for, without a CIDR prefix. Without
	// it, a matching statement with an IP condition counts as a deny.
	IP param.Opt[string] `json:"ip,omitzero"`
	paramObj
}

func (r IamSimulateParamsRequest) MarshalJSON() (data []byte, err error) {
	type shadow IamSimulateParamsRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamSimulateParamsRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[IamSimulateParamsRequest](
		"auth_method", "v2_api_key", "oauth2", "service_account_token", "workload_identity_token",
	)
}
