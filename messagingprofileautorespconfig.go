// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	shimjson "github.com/team-telnyx/telnyx-go/v4/internal/encoding/json"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Opt-Out Management
//
// MessagingProfileAutorespConfigService contains methods and other services that
// help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessagingProfileAutorespConfigService] method instead.
type MessagingProfileAutorespConfigService struct {
	Options []option.RequestOption
}

// NewMessagingProfileAutorespConfigService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewMessagingProfileAutorespConfigService(opts ...option.RequestOption) (r MessagingProfileAutorespConfigService) {
	r = MessagingProfileAutorespConfigService{}
	r.Options = opts
	return
}

// Creates an auto-response rule on the specified messaging profile. Matching
// inbound messages trigger the configured response.
func (r *MessagingProfileAutorespConfigService) New(ctx context.Context, profileID string, body MessagingProfileAutorespConfigNewParams, opts ...option.RequestOption) (res *AutoRespConfigResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if profileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/autoresp_configs", url.PathEscape(profileID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the matching criteria and response content for the specified
// auto-response rule.
func (r *MessagingProfileAutorespConfigService) Get(ctx context.Context, autorespCfgID string, query MessagingProfileAutorespConfigGetParams, opts ...option.RequestOption) (res *AutoRespConfigResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ProfileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	if autorespCfgID == "" {
		err = errors.New("missing required autoresp_cfg_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/autoresp_configs/%s", query.ProfileID, autorespCfgID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replaces the configuration of the specified auto-response rule.
func (r *MessagingProfileAutorespConfigService) Update(ctx context.Context, autorespCfgID string, params MessagingProfileAutorespConfigUpdateParams, opts ...option.RequestOption) (res *AutoRespConfigResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ProfileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	if autorespCfgID == "" {
		err = errors.New("missing required autoresp_cfg_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/autoresp_configs/%s", params.ProfileID, autorespCfgID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Returns the auto-response rules configured for the specified messaging profile.
func (r *MessagingProfileAutorespConfigService) List(ctx context.Context, profileID string, query MessagingProfileAutorespConfigListParams, opts ...option.RequestOption) (res *MessagingProfileAutorespConfigListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if profileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/autoresp_configs", profileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Deletes the specified auto-response rule from the messaging profile.
func (r *MessagingProfileAutorespConfigService) Delete(ctx context.Context, autorespCfgID string, body MessagingProfileAutorespConfigDeleteParams, opts ...option.RequestOption) (res *string, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ProfileID == "" {
		err = errors.New("missing required profile_id parameter")
		return nil, err
	}
	if autorespCfgID == "" {
		err = errors.New("missing required autoresp_cfg_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/autoresp_configs/%s", body.ProfileID, autorespCfgID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type AutoRespConfig struct {
	ID          string    `json:"id" api:"required"`
	CountryCode string    `json:"country_code" api:"required"`
	CreatedAt   time.Time `json:"created_at" api:"required" format:"date-time"`
	Keywords    []string  `json:"keywords" api:"required"`
	// Any of "start", "stop", "info".
	Op        AutoRespConfigOp `json:"op" api:"required"`
	UpdatedAt time.Time        `json:"updated_at" api:"required" format:"date-time"`
	RespText  string           `json:"resp_text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CountryCode respjson.Field
		CreatedAt   respjson.Field
		Keywords    respjson.Field
		Op          respjson.Field
		UpdatedAt   respjson.Field
		RespText    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AutoRespConfig) RawJSON() string { return r.JSON.raw }
func (r *AutoRespConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AutoRespConfigOp string

const (
	AutoRespConfigOpStart AutoRespConfigOp = "start"
	AutoRespConfigOpStop  AutoRespConfigOp = "stop"
	AutoRespConfigOpInfo  AutoRespConfigOp = "info"
)

type AutoRespConfigResponse struct {
	Data AutoRespConfig `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AutoRespConfigResponse) RawJSON() string { return r.JSON.raw }
func (r *AutoRespConfigResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties CountryCode, Keywords, Op are required.
type MessagingAutoRespConfigCreateSchemaParam struct {
	// ISO 3166-1 alpha-2 code of the sender's country the rule applies to, or `*` for
	// every country. A rule for the sender's country takes precedence over a `*` rule,
	// keyword by keyword. A `*` rule must include its `op`'s default keyword, exactly
	// as written: `STOP` for `stop`, `START` for `start`, `HELP` for `info`.
	CountryCode string `json:"country_code" api:"required"`
	// Keywords that trigger this rule, 1 to 20 characters each. Matching ignores case
	// and surrounding spaces, and a keyword can appear in only one rule per messaging
	// profile and `country_code`. Reserved keywords can only be used with one `op`:
	// `STOP`, `STOPALL`, `STOP ALL`, `END`, `CANCEL`, `UNSUBSCRIBE`, `QUIT`, `REVOKE`,
	// `OPT OUT`, `OPTOUT` and `OPT-OUT` with `stop`; `START` and `UNSTOP` with
	// `start`; `HELP` with `info`. A rule created before these limits may keep an
	// existing keyword that breaks them when updated with the same `op`.
	Keywords []string `json:"keywords,omitzero" api:"required"`
	// What a matching inbound message does: `stop` opts the sender out (creates a
	// block rule), `start` opts them back in (removes it), and `info` only sends
	// `resp_text`.
	//
	// Any of "start", "stop", "info".
	Op MessagingAutoRespConfigCreateSchemaOp `json:"op,omitzero" api:"required"`
	// Reply sent to the sender when the rule matches.
	RespText param.Opt[string] `json:"resp_text,omitzero"`
	paramObj
}

func (r MessagingAutoRespConfigCreateSchemaParam) MarshalJSON() (data []byte, err error) {
	type shadow MessagingAutoRespConfigCreateSchemaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessagingAutoRespConfigCreateSchemaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What a matching inbound message does: `stop` opts the sender out (creates a
// block rule), `start` opts them back in (removes it), and `info` only sends
// `resp_text`.
type MessagingAutoRespConfigCreateSchemaOp string

const (
	MessagingAutoRespConfigCreateSchemaOpStart MessagingAutoRespConfigCreateSchemaOp = "start"
	MessagingAutoRespConfigCreateSchemaOpStop  MessagingAutoRespConfigCreateSchemaOp = "stop"
	MessagingAutoRespConfigCreateSchemaOpInfo  MessagingAutoRespConfigCreateSchemaOp = "info"
)

// List of Auto-Response Settings
type MessagingProfileAutorespConfigListResponse struct {
	Data []AutoRespConfig                  `json:"data" api:"required"`
	Meta MessagingPaginationMeta0b38e7044b `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileAutorespConfigListResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileAutorespConfigListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileAutorespConfigNewParams struct {
	MessagingAutoRespConfigCreateSchema MessagingAutoRespConfigCreateSchemaParam
	paramObj
}

func (r MessagingProfileAutorespConfigNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MessagingAutoRespConfigCreateSchema)
}
func (r *MessagingProfileAutorespConfigNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileAutorespConfigGetParams struct {
	ProfileID string `path:"profile_id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type MessagingProfileAutorespConfigUpdateParams struct {
	ProfileID                           string `path:"profile_id" api:"required" format:"uuid" json:"-"`
	MessagingAutoRespConfigCreateSchema MessagingAutoRespConfigCreateSchemaParam
	paramObj
}

func (r MessagingProfileAutorespConfigUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.MessagingAutoRespConfigCreateSchema)
}
func (r *MessagingProfileAutorespConfigUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileAutorespConfigListParams struct {
	// Filter results by country code.
	CountryCode param.Opt[string] `query:"country_code,omitzero" json:"-"`
	// Consolidated created_at parameter (deepObject style). Originally:
	// created_at[gte], created_at[lte]
	CreatedAt MessagingProfileAutorespConfigListParamsCreatedAt `query:"created_at,omitzero" json:"-"`
	// Consolidated updated_at parameter (deepObject style). Originally:
	// updated_at[gte], updated_at[lte]
	UpdatedAt MessagingProfileAutorespConfigListParamsUpdatedAt `query:"updated_at,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileAutorespConfigListParams]'s query
// parameters as `url.Values`.
func (r MessagingProfileAutorespConfigListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated created_at parameter (deepObject style). Originally:
// created_at[gte], created_at[lte]
type MessagingProfileAutorespConfigListParamsCreatedAt struct {
	Gte param.Opt[string] `query:"gte,omitzero" json:"-"`
	Lte param.Opt[string] `query:"lte,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileAutorespConfigListParamsCreatedAt]'s query
// parameters as `url.Values`.
func (r MessagingProfileAutorespConfigListParamsCreatedAt) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated updated_at parameter (deepObject style). Originally:
// updated_at[gte], updated_at[lte]
type MessagingProfileAutorespConfigListParamsUpdatedAt struct {
	Gte param.Opt[string] `query:"gte,omitzero" json:"-"`
	Lte param.Opt[string] `query:"lte,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileAutorespConfigListParamsUpdatedAt]'s query
// parameters as `url.Values`.
func (r MessagingProfileAutorespConfigListParamsUpdatedAt) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessagingProfileAutorespConfigDeleteParams struct {
	ProfileID string `path:"profile_id" api:"required" format:"uuid" json:"-"`
	paramObj
}
