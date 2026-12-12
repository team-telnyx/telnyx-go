// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pagination

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"strconv"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type DefaultFlatPaginationMeta struct {
	PageNumber int64 `json:"page_number" api:"required"`
	TotalPages int64 `json:"total_pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber  respjson.Field
		TotalPages  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DefaultFlatPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *DefaultFlatPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DefaultFlatPagination[T any] struct {
	Data []T                       `json:"data"`
	Meta DefaultFlatPaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r DefaultFlatPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *DefaultFlatPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *DefaultFlatPagination[T]) GetNextPage() (res *DefaultFlatPagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	currentPage := r.Meta.PageNumber
	if r.Meta.TotalPages > 0 && currentPage >= r.Meta.TotalPages {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page[number]", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *DefaultFlatPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &DefaultFlatPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type DefaultFlatPaginationAutoPager[T any] struct {
	page *DefaultFlatPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewDefaultFlatPaginationAutoPager[T any](page *DefaultFlatPagination[T], err error) *DefaultFlatPaginationAutoPager[T] {
	return &DefaultFlatPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *DefaultFlatPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *DefaultFlatPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *DefaultFlatPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *DefaultFlatPaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *DefaultFlatPaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type DefaultFlatPaginationTopLevelArray[T any] struct {
	Items []T `json:",inline"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r DefaultFlatPaginationTopLevelArray[T]) RawJSON() string { return r.JSON.raw }
