// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	shimjson "github.com/team-telnyx/telnyx-go/v4/internal/encoding/json"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Phone number campaign assignment
//
// Messaging10dlcPhoneNumberCampaignService contains methods and other services
// that help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessaging10dlcPhoneNumberCampaignService] method instead.
type Messaging10dlcPhoneNumberCampaignService struct {
	Options []option.RequestOption
}

// NewMessaging10dlcPhoneNumberCampaignService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewMessaging10dlcPhoneNumberCampaignService(opts ...option.RequestOption) (r Messaging10dlcPhoneNumberCampaignService) {
	r = Messaging10dlcPhoneNumberCampaignService{}
	r.Options = opts
	return
}

// Assigns a phone number to a 10DLC campaign. The assignment controls which
// registered campaign is used for traffic from that number.
func (r *Messaging10dlcPhoneNumberCampaignService) New(ctx context.Context, body Messaging10dlcPhoneNumberCampaignNewParams, opts ...option.RequestOption) (res *PhoneNumberCampaign, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "10dlc/phone_number_campaigns"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve an individual phone number/campaign assignment by `phoneNumber`.
func (r *Messaging10dlcPhoneNumberCampaignService) Get(ctx context.Context, phoneNumber string, opts ...option.RequestOption) (res *PhoneNumberCampaign, err error) {
	opts = slices.Concat(r.Options, opts)
	if phoneNumber == "" {
		err = errors.New("missing required phoneNumber parameter")
		return nil, err
	}
	path := fmt.Sprintf("10dlc/phone_number_campaigns/%s", url.PathEscape(phoneNumber))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replaces the 10DLC campaign assignment for the specified phone number.
func (r *Messaging10dlcPhoneNumberCampaignService) Update(ctx context.Context, campaignPhoneNumber string, body Messaging10dlcPhoneNumberCampaignUpdateParams, opts ...option.RequestOption) (res *PhoneNumberCampaign, err error) {
	opts = slices.Concat(r.Options, opts)
	if campaignPhoneNumber == "" {
		err = errors.New("missing required campaign_phone_number parameter")
		return nil, err
	}
	path := fmt.Sprintf("10dlc/phone_number_campaigns/%s", url.PathEscape(campaignPhoneNumber))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns phone-number-to-campaign assignments for the authenticated account.
// Apply the documented filters and pagination parameters to narrow the result set.
func (r *Messaging10dlcPhoneNumberCampaignService) List(ctx context.Context, query Messaging10dlcPhoneNumberCampaignListParams, opts ...option.RequestOption) (res *pagination.PerPagePaginationV2[PhoneNumberCampaign], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "10dlc/phone_number_campaigns"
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

// Returns phone-number-to-campaign assignments for the authenticated account.
// Apply the documented filters and pagination parameters to narrow the result set.
func (r *Messaging10dlcPhoneNumberCampaignService) ListAutoPaging(ctx context.Context, query Messaging10dlcPhoneNumberCampaignListParams, opts ...option.RequestOption) *pagination.PerPagePaginationV2AutoPager[PhoneNumberCampaign] {
	return pagination.NewPerPagePaginationV2AutoPager(r.List(ctx, query, opts...))
}

// This endpoint allows you to remove a campaign assignment from the supplied
// `phoneNumber`.
func (r *Messaging10dlcPhoneNumberCampaignService) Delete(ctx context.Context, phoneNumber string, opts ...option.RequestOption) (res *PhoneNumberCampaign, err error) {
	opts = slices.Concat(r.Options, opts)
	if phoneNumber == "" {
		err = errors.New("missing required phoneNumber parameter")
		return nil, err
	}
	path := fmt.Sprintf("10dlc/phone_number_campaigns/%s", url.PathEscape(phoneNumber))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type PhoneNumberCampaign struct {
	// For shared campaigns, this is the TCR campaign ID, otherwise it is the campaign
	// ID
	CampaignID  string `json:"campaignId" api:"required"`
	CreatedAt   string `json:"createdAt" api:"required"`
	PhoneNumber string `json:"phoneNumber" api:"required"`
	UpdatedAt   string `json:"updatedAt" api:"required"`
	// The assignment status of the number.
	//
	// Any of "FAILED_ASSIGNMENT", "PENDING_ASSIGNMENT", "ASSIGNED",
	// "PENDING_UNASSIGNMENT", "FAILED_UNASSIGNMENT".
	AssignmentStatus PhoneNumberCampaignAssignmentStatus `json:"assignmentStatus"`
	// The AT&T assignment status of the number. One of `PENDING`, `ADDED`, `FAILED`,
	// or `DELETED`.
	AttNumberMappingStatus string `json:"attNumberMappingStatus"`
	// Brand ID. Empty if the number is associated to a shared campaign.
	BrandID string `json:"brandId"`
	// Extra info about a failure to assign/unassign a number. Relevant only if the
	// assignmentStatus is either FAILED_ASSIGNMENT or FAILED_UNASSIGNMENT
	FailureReasons string `json:"failureReasons"`
	// The assignment status of the number with carriers other than T-Mobile and AT&T,
	// such as Verizon. The only value is `ADDED`.
	NonTmobileNumberMappingStatus string `json:"nonTmobileNumberMappingStatus"`
	// TCR's alphanumeric ID for the brand.
	TcrBrandID string `json:"tcrBrandId"`
	// TCR's alphanumeric ID for the campaign.
	TcrCampaignID string `json:"tcrCampaignId"`
	// Campaign ID. Empty if the number is associated to a shared campaign.
	TelnyxCampaignID string `json:"telnyxCampaignId"`
	// The T-Mobile assignment status of the number. One of `PENDING`, `ADDED`,
	// `FAILED`, or `DELETED`.
	TmobileNumberMappingStatus string `json:"tmobileNumberMappingStatus"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CampaignID                    respjson.Field
		CreatedAt                     respjson.Field
		PhoneNumber                   respjson.Field
		UpdatedAt                     respjson.Field
		AssignmentStatus              respjson.Field
		AttNumberMappingStatus        respjson.Field
		BrandID                       respjson.Field
		FailureReasons                respjson.Field
		NonTmobileNumberMappingStatus respjson.Field
		TcrBrandID                    respjson.Field
		TcrCampaignID                 respjson.Field
		TelnyxCampaignID              respjson.Field
		TmobileNumberMappingStatus    respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PhoneNumberCampaign) RawJSON() string { return r.JSON.raw }
func (r *PhoneNumberCampaign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The assignment status of the number.
type PhoneNumberCampaignAssignmentStatus string

const (
	PhoneNumberCampaignAssignmentStatusFailedAssignment    PhoneNumberCampaignAssignmentStatus = "FAILED_ASSIGNMENT"
	PhoneNumberCampaignAssignmentStatusPendingAssignment   PhoneNumberCampaignAssignmentStatus = "PENDING_ASSIGNMENT"
	PhoneNumberCampaignAssignmentStatusAssigned            PhoneNumberCampaignAssignmentStatus = "ASSIGNED"
	PhoneNumberCampaignAssignmentStatusPendingUnassignment PhoneNumberCampaignAssignmentStatus = "PENDING_UNASSIGNMENT"
	PhoneNumberCampaignAssignmentStatusFailedUnassignment  PhoneNumberCampaignAssignmentStatus = "FAILED_UNASSIGNMENT"
)

// The properties CampaignID, PhoneNumber are required.
type PhoneNumberCampaignCreateParam struct {
	// The ID of the campaign you want to link to the specified phone number.
	CampaignID string `json:"campaignId" api:"required"`
	// The phone number you want to link to a specified campaign.
	PhoneNumber string `json:"phoneNumber" api:"required"`
	paramObj
}

func (r PhoneNumberCampaignCreateParam) MarshalJSON() (data []byte, err error) {
	type shadow PhoneNumberCampaignCreateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PhoneNumberCampaignCreateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Messaging10dlcPhoneNumberCampaignNewParams struct {
	PhoneNumberCampaignCreate PhoneNumberCampaignCreateParam
	paramObj
}

func (r Messaging10dlcPhoneNumberCampaignNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.PhoneNumberCampaignCreate)
}
func (r *Messaging10dlcPhoneNumberCampaignNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Messaging10dlcPhoneNumberCampaignUpdateParams struct {
	PhoneNumberCampaignCreate PhoneNumberCampaignCreateParam
	paramObj
}

func (r Messaging10dlcPhoneNumberCampaignUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.PhoneNumberCampaignCreate)
}
func (r *Messaging10dlcPhoneNumberCampaignUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Messaging10dlcPhoneNumberCampaignListParams struct {
	// Page number to retrieve (1-based).
	Page param.Opt[int64] `query:"page,omitzero" json:"-"`
	// Number of records to return per page.
	RecordsPerPage param.Opt[int64] `query:"recordsPerPage,omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally:
	// filter[telnyx_campaign_id], filter[telnyx_brand_id], filter[tcr_campaign_id],
	// filter[tcr_brand_id]
	Filter Messaging10dlcPhoneNumberCampaignListParamsFilter `query:"filter,omitzero" json:"-"`
	// Specifies the sort order for results. If not given, results are sorted by
	// createdAt in descending order.
	//
	// Any of "assignmentStatus", "-assignmentStatus", "createdAt", "-createdAt",
	// "phoneNumber", "-phoneNumber".
	Sort Messaging10dlcPhoneNumberCampaignListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [Messaging10dlcPhoneNumberCampaignListParams]'s query
// parameters as `url.Values`.
func (r Messaging10dlcPhoneNumberCampaignListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally:
// filter[telnyx_campaign_id], filter[telnyx_brand_id], filter[tcr_campaign_id],
// filter[tcr_brand_id]
type Messaging10dlcPhoneNumberCampaignListParamsFilter struct {
	// Filter results by the TCR Brand id
	TcrBrandID param.Opt[string] `query:"tcr_brand_id,omitzero" json:"-"`
	// Filter results by the TCR Campaign id
	TcrCampaignID param.Opt[string] `query:"tcr_campaign_id,omitzero" json:"-"`
	// Filter results by the Telnyx Brand id
	TelnyxBrandID param.Opt[string] `query:"telnyx_brand_id,omitzero" format:"uuid" json:"-"`
	// Filter results by the Telnyx Campaign id
	TelnyxCampaignID param.Opt[string] `query:"telnyx_campaign_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [Messaging10dlcPhoneNumberCampaignListParamsFilter]'s query
// parameters as `url.Values`.
func (r Messaging10dlcPhoneNumberCampaignListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Specifies the sort order for results. If not given, results are sorted by
// createdAt in descending order.
type Messaging10dlcPhoneNumberCampaignListParamsSort string

const (
	Messaging10dlcPhoneNumberCampaignListParamsSortAssignmentStatus     Messaging10dlcPhoneNumberCampaignListParamsSort = "assignmentStatus"
	Messaging10dlcPhoneNumberCampaignListParamsSortAssignmentStatusDesc Messaging10dlcPhoneNumberCampaignListParamsSort = "-assignmentStatus"
	Messaging10dlcPhoneNumberCampaignListParamsSortCreatedAt            Messaging10dlcPhoneNumberCampaignListParamsSort = "createdAt"
	Messaging10dlcPhoneNumberCampaignListParamsSortCreatedAtDesc        Messaging10dlcPhoneNumberCampaignListParamsSort = "-createdAt"
	Messaging10dlcPhoneNumberCampaignListParamsSortPhoneNumber          Messaging10dlcPhoneNumberCampaignListParamsSort = "phoneNumber"
	Messaging10dlcPhoneNumberCampaignListParamsSortPhoneNumberDesc      Messaging10dlcPhoneNumberCampaignListParamsSort = "-phoneNumber"
)
