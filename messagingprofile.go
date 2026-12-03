// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/team-telnyx/telnyx-go/v4/shared"
)

// MessagingProfileService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessagingProfileService] method instead.
type MessagingProfileService struct {
	Options []option.RequestOption
	// Opt-Out Management
	AutorespConfigs MessagingProfileAutorespConfigService
	Actions         MessagingProfileActionService
}

// NewMessagingProfileService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewMessagingProfileService(opts ...option.RequestOption) (r MessagingProfileService) {
	r = MessagingProfileService{}
	r.Options = opts
	r.AutorespConfigs = NewMessagingProfileAutorespConfigService(opts...)
	r.Actions = NewMessagingProfileActionService(opts...)
	return
}

// Creates a messaging profile that controls outbound sender selection, webhook
// delivery, and inbound message handling for associated numbers and short codes.
func (r *MessagingProfileService) New(ctx context.Context, body MessagingProfileNewParams, opts ...option.RequestOption) (res *MessagingProfileNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "messaging_profiles"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the complete configuration of the specified messaging profile, including
// webhook and sender-selection settings.
func (r *MessagingProfileService) Get(ctx context.Context, messagingProfileID string, opts ...option.RequestOption) (res *MessagingProfileGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messagingProfileID == "" {
		err = errors.New("missing required messaging_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s", messagingProfileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates the supplied settings on the specified messaging profile. Settings
// omitted from the request remain unchanged.
func (r *MessagingProfileService) Update(ctx context.Context, messagingProfileID string, body MessagingProfileUpdateParams, opts ...option.RequestOption) (res *MessagingProfileUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messagingProfileID == "" {
		err = errors.New("missing required messaging_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s", messagingProfileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Lists messaging profiles owned by the authenticated account. Apply the
// documented filters and pagination parameters to narrow the result set.
func (r *MessagingProfileService) List(ctx context.Context, query MessagingProfileListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[MessagingProfile], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "messaging_profiles"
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

// Lists messaging profiles owned by the authenticated account. Apply the
// documented filters and pagination parameters to narrow the result set.
func (r *MessagingProfileService) ListAutoPaging(ctx context.Context, query MessagingProfileListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[MessagingProfile] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes the specified messaging profile and returns the profile's final
// configuration.
func (r *MessagingProfileService) Delete(ctx context.Context, messagingProfileID string, opts ...option.RequestOption) (res *MessagingProfileDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messagingProfileID == "" {
		err = errors.New("missing required messaging_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s", messagingProfileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// List all alphanumeric sender IDs associated with a specific messaging profile.
func (r *MessagingProfileService) ListAlphanumericSenderIDs(ctx context.Context, id string, query MessagingProfileListAlphanumericSenderIDsParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[AlphanumericSenderID], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/alphanumeric_sender_ids", id)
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

// List all alphanumeric sender IDs associated with a specific messaging profile.
func (r *MessagingProfileService) ListAlphanumericSenderIDsAutoPaging(ctx context.Context, id string, query MessagingProfileListAlphanumericSenderIDsParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[AlphanumericSenderID] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.ListAlphanumericSenderIDs(ctx, id, query, opts...))
}

// Returns the phone numbers currently associated with the specified messaging
// profile.
func (r *MessagingProfileService) ListPhoneNumbers(ctx context.Context, messagingProfileID string, query MessagingProfileListPhoneNumbersParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[shared.PhoneNumberWithMessagingSettings], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if messagingProfileID == "" {
		err = errors.New("missing required messaging_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/phone_numbers", messagingProfileID)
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

// Returns the phone numbers currently associated with the specified messaging
// profile.
func (r *MessagingProfileService) ListPhoneNumbersAutoPaging(ctx context.Context, messagingProfileID string, query MessagingProfileListPhoneNumbersParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[shared.PhoneNumberWithMessagingSettings] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.ListPhoneNumbers(ctx, messagingProfileID, query, opts...))
}

// Returns the short codes currently associated with the specified messaging
// profile.
func (r *MessagingProfileService) ListShortCodes(ctx context.Context, messagingProfileID string, query MessagingProfileListShortCodesParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[shared.ShortCode], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if messagingProfileID == "" {
		err = errors.New("missing required messaging_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/short_codes", messagingProfileID)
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

// Returns the short codes currently associated with the specified messaging
// profile.
func (r *MessagingProfileService) ListShortCodesAutoPaging(ctx context.Context, messagingProfileID string, query MessagingProfileListShortCodesParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[shared.ShortCode] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.ListShortCodes(ctx, messagingProfileID, query, opts...))
}

// Get detailed metrics for a specific messaging profile, broken down by time
// interval.
func (r *MessagingProfileService) GetMetrics(ctx context.Context, id string, query MessagingProfileGetMetricsParams, opts ...option.RequestOption) (res *MessagingProfileGetMetricsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messaging_profiles/%s/metrics", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type MessagingProfile struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The AI assistant ID associated with this messaging profile.
	AIAssistantID string `json:"ai_assistant_id" api:"nullable"`
	// The alphanumeric sender ID to use when sending to destinations that require an
	// alphanumeric sender ID.
	AlphaSender string `json:"alpha_sender" api:"nullable"`
	// ISO 8601 formatted date indicating when the resource was created.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The maximum amount of money (in USD) that can be spent by this profile before
	// midnight UTC.
	DailySpendLimit string `json:"daily_spend_limit"`
	// Whether to enforce the value configured by `daily_spend_limit`.
	DailySpendLimitEnabled bool `json:"daily_spend_limit_enabled"`
	// Specifies whether the messaging profile is enabled or not.
	Enabled bool `json:"enabled"`
	// Telnyx product features the messaging customer can enable on the messaging
	// profile. Keys map to individual feature flags; unknown keys are accepted and
	// preserved for forward compatibility with rolling deployments.
	Features MessagingProfileFeatures `json:"features" api:"nullable"`
	// DEPRECATED: health check url service checking
	HealthWebhookURL string `json:"health_webhook_url" api:"nullable" format:"url"`
	// MM7 settings for inbound messages
	Mm7Metadata Mm7Metadata `json:"mm7_metadata" api:"nullable"`
	// enables SMS fallback for MMS messages.
	MmsFallBackToSMS bool `json:"mms_fall_back_to_sms"`
	// enables automated resizing of MMS media.
	MmsTranscoding bool `json:"mms_transcoding"`
	// Send messages only to mobile phone numbers.
	MobileOnly bool `json:"mobile_only"`
	// A user friendly name for the messaging profile.
	Name string `json:"name"`
	// Number Pool allows you to send messages from a pool of numbers of different
	// types, assigning weights to each type. The pool consists of all the long code
	// and toll free numbers assigned to the messaging profile.
	//
	// To disable this feature, set the object field to `null`.
	NumberPoolSettings NumberPoolSettings `json:"number_pool_settings" api:"nullable"`
	// The organization that owns this messaging profile.
	OrganizationID string `json:"organization_id"`
	// Identifies the type of the resource.
	//
	// Any of "messaging_profile".
	RecordType MessagingProfileRecordType `json:"record_type"`
	// Indicates whether message content redaction is enabled for this profile. When
	// enabled, message text, MMS media, and the counterparty phone number are redacted
	// in message records and reporting. Requires organization activation — contact
	// support to enable. The field is only present in responses for organizations with
	// redaction access.
	RedactionEnabled bool `json:"redaction_enabled"`
	// Determines how much information is redacted for privacy or compliance purposes.
	// Level 1: message records and reporting are redacted, but inbound webhook
	// payloads are not. Level 2 (default): message records, reporting, and inbound
	// webhook payloads are all redacted.
	RedactionLevel int64 `json:"redaction_level"`
	// The resource group ID associated with this messaging profile.
	ResourceGroupID string `json:"resource_group_id" api:"nullable"`
	// Enables automatic character encoding optimization for SMS messages. When
	// enabled, the system automatically selects the most efficient encoding (GSM-7 or
	// UCS-2) based on message content to maximize character limits and minimize costs.
	SmartEncoding bool `json:"smart_encoding"`
	// ISO 8601 formatted date indicating when the resource was updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// The URL shortener feature allows automatic replacement of URLs that were
	// generated using a public URL shortener service. Some examples include bit.do,
	// bit.ly, goo.gl, ht.ly, is.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com.
	// Such URLs are replaced with with links generated by Telnyx. The use of custom
	// links can improve branding and message deliverability.
	//
	// To disable this feature, set the object field to `null`.
	URLShortenerSettings URLShortenerSettings `json:"url_shortener_settings" api:"nullable"`
	// Secret used to authenticate with v1 endpoints.
	V1Secret string `json:"v1_secret"`
	// Determines which webhook format will be used, Telnyx API v1, v2, or a legacy
	// 2010-04-01 format.
	//
	// Any of "1", "2", "2010-04-01".
	WebhookAPIVersion MessagingProfileWebhookAPIVersion `json:"webhook_api_version"`
	// The failover URL where webhooks related to this messaging profile will be sent
	// if sending to the primary URL fails.
	WebhookFailoverURL string `json:"webhook_failover_url" api:"nullable" format:"url"`
	// The URL where webhooks related to this messaging profile will be sent.
	WebhookURL string `json:"webhook_url" api:"nullable" format:"url"`
	// Destinations to which the messaging profile is allowed to send. The elements in
	// the list must be valid ISO 3166-1 alpha-2 country codes. If set to `["*"]`, all
	// destinations will be allowed.
	WhitelistedDestinations []string `json:"whitelisted_destinations"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AIAssistantID           respjson.Field
		AlphaSender             respjson.Field
		CreatedAt               respjson.Field
		DailySpendLimit         respjson.Field
		DailySpendLimitEnabled  respjson.Field
		Enabled                 respjson.Field
		Features                respjson.Field
		HealthWebhookURL        respjson.Field
		Mm7Metadata             respjson.Field
		MmsFallBackToSMS        respjson.Field
		MmsTranscoding          respjson.Field
		MobileOnly              respjson.Field
		Name                    respjson.Field
		NumberPoolSettings      respjson.Field
		OrganizationID          respjson.Field
		RecordType              respjson.Field
		RedactionEnabled        respjson.Field
		RedactionLevel          respjson.Field
		ResourceGroupID         respjson.Field
		SmartEncoding           respjson.Field
		UpdatedAt               respjson.Field
		URLShortenerSettings    respjson.Field
		V1Secret                respjson.Field
		WebhookAPIVersion       respjson.Field
		WebhookFailoverURL      respjson.Field
		WebhookURL              respjson.Field
		WhitelistedDestinations respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfile) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type MessagingProfileRecordType string

const (
	MessagingProfileRecordTypeMessagingProfile MessagingProfileRecordType = "messaging_profile"
)

// Determines which webhook format will be used, Telnyx API v1, v2, or a legacy
// 2010-04-01 format.
type MessagingProfileWebhookAPIVersion string

const (
	MessagingProfileWebhookAPIVersionV1          MessagingProfileWebhookAPIVersion = "1"
	MessagingProfileWebhookAPIVersionV2          MessagingProfileWebhookAPIVersion = "2"
	MessagingProfileWebhookAPIVersionV2010_04_01 MessagingProfileWebhookAPIVersion = "2010-04-01"
)

// Telnyx product features the messaging customer can enable on the messaging
// profile. Keys map to individual feature flags; unknown keys are accepted and
// preserved for forward compatibility with rolling deployments.
type MessagingProfileFeatures struct {
	// Enables AI detection of inbound opt-out messages that do not follow the standard
	// STOP/UNSTOP/HELP opt-out keyword pattern. When enabled, the messaging platform
	// applies an AI model to identify non-standard opt-out requests (e.g.
	// natural-language phrases) and treats them as opt-outs.
	AIOptOutDetectionEnabled bool `json:"ai_opt_out_detection_enabled"`
	// Enables server-side chunking of outbound SMS. When enabled, an outbound message
	// that exceeds the maximum number of segments allowed for its destination (10
	// segments by default; some aggregators accept up to 25) is automatically split
	// into multiple child messages, each within the segment limit, and sent
	// sequentially in order. Splitting is encoding-aware: GSM-7 bodies split at
	// 153-character boundaries and UCS-2 bodies at 134-byte (67-character) boundaries.
	// When disabled (the default), messages exceeding the segment limit are rejected
	// with an error.
	AutoChunkLongMessages bool           `json:"auto_chunk_long_messages"`
	ExtraFields           map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AIOptOutDetectionEnabled respjson.Field
		AutoChunkLongMessages    respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileFeatures) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileFeatures) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this MessagingProfileFeatures to a
// MessagingProfileFeaturesParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// MessagingProfileFeaturesParam.Overrides()
func (r MessagingProfileFeatures) ToParam() MessagingProfileFeaturesParam {
	return param.Override[MessagingProfileFeaturesParam](json.RawMessage(r.RawJSON()))
}

// Telnyx product features the messaging customer can enable on the messaging
// profile. Keys map to individual feature flags; unknown keys are accepted and
// preserved for forward compatibility with rolling deployments.
type MessagingProfileFeaturesParam struct {
	// Enables AI detection of inbound opt-out messages that do not follow the standard
	// STOP/UNSTOP/HELP opt-out keyword pattern. When enabled, the messaging platform
	// applies an AI model to identify non-standard opt-out requests (e.g.
	// natural-language phrases) and treats them as opt-outs.
	AIOptOutDetectionEnabled param.Opt[bool] `json:"ai_opt_out_detection_enabled,omitzero"`
	// Enables server-side chunking of outbound SMS. When enabled, an outbound message
	// that exceeds the maximum number of segments allowed for its destination (10
	// segments by default; some aggregators accept up to 25) is automatically split
	// into multiple child messages, each within the segment limit, and sent
	// sequentially in order. Splitting is encoding-aware: GSM-7 bodies split at
	// 153-character boundaries and UCS-2 bodies at 134-byte (67-character) boundaries.
	// When disabled (the default), messages exceeding the segment limit are rejected
	// with an error.
	AutoChunkLongMessages param.Opt[bool] `json:"auto_chunk_long_messages,omitzero"`
	ExtraFields           map[string]any  `json:"-"`
	paramObj
}

func (r MessagingProfileFeaturesParam) MarshalJSON() (data []byte, err error) {
	type shadow MessagingProfileFeaturesParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *MessagingProfileFeaturesParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MM7 settings for inbound messages
type Mm7Metadata struct {
	// Failover webhook URL to receive inbound MM7 traffic
	Mm7FailoverWebhookURL string `json:"mm7_failover_webhook_url" format:"url"`
	// Webhook URL to receive inbound MM7 traffic
	Mm7WebhookURL string `json:"mm7_webhook_url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mm7FailoverWebhookURL respjson.Field
		Mm7WebhookURL         respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Mm7Metadata) RawJSON() string { return r.JSON.raw }
func (r *Mm7Metadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Mm7Metadata to a Mm7MetadataParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// Mm7MetadataParam.Overrides()
func (r Mm7Metadata) ToParam() Mm7MetadataParam {
	return param.Override[Mm7MetadataParam](json.RawMessage(r.RawJSON()))
}

// MM7 settings for inbound messages
type Mm7MetadataParam struct {
	// Failover webhook URL to receive inbound MM7 traffic
	Mm7FailoverWebhookURL param.Opt[string] `json:"mm7_failover_webhook_url,omitzero" format:"url"`
	// Webhook URL to receive inbound MM7 traffic
	Mm7WebhookURL param.Opt[string] `json:"mm7_webhook_url,omitzero" format:"url"`
	paramObj
}

func (r Mm7MetadataParam) MarshalJSON() (data []byte, err error) {
	type shadow Mm7MetadataParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *Mm7MetadataParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Number Pool allows you to send messages from a pool of numbers of different
// types, assigning weights to each type. The pool consists of all the long code
// and toll free numbers assigned to the messaging profile.
//
// To disable this feature, set the object field to `null`.
type NumberPoolSettings struct {
	// Defines the probability weight for a Long Code number to be selected when
	// sending a message. The higher the weight the higher the probability. The sum of
	// the weights for all number types does not necessarily need to add to 100. Weight
	// must be a non-negative number, and when equal to zero it will remove the number
	// type from the pool.
	LongCodeWeight float64 `json:"long_code_weight" api:"required"`
	// If set to true all unhealthy numbers will be automatically excluded from the
	// pool. Health metrics per number are calculated on a regular basis, taking into
	// account the deliverability rate and the amount of messages marked as spam by
	// upstream carriers. Numbers with a deliverability rate below 25% or spam ratio
	// over 75% will be considered unhealthy.
	SkipUnhealthy bool `json:"skip_unhealthy" api:"required"`
	// Defines the probability weight for a Toll Free number to be selected when
	// sending a message. The higher the weight the higher the probability. The sum of
	// the weights for all number types does not necessarily need to add to 100. Weight
	// must be a non-negative number, and when equal to zero it will remove the number
	// type from the pool.
	TollFreeWeight float64 `json:"toll_free_weight" api:"required"`
	// If set to true, Number Pool will try to choose a sending number with the same
	// area code as the destination number. If there are no such numbers available, a
	// nunber with a different area code will be chosen. Currently only NANP numbers
	// are supported.
	Geomatch bool `json:"geomatch"`
	// If set to true, Number Pool will try to choose the same sending number for all
	// messages to a particular recipient. If the sending number becomes unhealthy and
	// `skip_unhealthy` is set to true, a new number will be chosen.
	StickySender bool `json:"sticky_sender"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LongCodeWeight respjson.Field
		SkipUnhealthy  respjson.Field
		TollFreeWeight respjson.Field
		Geomatch       respjson.Field
		StickySender   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberPoolSettings) RawJSON() string { return r.JSON.raw }
func (r *NumberPoolSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NumberPoolSettings to a NumberPoolSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NumberPoolSettingsParam.Overrides()
func (r NumberPoolSettings) ToParam() NumberPoolSettingsParam {
	return param.Override[NumberPoolSettingsParam](json.RawMessage(r.RawJSON()))
}

// Number Pool allows you to send messages from a pool of numbers of different
// types, assigning weights to each type. The pool consists of all the long code
// and toll free numbers assigned to the messaging profile.
//
// To disable this feature, set the object field to `null`.
//
// The properties LongCodeWeight, SkipUnhealthy, TollFreeWeight are required.
type NumberPoolSettingsParam struct {
	// Defines the probability weight for a Long Code number to be selected when
	// sending a message. The higher the weight the higher the probability. The sum of
	// the weights for all number types does not necessarily need to add to 100. Weight
	// must be a non-negative number, and when equal to zero it will remove the number
	// type from the pool.
	LongCodeWeight float64 `json:"long_code_weight" api:"required"`
	// If set to true all unhealthy numbers will be automatically excluded from the
	// pool. Health metrics per number are calculated on a regular basis, taking into
	// account the deliverability rate and the amount of messages marked as spam by
	// upstream carriers. Numbers with a deliverability rate below 25% or spam ratio
	// over 75% will be considered unhealthy.
	SkipUnhealthy bool `json:"skip_unhealthy" api:"required"`
	// Defines the probability weight for a Toll Free number to be selected when
	// sending a message. The higher the weight the higher the probability. The sum of
	// the weights for all number types does not necessarily need to add to 100. Weight
	// must be a non-negative number, and when equal to zero it will remove the number
	// type from the pool.
	TollFreeWeight float64 `json:"toll_free_weight" api:"required"`
	// If set to true, Number Pool will try to choose a sending number with the same
	// area code as the destination number. If there are no such numbers available, a
	// nunber with a different area code will be chosen. Currently only NANP numbers
	// are supported.
	Geomatch param.Opt[bool] `json:"geomatch,omitzero"`
	// If set to true, Number Pool will try to choose the same sending number for all
	// messages to a particular recipient. If the sending number becomes unhealthy and
	// `skip_unhealthy` is set to true, a new number will be chosen.
	StickySender param.Opt[bool] `json:"sticky_sender,omitzero"`
	paramObj
}

func (r NumberPoolSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow NumberPoolSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NumberPoolSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The URL shortener feature allows automatic replacement of URLs that were
// generated using a public URL shortener service. Some examples include bit.do,
// bit.ly, goo.gl, ht.ly, is.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com.
// Such URLs are replaced with with links generated by Telnyx. The use of custom
// links can improve branding and message deliverability.
//
// To disable this feature, set the object field to `null`.
type URLShortenerSettings struct {
	// One of the domains provided by the Telnyx URL shortener service.
	Domain string `json:"domain" api:"required"`
	// Optional prefix that can be used to identify your brand, and will appear in the
	// Telnyx generated URLs after the domain name.
	Prefix string `json:"prefix"`
	// When true, preserves the original message body if URL replacement would increase
	// the number of SMS message parts (segments).
	PreventAdditionalSegments bool `json:"prevent_additional_segments"`
	// Use the link replacement tool only for links that are specifically blacklisted
	// by Telnyx.
	ReplaceBlacklistOnly bool `json:"replace_blacklist_only"`
	// Receive webhooks for when your replaced links are clicked. Webhooks are sent to
	// the webhooks on the messaging profile.
	SendWebhooks bool `json:"send_webhooks"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Domain                    respjson.Field
		Prefix                    respjson.Field
		PreventAdditionalSegments respjson.Field
		ReplaceBlacklistOnly      respjson.Field
		SendWebhooks              respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r URLShortenerSettings) RawJSON() string { return r.JSON.raw }
func (r *URLShortenerSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this URLShortenerSettings to a URLShortenerSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// URLShortenerSettingsParam.Overrides()
func (r URLShortenerSettings) ToParam() URLShortenerSettingsParam {
	return param.Override[URLShortenerSettingsParam](json.RawMessage(r.RawJSON()))
}

// The URL shortener feature allows automatic replacement of URLs that were
// generated using a public URL shortener service. Some examples include bit.do,
// bit.ly, goo.gl, ht.ly, is.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com.
// Such URLs are replaced with with links generated by Telnyx. The use of custom
// links can improve branding and message deliverability.
//
// To disable this feature, set the object field to `null`.
//
// The property Domain is required.
type URLShortenerSettingsParam struct {
	// One of the domains provided by the Telnyx URL shortener service.
	Domain string `json:"domain" api:"required"`
	// Optional prefix that can be used to identify your brand, and will appear in the
	// Telnyx generated URLs after the domain name.
	Prefix param.Opt[string] `json:"prefix,omitzero"`
	// When true, preserves the original message body if URL replacement would increase
	// the number of SMS message parts (segments).
	PreventAdditionalSegments param.Opt[bool] `json:"prevent_additional_segments,omitzero"`
	// Use the link replacement tool only for links that are specifically blacklisted
	// by Telnyx.
	ReplaceBlacklistOnly param.Opt[bool] `json:"replace_blacklist_only,omitzero"`
	// Receive webhooks for when your replaced links are clicked. Webhooks are sent to
	// the webhooks on the messaging profile.
	SendWebhooks param.Opt[bool] `json:"send_webhooks,omitzero"`
	paramObj
}

func (r URLShortenerSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow URLShortenerSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *URLShortenerSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileNewResponse struct {
	Data MessagingProfile `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileNewResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileGetResponse struct {
	Data MessagingProfile `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileGetResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileUpdateResponse struct {
	Data MessagingProfile `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileDeleteResponse struct {
	Data MessagingProfile `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileGetMetricsResponse struct {
	// Detailed metrics for a messaging profile.
	Data map[string]any `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingProfileGetMetricsResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingProfileGetMetricsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingProfileNewParams struct {
	// A user friendly name for the messaging profile.
	Name string `json:"name" api:"required"`
	// Destinations to which the messaging profile is allowed to send. The elements in
	// the list must be valid ISO 3166-1 alpha-2 country codes. If set to `["*"]` all
	// destinations will be allowed.
	WhitelistedDestinations []string `json:"whitelisted_destinations,omitzero" api:"required"`
	// The AI assistant ID to associate with this messaging profile.
	AIAssistantID param.Opt[string] `json:"ai_assistant_id,omitzero"`
	// The alphanumeric sender ID to use when sending to destinations that require an
	// alphanumeric sender ID.
	AlphaSender param.Opt[string] `json:"alpha_sender,omitzero"`
	// A URL to receive health check webhooks for numbers in this profile.
	HealthWebhookURL param.Opt[string] `json:"health_webhook_url,omitzero" format:"url"`
	// The resource group ID to associate with this messaging profile.
	ResourceGroupID param.Opt[string] `json:"resource_group_id,omitzero"`
	// The failover URL where webhooks related to this messaging profile will be sent
	// if sending to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this messaging profile will be sent.
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	// The maximum amount of money (in USD) that can be spent by this profile before
	// midnight UTC.
	DailySpendLimit param.Opt[string] `json:"daily_spend_limit,omitzero"`
	// Whether to enforce the value configured by `daily_spend_limit`.
	DailySpendLimitEnabled param.Opt[bool] `json:"daily_spend_limit_enabled,omitzero"`
	// Specifies whether the messaging profile is enabled or not.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// enables SMS fallback for MMS messages.
	MmsFallBackToSMS param.Opt[bool] `json:"mms_fall_back_to_sms,omitzero"`
	// enables automated resizing of MMS media.
	MmsTranscoding param.Opt[bool] `json:"mms_transcoding,omitzero"`
	// Send messages only to mobile phone numbers.
	MobileOnly param.Opt[bool] `json:"mobile_only,omitzero"`
	// Enables message content redaction for allowlisted organizations. Contact support
	// to enable access. For organizations not on the allowlist, creation uses
	// redaction_enabled=false and redaction_level=2.
	RedactionEnabled param.Opt[bool] `json:"redaction_enabled,omitzero"`
	// Applies when redaction_enabled is true. Level 1 redacts message records and
	// reporting, but not inbound webhook payloads. Level 2 (default) also redacts
	// message body, media, and source phone number in inbound webhook payloads.
	// Available only to allowlisted organizations. For organizations not on the
	// allowlist, creation uses redaction_enabled=false and redaction_level=2.
	RedactionLevel param.Opt[int64] `json:"redaction_level,omitzero"`
	// Enables automatic character encoding optimization for SMS messages. When
	// enabled, the system automatically selects the most efficient encoding (GSM-7 or
	// UCS-2) based on message content to maximize character limits and minimize costs.
	SmartEncoding param.Opt[bool] `json:"smart_encoding,omitzero"`
	// Telnyx product features the messaging customer can enable on the messaging
	// profile. Keys map to individual feature flags; unknown keys are accepted and
	// preserved for forward compatibility with rolling deployments.
	Features MessagingProfileFeaturesParam `json:"features,omitzero"`
	// MM7 settings for inbound messages
	Mm7Metadata Mm7MetadataParam `json:"mm7_metadata,omitzero"`
	// Number Pool allows you to send messages from a pool of numbers of different
	// types, assigning weights to each type. The pool consists of all the long code
	// and toll free numbers assigned to the messaging profile.
	//
	// To disable this feature, set the object field to `null`.
	NumberPoolSettings NumberPoolSettingsParam `json:"number_pool_settings,omitzero"`
	// The URL shortener feature allows automatic replacement of URLs that were
	// generated using a public URL shortener service. Some examples include bit.do,
	// bit.ly, goo.gl, ht.ly, is.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com.
	// Such URLs are replaced with with links generated by Telnyx. The use of custom
	// links can improve branding and message deliverability.
	//
	// To disable this feature, set the object field to `null`.
	URLShortenerSettings URLShortenerSettingsParam `json:"url_shortener_settings,omitzero"`
	// Determines which webhook format will be used, Telnyx API v1, v2, or a legacy
	// 2010-04-01 format.
	//
	// Any of "1", "2", "2010-04-01".
	WebhookAPIVersion MessagingProfileNewParamsWebhookAPIVersion `json:"webhook_api_version,omitzero"`
	paramObj
}

func (r MessagingProfileNewParams) MarshalJSON() (data []byte, err error) {
	type shadow MessagingProfileNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessagingProfileNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Determines which webhook format will be used, Telnyx API v1, v2, or a legacy
// 2010-04-01 format.
type MessagingProfileNewParamsWebhookAPIVersion string

const (
	MessagingProfileNewParamsWebhookAPIVersionV1          MessagingProfileNewParamsWebhookAPIVersion = "1"
	MessagingProfileNewParamsWebhookAPIVersionV2          MessagingProfileNewParamsWebhookAPIVersion = "2"
	MessagingProfileNewParamsWebhookAPIVersionV2010_04_01 MessagingProfileNewParamsWebhookAPIVersion = "2010-04-01"
)

type MessagingProfileUpdateParams struct {
	// The ID of the AI assistant associated with this messaging profile.
	AIAssistantID param.Opt[string] `json:"ai_assistant_id,omitzero"`
	// The alphanumeric sender ID to use when sending to destinations that require an
	// alphanumeric sender ID.
	AlphaSender param.Opt[string] `json:"alpha_sender,omitzero"`
	// The failover URL where webhooks related to this messaging profile will be sent
	// if sending to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this messaging profile will be sent.
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	// The maximum amount of money (in USD) that can be spent by this profile before
	// midnight UTC.
	DailySpendLimit param.Opt[string] `json:"daily_spend_limit,omitzero"`
	// Whether to enforce the value configured by `daily_spend_limit`.
	DailySpendLimitEnabled param.Opt[bool] `json:"daily_spend_limit_enabled,omitzero"`
	// Specifies whether the messaging profile is enabled or not.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// enables SMS fallback for MMS messages.
	MmsFallBackToSMS param.Opt[bool] `json:"mms_fall_back_to_sms,omitzero"`
	// enables automated resizing of MMS media.
	MmsTranscoding param.Opt[bool] `json:"mms_transcoding,omitzero"`
	// Send messages only to mobile phone numbers.
	MobileOnly param.Opt[bool] `json:"mobile_only,omitzero"`
	// A user friendly name for the messaging profile.
	Name param.Opt[string] `json:"name,omitzero"`
	// Enables message content redaction for allowlisted organizations. Contact support
	// to enable access. Updates to these fields are ignored for organizations not on
	// the allowlist.
	RedactionEnabled param.Opt[bool] `json:"redaction_enabled,omitzero"`
	// Applies when redaction_enabled is true. Level 1 redacts message records and
	// reporting, but not inbound webhook payloads. Level 2 (default) also redacts
	// message body, media, and source phone number in inbound webhook payloads.
	// Available only to allowlisted organizations. Updates to these fields are ignored
	// for organizations not on the allowlist.
	RedactionLevel param.Opt[int64] `json:"redaction_level,omitzero"`
	// Enables automatic character encoding optimization for SMS messages. When
	// enabled, the system automatically selects the most efficient encoding (GSM-7 or
	// UCS-2) based on message content to maximize character limits and minimize costs.
	SmartEncoding param.Opt[bool] `json:"smart_encoding,omitzero"`
	// Secret used to authenticate with v1 endpoints.
	V1Secret param.Opt[string] `json:"v1_secret,omitzero"`
	// Telnyx product features the messaging customer can enable on the messaging
	// profile. Keys map to individual feature flags; unknown keys are accepted and
	// preserved for forward compatibility with rolling deployments.
	Features MessagingProfileFeaturesParam `json:"features,omitzero"`
	// MM7 settings for inbound messages
	Mm7Metadata Mm7MetadataParam `json:"mm7_metadata,omitzero"`
	// Number Pool allows you to send messages from a pool of numbers of different
	// types, assigning weights to each type. The pool consists of all the long code
	// and toll free numbers assigned to the messaging profile.
	//
	// To disable this feature, set the object field to `null`.
	NumberPoolSettings NumberPoolSettingsParam `json:"number_pool_settings,omitzero"`
	// The URL shortener feature allows automatic replacement of URLs that were
	// generated using a public URL shortener service. Some examples include bit.do,
	// bit.ly, goo.gl, ht.ly, is.gd, ow.ly, rebrand.ly, t.co, tiny.cc, and tinyurl.com.
	// Such URLs are replaced with with links generated by Telnyx. The use of custom
	// links can improve branding and message deliverability.
	//
	// To disable this feature, set the object field to `null`.
	URLShortenerSettings URLShortenerSettingsParam `json:"url_shortener_settings,omitzero"`
	// Determines which webhook format will be used, Telnyx API v1, v2, or a legacy
	// 2010-04-01 format.
	//
	// Any of "1", "2", "2010-04-01".
	WebhookAPIVersion MessagingProfileUpdateParamsWebhookAPIVersion `json:"webhook_api_version,omitzero"`
	// Destinations to which the messaging profile is allowed to send. The elements in
	// the list must be valid ISO 3166-1 alpha-2 country codes. If set to `["*"]`, all
	// destinations will be allowed.
	//
	// This field is required if the messaging profile doesn't have it defined yet.
	WhitelistedDestinations []string `json:"whitelisted_destinations,omitzero"`
	paramObj
}

func (r MessagingProfileUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow MessagingProfileUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessagingProfileUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Determines which webhook format will be used, Telnyx API v1, v2, or a legacy
// 2010-04-01 format.
type MessagingProfileUpdateParamsWebhookAPIVersion string

const (
	MessagingProfileUpdateParamsWebhookAPIVersionV1          MessagingProfileUpdateParamsWebhookAPIVersion = "1"
	MessagingProfileUpdateParamsWebhookAPIVersionV2          MessagingProfileUpdateParamsWebhookAPIVersion = "2"
	MessagingProfileUpdateParamsWebhookAPIVersionV2010_04_01 MessagingProfileUpdateParamsWebhookAPIVersion = "2010-04-01"
)

type MessagingProfileListParams struct {
	// Filter profiles by name containing the given string.
	FilterNameContains param.Opt[string] `query:"filter[name][contains],omitzero" json:"-"`
	// Filter profiles by exact name match.
	FilterNameEq param.Opt[string] `query:"filter[name][eq],omitzero" json:"-"`
	PageNumber   param.Opt[int64]  `query:"page[number],omitzero" json:"-"`
	PageSize     param.Opt[int64]  `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally: filter[name]
	Filter MessagingProfileListParamsFilter `query:"filter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileListParams]'s query parameters as
// `url.Values`.
func (r MessagingProfileListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally: filter[name]
type MessagingProfileListParamsFilter struct {
	// Filter by name
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileListParamsFilter]'s query parameters as
// `url.Values`.
func (r MessagingProfileListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessagingProfileListAlphanumericSenderIDsParams struct {
	// Page number to retrieve (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items to return per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileListAlphanumericSenderIDsParams]'s query
// parameters as `url.Values`.
func (r MessagingProfileListAlphanumericSenderIDsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessagingProfileListPhoneNumbersParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileListPhoneNumbersParams]'s query parameters
// as `url.Values`.
func (r MessagingProfileListPhoneNumbersParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessagingProfileListShortCodesParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileListShortCodesParams]'s query parameters as
// `url.Values`.
func (r MessagingProfileListShortCodesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessagingProfileGetMetricsParams struct {
	// The time frame for metrics.
	//
	// Any of "1h", "3h", "24h", "3d", "7d", "30d".
	TimeFrame MessagingMetricsTimeFrame `query:"time_frame,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessagingProfileGetMetricsParams]'s query parameters as
// `url.Values`.
func (r MessagingProfileGetMetricsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
