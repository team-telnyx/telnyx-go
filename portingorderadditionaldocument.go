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

// Endpoints related to porting orders management.
//
// PortingOrderAdditionalDocumentService contains methods and other services that
// help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPortingOrderAdditionalDocumentService] method instead.
type PortingOrderAdditionalDocumentService struct {
	Options []option.RequestOption
}

// NewPortingOrderAdditionalDocumentService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewPortingOrderAdditionalDocumentService(opts ...option.RequestOption) (r PortingOrderAdditionalDocumentService) {
	r = PortingOrderAdditionalDocumentService{}
	r.Options = opts
	return
}

// Creates a list of additional documents for a porting order.
func (r *PortingOrderAdditionalDocumentService) New(ctx context.Context, id string, body PortingOrderAdditionalDocumentNewParams, opts ...option.RequestOption) (res *PortingOrderAdditionalDocumentNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("porting_orders/%s/additional_documents", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a list of additional documents for a porting order.
func (r *PortingOrderAdditionalDocumentService) List(ctx context.Context, id string, query PortingOrderAdditionalDocumentListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[PortingAdditionalDocument], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("porting_orders/%s/additional_documents", id)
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

// Returns a list of additional documents for a porting order.
func (r *PortingOrderAdditionalDocumentService) ListAutoPaging(ctx context.Context, id string, query PortingOrderAdditionalDocumentListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[PortingAdditionalDocument] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, id, query, opts...))
}

// Deletes an additional document for a porting order.
func (r *PortingOrderAdditionalDocumentService) Delete(ctx context.Context, additionalDocumentID string, body PortingOrderAdditionalDocumentDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if additionalDocumentID == "" {
		err = errors.New("missing required additional_document_id parameter")
		return err
	}
	path := fmt.Sprintf("porting_orders/%s/additional_documents/%s", body.ID, additionalDocumentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type PortingAdditionalDocument struct {
	// Uniquely identifies this additional document
	ID string `json:"id" format:"uuid"`
	// The content type of the related document.
	ContentType string `json:"content_type"`
	// ISO 8601 formatted date indicating when the resource was created.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Identifies the associated document
	DocumentID string `json:"document_id" format:"uuid"`
	// Identifies the type of additional document
	//
	// Any of "loa", "invoice", "csr", "other".
	DocumentType PortingAdditionalDocumentDocumentType `json:"document_type"`
	// The filename of the related document.
	Filename string `json:"filename"`
	// Identifies the associated porting order
	PortingOrderID string `json:"porting_order_id" format:"uuid"`
	// Identifies the type of the resource.
	RecordType string `json:"record_type"`
	// Human-readable detail matching reject_reason; null unless validation_status is
	// rejected.
	RejectDetails string `json:"reject_details" api:"nullable"`
	// Structured reason the document was rejected; null unless validation_status is
	// rejected. other is used only for documents too large for automated processing
	// (upload a smaller file or contact support).
	//
	// Any of "blank_or_unreadable", "unsupported_format", "corrupted_file",
	// "data_mismatch", "download_failed", "other".
	RejectReason PortingAdditionalDocumentRejectReason `json:"reject_reason" api:"nullable"`
	// ISO 8601 formatted date indicating when the resource was updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Document validation outcome. pending: the document passed sync checks and awaits
	// a possible async AI verdict, or sync validation failed open on a newly inserted
	// row (transient download error or unexpected exception — sync checks not known to
	// have passed). An async verdict is possible only when the porting order is not in
	// draft status, the document_validation_worker feature flag is enabled, the
	// document type is invoice or csr, the row is not a re-upload conflict, and
	// enqueue succeeded — otherwise the row keeps its sync verdict (pending stays
	// pending; rejected stays rejected). Sync validation produces only pending or
	// rejected; validated and validated_with_warnings are produced exclusively by the
	// async validator. rejected is the document's most recent validation outcome — fix
	// per reject_details and re-upload under a NEW document_id (re-posting the same
	// porting_order_id + document_id + document_type is a conflict: the stored verdict
	// is preserved and no new validation is enqueued) — and is not guaranteed
	// permanent: a later successful async pass can overwrite it. Transient async
	// download failures preserve the stored verdict.
	//
	// Any of "pending", "validated", "validated_with_warnings", "rejected".
	ValidationStatus PortingAdditionalDocumentValidationStatus `json:"validation_status" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		ContentType      respjson.Field
		CreatedAt        respjson.Field
		DocumentID       respjson.Field
		DocumentType     respjson.Field
		Filename         respjson.Field
		PortingOrderID   respjson.Field
		RecordType       respjson.Field
		RejectDetails    respjson.Field
		RejectReason     respjson.Field
		UpdatedAt        respjson.Field
		ValidationStatus respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PortingAdditionalDocument) RawJSON() string { return r.JSON.raw }
func (r *PortingAdditionalDocument) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of additional document
type PortingAdditionalDocumentDocumentType string

const (
	PortingAdditionalDocumentDocumentTypeLoa     PortingAdditionalDocumentDocumentType = "loa"
	PortingAdditionalDocumentDocumentTypeInvoice PortingAdditionalDocumentDocumentType = "invoice"
	PortingAdditionalDocumentDocumentTypeCsr     PortingAdditionalDocumentDocumentType = "csr"
	PortingAdditionalDocumentDocumentTypeOther   PortingAdditionalDocumentDocumentType = "other"
)

// Structured reason the document was rejected; null unless validation_status is
// rejected. other is used only for documents too large for automated processing
// (upload a smaller file or contact support).
type PortingAdditionalDocumentRejectReason string

const (
	PortingAdditionalDocumentRejectReasonBlankOrUnreadable PortingAdditionalDocumentRejectReason = "blank_or_unreadable"
	PortingAdditionalDocumentRejectReasonUnsupportedFormat PortingAdditionalDocumentRejectReason = "unsupported_format"
	PortingAdditionalDocumentRejectReasonCorruptedFile     PortingAdditionalDocumentRejectReason = "corrupted_file"
	PortingAdditionalDocumentRejectReasonDataMismatch      PortingAdditionalDocumentRejectReason = "data_mismatch"
	PortingAdditionalDocumentRejectReasonDownloadFailed    PortingAdditionalDocumentRejectReason = "download_failed"
	PortingAdditionalDocumentRejectReasonOther             PortingAdditionalDocumentRejectReason = "other"
)

// Document validation outcome. pending: the document passed sync checks and awaits
// a possible async AI verdict, or sync validation failed open on a newly inserted
// row (transient download error or unexpected exception — sync checks not known to
// have passed). An async verdict is possible only when the porting order is not in
// draft status, the document_validation_worker feature flag is enabled, the
// document type is invoice or csr, the row is not a re-upload conflict, and
// enqueue succeeded — otherwise the row keeps its sync verdict (pending stays
// pending; rejected stays rejected). Sync validation produces only pending or
// rejected; validated and validated_with_warnings are produced exclusively by the
// async validator. rejected is the document's most recent validation outcome — fix
// per reject_details and re-upload under a NEW document_id (re-posting the same
// porting_order_id + document_id + document_type is a conflict: the stored verdict
// is preserved and no new validation is enqueued) — and is not guaranteed
// permanent: a later successful async pass can overwrite it. Transient async
// download failures preserve the stored verdict.
type PortingAdditionalDocumentValidationStatus string

const (
	PortingAdditionalDocumentValidationStatusPending               PortingAdditionalDocumentValidationStatus = "pending"
	PortingAdditionalDocumentValidationStatusValidated             PortingAdditionalDocumentValidationStatus = "validated"
	PortingAdditionalDocumentValidationStatusValidatedWithWarnings PortingAdditionalDocumentValidationStatus = "validated_with_warnings"
	PortingAdditionalDocumentValidationStatusRejected              PortingAdditionalDocumentValidationStatus = "rejected"
)

type PortingOrderAdditionalDocumentNewResponse struct {
	Data []PortingAdditionalDocument `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PortingOrderAdditionalDocumentNewResponse) RawJSON() string { return r.JSON.raw }
func (r *PortingOrderAdditionalDocumentNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PortingOrderAdditionalDocumentNewParams struct {
	AdditionalDocuments []PortingOrderAdditionalDocumentNewParamsAdditionalDocument `json:"additional_documents,omitzero"`
	paramObj
}

func (r PortingOrderAdditionalDocumentNewParams) MarshalJSON() (data []byte, err error) {
	type shadow PortingOrderAdditionalDocumentNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PortingOrderAdditionalDocumentNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PortingOrderAdditionalDocumentNewParamsAdditionalDocument struct {
	// The document identification
	DocumentID param.Opt[string] `json:"document_id,omitzero" format:"uuid"`
	// The type of document being created.
	//
	// Any of "loa", "invoice", "csr", "other".
	DocumentType string `json:"document_type,omitzero"`
	paramObj
}

func (r PortingOrderAdditionalDocumentNewParamsAdditionalDocument) MarshalJSON() (data []byte, err error) {
	type shadow PortingOrderAdditionalDocumentNewParamsAdditionalDocument
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PortingOrderAdditionalDocumentNewParamsAdditionalDocument) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PortingOrderAdditionalDocumentNewParamsAdditionalDocument](
		"document_type", "loa", "invoice", "csr", "other",
	)
}

type PortingOrderAdditionalDocumentListParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally:
	// filter[document_type]
	Filter PortingOrderAdditionalDocumentListParamsFilter `query:"filter,omitzero" json:"-"`
	// Consolidated sort parameter (deepObject style). Originally: sort[value]
	Sort PortingOrderAdditionalDocumentListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PortingOrderAdditionalDocumentListParams]'s query
// parameters as `url.Values`.
func (r PortingOrderAdditionalDocumentListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally:
// filter[document_type]
type PortingOrderAdditionalDocumentListParamsFilter struct {
	// Filter additional documents by a list of document types
	//
	// Any of "loa", "invoice", "csr", "other".
	DocumentType []string `query:"document_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PortingOrderAdditionalDocumentListParamsFilter]'s query
// parameters as `url.Values`.
func (r PortingOrderAdditionalDocumentListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated sort parameter (deepObject style). Originally: sort[value]
type PortingOrderAdditionalDocumentListParamsSort struct {
	// Specifies the sort order for results. If not given, results are sorted by
	// created_at in descending order.
	//
	// Any of "created_at", "-created_at".
	Value string `query:"value,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [PortingOrderAdditionalDocumentListParamsSort]'s query
// parameters as `url.Values`.
func (r PortingOrderAdditionalDocumentListParamsSort) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type PortingOrderAdditionalDocumentDeleteParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	paramObj
}
