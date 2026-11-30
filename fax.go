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
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Programmable fax command operations
//
// FaxService contains methods and other services that help with interacting with
// the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFaxService] method instead.
type FaxService struct {
	Options []option.RequestOption
	// Programmable fax command operations
	Actions FaxActionService
}

// NewFaxService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewFaxService(opts ...option.RequestOption) (r FaxService) {
	r = FaxService{}
	r.Options = opts
	r.Actions = NewFaxActionService(opts...)
	return
}

// Send a fax. Each media file is validated on its own:
//
//   - **File size:** up to 50,000,000 bytes (50 MB) during media processing. Word,
//     RTF, and text files are measured after conversion to PDF. A larger file fails
//     with `file_size_limit_exceeded`. Uploads in the multipart `contents` field are
//     limited to 20 MB.
//   - **Page count:** up to 350 pages. A longer file fails with
//     `page_count_limit_exceeded`.
//   - **Page dimensions:** each PDF page's width and height (its MediaBox multiplied
//     by its `/UserUnit`) can currently be up to 48 in (3,456 points); exactly 48 in
//     is accepted. A larger page fails with `page_dimension_limit_exceeded`.
//
// Validation runs asynchronously after this request returns `202` and before any
// call is placed. A file that fails validation fails the fax, and the `fax.failed`
// webhook carries the matching `failure_reason`. See
// [Media requirements and limits](https://developers.telnyx.com/docs/programmable-fax/send-a-fax-api#media-requirements-and-limits).
//
// **Supported file formats:**
//
//   - PDF (`application/pdf`)
//   - TIFF (`application/tiff`, `image/tiff`)
//   - JPEG (`image/jpeg`)
//   - PNG (`image/png`)
//   - Microsoft Word `.doc` (`application/msword`)
//   - Microsoft Word `.docx`
//     (`application/vnd.openxmlformats-officedocument.wordprocessingml.document`)
//   - Rich Text Format `.rtf` (`application/rtf`)
//   - Plain text `.txt` (`text/plain`)
//
// **Expected Webhooks:**
//
// - `fax.queued`
// - `fax.media.processed`
// - `fax.sending.started`
// - `fax.delivered`
// - `fax.failed`
func (r *FaxService) New(ctx context.Context, body FaxNewParams, opts ...option.RequestOption) (res *FaxNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "faxes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the details of a single fax, including its current status.
func (r *FaxService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *FaxGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("faxes/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieve a paginated list of faxes sent or received on your account.
func (r *FaxService) List(ctx context.Context, query FaxListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[Fax], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "faxes"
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

// Retrieve a paginated list of faxes sent or received on your account.
func (r *FaxService) ListAutoPaging(ctx context.Context, query FaxListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[Fax] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Delete a fax resource from your account.
func (r *FaxService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("faxes/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type Fax struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// The ID of the connection used to send the fax.
	ConnectionID string `json:"connection_id"`
	// ISO 8601 timestamp when resource was created
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The direction of the fax.
	//
	// Any of "inbound", "outbound".
	Direction FaxDirection `json:"direction"`
	// Customer-facing failure reason for the fax. Present on every fax object (null
	// when the fax has not failed). Mapped from the more granular
	// `internal_failure_reason`. Common values include: `receiver_call_dropped`,
	// `sender_call_dropped`, `sender_canceled`, `carrier_lost`, `service_unavailable`,
	// `fax_signaling_error`, `receiver_communication_error`,
	// `sender_communication_error`, `receiver_decline`,
	// `receiver_recovery_on_timer_expire`, `receiver_no_response`,
	// `receiver_invalid_number_format`, `receiver_no_answer`,
	// `receiver_incompatible_destination`, `receiver_unallocated_number`,
	// `destination_unreachable`, `user_busy`, `invalid_ecm_response_from_receiver`,
	// `fax_initial_communication_timeout`, `destination_not_in_service_plan`,
	// `account_disabled`, `destination_invalid`, `no_outbound_profile`,
	// `destination_not_in_countries_whitelist`, `user_channel_limit_exceeded`,
	// `outbound_profile_channel_limit_exceeded`, `connection_channel_limit_exceeded`,
	// `outbound_profile_daily_spend_limit_exceeded`, `unverified_origination_number`,
	// `unverified_destination_not_allowed`, `file_format_invalid`,
	// `file_download_failed`, `file_size_limit_exceeded`, `page_count_limit_exceeded`,
	// `page_dimension_limit_exceeded`, `media_processing_exception`.
	FailureReason string `json:"failure_reason" api:"nullable"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from"`
	// The string used as the caller id name (SIP From Display Name) presented to the
	// destination (`to` number).
	FromDisplayName string `json:"from_display_name"`
	// Internal, more granular failure reason for the fax. Present on every fax object
	// (null when the fax has not failed). Useful for deeper debugging beyond the
	// customer-facing `failure_reason`.
	InternalFailureReason string `json:"internal_failure_reason" api:"nullable"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName string `json:"media_name"`
	// The URL (or list of URLs) to the fax document. Supported formats: PDF, TIFF,
	// JPEG, PNG, DOC, DOCX, RTF, and TXT. media_url and media_name/contents can't be
	// submitted together.
	MediaURL string `json:"media_url"`
	// If `store_preview` was set to `true`, this is a link to temporary location. Link
	// expires after 10 minutes.
	PreviewURL string `json:"preview_url"`
	// The quality of the fax. The `ultra` settings provides the highest quality
	// available, but also present longer fax processing times. `ultra_light` is best
	// suited for images, wihle `ultra_dark` is best suited for text.
	//
	// Any of "normal", "high", "very_high", "ultra_light", "ultra_dark".
	Quality Quality `json:"quality"`
	// Identifies the type of the resource.
	//
	// Any of "fax".
	RecordType FaxRecordType `json:"record_type"`
	// Status of the fax
	//
	// Any of "queued", "media.processed", "originated", "sending", "delivered",
	// "failed", "initiated", "receiving", "media.processing", "received".
	Status FaxStatus `json:"status"`
	// Should fax media be stored on temporary URL. It does not support media_name.
	StoreMedia bool `json:"store_media"`
	// If store_media was set to true, this is a link to temporary location. Link
	// expires after 10 minutes.
	StoredMediaURL string `json:"stored_media_url"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to"`
	// ISO 8601 timestamp when resource was updated
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Optional failover URL that will receive fax webhooks if webhook_url doesn't
	// return a 2XX response
	WebhookFailoverURL string `json:"webhook_failover_url"`
	// URL that will receive fax webhooks
	WebhookURL string `json:"webhook_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		ClientState           respjson.Field
		ConnectionID          respjson.Field
		CreatedAt             respjson.Field
		Direction             respjson.Field
		FailureReason         respjson.Field
		From                  respjson.Field
		FromDisplayName       respjson.Field
		InternalFailureReason respjson.Field
		MediaName             respjson.Field
		MediaURL              respjson.Field
		PreviewURL            respjson.Field
		Quality               respjson.Field
		RecordType            respjson.Field
		Status                respjson.Field
		StoreMedia            respjson.Field
		StoredMediaURL        respjson.Field
		To                    respjson.Field
		UpdatedAt             respjson.Field
		WebhookFailoverURL    respjson.Field
		WebhookURL            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Fax) RawJSON() string { return r.JSON.raw }
func (r *Fax) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The direction of the fax.
type FaxDirection string

const (
	FaxDirectionInbound  FaxDirection = "inbound"
	FaxDirectionOutbound FaxDirection = "outbound"
)

// Identifies the type of the resource.
type FaxRecordType string

const (
	FaxRecordTypeFax FaxRecordType = "fax"
)

// Status of the fax
type FaxStatus string

const (
	FaxStatusQueued          FaxStatus = "queued"
	FaxStatusMediaProcessed  FaxStatus = "media.processed"
	FaxStatusOriginated      FaxStatus = "originated"
	FaxStatusSending         FaxStatus = "sending"
	FaxStatusDelivered       FaxStatus = "delivered"
	FaxStatusFailed          FaxStatus = "failed"
	FaxStatusInitiated       FaxStatus = "initiated"
	FaxStatusReceiving       FaxStatus = "receiving"
	FaxStatusMediaProcessing FaxStatus = "media.processing"
	FaxStatusReceived        FaxStatus = "received"
)

// The quality of the fax. The `ultra` settings provides the highest quality
// available, but also present longer fax processing times. `ultra_light` is best
// suited for images, wihle `ultra_dark` is best suited for text.
type Quality string

const (
	QualityNormal     Quality = "normal"
	QualityHigh       Quality = "high"
	QualityVeryHigh   Quality = "very_high"
	QualityUltraLight Quality = "ultra_light"
	QualityUltraDark  Quality = "ultra_dark"
)

type FaxNewResponse struct {
	Data Fax `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxNewResponse) RawJSON() string { return r.JSON.raw }
func (r *FaxNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxGetResponse struct {
	Data Fax `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxGetResponse) RawJSON() string { return r.JSON.raw }
func (r *FaxGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxNewParams struct {
	// The connection ID to send the fax with.
	ConnectionID string `json:"connection_id" api:"required"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from" api:"required"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to" api:"required"`
	// The black threshold percentage for monochrome faxes. Only applicable if
	// `monochrome` is set to `true`.
	BlackThreshold param.Opt[int64] `json:"black_threshold,omitzero"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// The `from_display_name` string to be used as the caller id name (SIP From
	// Display Name) presented to the destination (`to` number). The string should have
	// a maximum of 128 characters, containing only letters, numbers, spaces, and
	// -\_~!.+ special characters. If ommited, the display name will be the same as the
	// number in the `from` field.
	FromDisplayName param.Opt[string] `json:"from_display_name,omitzero"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName param.Opt[string] `json:"media_name,omitzero"`
	// The URL (or list of URLs) to the fax document. Supported formats: PDF, TIFF,
	// JPEG, PNG, DOC, DOCX, RTF, and TXT. media_url and media_name/contents can't be
	// submitted together.
	MediaURL param.Opt[string] `json:"media_url,omitzero"`
	// The flag to enable monochrome, true black and white fax results.
	Monochrome param.Opt[bool] `json:"monochrome,omitzero"`
	// Should fax media be stored on temporary URL. It does not support media_name,
	// they can't be submitted together.
	StoreMedia param.Opt[bool] `json:"store_media,omitzero"`
	// Should fax preview be stored on temporary URL.
	StorePreview param.Opt[bool] `json:"store_preview,omitzero"`
	// The flag to disable the T.38 protocol.
	T38Enabled param.Opt[bool] `json:"t38_enabled,omitzero"`
	// Use this field to override the URL to which Telnyx will send subsequent webhooks
	// for this fax.
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero"`
	// The format for the preview file in case the `store_preview` is `true`.
	//
	// Any of "pdf", "tiff".
	PreviewFormat FaxNewParamsPreviewFormat `json:"preview_format,omitzero"`
	// The quality of the fax. The `ultra` settings provides the highest quality
	// available, but also present longer fax processing times. `ultra_light` is best
	// suited for images, wihle `ultra_dark` is best suited for text.
	//
	// Any of "normal", "high", "very_high", "ultra_light", "ultra_dark".
	Quality Quality `json:"quality,omitzero"`
	paramObj
}

func (r FaxNewParams) MarshalJSON() (data []byte, err error) {
	type shadow FaxNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FaxNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The format for the preview file in case the `store_preview` is `true`.
type FaxNewParamsPreviewFormat string

const (
	FaxNewParamsPreviewFormatPdf  FaxNewParamsPreviewFormat = "pdf"
	FaxNewParamsPreviewFormatTiff FaxNewParamsPreviewFormat = "tiff"
)

type FaxListParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally:
	// filter[created_at][gte], filter[created_at][gt], filter[created_at][lte],
	// filter[created_at][lt], filter[direction][eq], filter[from][eq], filter[to][eq]
	Filter FaxListParamsFilter `query:"filter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FaxListParams]'s query parameters as `url.Values`.
func (r FaxListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally:
// filter[created_at][gte], filter[created_at][gt], filter[created_at][lte],
// filter[created_at][lt], filter[direction][eq], filter[from][eq], filter[to][eq]
type FaxListParamsFilter struct {
	// Date range filtering operations for fax creation timestamp
	CreatedAt FaxListParamsFilterCreatedAt `query:"created_at,omitzero" json:"-"`
	// Direction filtering operations
	Direction FaxListParamsFilterDirection `query:"direction,omitzero" json:"-"`
	// From number filtering operations
	From FaxListParamsFilterFrom `query:"from,omitzero" json:"-"`
	// To number filtering operations
	To FaxListParamsFilterTo `query:"to,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FaxListParamsFilter]'s query parameters as `url.Values`.
func (r FaxListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Date range filtering operations for fax creation timestamp
type FaxListParamsFilterCreatedAt struct {
	// ISO 8601 date time for filtering faxes created after that date
	Gt param.Opt[time.Time] `query:"gt,omitzero" format:"date-time" json:"-"`
	// ISO 8601 date time for filtering faxes created after or on that date
	Gte param.Opt[time.Time] `query:"gte,omitzero" format:"date-time" json:"-"`
	// ISO 8601 formatted date time for filtering faxes created before that date
	Lt param.Opt[time.Time] `query:"lt,omitzero" format:"date-time" json:"-"`
	// ISO 8601 formatted date time for filtering faxes created on or before that date
	Lte param.Opt[time.Time] `query:"lte,omitzero" format:"date-time" json:"-"`
	paramObj
}

// URLQuery serializes [FaxListParamsFilterCreatedAt]'s query parameters as
// `url.Values`.
func (r FaxListParamsFilterCreatedAt) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Direction filtering operations
type FaxListParamsFilterDirection struct {
	// The direction, inbound or outbound, for filtering faxes sent from this account
	Eq param.Opt[string] `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FaxListParamsFilterDirection]'s query parameters as
// `url.Values`.
func (r FaxListParamsFilterDirection) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// From number filtering operations
type FaxListParamsFilterFrom struct {
	// The phone number, in E.164 format for filtering faxes sent from this number
	Eq param.Opt[string] `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FaxListParamsFilterFrom]'s query parameters as
// `url.Values`.
func (r FaxListParamsFilterFrom) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// To number filtering operations
type FaxListParamsFilterTo struct {
	// The phone number, in E.164 format for filtering faxes sent to this number
	Eq param.Opt[string] `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FaxListParamsFilterTo]'s query parameters as `url.Values`.
func (r FaxListParamsFilterTo) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
