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
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// The catalog of actions that routes declare and statements allow or deny.
//
// IamActionService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamActionService] method instead.
type IamActionService struct {
	Options []option.RequestOption
}

// NewIamActionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamActionService(opts ...option.RequestOption) (r IamActionService) {
	r = IamActionService{}
	r.Options = opts
	return
}

// Returns one action of the catalog and the operations it covers.
//
// Its action is `actions.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamActionService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *IamActionGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/actions/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists the actions that routes declare and statements allow or deny, with the
// operations each action covers. The catalog is the same for every organization.
// Search it by action ID, description, or path, or filter it by product or by the
// path of an operation.
//
// Its action is `actions.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamActionService) List(ctx context.Context, query IamActionListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamAction], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "iam/actions"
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

// Lists the actions that routes declare and statements allow or deny, with the
// operations each action covers. The catalog is the same for every organization.
// Search it by action ID, description, or path, or filter it by product or by the
// path of an operation.
//
// Its action is `actions.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamActionService) ListAutoPaging(ctx context.Context, query IamActionListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamAction] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

type IamAction struct {
	// The action ID, `<resource>.<verb>`.
	ID string `json:"id" api:"required"`
	// What the action allows.
	Description string `json:"description" api:"required"`
	// The operations that declare this action.
	Endpoints []IamActionEndpoint `json:"endpoints" api:"required"`
	// The product the action belongs to.
	ProductID string `json:"product_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "action".
	RecordType IamActionRecordType `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Description respjson.Field
		Endpoints   respjson.Field
		ProductID   respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamAction) RawJSON() string { return r.JSON.raw }
func (r *IamAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamActionEndpoint struct {
	// The HTTP method of the operation, or `null` when the route accepts every method.
	Method string `json:"method" api:"required"`
	// The path of the operation, with its parameters in braces. A route that matches a
	// path prefix or a pattern shows the prefix or the pattern.
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamActionEndpoint) RawJSON() string { return r.JSON.raw }
func (r *IamActionEndpoint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamActionRecordType string

const (
	IamActionRecordTypeAction IamActionRecordType = "action"
)

type IamPaginationMeta struct {
	// The page returned, counting from 1.
	PageNumber int64 `json:"page_number" api:"required"`
	// The number of results per page.
	PageSize int64 `json:"page_size" api:"required"`
	// The number of pages.
	TotalPages int64 `json:"total_pages" api:"required"`
	// The number of results across all pages.
	TotalResults int64 `json:"total_results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber   respjson.Field
		PageSize     respjson.Field
		TotalPages   respjson.Field
		TotalResults respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *IamPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamActionGetResponse struct {
	Data IamAction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamActionGetResponse) RawJSON() string { return r.JSON.raw }
func (r *IamActionGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamActionListParams struct {
	// Keeps the actions with an operation at exactly this path.
	FilterPath param.Opt[string] `query:"filter[path],omitzero" json:"-"`
	// Keeps the actions with an operation whose path contains this text.
	FilterPathContains param.Opt[string] `query:"filter[path][contains],omitzero" json:"-"`
	// Keeps the actions of one product.
	FilterProductID param.Opt[string] `query:"filter[product_id],omitzero" json:"-"`
	// Matches the action ID, its description, or the path of an operation it covers.
	FilterSearch param.Opt[string] `query:"filter[search],omitzero" json:"-"`
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamActionListParams]'s query parameters as `url.Values`.
func (r IamActionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
