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
	"github.com/tidwall/gjson"
)

// Configure your phone numbers
//
// PhoneNumberService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPhoneNumberService] method instead.
type PhoneNumberService struct {
	Options []option.RequestOption
	// Configure your phone numbers
	Actions      PhoneNumberActionService
	CsvDownloads PhoneNumberCsvDownloadService
	// Background jobs performed over a batch of phone numbers
	Jobs PhoneNumberJobService
	// Configure your phone numbers
	Messaging PhoneNumberMessagingService
	// Configure your phone numbers
	Voice PhoneNumberVoiceService
	// Voicemail API
	Voicemail PhoneNumberVoicemailService
}

// NewPhoneNumberService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPhoneNumberService(opts ...option.RequestOption) (r PhoneNumberService) {
	r = PhoneNumberService{}
	r.Options = opts
	r.Actions = NewPhoneNumberActionService(opts...)
	r.CsvDownloads = NewPhoneNumberCsvDownloadService(opts...)
	r.Jobs = NewPhoneNumberJobService(opts...)
	r.Messaging = NewPhoneNumberMessagingService(opts...)
	r.Voice = NewPhoneNumberVoiceService(opts...)
	r.Voicemail = NewPhoneNumberVoicemailService(opts...)
	return
}

// Returns the detailed configuration and current state of the phone number
// identified by `id`.
//
// ### Get this number's emergency address
//
// If `emergency_address_id` is set, use it with
// `GET /v2/addresses/{emergency_address_id}` to retrieve the address. The response
// also includes `emergency_enabled` and `emergency_status`.
//
// See
// [Retrieve an address](https://developers.telnyx.com/api-reference/addresses/retrieve-an-address).
func (r *PhoneNumberService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *PhoneNumberGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("phone_numbers/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates the configurable settings of the specified phone number. The response
// contains the complete updated phone-number representation.
func (r *PhoneNumberService) Update(ctx context.Context, phoneNumberID string, body PhoneNumberUpdateParams, opts ...option.RequestOption) (res *PhoneNumberUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if phoneNumberID == "" {
		err = errors.New("missing required phone_number_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("phone_numbers/%s", url.PathEscape(phoneNumberID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Returns phone numbers associated with the account. Results support pagination,
// sorting, and filters for number attributes, status, source, connections, billing
// groups, emergency addresses, tags, and customer references.
func (r *PhoneNumberService) List(ctx context.Context, query PhoneNumberListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[NumbersPhoneNumberDetailed], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "phone_numbers"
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

// Returns phone numbers associated with the account. Results support pagination,
// sorting, and filters for number attributes, status, source, connections, billing
// groups, emergency addresses, tags, and customer references.
func (r *PhoneNumberService) ListAutoPaging(ctx context.Context, query PhoneNumberListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[NumbersPhoneNumberDetailed] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes the specified phone number from the account. The response contains the
// phone number's final deleted representation.
func (r *PhoneNumberService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *PhoneNumberDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("phone_numbers/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// List phone numbers, This endpoint is a lighter version of the /phone_numbers
// endpoint having higher performance and rate limit.
func (r *PhoneNumberService) SlimList(ctx context.Context, query PhoneNumberSlimListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[PhoneNumberSlimListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "phone_numbers/slim"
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

// List phone numbers, This endpoint is a lighter version of the /phone_numbers
// endpoint having higher performance and rate limit.
func (r *PhoneNumberService) SlimListAutoPaging(ctx context.Context, query PhoneNumberSlimListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[PhoneNumberSlimListResponse] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.SlimList(ctx, query, opts...))
}

type NumbersError73c9788e53 struct {
	Code   string                       `json:"code"`
	Detail string                       `json:"detail"`
	Meta   NumbersError73c9788e53Meta   `json:"meta"`
	Source NumbersError73c9788e53Source `json:"source"`
	Title  string                       `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Detail      respjson.Field
		Meta        respjson.Field
		Source      respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumbersError73c9788e53) RawJSON() string { return r.JSON.raw }
func (r *NumbersError73c9788e53) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumbersError73c9788e53Meta struct {
	// URL with additional information on the error.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumbersError73c9788e53Meta) RawJSON() string { return r.JSON.raw }
func (r *NumbersError73c9788e53Meta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumbersError73c9788e53Source struct {
	// Indicates which query parameter caused the error.
	Parameter string `json:"parameter"`
	// JSON pointer (RFC6901) to the offending entity.
	Pointer string `json:"pointer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Parameter   respjson.Field
		Pointer     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumbersError73c9788e53Source) RawJSON() string { return r.JSON.raw }
func (r *NumbersError73c9788e53Source) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumbersPhoneNumberDetailed struct {
	// Identifies the resource.
	ID string `json:"id" api:"required"`
	// The ISO 3166-1 alpha-2 country code of the phone number.
	CountryISOAlpha2 string `json:"country_iso_alpha2" api:"required"`
	// ISO 8601 formatted date indicating when the resource was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Indicates whether deletion lock is enabled for this number. When enabled, this
	// prevents the phone number from being deleted via the API or Telnyx portal.
	DeletionLockEnabled bool `json:"deletion_lock_enabled" api:"required"`
	// If someone attempts to port your phone number away from Telnyx and your phone
	// number has an external PIN set, Telnyx will attempt to verify that you provided
	// the correct external PIN to the winning carrier. Note that not all carriers
	// cooperate with this security mechanism.
	ExternalPin string `json:"external_pin" api:"required"`
	// The +E.164-formatted phone number associated with this record.
	PhoneNumber string `json:"phone_number" api:"required"`
	// The phone number's type. Note: For numbers purchased prior to July 2023 or when
	// fetching a number's details immediately after a purchase completes, the legacy
	// values `tollfree`, `shortcode` or `longcode` may be returned instead.
	//
	// Any of "local", "toll_free", "mobile", "national", "shared_cost", "landline",
	// "tollfree", "shortcode", "longcode".
	PhoneNumberType NumbersPhoneNumberDetailedPhoneNumberType `json:"phone_number_type" api:"required"`
	// ISO 8601 formatted date indicating when the resource was purchased.
	PurchasedAt string `json:"purchased_at" api:"required"`
	// Identifies the type of the resource.
	RecordType string `json:"record_type" api:"required"`
	// The phone number's current status.
	//
	// Any of "purchase-pending", "purchase-failed", "port-pending", "port-failed",
	// "active", "deleted", "emergency-only", "ported-out", "port-out-pending",
	// "requirement-info-pending", "requirement-info-under-review",
	// "requirement-info-exception", "provision-pending".
	Status NumbersPhoneNumberDetailedStatus `json:"status" api:"required"`
	// A list of user-assigned tags to help manage the phone number.
	Tags []string `json:"tags" api:"required"`
	// ISO 8601 formatted date indicating when the phone number was first activated
	// (transitioned from purchase-pending or port-pending to active). Will be null for
	// numbers that have not yet been activated, or for legacy numbers activated before
	// this field was tracked.
	ActivatedAt time.Time `json:"activated_at" api:"nullable" format:"date-time"`
	// Identifies the billing group associated with the phone number.
	BillingGroupID string `json:"billing_group_id" api:"nullable"`
	// Indicates if call forwarding will be enabled for this number if forwards_to and
	// forwarding_type are filled in. Defaults to true for backwards compatibility with
	// APIV1 use of numbers endpoints.
	CallForwardingEnabled bool `json:"call_forwarding_enabled"`
	// Indicates whether call recording is enabled for this number.
	CallRecordingEnabled bool `json:"call_recording_enabled"`
	// Indicates whether caller ID is enabled for this number.
	CallerIDNameEnabled bool `json:"caller_id_name_enabled"`
	// Indicates whether a CNAM listing is enabled for this number.
	CnamListingEnabled bool `json:"cnam_listing_enabled"`
	// Identifies the connection associated with the phone number.
	ConnectionID string `json:"connection_id" api:"nullable"`
	// The user-assigned name of the connection to be associated with this phone
	// number.
	ConnectionName string `json:"connection_name" api:"nullable"`
	// A customer reference string for customer look ups.
	CustomerReference string `json:"customer_reference" api:"nullable"`
	// Identifies the emergency address associated with the phone number.
	EmergencyAddressID string `json:"emergency_address_id" api:"nullable"`
	// Indicates whether emergency services are enabled for this number.
	EmergencyEnabled bool `json:"emergency_enabled"`
	// Indicates the status of the provisioning of emergency services for the phone
	// number. This field contains information about activity that may be ongoing for a
	// number where it either is being provisioned or deprovisioned but is not yet
	// enabled/disabled.
	//
	// Any of "active", "deprovisioning", "disabled", "provisioning",
	// "provisioning-failed".
	EmergencyStatus NumbersPhoneNumberDetailedEmergencyStatus `json:"emergency_status"`
	// Indicates whether HD voice is enabled for this number.
	HDVoiceEnabled bool `json:"hd_voice_enabled"`
	// The inbound_call_screening setting is a phone number configuration option
	// variable that allows users to configure their settings to block or flag
	// fraudulent calls. It can be set to disabled, reject_calls, or flag_calls. This
	// feature has an additional per-number monthly cost associated with it.
	//
	// Any of "disabled", "reject_calls", "flag_calls".
	InboundCallScreening NumbersPhoneNumberDetailedInboundCallScreening `json:"inbound_call_screening"`
	// Identifies the messaging campaign associated with the phone number's messaging
	// profile. If the messaging profile details could not be retrieved, this value is
	// the string `UNAVAILABLE`.
	MessagingCampaignID string `json:"messaging_campaign_id" api:"nullable"`
	// Identifies the messaging profile associated with the phone number. If the
	// messaging profile details could not be retrieved, this value is the string
	// `UNAVAILABLE`.
	MessagingProfileID string `json:"messaging_profile_id" api:"nullable"`
	// The name of the messaging profile associated with the phone number. If the
	// messaging profile details could not be retrieved, this value is the string
	// `UNAVAILABLE`.
	MessagingProfileName string `json:"messaging_profile_name" api:"nullable"`
	// Whether dynamic emergency calling with PIDF-LO MIME is enabled for this phone
	// number. If the field is omitted, the response does not report this setting.
	PidfloMimeEnabled bool `json:"pidflo_mime_enabled"`
	// Indicates if the phone number was purchased or ported in. For some numbers this
	// information may not be available.
	//
	// Any of "number_order", "port_request".
	SourceType NumbersPhoneNumberDetailedSourceType `json:"source_type" api:"nullable"`
	// Indicates whether T38 Fax Gateway for inbound calls to this number.
	T38FaxGatewayEnabled bool `json:"t38_fax_gateway_enabled"`
	// ISO 8601 formatted date indicating when the resource was updated.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		CountryISOAlpha2      respjson.Field
		CreatedAt             respjson.Field
		DeletionLockEnabled   respjson.Field
		ExternalPin           respjson.Field
		PhoneNumber           respjson.Field
		PhoneNumberType       respjson.Field
		PurchasedAt           respjson.Field
		RecordType            respjson.Field
		Status                respjson.Field
		Tags                  respjson.Field
		ActivatedAt           respjson.Field
		BillingGroupID        respjson.Field
		CallForwardingEnabled respjson.Field
		CallRecordingEnabled  respjson.Field
		CallerIDNameEnabled   respjson.Field
		CnamListingEnabled    respjson.Field
		ConnectionID          respjson.Field
		ConnectionName        respjson.Field
		CustomerReference     respjson.Field
		EmergencyAddressID    respjson.Field
		EmergencyEnabled      respjson.Field
		EmergencyStatus       respjson.Field
		HDVoiceEnabled        respjson.Field
		InboundCallScreening  respjson.Field
		MessagingCampaignID   respjson.Field
		MessagingProfileID    respjson.Field
		MessagingProfileName  respjson.Field
		PidfloMimeEnabled     respjson.Field
		SourceType            respjson.Field
		T38FaxGatewayEnabled  respjson.Field
		UpdatedAt             respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumbersPhoneNumberDetailed) RawJSON() string { return r.JSON.raw }
func (r *NumbersPhoneNumberDetailed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The phone number's type. Note: For numbers purchased prior to July 2023 or when
// fetching a number's details immediately after a purchase completes, the legacy
// values `tollfree`, `shortcode` or `longcode` may be returned instead.
type NumbersPhoneNumberDetailedPhoneNumberType string

const (
	NumbersPhoneNumberDetailedPhoneNumberTypeLocal      NumbersPhoneNumberDetailedPhoneNumberType = "local"
	NumbersPhoneNumberDetailedPhoneNumberTypeTollFree   NumbersPhoneNumberDetailedPhoneNumberType = "toll_free"
	NumbersPhoneNumberDetailedPhoneNumberTypeMobile     NumbersPhoneNumberDetailedPhoneNumberType = "mobile"
	NumbersPhoneNumberDetailedPhoneNumberTypeNational   NumbersPhoneNumberDetailedPhoneNumberType = "national"
	NumbersPhoneNumberDetailedPhoneNumberTypeSharedCost NumbersPhoneNumberDetailedPhoneNumberType = "shared_cost"
	NumbersPhoneNumberDetailedPhoneNumberTypeLandline   NumbersPhoneNumberDetailedPhoneNumberType = "landline"
	NumbersPhoneNumberDetailedPhoneNumberTypeTollfree   NumbersPhoneNumberDetailedPhoneNumberType = "tollfree"
	NumbersPhoneNumberDetailedPhoneNumberTypeShortcode  NumbersPhoneNumberDetailedPhoneNumberType = "shortcode"
	NumbersPhoneNumberDetailedPhoneNumberTypeLongcode   NumbersPhoneNumberDetailedPhoneNumberType = "longcode"
)

// The phone number's current status.
type NumbersPhoneNumberDetailedStatus string

const (
	NumbersPhoneNumberDetailedStatusPurchasePending            NumbersPhoneNumberDetailedStatus = "purchase-pending"
	NumbersPhoneNumberDetailedStatusPurchaseFailed             NumbersPhoneNumberDetailedStatus = "purchase-failed"
	NumbersPhoneNumberDetailedStatusPortPending                NumbersPhoneNumberDetailedStatus = "port-pending"
	NumbersPhoneNumberDetailedStatusPortFailed                 NumbersPhoneNumberDetailedStatus = "port-failed"
	NumbersPhoneNumberDetailedStatusActive                     NumbersPhoneNumberDetailedStatus = "active"
	NumbersPhoneNumberDetailedStatusDeleted                    NumbersPhoneNumberDetailedStatus = "deleted"
	NumbersPhoneNumberDetailedStatusEmergencyOnly              NumbersPhoneNumberDetailedStatus = "emergency-only"
	NumbersPhoneNumberDetailedStatusPortedOut                  NumbersPhoneNumberDetailedStatus = "ported-out"
	NumbersPhoneNumberDetailedStatusPortOutPending             NumbersPhoneNumberDetailedStatus = "port-out-pending"
	NumbersPhoneNumberDetailedStatusRequirementInfoPending     NumbersPhoneNumberDetailedStatus = "requirement-info-pending"
	NumbersPhoneNumberDetailedStatusRequirementInfoUnderReview NumbersPhoneNumberDetailedStatus = "requirement-info-under-review"
	NumbersPhoneNumberDetailedStatusRequirementInfoException   NumbersPhoneNumberDetailedStatus = "requirement-info-exception"
	NumbersPhoneNumberDetailedStatusProvisionPending           NumbersPhoneNumberDetailedStatus = "provision-pending"
)

// Indicates the status of the provisioning of emergency services for the phone
// number. This field contains information about activity that may be ongoing for a
// number where it either is being provisioned or deprovisioned but is not yet
// enabled/disabled.
type NumbersPhoneNumberDetailedEmergencyStatus string

const (
	NumbersPhoneNumberDetailedEmergencyStatusActive             NumbersPhoneNumberDetailedEmergencyStatus = "active"
	NumbersPhoneNumberDetailedEmergencyStatusDeprovisioning     NumbersPhoneNumberDetailedEmergencyStatus = "deprovisioning"
	NumbersPhoneNumberDetailedEmergencyStatusDisabled           NumbersPhoneNumberDetailedEmergencyStatus = "disabled"
	NumbersPhoneNumberDetailedEmergencyStatusProvisioning       NumbersPhoneNumberDetailedEmergencyStatus = "provisioning"
	NumbersPhoneNumberDetailedEmergencyStatusProvisioningFailed NumbersPhoneNumberDetailedEmergencyStatus = "provisioning-failed"
)

// The inbound_call_screening setting is a phone number configuration option
// variable that allows users to configure their settings to block or flag
// fraudulent calls. It can be set to disabled, reject_calls, or flag_calls. This
// feature has an additional per-number monthly cost associated with it.
type NumbersPhoneNumberDetailedInboundCallScreening string

const (
	NumbersPhoneNumberDetailedInboundCallScreeningDisabled    NumbersPhoneNumberDetailedInboundCallScreening = "disabled"
	NumbersPhoneNumberDetailedInboundCallScreeningRejectCalls NumbersPhoneNumberDetailedInboundCallScreening = "reject_calls"
	NumbersPhoneNumberDetailedInboundCallScreeningFlagCalls   NumbersPhoneNumberDetailedInboundCallScreening = "flag_calls"
)

// Indicates if the phone number was purchased or ported in. For some numbers this
// information may not be available.
type NumbersPhoneNumberDetailedSourceType string

const (
	NumbersPhoneNumberDetailedSourceTypeNumberOrder NumbersPhoneNumberDetailedSourceType = "number_order"
	NumbersPhoneNumberDetailedSourceTypePortRequest NumbersPhoneNumberDetailedSourceType = "port_request"
)

type PhoneNumberGetResponse struct {
	Data NumbersPhoneNumberDetailed `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PhoneNumberGetResponse) RawJSON() string { return r.JSON.raw }
func (r *PhoneNumberGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PhoneNumberUpdateResponse struct {
	Data NumbersPhoneNumberDetailed `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PhoneNumberUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *PhoneNumberUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PhoneNumberDeleteResponse struct {
	Data PhoneNumberDeleteResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PhoneNumberDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *PhoneNumberDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PhoneNumberDeleteResponseData struct {
	// Identifies the resource.
	ID string `json:"id"`
	// ISO 8601 formatted date indicating when the phone number was first activated
	// (transitioned from purchase-pending or port-pending to active). Will be null for
	// numbers that have not yet been activated, or for legacy numbers activated before
	// this field was tracked.
	ActivatedAt time.Time `json:"activated_at" api:"nullable" format:"date-time"`
	// Identifies the billing group associated with the phone number.
	BillingGroupID string `json:"billing_group_id"`
	// Indicates if call forwarding will be enabled for this number if forwards_to and
	// forwarding_type are filled in. Defaults to true for backwards compatibility with
	// APIV1 use of numbers endpoints.
	CallForwardingEnabled bool `json:"call_forwarding_enabled"`
	// Indicates whether call recording is enabled for this number.
	CallRecordingEnabled bool `json:"call_recording_enabled"`
	// Indicates whether caller ID is enabled for this number.
	CallerIDNameEnabled bool `json:"caller_id_name_enabled"`
	// Indicates whether a CNAM listing is enabled for this number.
	CnamListingEnabled bool `json:"cnam_listing_enabled"`
	// Identifies the connection associated with the phone number.
	ConnectionID string `json:"connection_id"`
	// The user-assigned name of the connection to be associated with this phone
	// number.
	ConnectionName string `json:"connection_name"`
	// ISO 8601 formatted date indicating when the time it took to activate after the
	// purchase.
	CreatedAt string `json:"created_at"`
	// A customer reference string for customer look ups.
	CustomerReference string `json:"customer_reference"`
	// Indicates whether deletion lock is enabled for this number. When enabled, this
	// prevents the phone number from being deleted via the API or Telnyx portal.
	DeletionLockEnabled bool `json:"deletion_lock_enabled"`
	// Identifies the emergency address associated with the phone number.
	EmergencyAddressID string `json:"emergency_address_id"`
	// Indicates whether emergency services are enabled for this number.
	EmergencyEnabled bool `json:"emergency_enabled"`
	// If someone attempts to port your phone number away from Telnyx and your phone
	// number has an external PIN set, Telnyx will attempt to verify that you provided
	// the correct external PIN to the winning carrier. Note that not all carriers
	// cooperate with this security mechanism.
	ExternalPin string `json:"external_pin"`
	// Indicates whether HD voice is enabled for this number.
	HDVoiceEnabled bool `json:"hd_voice_enabled"`
	// Identifies the messaging profile associated with the phone number.
	MessagingProfileID string `json:"messaging_profile_id"`
	// The name of the messaging profile associated with the phone number.
	MessagingProfileName string `json:"messaging_profile_name"`
	// The +E.164-formatted phone number associated with this record.
	PhoneNumber string `json:"phone_number"`
	// The phone number's type.
	//
	// Any of "local", "toll_free", "mobile", "national", "shared_cost", "landline".
	PhoneNumberType string `json:"phone_number_type"`
	// ISO 8601 formatted date indicating the time the request was made to purchase the
	// number.
	PurchasedAt string `json:"purchased_at"`
	// Identifies the type of the resource.
	RecordType string `json:"record_type"`
	// The phone number's current status.
	//
	// Any of "purchase-pending", "purchase-failed", "port-pending", "port-failed",
	// "active", "deleted", "emergency-only", "ported-out", "port-out-pending".
	Status string `json:"status"`
	// Indicates whether T38 Fax Gateway for inbound calls to this number.
	T38FaxGatewayEnabled bool `json:"t38_fax_gateway_enabled"`
	// A list of user-assigned tags to help manage the phone number.
	Tags []string `json:"tags"`
	// ISO 8601 formatted date indicating when the resource was updated.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		ActivatedAt           respjson.Field
		BillingGroupID        respjson.Field
		CallForwardingEnabled respjson.Field
		CallRecordingEnabled  respjson.Field
		CallerIDNameEnabled   respjson.Field
		CnamListingEnabled    respjson.Field
		ConnectionID          respjson.Field
		ConnectionName        respjson.Field
		CreatedAt             respjson.Field
		CustomerReference     respjson.Field
		DeletionLockEnabled   respjson.Field
		EmergencyAddressID    respjson.Field
		EmergencyEnabled      respjson.Field
		ExternalPin           respjson.Field
		HDVoiceEnabled        respjson.Field
		MessagingProfileID    respjson.Field
		MessagingProfileName  respjson.Field
		PhoneNumber           respjson.Field
		PhoneNumberType       respjson.Field
		PurchasedAt           respjson.Field
		RecordType            respjson.Field
		Status                respjson.Field
		T38FaxGatewayEnabled  respjson.Field
		Tags                  respjson.Field
		UpdatedAt             respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PhoneNumberDeleteResponseData) RawJSON() string { return r.JSON.raw }
func (r *PhoneNumberDeleteResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PhoneNumberSlimListResponse struct {
	// Identifies the resource.
	ID string `json:"id"`
	// ISO 8601 formatted date indicating when the phone number was first activated
	// (transitioned from purchase-pending or port-pending to active). Will be null for
	// numbers that have not yet been activated, or for legacy numbers activated before
	// this field was tracked.
	ActivatedAt time.Time `json:"activated_at" api:"nullable" format:"date-time"`
	// Identifies the billing group associated with the phone number.
	BillingGroupID string `json:"billing_group_id"`
	// Indicates if call forwarding will be enabled for this number if forwards_to and
	// forwarding_type are filled in. Defaults to true for backwards compatibility with
	// APIV1 use of numbers endpoints.
	CallForwardingEnabled bool `json:"call_forwarding_enabled"`
	// Indicates whether call recording is enabled for this number.
	CallRecordingEnabled bool `json:"call_recording_enabled"`
	// Indicates whether caller ID is enabled for this number.
	CallerIDNameEnabled bool `json:"caller_id_name_enabled"`
	// Indicates whether a CNAM listing is enabled for this number.
	CnamListingEnabled bool `json:"cnam_listing_enabled"`
	// Identifies the connection associated with the phone number.
	ConnectionID string `json:"connection_id"`
	// The ISO 3166-1 alpha-2 country code of the phone number.
	CountryISOAlpha2 string `json:"country_iso_alpha2"`
	// ISO 8601 formatted date indicating when the resource was created.
	CreatedAt string `json:"created_at"`
	// A customer reference string for customer look ups.
	CustomerReference string `json:"customer_reference"`
	// Identifies the emergency address associated with the phone number.
	EmergencyAddressID string `json:"emergency_address_id"`
	// Indicates whether emergency services are enabled for this number.
	EmergencyEnabled bool `json:"emergency_enabled"`
	// Indicates the status of the provisioning of emergency services for the phone
	// number. This field contains information about activity that may be ongoing for a
	// number where it either is being provisioned or deprovisioned but is not yet
	// enabled/disabled.
	//
	// Any of "active", "deprovisioning", "disabled", "provisioning",
	// "provisioning-failed".
	EmergencyStatus PhoneNumberSlimListResponseEmergencyStatus `json:"emergency_status"`
	// If someone attempts to port your phone number away from Telnyx and your phone
	// number has an external PIN set, Telnyx will attempt to verify that you provided
	// the correct external PIN to the winning carrier. Note that not all carriers
	// cooperate with this security mechanism.
	ExternalPin string `json:"external_pin"`
	// Indicates whether HD voice is enabled for this number.
	HDVoiceEnabled bool `json:"hd_voice_enabled"`
	// The inbound_call_screening setting is a phone number configuration option
	// variable that allows users to configure their settings to block or flag
	// fraudulent calls. It can be set to disabled, reject_calls, or flag_calls. This
	// feature has an additional per-number monthly cost associated with it.
	//
	// Any of "disabled", "reject_calls", "flag_calls".
	InboundCallScreening PhoneNumberSlimListResponseInboundCallScreening `json:"inbound_call_screening"`
	// The +E.164-formatted phone number associated with this record.
	PhoneNumber string `json:"phone_number"`
	// The phone number's type. Note: For numbers purchased prior to July 2023 or when
	// fetching a number's details immediately after a purchase completes, the legacy
	// values `tollfree`, `shortcode` or `longcode` may be returned instead.
	//
	// Any of "local", "toll_free", "mobile", "national", "shared_cost", "landline",
	// "tollfree", "shortcode", "longcode".
	PhoneNumberType PhoneNumberSlimListResponsePhoneNumberType `json:"phone_number_type"`
	// ISO 8601 formatted date indicating when the resource was purchased.
	PurchasedAt string `json:"purchased_at"`
	// Identifies the type of the resource.
	RecordType string `json:"record_type"`
	// The phone number's current status.
	//
	// Any of "purchase-pending", "purchase-failed", "port-pending", "port-failed",
	// "active", "deleted", "emergency-only", "ported-out", "port-out-pending",
	// "requirement-info-pending", "requirement-info-under-review",
	// "requirement-info-exception", "provision-pending".
	Status PhoneNumberSlimListResponseStatus `json:"status"`
	// Indicates whether T38 Fax Gateway for inbound calls to this number.
	T38FaxGatewayEnabled bool `json:"t38_fax_gateway_enabled"`
	// ISO 8601 formatted date indicating when the resource was updated.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		ActivatedAt           respjson.Field
		BillingGroupID        respjson.Field
		CallForwardingEnabled respjson.Field
		CallRecordingEnabled  respjson.Field
		CallerIDNameEnabled   respjson.Field
		CnamListingEnabled    respjson.Field
		ConnectionID          respjson.Field
		CountryISOAlpha2      respjson.Field
		CreatedAt             respjson.Field
		CustomerReference     respjson.Field
		EmergencyAddressID    respjson.Field
		EmergencyEnabled      respjson.Field
		EmergencyStatus       respjson.Field
		ExternalPin           respjson.Field
		HDVoiceEnabled        respjson.Field
		InboundCallScreening  respjson.Field
		PhoneNumber           respjson.Field
		PhoneNumberType       respjson.Field
		PurchasedAt           respjson.Field
		RecordType            respjson.Field
		Status                respjson.Field
		T38FaxGatewayEnabled  respjson.Field
		UpdatedAt             respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PhoneNumberSlimListResponse) RawJSON() string { return r.JSON.raw }
func (r *PhoneNumberSlimListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates the status of the provisioning of emergency services for the phone
// number. This field contains information about activity that may be ongoing for a
// number where it either is being provisioned or deprovisioned but is not yet
// enabled/disabled.
type PhoneNumberSlimListResponseEmergencyStatus string

const (
	PhoneNumberSlimListResponseEmergencyStatusActive             PhoneNumberSlimListResponseEmergencyStatus = "active"
	PhoneNumberSlimListResponseEmergencyStatusDeprovisioning     PhoneNumberSlimListResponseEmergencyStatus = "deprovisioning"
	PhoneNumberSlimListResponseEmergencyStatusDisabled           PhoneNumberSlimListResponseEmergencyStatus = "disabled"
	PhoneNumberSlimListResponseEmergencyStatusProvisioning       PhoneNumberSlimListResponseEmergencyStatus = "provisioning"
	PhoneNumberSlimListResponseEmergencyStatusProvisioningFailed PhoneNumberSlimListResponseEmergencyStatus = "provisioning-failed"
)

// The inbound_call_screening setting is a phone number configuration option
// variable that allows users to configure their settings to block or flag
// fraudulent calls. It can be set to disabled, reject_calls, or flag_calls. This
// feature has an additional per-number monthly cost associated with it.
type PhoneNumberSlimListResponseInboundCallScreening string

const (
	PhoneNumberSlimListResponseInboundCallScreeningDisabled    PhoneNumberSlimListResponseInboundCallScreening = "disabled"
	PhoneNumberSlimListResponseInboundCallScreeningRejectCalls PhoneNumberSlimListResponseInboundCallScreening = "reject_calls"
	PhoneNumberSlimListResponseInboundCallScreeningFlagCalls   PhoneNumberSlimListResponseInboundCallScreening = "flag_calls"
)

// The phone number's type. Note: For numbers purchased prior to July 2023 or when
// fetching a number's details immediately after a purchase completes, the legacy
// values `tollfree`, `shortcode` or `longcode` may be returned instead.
type PhoneNumberSlimListResponsePhoneNumberType string

const (
	PhoneNumberSlimListResponsePhoneNumberTypeLocal      PhoneNumberSlimListResponsePhoneNumberType = "local"
	PhoneNumberSlimListResponsePhoneNumberTypeTollFree   PhoneNumberSlimListResponsePhoneNumberType = "toll_free"
	PhoneNumberSlimListResponsePhoneNumberTypeMobile     PhoneNumberSlimListResponsePhoneNumberType = "mobile"
	PhoneNumberSlimListResponsePhoneNumberTypeNational   PhoneNumberSlimListResponsePhoneNumberType = "national"
	PhoneNumberSlimListResponsePhoneNumberTypeSharedCost PhoneNumberSlimListResponsePhoneNumberType = "shared_cost"
	PhoneNumberSlimListResponsePhoneNumberTypeLandline   PhoneNumberSlimListResponsePhoneNumberType = "landline"
	PhoneNumberSlimListResponsePhoneNumberTypeTollfree   PhoneNumberSlimListResponsePhoneNumberType = "tollfree"
	PhoneNumberSlimListResponsePhoneNumberTypeShortcode  PhoneNumberSlimListResponsePhoneNumberType = "shortcode"
	PhoneNumberSlimListResponsePhoneNumberTypeLongcode   PhoneNumberSlimListResponsePhoneNumberType = "longcode"
)

// The phone number's current status.
type PhoneNumberSlimListResponseStatus string

const (
	PhoneNumberSlimListResponseStatusPurchasePending            PhoneNumberSlimListResponseStatus = "purchase-pending"
	PhoneNumberSlimListResponseStatusPurchaseFailed             PhoneNumberSlimListResponseStatus = "purchase-failed"
	PhoneNumberSlimListResponseStatusPortPending                PhoneNumberSlimListResponseStatus = "port-pending"
	PhoneNumberSlimListResponseStatusPortFailed                 PhoneNumberSlimListResponseStatus = "port-failed"
	PhoneNumberSlimListResponseStatusActive                     PhoneNumberSlimListResponseStatus = "active"
	PhoneNumberSlimListResponseStatusDeleted                    PhoneNumberSlimListResponseStatus = "deleted"
	PhoneNumberSlimListResponseStatusEmergencyOnly              PhoneNumberSlimListResponseStatus = "emergency-only"
	PhoneNumberSlimListResponseStatusPortedOut                  PhoneNumberSlimListResponseStatus = "ported-out"
	PhoneNumberSlimListResponseStatusPortOutPending             PhoneNumberSlimListResponseStatus = "port-out-pending"
	PhoneNumberSlimListResponseStatusRequirementInfoPending     PhoneNumberSlimListResponseStatus = "requirement-info-pending"
	PhoneNumberSlimListResponseStatusRequirementInfoUnderReview PhoneNumberSlimListResponseStatus = "requirement-info-under-review"
	PhoneNumberSlimListResponseStatusRequirementInfoException   PhoneNumberSlimListResponseStatus = "requirement-info-exception"
	PhoneNumberSlimListResponseStatusProvisionPending           PhoneNumberSlimListResponseStatus = "provision-pending"
)

type PhoneNumberUpdateParams struct {
	// Identifies the billing group associated with the phone number.
	BillingGroupID param.Opt[string] `json:"billing_group_id,omitzero"`
	// Identifies the connection associated with the phone number.
	ConnectionID param.Opt[string] `json:"connection_id,omitzero"`
	// A customer reference string for customer look ups.
	CustomerReference param.Opt[string] `json:"customer_reference,omitzero"`
	// Enables deletion lock for the phone number. The lock can be disabled by setting
	// this field to false through PATCH /phone_numbers/{id}.
	DeletionLockEnabled param.Opt[bool] `json:"deletion_lock_enabled,omitzero"`
	// If someone attempts to port your phone number away from Telnyx and your phone
	// number has an external PIN set, we will attempt to verify that you provided the
	// correct external PIN to the winning carrier. Note that not all carriers
	// cooperate with this security mechanism.
	ExternalPin param.Opt[string] `json:"external_pin,omitzero"`
	// Indicates whether HD voice is enabled for this number.
	HDVoiceEnabled param.Opt[bool] `json:"hd_voice_enabled,omitzero"`
	// Direction in which noise suppression is applied, or disabled.
	//
	// Any of "inbound", "outbound", "both", "disabled".
	NoiseSuppression PhoneNumberUpdateParamsNoiseSuppression `json:"noise_suppression,omitzero"`
	// A list of user-assigned tags to help organize phone numbers.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r PhoneNumberUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow PhoneNumberUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PhoneNumberUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Direction in which noise suppression is applied, or disabled.
type PhoneNumberUpdateParamsNoiseSuppression string

const (
	PhoneNumberUpdateParamsNoiseSuppressionInbound  PhoneNumberUpdateParamsNoiseSuppression = "inbound"
	PhoneNumberUpdateParamsNoiseSuppressionOutbound PhoneNumberUpdateParamsNoiseSuppression = "outbound"
	PhoneNumberUpdateParamsNoiseSuppressionBoth     PhoneNumberUpdateParamsNoiseSuppression = "both"
	PhoneNumberUpdateParamsNoiseSuppressionDisabled PhoneNumberUpdateParamsNoiseSuppression = "disabled"
)

type PhoneNumberListParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally: filter[tag],
	// filter[phone_number], filter[status], filter[country_iso_alpha2],
	// filter[connection_id], filter[voice.connection_name],
	// filter[voice.usage_payment_method], filter[billing_group_id],
	// filter[emergency_address_id], filter[customer_reference], filter[number_type],
	// filter[source]
	Filter PhoneNumberListParamsFilter `query:"filter,omitzero" json:"-"`
	// Although it is an infrequent occurrence, due to the highly distributed nature of
	// the Telnyx platform, it is possible that there will be an issue when loading in
	// Messaging Profile information. As such, when this parameter is set to `true` and
	// an error in fetching this information occurs, messaging profile related fields
	// will be omitted in the response and an error message will be included instead of
	// returning a 503 error.
	//
	// Any of "true", "false".
	HandleMessagingProfileError PhoneNumberListParamsHandleMessagingProfileError `query:"handle_messaging_profile_error,omitzero" json:"-"`
	// Specifies the sort order for results. If not given, results are sorted by
	// created_at in descending order.
	//
	// Any of "purchased_at", "phone_number", "connection_name",
	// "usage_payment_method", "tags", "-tags".
	Sort PhoneNumberListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberListParams]'s query parameters as `url.Values`.
func (r PhoneNumberListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally: filter[tag],
// filter[phone_number], filter[status], filter[country_iso_alpha2],
// filter[connection_id], filter[voice.connection_name],
// filter[voice.usage_payment_method], filter[billing_group_id],
// filter[emergency_address_id], filter[customer_reference], filter[number_type],
// filter[source]
type PhoneNumberListParamsFilter struct {
	// Filter by the billing_group_id associated with phone numbers. To filter to only
	// phone numbers that have no billing group associated them, set the value of this
	// filter to the string 'null'.
	BillingGroupID param.Opt[string] `query:"billing_group_id,omitzero" json:"-"`
	// Filter by the bundle the phone number is assigned to.
	BundleID param.Opt[string] `query:"bundle_id,omitzero" json:"-"`
	// Filter by connection_id.
	ConnectionID param.Opt[string] `query:"connection_id,omitzero" json:"-"`
	// Filter numbers via the customer_reference set.
	CustomerReference param.Opt[string] `query:"customer_reference,omitzero" json:"-"`
	// Filter by the emergency_address_id associated with phone numbers. To filter only
	// phone numbers that have no emergency address associated with them, set the value
	// of this filter to the string 'null'.
	EmergencyAddressID param.Opt[string] `query:"emergency_address_id,omitzero" json:"-"`
	// Filter by the ID of the inbound interception application.
	InboundInterceptionAppID param.Opt[string] `query:"inbound.interception_app_id,omitzero" json:"-"`
	// Filter by the name of the inbound interception application.
	InboundInterceptionAppName param.Opt[string] `query:"inbound.interception_app_name,omitzero" json:"-"`
	// Filter by the ID of the outbound interception application.
	OutboundInterceptionAppID param.Opt[string] `query:"outbound.interception_app_id,omitzero" json:"-"`
	// Filter by the name of the outbound interception application.
	OutboundInterceptionAppName param.Opt[string] `query:"outbound.interception_app_name,omitzero" json:"-"`
	// Filter by phone number. Requires at least three digits. Non-numerical characters
	// will result in no values being returned.
	PhoneNumber param.Opt[string] `query:"phone_number,omitzero" json:"-"`
	// Filter by phone number tags.
	Tag param.Opt[string] `query:"tag,omitzero" json:"-"`
	// This parameter has no effect. It does not include deleted or ported-out numbers.
	//
	// Any of "true", "false".
	AllNumbers string `query:"all_numbers,omitzero" json:"-"`
	// Filter by phone number country ISO alpha-2 code. Can be a single value or an
	// array of values.
	CountryISOAlpha2 PhoneNumberListParamsFilterCountryISOAlpha2Union `query:"country_iso_alpha2,omitzero" json:"-"`
	// Filter by emergency status using a scalar value (filter[emergency_status]) or
	// nested equality (filter[emergency_status][eq]).
	EmergencyStatus PhoneNumberListParamsFilterEmergencyStatusUnion `query:"emergency_status,omitzero" json:"-"`
	// If "true", return only numbers assigned to a bundle. If "false", only numbers
	// without a bundle.
	//
	// Any of "true", "false".
	HasBundle string `query:"has_bundle,omitzero" json:"-"`
	// If "true", return only numbers with inbound call interception configured. If
	// "false", only numbers without.
	//
	// Any of "true", "false".
	InboundCallInterceptionEnabled string `query:"inbound.call_interception_enabled,omitzero" json:"-"`
	// If "true", return only numbers with mobile voice enabled.
	//
	// Any of "true", "false".
	MobileVoiceEnabled string `query:"mobile_voice_enabled,omitzero" json:"-"`
	// If "true", return only numbers with no connection set or a connection that only
	// forwards. Cannot be used with connection filters.
	//
	// Any of "true", "false".
	NoConnectionOrForwardOnly string `query:"no_connection_or_forward_only,omitzero" json:"-"`
	// Filter phone numbers by phone number type.
	NumberType PhoneNumberListParamsFilterNumberType `query:"number_type,omitzero" json:"-"`
	// If "true", return only numbers with outbound call interception configured. If
	// "false", only numbers without.
	//
	// Any of "true", "false".
	OutboundCallInterceptionEnabled string `query:"outbound.call_interception_enabled,omitzero" json:"-"`
	// Filter phone numbers by their source. Use 'ported' for numbers ported from other
	// carriers, or 'purchased' for numbers bought directly from Telnyx.
	//
	// Any of "ported", "purchased".
	Source string `query:"source,omitzero" json:"-"`
	// Filter by phone number status.
	//
	// Any of "purchase-pending", "purchase-failed", "port-pending", "active",
	// "deleted", "port-failed", "emergency-only", "ported-out", "port-out-pending",
	// "requirement-info-pending", "requirement-info-under-review",
	// "requirement-info-exception", "provision-pending".
	Status string `query:"status,omitzero" json:"-"`
	// If present, filter to numbers that are ("true") or are not ("false") toll-free.
	//
	// Any of "true", "false".
	TollFree string `query:"toll_free,omitzero" json:"-"`
	// Filter by voice connection name pattern matching.
	VoiceConnectionName PhoneNumberListParamsFilterVoiceConnectionName `query:"voice.connection_name,omitzero" json:"-"`
	// Filter by usage_payment_method.
	//
	// Any of "pay-per-minute", "channel".
	VoiceUsagePaymentMethod string `query:"voice.usage_payment_method,omitzero" json:"-"`
	// When true, returns numbers with no tags. When false, no tag filtering is
	// applied.
	//
	// Any of "true", "false".
	WithoutTags string `query:"without_tags,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberListParamsFilter]'s query parameters as
// `url.Values`.
func (r PhoneNumberListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type PhoneNumberListParamsFilterCountryISOAlpha2Union struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *PhoneNumberListParamsFilterCountryISOAlpha2Union) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type PhoneNumberListParamsFilterEmergencyStatusUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfEmergencyStatusValue)
	OfEmergencyStatusValue param.Opt[string]                                    `query:",omitzero,inline"`
	OfOperators            *PhoneNumberListParamsFilterEmergencyStatusOperators `query:",omitzero,inline"`
	paramUnion
}

func (u *PhoneNumberListParamsFilterEmergencyStatusUnion) asAny() any {
	if !param.IsOmitted(u.OfEmergencyStatusValue) {
		return &u.OfEmergencyStatusValue
	} else if !param.IsOmitted(u.OfOperators) {
		return u.OfOperators
	}
	return nil
}

func init() {
	apijson.RegisterUnion[PhoneNumberListParamsFilterEmergencyStatusUnion]("", apijson.Variant[PhoneNumberListParamsFilterEmergencyStatusOperators](gjson.JSON))
}

type PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValue string

const (
	PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValueDisabled           PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValue = "disabled"
	PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValueProvisioning       PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValue = "provisioning"
	PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValueActive             PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValue = "active"
	PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValueDeprovisioning     PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValue = "deprovisioning"
	PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValueProvisioningFailed PhoneNumberListParamsFilterEmergencyStatusEmergencyStatusValue = "provisioning-failed"
)

type PhoneNumberListParamsFilterEmergencyStatusOperators struct {
	// Any of "disabled", "provisioning", "active", "deprovisioning",
	// "provisioning-failed".
	Eq string `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberListParamsFilterEmergencyStatusOperators]'s
// query parameters as `url.Values`.
func (r PhoneNumberListParamsFilterEmergencyStatusOperators) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter phone numbers by phone number type.
type PhoneNumberListParamsFilterNumberType struct {
	// Filter phone numbers by phone number type.
	//
	// Any of "local", "national", "toll_free", "mobile", "shared_cost".
	Eq string `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberListParamsFilterNumberType]'s query parameters
// as `url.Values`.
func (r PhoneNumberListParamsFilterNumberType) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by voice connection name pattern matching.
type PhoneNumberListParamsFilterVoiceConnectionName struct {
	// Filter contains connection name. Requires at least three characters.
	Contains param.Opt[string] `query:"contains,omitzero" json:"-"`
	// Filter ends with connection name. Requires at least three characters.
	EndsWith param.Opt[string] `query:"ends_with,omitzero" json:"-"`
	// Filter by connection name.
	Eq param.Opt[string] `query:"eq,omitzero" json:"-"`
	// Filter starts with connection name. Requires at least three characters.
	StartsWith param.Opt[string] `query:"starts_with,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberListParamsFilterVoiceConnectionName]'s query
// parameters as `url.Values`.
func (r PhoneNumberListParamsFilterVoiceConnectionName) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Although it is an infrequent occurrence, due to the highly distributed nature of
// the Telnyx platform, it is possible that there will be an issue when loading in
// Messaging Profile information. As such, when this parameter is set to `true` and
// an error in fetching this information occurs, messaging profile related fields
// will be omitted in the response and an error message will be included instead of
// returning a 503 error.
type PhoneNumberListParamsHandleMessagingProfileError string

const (
	PhoneNumberListParamsHandleMessagingProfileErrorTrue  PhoneNumberListParamsHandleMessagingProfileError = "true"
	PhoneNumberListParamsHandleMessagingProfileErrorFalse PhoneNumberListParamsHandleMessagingProfileError = "false"
)

// Specifies the sort order for results. If not given, results are sorted by
// created_at in descending order.
type PhoneNumberListParamsSort string

const (
	PhoneNumberListParamsSortPurchasedAt        PhoneNumberListParamsSort = "purchased_at"
	PhoneNumberListParamsSortPhoneNumber        PhoneNumberListParamsSort = "phone_number"
	PhoneNumberListParamsSortConnectionName     PhoneNumberListParamsSort = "connection_name"
	PhoneNumberListParamsSortUsagePaymentMethod PhoneNumberListParamsSort = "usage_payment_method"
	PhoneNumberListParamsSortTags               PhoneNumberListParamsSort = "tags"
	PhoneNumberListParamsSortMinusTags          PhoneNumberListParamsSort = "-tags"
)

type PhoneNumberSlimListParams struct {
	// Include the connection associated with the phone number.
	IncludeConnection param.Opt[bool] `query:"include_connection,omitzero" json:"-"`
	// Include the tags associated with the phone number.
	IncludeTags param.Opt[bool]  `query:"include_tags,omitzero" json:"-"`
	PageNumber  param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize    param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally: filter[tag],
	// filter[phone_number], filter[status], filter[country_iso_alpha2],
	// filter[connection_id], filter[voice.connection_name],
	// filter[voice.usage_payment_method], filter[billing_group_id],
	// filter[emergency_address_id], filter[customer_reference], filter[number_type],
	// filter[source]
	Filter PhoneNumberSlimListParamsFilter `query:"filter,omitzero" json:"-"`
	// Specifies the sort order for results. If not given, results are sorted by
	// created_at in descending order.
	//
	// Any of "purchased_at", "phone_number", "connection_name",
	// "usage_payment_method", "tags", "-tags".
	Sort PhoneNumberSlimListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberSlimListParams]'s query parameters as
// `url.Values`.
func (r PhoneNumberSlimListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally: filter[tag],
// filter[phone_number], filter[status], filter[country_iso_alpha2],
// filter[connection_id], filter[voice.connection_name],
// filter[voice.usage_payment_method], filter[billing_group_id],
// filter[emergency_address_id], filter[customer_reference], filter[number_type],
// filter[source]
type PhoneNumberSlimListParamsFilter struct {
	// Filter by the billing_group_id associated with phone numbers. To filter to only
	// phone numbers that have no billing group associated them, set the value of this
	// filter to the string 'null'.
	BillingGroupID param.Opt[string] `query:"billing_group_id,omitzero" json:"-"`
	// Filter by the bundle the phone number is assigned to.
	BundleID param.Opt[string] `query:"bundle_id,omitzero" json:"-"`
	// Filter by connection_id.
	ConnectionID param.Opt[string] `query:"connection_id,omitzero" json:"-"`
	// Filter numbers via the customer_reference set.
	CustomerReference param.Opt[string] `query:"customer_reference,omitzero" json:"-"`
	// Filter by the emergency_address_id associated with phone numbers. To filter only
	// phone numbers that have no emergency address associated with them, set the value
	// of this filter to the string 'null'.
	EmergencyAddressID param.Opt[string] `query:"emergency_address_id,omitzero" json:"-"`
	// Filter by the ID of the inbound interception application.
	InboundInterceptionAppID param.Opt[string] `query:"inbound.interception_app_id,omitzero" json:"-"`
	// Filter by the name of the inbound interception application.
	InboundInterceptionAppName param.Opt[string] `query:"inbound.interception_app_name,omitzero" json:"-"`
	// Filter by the ID of the outbound interception application.
	OutboundInterceptionAppID param.Opt[string] `query:"outbound.interception_app_id,omitzero" json:"-"`
	// Filter by the name of the outbound interception application.
	OutboundInterceptionAppName param.Opt[string] `query:"outbound.interception_app_name,omitzero" json:"-"`
	// Filter by phone number. Requires at least three digits. Non-numerical characters
	// will result in no values being returned.
	PhoneNumber param.Opt[string] `query:"phone_number,omitzero" json:"-"`
	// Filter by phone number tags. (This requires the include_tags param)
	Tag param.Opt[string] `query:"tag,omitzero" json:"-"`
	// When true, returns numbers with no tags. When false, no tag filtering is
	// applied.
	WithoutTags param.Opt[string] `query:"without_tags,omitzero" json:"-"`
	// This parameter has no effect. It does not include deleted or ported-out numbers.
	//
	// Any of "true", "false".
	AllNumbers string `query:"all_numbers,omitzero" json:"-"`
	// Filter by phone number country ISO alpha-2 code. Can be a single value or an
	// array of values.
	CountryISOAlpha2 PhoneNumberSlimListParamsFilterCountryISOAlpha2Union `query:"country_iso_alpha2,omitzero" json:"-"`
	// Filter by emergency status using a scalar value (filter[emergency_status]) or
	// nested equality (filter[emergency_status][eq]).
	EmergencyStatus PhoneNumberSlimListParamsFilterEmergencyStatusUnion `query:"emergency_status,omitzero" json:"-"`
	// If "true", return only numbers assigned to a bundle. If "false", only numbers
	// without a bundle.
	//
	// Any of "true", "false".
	HasBundle string `query:"has_bundle,omitzero" json:"-"`
	// If "true", return only numbers with inbound call interception configured. If
	// "false", only numbers without.
	//
	// Any of "true", "false".
	InboundCallInterceptionEnabled string `query:"inbound.call_interception_enabled,omitzero" json:"-"`
	// If "true", return only numbers with mobile voice enabled.
	//
	// Any of "true", "false".
	MobileVoiceEnabled string `query:"mobile_voice_enabled,omitzero" json:"-"`
	// If "true", return only numbers with no connection set or a connection that only
	// forwards. Cannot be used with connection filters.
	//
	// Any of "true", "false".
	NoConnectionOrForwardOnly string `query:"no_connection_or_forward_only,omitzero" json:"-"`
	// Filter phone numbers by phone number type.
	NumberType PhoneNumberSlimListParamsFilterNumberType `query:"number_type,omitzero" json:"-"`
	// If "true", return only numbers with outbound call interception configured. If
	// "false", only numbers without.
	//
	// Any of "true", "false".
	OutboundCallInterceptionEnabled string `query:"outbound.call_interception_enabled,omitzero" json:"-"`
	// Filter phone numbers by their source. Use 'ported' for numbers ported from other
	// carriers, or 'purchased' for numbers bought directly from Telnyx.
	//
	// Any of "ported", "purchased".
	Source string `query:"source,omitzero" json:"-"`
	// Filter by phone number status.
	//
	// Any of "purchase-pending", "purchase-failed", "port-pending", "active",
	// "deleted", "port-failed", "emergency-only", "ported-out", "port-out-pending",
	// "requirement-info-pending", "requirement-info-under-review",
	// "requirement-info-exception", "provision-pending".
	Status string `query:"status,omitzero" json:"-"`
	// Filter by voice connection name pattern matching (requires include_connection
	// param).
	VoiceConnectionName PhoneNumberSlimListParamsFilterVoiceConnectionName `query:"voice.connection_name,omitzero" json:"-"`
	// Filter by usage_payment_method.
	//
	// Any of "pay-per-minute", "channel".
	VoiceUsagePaymentMethod string `query:"voice.usage_payment_method,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberSlimListParamsFilter]'s query parameters as
// `url.Values`.
func (r PhoneNumberSlimListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type PhoneNumberSlimListParamsFilterCountryISOAlpha2Union struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *PhoneNumberSlimListParamsFilterCountryISOAlpha2Union) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type PhoneNumberSlimListParamsFilterEmergencyStatusUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfEmergencyStatusValue)
	OfEmergencyStatusValue param.Opt[string]                                        `query:",omitzero,inline"`
	OfOperators            *PhoneNumberSlimListParamsFilterEmergencyStatusOperators `query:",omitzero,inline"`
	paramUnion
}

func (u *PhoneNumberSlimListParamsFilterEmergencyStatusUnion) asAny() any {
	if !param.IsOmitted(u.OfEmergencyStatusValue) {
		return &u.OfEmergencyStatusValue
	} else if !param.IsOmitted(u.OfOperators) {
		return u.OfOperators
	}
	return nil
}

func init() {
	apijson.RegisterUnion[PhoneNumberSlimListParamsFilterEmergencyStatusUnion]("", apijson.Variant[PhoneNumberSlimListParamsFilterEmergencyStatusOperators](gjson.JSON))
}

type PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValue string

const (
	PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValueDisabled           PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValue = "disabled"
	PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValueProvisioning       PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValue = "provisioning"
	PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValueActive             PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValue = "active"
	PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValueDeprovisioning     PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValue = "deprovisioning"
	PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValueProvisioningFailed PhoneNumberSlimListParamsFilterEmergencyStatusEmergencyStatusValue = "provisioning-failed"
)

type PhoneNumberSlimListParamsFilterEmergencyStatusOperators struct {
	// Any of "disabled", "provisioning", "active", "deprovisioning",
	// "provisioning-failed".
	Eq string `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberSlimListParamsFilterEmergencyStatusOperators]'s
// query parameters as `url.Values`.
func (r PhoneNumberSlimListParamsFilterEmergencyStatusOperators) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter phone numbers by phone number type.
type PhoneNumberSlimListParamsFilterNumberType struct {
	// Filter phone numbers by phone number type.
	//
	// Any of "local", "national", "toll_free", "mobile", "shared_cost".
	Eq string `query:"eq,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberSlimListParamsFilterNumberType]'s query
// parameters as `url.Values`.
func (r PhoneNumberSlimListParamsFilterNumberType) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by voice connection name pattern matching (requires include_connection
// param).
type PhoneNumberSlimListParamsFilterVoiceConnectionName struct {
	// Filter contains connection name. Requires at least three characters and the
	// include_connection param.
	Contains param.Opt[string] `query:"contains,omitzero" json:"-"`
	// Filter ends with connection name. Requires at least three characters and the
	// include_connection param.
	EndsWith param.Opt[string] `query:"ends_with,omitzero" json:"-"`
	// Filter by connection name.
	Eq param.Opt[string] `query:"eq,omitzero" json:"-"`
	// Filter starts with connection name. Requires at least three characters and the
	// include_connection param.
	StartsWith param.Opt[string] `query:"starts_with,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PhoneNumberSlimListParamsFilterVoiceConnectionName]'s query
// parameters as `url.Values`.
func (r PhoneNumberSlimListParamsFilterVoiceConnectionName) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Specifies the sort order for results. If not given, results are sorted by
// created_at in descending order.
type PhoneNumberSlimListParamsSort string

const (
	PhoneNumberSlimListParamsSortPurchasedAt        PhoneNumberSlimListParamsSort = "purchased_at"
	PhoneNumberSlimListParamsSortPhoneNumber        PhoneNumberSlimListParamsSort = "phone_number"
	PhoneNumberSlimListParamsSortConnectionName     PhoneNumberSlimListParamsSort = "connection_name"
	PhoneNumberSlimListParamsSortUsagePaymentMethod PhoneNumberSlimListParamsSort = "usage_payment_method"
	PhoneNumberSlimListParamsSortTags               PhoneNumberSlimListParamsSort = "tags"
	PhoneNumberSlimListParamsSortMinusTags          PhoneNumberSlimListParamsSort = "-tags"
)
