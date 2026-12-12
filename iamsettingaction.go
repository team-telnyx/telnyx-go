// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Whether the organization has enabled IAM.
//
// IamSettingActionService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamSettingActionService] method instead.
type IamSettingActionService struct {
	Options []option.RequestOption
}

// NewIamSettingActionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIamSettingActionService(opts ...option.RequestOption) (r IamSettingActionService) {
	r = IamSettingActionService{}
	r.Options = opts
	return
}

// Organization owner only. Seeds an empty guardrail, denies v2_api_key
// authentication on regular IAM requests, denies API-key creation, and sets the
// SAT lifetime cap to exactly 90 days. Preserves IAM enablement and API-key rules.
// Existing tokens and IAM-exempt routes are unchanged. Steps persist
// independently; on failure earlier successes remain and later steps are skipped.
// Repeating the request reuses existing statements.
func (r *IamSettingActionService) ApplyTemplate(ctx context.Context, body IamSettingActionApplyTemplateParams, opts ...option.RequestOption) (res *IamSettingActionApplyTemplateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/settings/actions/apply_template"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type IamError struct {
	// The Telnyx error code.
	Code string `json:"code" api:"required"`
	// A short summary of the error.
	Title string `json:"title" api:"required"`
	// What went wrong.
	Detail string       `json:"detail"`
	Meta   IamErrorMeta `json:"meta"`
	// The part of the request that caused the error.
	Source IamErrorSource `json:"source"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Title       respjson.Field
		Detail      respjson.Field
		Meta        respjson.Field
		Source      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamError) RawJSON() string { return r.JSON.raw }
func (r *IamError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamErrorMeta struct {
	// The granted roles whose deny statements refused the request, when a role refused
	// it.
	DeniedRoleIDs []string `json:"denied_role_ids" format:"uuid"`
	// The documentation page for the error code.
	URL string `json:"url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeniedRoleIDs respjson.Field
		URL           respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamErrorMeta) RawJSON() string { return r.JSON.raw }
func (r *IamErrorMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The part of the request that caused the error.
type IamErrorSource struct {
	// A JSON pointer to the field that caused the error.
	Pointer string `json:"pointer"`
	// The value that caused the error.
	Value any `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pointer     respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamErrorSource) RawJSON() string { return r.JSON.raw }
func (r *IamErrorSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingActionApplyTemplateResponse struct {
	Data   IamSettingActionApplyTemplateResponseData `json:"data"`
	Errors []IamError                                `json:"errors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Errors      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettingActionApplyTemplateResponse) RawJSON() string { return r.JSON.raw }
func (r *IamSettingActionApplyTemplateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingActionApplyTemplateResponseData struct {
	// Any of "iam_template_application".
	RecordType string                                          `json:"record_type" api:"required"`
	Steps      []IamSettingActionApplyTemplateResponseDataStep `json:"steps" api:"required"`
	Success    bool                                            `json:"success" api:"required"`
	Template   string                                          `json:"template" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RecordType  respjson.Field
		Steps       respjson.Field
		Success     respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettingActionApplyTemplateResponseData) RawJSON() string { return r.JSON.raw }
func (r *IamSettingActionApplyTemplateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingActionApplyTemplateResponseDataStep struct {
	// Any of "succeeded", "failed", "skipped".
	Status string `json:"status" api:"required"`
	// Any of "seed_guardrail", "deny_api_key_authentication", "deny_api_key_creation",
	// "set_sat_lifetime".
	Step   string     `json:"step" api:"required"`
	ID     string     `json:"id" api:"nullable"`
	Errors []IamError `json:"errors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Step        respjson.Field
		ID          respjson.Field
		Errors      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettingActionApplyTemplateResponseDataStep) RawJSON() string { return r.JSON.raw }
func (r *IamSettingActionApplyTemplateResponseDataStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingActionApplyTemplateParams struct {
	// Any of "enterprise".
	Template IamSettingActionApplyTemplateParamsTemplate `json:"template,omitzero" api:"required"`
	paramObj
}

func (r IamSettingActionApplyTemplateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamSettingActionApplyTemplateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamSettingActionApplyTemplateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingActionApplyTemplateParamsTemplate string

const (
	IamSettingActionApplyTemplateParamsTemplateEnterprise IamSettingActionApplyTemplateParamsTemplate = "enterprise"
)