func (r *DefaultFlatPaginationTopLevelArray[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *DefaultFlatPaginationTopLevelArray[T]) GetNextPage() (res *DefaultFlatPaginationTopLevelArray[T], err error) {
	if len(r.Items) == 0 {
		return nil, nil
	}
	u := r.cfg.Request.URL
	currentPage, err := strconv.ParseInt(u.Query().Get("page[number]"), 10, 64)
	if err != nil {
		currentPage = 1
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page[number]", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *DefaultFlatPaginationTopLevelArray[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &DefaultFlatPaginationTopLevelArray[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type DefaultFlatPaginationTopLevelArrayAutoPager[T any] struct {
	page *DefaultFlatPaginationTopLevelArray[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewDefaultFlatPaginationTopLevelArrayAutoPager[T any](page *DefaultFlatPaginationTopLevelArray[T], err error) *DefaultFlatPaginationTopLevelArrayAutoPager[T] {
	return &DefaultFlatPaginationTopLevelArrayAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *DefaultFlatPaginationTopLevelArrayAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Items) == 0 {
		return false
	}
	if r.idx >= len(r.page.Items) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Items) == 0 {
			return false
		}
	}
	r.cur = r.page.Items[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *DefaultFlatPaginationTopLevelArrayAutoPager[T]) Current() T {
	return r.cur
}

func (r *DefaultFlatPaginationTopLevelArrayAutoPager[T]) Err() error {
	return r.err
}

func (r *DefaultFlatPaginationTopLevelArrayAutoPager[T]) Index() int {
	return r.run
}

func (r *DefaultFlatPaginationTopLevelArrayAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type DefaultPaginationForLogMessagesMeta struct {
	PageNumber int64 `json:"page_number" api:"required"`
	TotalPages int64 `json:"total_pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber  respjson.Field
		TotalPages  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DefaultPaginationForLogMessagesMeta) RawJSON() string { return r.JSON.raw }
func (r *DefaultPaginationForLogMessagesMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DefaultPaginationForLogMessages[T any] struct {
	LogMessages []T                                 `json:"log_messages"`
	Meta        DefaultPaginationForLogMessagesMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LogMessages respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r DefaultPaginationForLogMessages[T]) RawJSON() string { return r.JSON.raw }
func (r *DefaultPaginationForLogMessages[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *DefaultPaginationForLogMessages[T]) GetNextPage() (res *DefaultPaginationForLogMessages[T], err error) {
	if len(r.LogMessages) == 0 {
		return nil, nil
	}
	currentPage := r.Meta.PageNumber
	if r.Meta.TotalPages > 0 && currentPage >= r.Meta.TotalPages {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page[number]", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *DefaultPaginationForLogMessages[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &DefaultPaginationForLogMessages[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type DefaultPaginationForLogMessagesAutoPager[T any] struct {
	page *DefaultPaginationForLogMessages[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewDefaultPaginationForLogMessagesAutoPager[T any](page *DefaultPaginationForLogMessages[T], err error) *DefaultPaginationForLogMessagesAutoPager[T] {
	return &DefaultPaginationForLogMessagesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *DefaultPaginationForLogMessagesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.LogMessages) == 0 {
		return false
	}
	if r.idx >= len(r.page.LogMessages) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.LogMessages) == 0 {
			return false
		}
	}
	r.cur = r.page.LogMessages[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *DefaultPaginationForLogMessagesAutoPager[T]) Current() T {
	return r.cur
}

func (r *DefaultPaginationForLogMessagesAutoPager[T]) Err() error {
	return r.err
}

func (r *DefaultPaginationForLogMessagesAutoPager[T]) Index() int {
	return r.run
}

func (r *DefaultPaginationForLogMessagesAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type DefaultPaginationForMessagingTollfree[T any] struct {
	Records      []T   `json:"records"`
	TotalRecords int64 `json:"total_records"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Records      respjson.Field
		TotalRecords respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r DefaultPaginationForMessagingTollfree[T]) RawJSON() string { return r.JSON.raw }
func (r *DefaultPaginationForMessagingTollfree[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *DefaultPaginationForMessagingTollfree[T]) GetNextPage() (res *DefaultPaginationForMessagingTollfree[T], err error) {
	if len(r.Records) == 0 {
		return nil, nil
	}
	u := r.cfg.Request.URL
	currentPage, err := strconv.ParseInt(u.Query().Get("page"), 10, 64)
	if err != nil {
		currentPage = 1
	}
	if r.TotalRecords > 0 && currentPage >= r.TotalRecords {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *DefaultPaginationForMessagingTollfree[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &DefaultPaginationForMessagingTollfree[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type DefaultPaginationForMessagingTollfreeAutoPager[T any] struct {
	page *DefaultPaginationForMessagingTollfree[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewDefaultPaginationForMessagingTollfreeAutoPager[T any](page *DefaultPaginationForMessagingTollfree[T], err error) *DefaultPaginationForMessagingTollfreeAutoPager[T] {
	return &DefaultPaginationForMessagingTollfreeAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *DefaultPaginationForMessagingTollfreeAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Records) == 0 {
		return false
	}
	if r.idx >= len(r.page.Records) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Records) == 0 {
			return false
		}
	}
	r.cur = r.page.Records[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *DefaultPaginationForMessagingTollfreeAutoPager[T]) Current() T {
	return r.cur
}

func (r *DefaultPaginationForMessagingTollfreeAutoPager[T]) Err() error {
	return r.err
}

func (r *DefaultPaginationForMessagingTollfreeAutoPager[T]) Index() int {
	return r.run
}

func (r *DefaultPaginationForMessagingTollfreeAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type DefaultPaginationForQueues[T any] struct {
	Queues []T `json:"queues"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Queues      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r DefaultPaginationForQueues[T]) RawJSON() string { return r.JSON.raw }
func (r *DefaultPaginationForQueues[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *DefaultPaginationForQueues[T]) GetNextPage() (res *DefaultPaginationForQueues[T], err error) {
	if len(r.Queues) == 0 {
		return nil, nil
	}
	u := r.cfg.Request.URL
	currentPage, err := strconv.ParseInt(u.Query().Get("Page"), 10, 64)
	if err != nil {
		currentPage = 1
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("Page", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *DefaultPaginationForQueues[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &DefaultPaginationForQueues[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type DefaultPaginationForQueuesAutoPager[T any] struct {
	page *DefaultPaginationForQueues[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewDefaultPaginationForQueuesAutoPager[T any](page *DefaultPaginationForQueues[T], err error) *DefaultPaginationForQueuesAutoPager[T] {
	return &DefaultPaginationForQueuesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *DefaultPaginationForQueuesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Queues) == 0 {
		return false
	}
	if r.idx >= len(r.page.Queues) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Queues) == 0 {
			return false
		}
	}
	r.cur = r.page.Queues[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *DefaultPaginationForQueuesAutoPager[T]) Current() T {
	return r.cur
}

func (r *DefaultPaginationForQueuesAutoPager[T]) Err() error {
	return r.err
}

func (r *DefaultPaginationForQueuesAutoPager[T]) Index() int {
	return r.run
}

func (r *DefaultPaginationForQueuesAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type DefaultFlatPaginationForInexplicitNumberOrdersMeta struct {
	PageNumber int64 `json:"page_number" api:"required"`
	TotalPages int64 `json:"total_pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber  respjson.Field
		TotalPages  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DefaultFlatPaginationForInexplicitNumberOrdersMeta) RawJSON() string { return r.JSON.raw }
func (r *DefaultFlatPaginationForInexplicitNumberOrdersMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DefaultFlatPaginationForInexplicitNumberOrders[T any] struct {
	Data []T                                                `json:"data"`
	Meta DefaultFlatPaginationForInexplicitNumberOrdersMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r DefaultFlatPaginationForInexplicitNumberOrders[T]) RawJSON() string { return r.JSON.raw }
func (r *DefaultFlatPaginationForInexplicitNumberOrders[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *DefaultFlatPaginationForInexplicitNumberOrders[T]) GetNextPage() (res *DefaultFlatPaginationForInexplicitNumberOrders[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	currentPage := r.Meta.PageNumber
	if r.Meta.TotalPages > 0 && currentPage >= r.Meta.TotalPages {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page_number", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *DefaultFlatPaginationForInexplicitNumberOrders[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &DefaultFlatPaginationForInexplicitNumberOrders[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T any] struct {
	page *DefaultFlatPaginationForInexplicitNumberOrders[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewDefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T any](page *DefaultFlatPaginationForInexplicitNumberOrders[T], err error) *DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T] {
	return &DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T]) Current() T {
	return r.cur
}

func (r *DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T]) Err() error {
	return r.err
}

func (r *DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T]) Index() int {
	return r.run
}

func (r *DefaultFlatPaginationForInexplicitNumberOrdersAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type PerPagePaginationMeta struct {
	PageNumber int64 `json:"page_number" api:"required"`
	TotalPages int64 `json:"total_pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber  respjson.Field
		TotalPages  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PerPagePaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *PerPagePaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PerPagePagination[T any] struct {
	Data []T                   `json:"data"`
	Meta PerPagePaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r PerPagePagination[T]) RawJSON() string { return r.JSON.raw }
func (r *PerPagePagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *PerPagePagination[T]) GetNextPage() (res *PerPagePagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	currentPage := r.Meta.PageNumber
	if r.Meta.TotalPages > 0 && currentPage >= r.Meta.TotalPages {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *PerPagePagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &PerPagePagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type PerPagePaginationAutoPager[T any] struct {
	page *PerPagePagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewPerPagePaginationAutoPager[T any](page *PerPagePagination[T], err error) *PerPagePaginationAutoPager[T] {
	return &PerPagePaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *PerPagePaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *PerPagePaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *PerPagePaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *PerPagePaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *PerPagePaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type PerPagePaginationV2[T any] struct {
	Records      []T   `json:"records"`
	Page         int64 `json:"page" api:"required"`
	TotalRecords int64 `json:"totalRecords" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Records      respjson.Field
		Page         respjson.Field
		TotalRecords respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r PerPagePaginationV2[T]) RawJSON() string { return r.JSON.raw }
func (r *PerPagePaginationV2[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *PerPagePaginationV2[T]) GetNextPage() (res *PerPagePaginationV2[T], err error) {
	if len(r.Records) == 0 {
		return nil, nil
	}
	currentPage := r.Page
	if r.TotalRecords > 0 && currentPage >= r.TotalRecords {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *PerPagePaginationV2[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &PerPagePaginationV2[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type PerPagePaginationV2AutoPager[T any] struct {
	page *PerPagePaginationV2[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewPerPagePaginationV2AutoPager[T any](page *PerPagePaginationV2[T], err error) *PerPagePaginationV2AutoPager[T] {
	return &PerPagePaginationV2AutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *PerPagePaginationV2AutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Records) == 0 {
		return false
	}
	if r.idx >= len(r.page.Records) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Records) == 0 {
			return false
		}
	}
	r.cur = r.page.Records[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *PerPagePaginationV2AutoPager[T]) Current() T {
	return r.cur
}

func (r *PerPagePaginationV2AutoPager[T]) Err() error {
	return r.err
}

func (r *PerPagePaginationV2AutoPager[T]) Index() int {
	return r.run
}

func (r *PerPagePaginationV2AutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type CursorFlatPaginationMeta struct {
	Cursor  string `json:"cursor"`
	HasMore bool   `json:"has_more"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cursor      respjson.Field
		HasMore     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CursorFlatPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *CursorFlatPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CursorFlatPagination[T any] struct {
	Data []T                      `json:"data"`
	Meta CursorFlatPaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorFlatPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorFlatPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorFlatPagination[T]) GetNextPage() (res *CursorFlatPagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	next := r.Meta.Cursor
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("cursor", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorFlatPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorFlatPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorFlatPaginationAutoPager[T any] struct {
	page *CursorFlatPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorFlatPaginationAutoPager[T any](page *CursorFlatPagination[T], err error) *CursorFlatPaginationAutoPager[T] {
	return &CursorFlatPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorFlatPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorFlatPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorFlatPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorFlatPaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *CursorFlatPaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type EmailCursorPaginationMeta struct {
	PageCursor string `json:"page_cursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EmailCursorPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *EmailCursorPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EmailCursorPagination[T any] struct {
	Data []T                       `json:"data"`
	Meta EmailCursorPaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r EmailCursorPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *EmailCursorPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *EmailCursorPagination[T]) GetNextPage() (res *EmailCursorPagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	next := r.Meta.PageCursor
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("page_cursor", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *EmailCursorPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &EmailCursorPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type EmailCursorPaginationAutoPager[T any] struct {
	page *EmailCursorPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewEmailCursorPaginationAutoPager[T any](page *EmailCursorPagination[T], err error) *EmailCursorPaginationAutoPager[T] {
	return &EmailCursorPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *EmailCursorPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *EmailCursorPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *EmailCursorPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *EmailCursorPaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *EmailCursorPaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type EmailEventsCursorPaginationMeta struct {
	PageCursor string `json:"page_cursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EmailEventsCursorPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *EmailEventsCursorPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EmailEventsCursorPagination[T any] struct {
	Data []T                             `json:"data"`
	Meta EmailEventsCursorPaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r EmailEventsCursorPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *EmailEventsCursorPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *EmailEventsCursorPagination[T]) GetNextPage() (res *EmailEventsCursorPagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	next := r.Meta.PageCursor
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("page[cursor]", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *EmailEventsCursorPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &EmailEventsCursorPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type EmailEventsCursorPaginationAutoPager[T any] struct {
	page *EmailEventsCursorPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewEmailEventsCursorPaginationAutoPager[T any](page *EmailEventsCursorPagination[T], err error) *EmailEventsCursorPaginationAutoPager[T] {
	return &EmailEventsCursorPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *EmailEventsCursorPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *EmailEventsCursorPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *EmailEventsCursorPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *EmailEventsCursorPaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *EmailEventsCursorPaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type EmailBracketCursorPaginationMeta struct {
	PageCursor string `json:"page_cursor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EmailBracketCursorPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *EmailBracketCursorPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type EmailBracketCursorPagination[T any] struct {
	Data []T                              `json:"data"`
	Meta EmailBracketCursorPaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r EmailBracketCursorPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *EmailBracketCursorPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *EmailBracketCursorPagination[T]) GetNextPage() (res *EmailBracketCursorPagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	next := r.Meta.PageCursor
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("page[after]", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *EmailBracketCursorPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &EmailBracketCursorPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type EmailBracketCursorPaginationAutoPager[T any] struct {
	page *EmailBracketCursorPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewEmailBracketCursorPaginationAutoPager[T any](page *EmailBracketCursorPagination[T], err error) *EmailBracketCursorPaginationAutoPager[T] {
	return &EmailBracketCursorPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *EmailBracketCursorPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *EmailBracketCursorPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *EmailBracketCursorPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *EmailBracketCursorPaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *EmailBracketCursorPaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}

type CloudfsCursorPaginationMeta struct {
	Cursors CloudfsCursorPaginationMetaCursors `json:"cursors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cursors     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CloudfsCursorPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *CloudfsCursorPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CloudfsCursorPaginationMetaCursors struct {
	After string `json:"after"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		After       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CloudfsCursorPaginationMetaCursors) RawJSON() string { return r.JSON.raw }
func (r *CloudfsCursorPaginationMetaCursors) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CloudfsCursorPagination[T any] struct {
	Data []T                         `json:"data"`
	Meta CloudfsCursorPaginationMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CloudfsCursorPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *CloudfsCursorPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CloudfsCursorPagination[T]) GetNextPage() (res *CloudfsCursorPagination[T], err error) {
	if len(r.Data) == 0 {
		return nil, nil
	}
	next := r.Meta.Cursors.After
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("page[after]", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CloudfsCursorPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CloudfsCursorPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CloudfsCursorPaginationAutoPager[T any] struct {
	page *CloudfsCursorPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCloudfsCursorPaginationAutoPager[T any](page *CloudfsCursorPagination[T], err error) *CloudfsCursorPaginationAutoPager[T] {
	return &CloudfsCursorPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CloudfsCursorPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Data) == 0 {
		return false
	}
	if r.idx >= len(r.page.Data) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Data) == 0 {
			return false
		}
	}
	r.cur = r.page.Data[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CloudfsCursorPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *CloudfsCursorPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *CloudfsCursorPaginationAutoPager[T]) Index() int {
	return r.run
}

func (r *CloudfsCursorPaginationAutoPager[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for r.Next() {
			if !yield(r.Current()) {
				break
			}
		}
	}
}
