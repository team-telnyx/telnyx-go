// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Phone-number reputation monitoring (spam-score lookup and tracking).
//
// EnterpriseReputationLoaService contains methods and other services that help
// with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEnterpriseReputationLoaService] method instead.
type EnterpriseReputationLoaService struct {
	Options []option.RequestOption
}

// NewEnterpriseReputationLoaService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewEnterpriseReputationLoaService(opts ...option.RequestOption) (r EnterpriseReputationLoaService) {
	r = EnterpriseReputationLoaService{}
	r.Options = opts
	return
}

// Point the enterprise's reputation settings at a new signed LOA document. This
// resets LOA approval to `pending` (and clears `loa_approved_at`); the new
// document must be approved before additional phone numbers can be added.
//
// Allowed while `loa_status` is `pending` or `rejected`. Once the LOA is
// `approved` the document is locked in, with one exception: when
// `loa_resign_required` is `true`, you may replace it with a document generated
// from a form that appoints Telnyx as RND Caller Agent (send its
// `loa_template_version`, see `GET .../reputation/loa`). That re-sign also resets
// `loa_status` to `pending`, so no numbers can be added until the new LOA is
// approved; `loa_resign_required` becomes `false` as soon as the new document is
// recorded, so ownership proof can be submitted right away.
//
// Failure modes:
//
//   - `400` - LOA already approved and the change is not a required re-sign ("The
//     authorization document cannot be changed after it has been approved.").
//   - `400` - `loa_template_version` is not a known Telnyx reputation LOA template
//     name (error code `10015`, `detail` lists the accepted names).
//   - `404` - enterprise does not exist, does not belong to your account, or
//     reputation is not enabled.
func (r *EnterpriseReputationLoaService) Update(ctx context.Context, enterpriseID string, body EnterpriseReputationLoaUpdateParams, opts ...option.RequestOption) (res *EnterpriseReputationPublicWrapped, err error) {
	opts = slices.Concat(r.Options, opts)
	if enterpriseID == "" {
		err = errors.New("missing required enterprise_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("enterprises/%s/reputation/loa", enterpriseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Describe the LOA form that `POST .../reputation/loa` renders today.
// `template_version` is the name of that form (the rendered PDF is named after
// it); send it back as `loa_template_version` when you enable reputation or
// replace the LOA with a document generated from that form. Always copy the value
// from this response rather than hard-coding a form name: the rendered form
// changes when Telnyx publishes a new version, and the value you send is recorded
// as the form that was signed. `rnd_caller_agent_appointment` tells you whether
// the form appoints Telnyx as the enterprise's Caller Agent for the FCC Reassigned
// Numbers Database (RND); a signed LOA with that appointment is required before
// phone numbers hosted with another provider can be verified (see
// `loa_resign_required` on the reputation settings).
//
// Failure modes:
//
// - `403` - Phone Number Reputation Terms of Service not accepted.
// - `404` - enterprise does not exist or does not belong to your account.
func (r *EnterpriseReputationLoaService) List(ctx context.Context, enterpriseID string, opts ...option.RequestOption) (res *EnterpriseReputationLoaListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if enterpriseID == "" {
		err = errors.New("missing required enterprise_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("enterprises/%s/reputation/loa", enterpriseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Render the LOA for this enterprise as a PDF. The enterprise identity, address,
// and authorized-representative contact are taken from the enterprise record; the
// optional `agent` block is supplied only when a third-party partner manages the
// numbers. The response is the PDF itself (unsigned unless a `signature` is
// provided). Sign it and upload it to the Telnyx Documents API
// (`POST /v2/documents`, see https://developers.telnyx.com/api/documents) to
// obtain the `loa_document_id` required by `POST .../reputation`.
// `GET .../reputation/loa` tells you which form is rendered; pass its
// `template_version` as `loa_template_version` together with the
// `loa_document_id`.
func (r *EnterpriseReputationLoaService) Render(ctx context.Context, enterpriseID string, body EnterpriseReputationLoaRenderParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/pdf")}, opts...)
	if enterpriseID == "" {
		err = errors.New("missing required enterprise_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("enterprises/%s/reputation/loa", enterpriseID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Third-party reseller / partner managing the enterprise's phone numbers on its
// behalf, such as a call center (BPO) acting for a client. Omit when the
// enterprise manages its own numbers.
//
// The properties AdministrativeArea, City, ContactEmail, ContactName,
// ContactPhone, ContactTitle, Country, LegalName, PostalCode, StreetAddress are
// required.
type AgentInputParam struct {
	// The state or province of the partner's address, as its code, for example IL or
	// ON.
	AdministrativeArea string `json:"administrative_area" api:"required"`
	// The city of the partner's address.
	City string `json:"city" api:"required"`
	// The email address of the contact person at the partner.
	ContactEmail string `json:"contact_email" api:"required" format:"email"`
	// The name of a contact person at the partner.
	ContactName string `json:"contact_name" api:"required"`
	// The phone number of the contact person at the partner, in E.164 format, for
	// example +13125550000.
	ContactPhone string `json:"contact_phone" api:"required"`
	// The job title of the contact person at the partner.
	ContactTitle string `json:"contact_title" api:"required"`
	// The two-letter country code of the partner's address, for example US.
	Country string `json:"country" api:"required"`
	// The legal name of the third-party partner or reseller managing these numbers on
	// your behalf.
	LegalName string `json:"legal_name" api:"required"`
	// The postal or ZIP code of the partner's address.
	PostalCode string `json:"postal_code" api:"required"`
	// The street address of the partner, including the building number and street
	// name.
	StreetAddress string `json:"street_address" api:"required"`
	// The trade name (Doing Business As) the partner operates under, if different from
	// its legal name. Leave blank if it does not apply.
	Dba param.Opt[string] `json:"dba,omitzero"`
	// An optional second address line for the partner, such as a suite, unit, or
	// floor. Leave blank if it does not apply.
	ExtendedAddress param.Opt[string] `json:"extended_address,omitzero"`
	paramObj
}

func (r AgentInputParam) MarshalJSON() (data []byte, err error) {
	type shadow AgentInputParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentInputParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseReputationLoaListResponse struct {
	Data EnterpriseReputationLoaListResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseReputationLoaListResponse) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseReputationLoaListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseReputationLoaListResponseData struct {
	// `true` when the form appoints Telnyx as the enterprise's Caller Agent for the
	// FCC Reassigned Numbers Database (`reputation_loa_v2` and later). A signed LOA
	// with this appointment is required before numbers hosted with another provider
	// can be verified.
	RndCallerAgentAppointment bool `json:"rnd_caller_agent_appointment" api:"required"`
	// Name of the LOA form that `POST .../reputation/loa` renders today; the rendered
	// PDF is named `<template_version>.pdf`. Send it as `loa_template_version` with a
	// document generated from this form.
	TemplateVersion string `json:"template_version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RndCallerAgentAppointment respjson.Field
		TemplateVersion           respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EnterpriseReputationLoaListResponseData) RawJSON() string { return r.JSON.raw }
func (r *EnterpriseReputationLoaListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseReputationLoaUpdateParams struct {
	// Id of the new signed LOA document (from the Telnyx Documents API). Changing it
	// resets LOA approval; the new document must be approved before more numbers can
	// be added.
	LoaDocumentID string `json:"loa_document_id" api:"required"`
	// Name of the Telnyx LOA form the document was generated from, as returned in
	// `template_version` by `GET .../reputation/loa` at the time you rendered it. Copy
	// that value; do not hard-code a form name. Recorded with the document so Telnyx
	// knows which form was signed. Omit when uploading a letter that was not generated
	// by Telnyx. `400` (error code `10015`) when the value is not a known Telnyx
	// reputation LOA template name.
	LoaTemplateVersion param.Opt[string] `json:"loa_template_version,omitzero"`
	paramObj
}

func (r EnterpriseReputationLoaUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseReputationLoaUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseReputationLoaUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EnterpriseReputationLoaRenderParams struct {
	// Third-party reseller / partner managing the enterprise's phone numbers. Omit
	// when the enterprise works directly with Telnyx.
	Agent EnterpriseReputationLoaRenderParamsAgent `json:"agent,omitzero"`
	// Optional signature embedded in the rendered PDF. When omitted the PDF is
	// returned unsigned for the customer to sign and upload.
	Signature EnterpriseReputationLoaRenderParamsSignature `json:"signature,omitzero"`
	paramObj
}

func (r EnterpriseReputationLoaRenderParams) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseReputationLoaRenderParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseReputationLoaRenderParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Third-party reseller / partner managing the enterprise's phone numbers. Omit
// when the enterprise works directly with Telnyx.
//
// The properties AdministrativeArea, City, ContactEmail, ContactName,
// ContactPhone, ContactTitle, Country, LegalName, PostalCode, StreetAddress are
// required.
type EnterpriseReputationLoaRenderParamsAgent struct {
	AdministrativeArea string            `json:"administrative_area" api:"required"`
	City               string            `json:"city" api:"required"`
	ContactEmail       string            `json:"contact_email" api:"required" format:"email"`
	ContactName        string            `json:"contact_name" api:"required"`
	ContactPhone       string            `json:"contact_phone" api:"required"`
	ContactTitle       string            `json:"contact_title" api:"required"`
	Country            string            `json:"country" api:"required"`
	LegalName          string            `json:"legal_name" api:"required"`
	PostalCode         string            `json:"postal_code" api:"required"`
	StreetAddress      string            `json:"street_address" api:"required"`
	Dba                param.Opt[string] `json:"dba,omitzero"`
	ExtendedAddress    param.Opt[string] `json:"extended_address,omitzero"`
	paramObj
}

func (r EnterpriseReputationLoaRenderParamsAgent) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseReputationLoaRenderParamsAgent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseReputationLoaRenderParamsAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional signature embedded in the rendered PDF. When omitted the PDF is
// returned unsigned for the customer to sign and upload.
//
// The property ImageBase64 is required.
type EnterpriseReputationLoaRenderParamsSignature struct {
	// Base64-encoded signature image.
	ImageBase64 string            `json:"image_base64" api:"required"`
	SignerName  param.Opt[string] `json:"signer_name,omitzero"`
	paramObj
}

func (r EnterpriseReputationLoaRenderParamsSignature) MarshalJSON() (data []byte, err error) {
	type shadow EnterpriseReputationLoaRenderParamsSignature
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EnterpriseReputationLoaRenderParamsSignature) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
