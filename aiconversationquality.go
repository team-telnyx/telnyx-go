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

// Manage historical AI assistant conversations
//
// AIConversationQualityService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIConversationQualityService] method instead.
type AIConversationQualityService struct {
	Options []option.RequestOption
}

// NewAIConversationQualityService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAIConversationQualityService(opts ...option.RequestOption) (r AIConversationQualityService) {
	r = AIConversationQualityService{}
	r.Options = opts
	return
}

// List per-call quality records of AI Assistant voice calls, newest call first,
// filtered by assistant, assistant version and the time the call ended. See
// [Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)
// for definitions.
func (r *AIConversationQualityService) List(ctx context.Context, query AIConversationQualityListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[ConversationQuality], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/conversations/quality"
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

// List per-call quality records of AI Assistant voice calls, newest call first,
// filtered by assistant, assistant version and the time the call ended. See
// [Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)
// for definitions.
func (r *AIConversationQualityService) ListAutoPaging(ctx context.Context, query AIConversationQualityListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[ConversationQuality] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Retrieve the per-call quality record of an AI Assistant voice call. See
// [Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)
// for definitions.
func (r *AIConversationQualityService) Get(ctx context.Context, conversationID string, opts ...option.RequestOption) (res *AIConversationQualityGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if conversationID == "" {
		err = errors.New("missing required conversation_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/conversations/%s/quality", url.PathEscape(conversationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Per-call quality record of an AI Assistant voice call. See
// [Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)
// for definitions.
type ConversationQuality struct {
	// ID of the assistant that handled the call.
	AssistantID string `json:"assistant_id" api:"required"`
	// Spoken assistant replies.
	AssistantTurnCount int64 `json:"assistant_turn_count" api:"required"`
	// Assistant version the call ran, when known.
	AssistantVersionID string `json:"assistant_version_id" api:"required"`
	// ID of the conversation.
	ConversationID string `json:"conversation_id" api:"required" format:"uuid"`
	// Call duration in milliseconds.
	DurationMs int64 `json:"duration_ms" api:"required"`
	// Why the call ended. `timeout` covers both the user idle timeout and the maximum
	// call duration.
	//
	// Any of "user_hangup", "assistant_hangup", "transfer", "error", "timeout",
	// "other".
	EndReason ConversationQualityEndReason `json:"end_reason" api:"required"`
	// When the call ended.
	EndedAt time.Time `json:"ended_at" api:"required" format:"date-time"`
	// Errors reported during the call, including the one that ended it.
	ErrorCount int64 `json:"error_count" api:"required"`
	// The language model failed at least once.
	LlmFailure bool `json:"llm_failure" api:"required"`
	// The assistant gave 3 or more near-identical replies in a row.
	LoopDetected bool `json:"loop_detected" api:"required"`
	// Longest run of consecutive near-identical assistant replies.
	MaxRepeatedReplies int64 `json:"max_repeated_replies" api:"required"`
	// Median time from the end of the caller's speech to the start of the assistant's
	// reply; null without such a reply.
	ResponseLatencyP50Ms int64 `json:"response_latency_p50_ms" api:"required"`
	// 95th percentile (nearest rank) of the same response latency; null without such a
	// reply.
	ResponseLatencyP95Ms int64 `json:"response_latency_p95_ms" api:"required"`
	// User-silence timeouts hit: idle re-prompts plus the idle hangup.
	SilenceTimeoutCount int64 `json:"silence_timeout_count" api:"required"`
	// When the assistant started.
	StartedAt time.Time `json:"started_at" api:"required" format:"date-time"`
	// Speech-to-text failed at least once.
	SttFailure bool `json:"stt_failure" api:"required"`
	// From the conversation's latest completed insight whose result has a boolean
	// `task_success` field; null until such an insight exists.
	TaskSuccess bool `json:"task_success" api:"required"`
	// Time from the start request to the first assistant audio sent to the call; null
	// when not measured (the assistant never spoke, or a Realtime WebSocket session).
	TimeToFirstSpeechMs int64 `json:"time_to_first_speech_ms" api:"required"`
	// Text-to-speech failed at least once.
	TtsFailure bool `json:"tts_failure" api:"required"`
	// Caller utterances transcribed to non-empty text.
	UserTurnCount int64 `json:"user_turn_count" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssistantID          respjson.Field
		AssistantTurnCount   respjson.Field
		AssistantVersionID   respjson.Field
		ConversationID       respjson.Field
		DurationMs           respjson.Field
		EndReason            respjson.Field
		EndedAt              respjson.Field
		ErrorCount           respjson.Field
		LlmFailure           respjson.Field
		LoopDetected         respjson.Field
		MaxRepeatedReplies   respjson.Field
		ResponseLatencyP50Ms respjson.Field
		ResponseLatencyP95Ms respjson.Field
		SilenceTimeoutCount  respjson.Field
		StartedAt            respjson.Field
		SttFailure           respjson.Field
		TaskSuccess          respjson.Field
		TimeToFirstSpeechMs  respjson.Field
		TtsFailure           respjson.Field
		UserTurnCount        respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConversationQuality) RawJSON() string { return r.JSON.raw }
func (r *ConversationQuality) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the call ended. `timeout` covers both the user idle timeout and the maximum
// call duration.
type ConversationQualityEndReason string

const (
	ConversationQualityEndReasonUserHangup      ConversationQualityEndReason = "user_hangup"
	ConversationQualityEndReasonAssistantHangup ConversationQualityEndReason = "assistant_hangup"
	ConversationQualityEndReasonTransfer        ConversationQualityEndReason = "transfer"
	ConversationQualityEndReasonError           ConversationQualityEndReason = "error"
	ConversationQualityEndReasonTimeout         ConversationQualityEndReason = "timeout"
	ConversationQualityEndReasonOther           ConversationQualityEndReason = "other"
)

type AIConversationQualityGetResponse struct {
	// Per-call quality record of an AI Assistant voice call. See
	// [Call quality signals](https://developers.telnyx.com/docs/inference/ai-insights/call-quality)
	// for definitions.
	Data ConversationQuality `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIConversationQualityGetResponse) RawJSON() string { return r.JSON.raw }
func (r *AIConversationQualityGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIConversationQualityListParams struct {
	// Only calls handled by this assistant.
	AssistantID param.Opt[string] `query:"assistant_id,omitzero" json:"-"`
	// Only calls that ran this assistant version.
	AssistantVersionID param.Opt[string] `query:"assistant_version_id,omitzero" json:"-"`
	// Only calls that ended at or after this time (ISO 8601).
	EndedAtGte param.Opt[time.Time] `query:"ended_at[gte],omitzero" format:"date-time" json:"-"`
	// Only calls that ended at or before this time (ISO 8601).
	EndedAtLte param.Opt[time.Time] `query:"ended_at[lte],omitzero" format:"date-time" json:"-"`
	// Page number (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Records per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIConversationQualityListParams]'s query parameters as
// `url.Values`.
func (r AIConversationQualityListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
