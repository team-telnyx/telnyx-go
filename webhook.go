// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"encoding/json"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/team-telnyx/telnyx-go/v4/shared/constant"
)

// WebhookService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWebhookService] method instead.
type WebhookService struct {
	Options []option.RequestOption
}

// NewWebhookService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWebhookService(opts ...option.RequestOption) (r WebhookService) {
	r = WebhookService{}
	r.Options = opts
	return
}

type CallAIGatherEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.ai_gather.ended".
	EventType CallAIGatherEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                `json:"occurred_at" format:"date-time"`
	Payload    CallAIGatherEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallAIGatherEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherEnded) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallAIGatherEndedEventType string

const (
	CallAIGatherEndedEventTypeCallAIGatherEnded CallAIGatherEndedEventType = "call.ai_gather.ended"
)

type CallAIGatherEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Telnyx connection ID used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// The history of the messages exchanged during the AI gather
	MessageHistory []CallAIGatherEndedPayloadMessageHistory `json:"message_history"`
	// The result of the AI gather, its type depends of the `parameters` provided in
	// the command
	Result map[string]any `json:"result"`
	// Reflects how command ended.
	//
	// Any of "valid", "invalid".
	Status string `json:"status"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID  respjson.Field
		CallLegID      respjson.Field
		CallSessionID  respjson.Field
		ClientState    respjson.Field
		ConnectionID   respjson.Field
		From           respjson.Field
		MessageHistory respjson.Field
		Result         respjson.Field
		Status         respjson.Field
		To             respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherEndedPayloadMessageHistory struct {
	// The content of the message
	Content string `json:"content"`
	// The role of the message sender
	//
	// Any of "assistant", "user".
	Role string `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherEndedPayloadMessageHistory) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherEndedPayloadMessageHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallAIGatherEndedRecordType string

const (
	CallAIGatherEndedRecordTypeEvent CallAIGatherEndedRecordType = "event"
)

type CallAIGatherMessageHistoryUpdated struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.ai_gather.message_history_updated".
	EventType CallAIGatherMessageHistoryUpdatedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                `json:"occurred_at" format:"date-time"`
	Payload    CallAIGatherMessageHistoryUpdatedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallAIGatherMessageHistoryUpdatedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherMessageHistoryUpdated) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherMessageHistoryUpdated) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallAIGatherMessageHistoryUpdatedEventType string

const (
	CallAIGatherMessageHistoryUpdatedEventTypeCallAIGatherMessageHistoryUpdated CallAIGatherMessageHistoryUpdatedEventType = "call.ai_gather.message_history_updated"
)

type CallAIGatherMessageHistoryUpdatedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Telnyx connection ID used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// The history of the messages exchanged during the conversation so far.
	MessageHistory []CallAIGatherMessageHistoryUpdatedPayloadMessageHistory `json:"message_history"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID  respjson.Field
		CallLegID      respjson.Field
		CallSessionID  respjson.Field
		ClientState    respjson.Field
		ConnectionID   respjson.Field
		From           respjson.Field
		MessageHistory respjson.Field
		To             respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherMessageHistoryUpdatedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherMessageHistoryUpdatedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherMessageHistoryUpdatedPayloadMessageHistory struct {
	// The content of the message. Absent on an assistant message that only calls
	// tools.
	Content string `json:"content"`
	// Per-message details such as the speech-to-text model or latency measurements.
	// Informational: its keys are not a stable contract.
	Metadata map[string]any `json:"metadata"`
	// The role of the message sender. `tool` entries are the results of tools the
	// assistant called.
	//
	// Any of "assistant", "user", "tool".
	Role string `json:"role"`
	// The `id` of the tool call this message answers. Only present on `tool` messages.
	ToolCallID string `json:"tool_call_id"`
	// Tools the assistant called. Only present on `assistant` messages that call
	// tools.
	ToolCalls []CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCall `json:"tool_calls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Metadata    respjson.Field
		Role        respjson.Field
		ToolCallID  respjson.Field
		ToolCalls   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherMessageHistoryUpdatedPayloadMessageHistory) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherMessageHistoryUpdatedPayloadMessageHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCall struct {
	// Identifier of the tool call, referenced by the matching tool result's
	// `tool_call_id`.
	ID       string                                                                  `json:"id"`
	Function CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCallsFunction `json:"function"`
	// The type of tool call.
	//
	// Any of "function".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Function    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCall) RawJSON() string {
	return r.JSON.raw
}
func (r *CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCallsFunction struct {
	// The arguments passed to the tool, as a JSON-encoded string.
	Arguments string `json:"arguments"`
	// The name of the tool that was called.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Arguments   respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCallsFunction) RawJSON() string {
	return r.JSON.raw
}
func (r *CallAIGatherMessageHistoryUpdatedPayloadMessageHistoryToolCallsFunction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallAIGatherMessageHistoryUpdatedRecordType string

const (
	CallAIGatherMessageHistoryUpdatedRecordTypeEvent CallAIGatherMessageHistoryUpdatedRecordType = "event"
)

type CallAIGatherPartialResults struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.ai_gather.partial_results".
	EventType CallAIGatherPartialResultsEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                         `json:"occurred_at" format:"date-time"`
	Payload    CallAIGatherPartialResultsPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallAIGatherPartialResultsRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherPartialResults) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherPartialResults) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallAIGatherPartialResultsEventType string

const (
	CallAIGatherPartialResultsEventTypeCallAIGatherPartialResults CallAIGatherPartialResultsEventType = "call.ai_gather.partial_results"
)

type CallAIGatherPartialResultsPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Telnyx connection ID used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// The history of the messages exchanged during the AI gather
	MessageHistory []CallAIGatherPartialResultsPayloadMessageHistory `json:"message_history"`
	// The partial result of the AI gather, its type depends of the `parameters`
	// provided in the command
	PartialResults map[string]any `json:"partial_results"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID  respjson.Field
		CallLegID      respjson.Field
		CallSessionID  respjson.Field
		ClientState    respjson.Field
		ConnectionID   respjson.Field
		From           respjson.Field
		MessageHistory respjson.Field
		PartialResults respjson.Field
		To             respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherPartialResultsPayload) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherPartialResultsPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherPartialResultsPayloadMessageHistory struct {
	// The content of the message
	Content string `json:"content"`
	// The role of the message sender
	//
	// Any of "assistant", "user".
	Role string `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherPartialResultsPayloadMessageHistory) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherPartialResultsPayloadMessageHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallAIGatherPartialResultsRecordType string

const (
	CallAIGatherPartialResultsRecordTypeEvent CallAIGatherPartialResultsRecordType = "event"
)

type CallAnswered struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.answered".
	EventType CallAnsweredEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time           `json:"occurred_at" format:"date-time"`
	Payload    CallAnsweredPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallAnsweredRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnswered) RawJSON() string { return r.JSON.raw }
func (r *CallAnswered) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallAnsweredEventType string

const (
	CallAnsweredEventTypeCallAnswered CallAnsweredEventType = "call.answered"
)

type CallAnsweredPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Custom headers set on answer command
	CustomHeaders []CustomSipHeader `json:"custom_headers"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// User-to-User and Diversion headers from sip invite.
	SipHeaders []InboundSipHeader `json:"sip_headers"`
	// ISO 8601 datetime of when the call started.
	StartTime time.Time `json:"start_time" format:"date-time"`
	// State received from a command.
	//
	// Any of "answered".
	State string `json:"state"`
	// Array of tags associated to number.
	Tags []string `json:"tags"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		CustomHeaders respjson.Field
		From          respjson.Field
		SipHeaders    respjson.Field
		StartTime     respjson.Field
		State         respjson.Field
		Tags          respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnsweredPayload) RawJSON() string { return r.JSON.raw }
func (r *CallAnsweredPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallAnsweredRecordType string

const (
	CallAnsweredRecordTypeEvent CallAnsweredRecordType = "event"
)

type CallBridged struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.bridged".
	EventType CallBridgedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time          `json:"occurred_at" format:"date-time"`
	Payload    CallBridgedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallBridgedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallBridged) RawJSON() string { return r.JSON.raw }
func (r *CallBridged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallBridgedEventType string

const (
	CallBridgedEventTypeCallBridged CallBridgedEventType = "call.bridged"
)

type CallBridgedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallBridgedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallBridgedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallBridgedRecordType string

const (
	CallBridgedRecordTypeEvent CallBridgedRecordType = "event"
)

type CallConversationEnded struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// Timestamp when the event was created in the system.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The type of event being delivered.
	//
	// Any of "call.conversation.ended".
	EventType CallConversationEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                    `json:"occurred_at" format:"date-time"`
	Payload    CallConversationEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallConversationEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationEnded) RawJSON() string { return r.JSON.raw }
func (r *CallConversationEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallConversationEndedEventType string

const (
	CallConversationEndedEventTypeCallConversationEnded CallConversationEndedEventType = "call.conversation.ended"
)

type CallConversationEndedPayload struct {
	// Unique identifier of the assistant involved in the call.
	AssistantID string `json:"assistant_id"`
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call leg.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session (group of related call legs).
	CallSessionID string `json:"call_session_id"`
	// The type of calling party connection.
	//
	// Any of "pstn", "sip".
	CallingPartyType string `json:"calling_party_type"`
	// Base64-encoded state received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID unique to the conversation or insight group generated for the call.
	ConversationID string `json:"conversation_id"`
	// Duration of the conversation in seconds.
	DurationSec int64 `json:"duration_sec"`
	// The caller's number or identifier.
	From string `json:"from"`
	// The large language model used during the conversation.
	LlmModel string `json:"llm_model"`
	// The conversation transcript, in order. By default it contains only `user` and
	// `assistant` text turns. When the assistant's
	// `telephony_settings.conversation_ended_full_history` is `true`, it contains the
	// full conversation history, including assistant tool calls, tool results, and
	// `system` and `developer` entries. Redacted when data retention is disabled for
	// the account.
	Messages []CallConversationEndedPayloadMessage `json:"messages"`
	// Reason the conversation ended. For Conversation Relay, `customer_disconnect`
	// indicates that the customer WebSocket disconnected.
	Reason string `json:"reason" api:"nullable"`
	// The speech-to-text model used in the conversation.
	SttModel string `json:"stt_model"`
	// The callee's number or SIP address.
	To string `json:"to"`
	// The model ID used for text-to-speech synthesis.
	TtsModelID string `json:"tts_model_id"`
	// The text-to-speech provider used in the call.
	TtsProvider string `json:"tts_provider"`
	// Voice ID used for TTS.
	TtsVoiceID string `json:"tts_voice_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssistantID      respjson.Field
		CallControlID    respjson.Field
		CallLegID        respjson.Field
		CallSessionID    respjson.Field
		CallingPartyType respjson.Field
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		ConversationID   respjson.Field
		DurationSec      respjson.Field
		From             respjson.Field
		LlmModel         respjson.Field
		Messages         respjson.Field
		Reason           respjson.Field
		SttModel         respjson.Field
		To               respjson.Field
		TtsModelID       respjson.Field
		TtsProvider      respjson.Field
		TtsVoiceID       respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallConversationEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationEndedPayloadMessage struct {
	// The text of the message. For a tool result, the tool output. May be absent on an
	// assistant message that only contains `tool_calls`.
	Content string `json:"content"`
	// The author of the message. `tool`, `system`, and `developer` only appear when
	// `conversation_ended_full_history` is enabled. `system` and `developer` entries
	// are informational (for example idle check-ins, voicemail prompts,
	// participant-left notices, or messages added through the API); their wording is
	// not a stable contract.
	//
	// Any of "user", "assistant", "tool", "system", "developer".
	Role string `json:"role"`
	// ISO 8601 datetime of when the message was added to the conversation.
	Timestamp time.Time `json:"timestamp" format:"date-time"`
	// The `id` of the tool call this message answers. Only present on `tool` messages
	// when `conversation_ended_full_history` is enabled.
	ToolCallID string `json:"tool_call_id"`
	// Tools the assistant called in this turn. Only present on `assistant` messages
	// when `conversation_ended_full_history` is enabled.
	ToolCalls []CallConversationEndedPayloadMessagesToolCall `json:"tool_calls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Role        respjson.Field
		Timestamp   respjson.Field
		ToolCallID  respjson.Field
		ToolCalls   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationEndedPayloadMessage) RawJSON() string { return r.JSON.raw }
func (r *CallConversationEndedPayloadMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationEndedPayloadMessagesToolCall struct {
	// Identifier of the tool call, referenced by the matching tool result's
	// `tool_call_id`.
	ID       string                                                `json:"id"`
	Function CallConversationEndedPayloadMessagesToolCallsFunction `json:"function"`
	// The type of tool call.
	//
	// Any of "function".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Function    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationEndedPayloadMessagesToolCall) RawJSON() string { return r.JSON.raw }
func (r *CallConversationEndedPayloadMessagesToolCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationEndedPayloadMessagesToolCallsFunction struct {
	// The arguments passed to the tool, as a JSON-encoded string.
	Arguments string `json:"arguments"`
	// The name of the tool that was called.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Arguments   respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationEndedPayloadMessagesToolCallsFunction) RawJSON() string { return r.JSON.raw }
func (r *CallConversationEndedPayloadMessagesToolCallsFunction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallConversationEndedRecordType string

const (
	CallConversationEndedRecordTypeEvent CallConversationEndedRecordType = "event"
)

type CallConversationInsightsGenerated struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.conversation_insights.generated".
	EventType CallConversationInsightsGeneratedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                `json:"occurred_at" format:"date-time"`
	Payload    CallConversationInsightsGeneratedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallConversationInsightsGeneratedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationInsightsGenerated) RawJSON() string { return r.JSON.raw }
func (r *CallConversationInsightsGenerated) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallConversationInsightsGeneratedEventType string

const (
	CallConversationInsightsGeneratedEventTypeCallConversationInsightsGenerated CallConversationInsightsGeneratedEventType = "call.conversation_insights.generated"
)

type CallConversationInsightsGeneratedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// The type of calling party connection.
	//
	// Any of "pstn", "sip".
	CallingPartyType string `json:"calling_party_type"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the insight group being generated for the call.
	InsightGroupID string `json:"insight_group_id"`
	// Array of insight results being generated for the call.
	Results []CallConversationInsightsGeneratedPayloadResult `json:"results"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID    respjson.Field
		CallLegID        respjson.Field
		CallSessionID    respjson.Field
		CallingPartyType respjson.Field
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		InsightGroupID   respjson.Field
		Results          respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationInsightsGeneratedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallConversationInsightsGeneratedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationInsightsGeneratedPayloadResult struct {
	// ID that is unique to the insight result being generated for the call.
	InsightID string `json:"insight_id"`
	// The result of the insight.
	Result CallConversationInsightsGeneratedPayloadResultsResultUnion `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InsightID   respjson.Field
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationInsightsGeneratedPayloadResult) RawJSON() string { return r.JSON.raw }
func (r *CallConversationInsightsGeneratedPayloadResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CallConversationInsightsGeneratedPayloadResultsResultUnion contains all possible
// properties and values from [map[string]any], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid:
// OfCallConversationInsightsGeneratedPayloadResultsResultInsightObjectResult
// OfString]
type CallConversationInsightsGeneratedPayloadResultsResultUnion struct {
	// This field will be present if the value is a [any] instead of an object.
	OfCallConversationInsightsGeneratedPayloadResultsResultInsightObjectResult any `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfCallConversationInsightsGeneratedPayloadResultsResultInsightObjectResult respjson.Field
		OfString                                                                   respjson.Field
		raw                                                                        string
	} `json:"-"`
}

func (u CallConversationInsightsGeneratedPayloadResultsResultUnion) AsInsightObjectResult() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CallConversationInsightsGeneratedPayloadResultsResultUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CallConversationInsightsGeneratedPayloadResultsResultUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *CallConversationInsightsGeneratedPayloadResultsResultUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallConversationInsightsGeneratedRecordType string

const (
	CallConversationInsightsGeneratedRecordTypeEvent CallConversationInsightsGeneratedRecordType = "event"
)

type CallDtmfReceived struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.dtmf.received".
	EventType CallDtmfReceivedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time               `json:"occurred_at" format:"date-time"`
	Payload    CallDtmfReceivedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallDtmfReceivedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDtmfReceived) RawJSON() string { return r.JSON.raw }
func (r *CallDtmfReceived) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallDtmfReceivedEventType string

const (
	CallDtmfReceivedEventTypeCallDtmfReceived CallDtmfReceivedEventType = "call.dtmf.received"
)

type CallDtmfReceivedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Identifies the type of resource.
	ConnectionID string `json:"connection_id"`
	// The received DTMF digit or symbol.
	Digit string `json:"digit"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		Digit         respjson.Field
		From          respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDtmfReceivedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallDtmfReceivedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallDtmfReceivedRecordType string

const (
	CallDtmfReceivedRecordTypeEvent CallDtmfReceivedRecordType = "event"
)

type CallEnqueued struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.enqueued".
	EventType CallEnqueuedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time           `json:"occurred_at" format:"date-time"`
	Payload    CallEnqueuedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallEnqueuedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallEnqueued) RawJSON() string { return r.JSON.raw }
func (r *CallEnqueued) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallEnqueuedEventType string

const (
	CallEnqueuedEventTypeCallEnqueued CallEnqueuedEventType = "call.enqueued"
)

type CallEnqueuedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Current position of the call in the queue.
	CurrentPosition int64 `json:"current_position"`
	// The name of the queue
	Queue string `json:"queue"`
	// Average time call spends in the queue in seconds.
	QueueAvgWaitTimeSecs int64 `json:"queue_avg_wait_time_secs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID        respjson.Field
		CallLegID            respjson.Field
		CallSessionID        respjson.Field
		ClientState          respjson.Field
		ConnectionID         respjson.Field
		CurrentPosition      respjson.Field
		Queue                respjson.Field
		QueueAvgWaitTimeSecs respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallEnqueuedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallEnqueuedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallEnqueuedRecordType string

const (
	CallEnqueuedRecordTypeEvent CallEnqueuedRecordType = "event"
)

type CallForkStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.fork.started".
	EventType CallForkStartedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time              `json:"occurred_at" format:"date-time"`
	Payload    CallForkStartedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallForkStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallForkStarted) RawJSON() string { return r.JSON.raw }
func (r *CallForkStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallForkStartedEventType string

const (
	CallForkStartedEventTypeCallForkStarted CallForkStartedEventType = "call.fork.started"
)

type CallForkStartedPayload struct {
	// Unique ID for controlling the call.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Type of media streamed. It can be either 'raw' or 'decrypted'.
	//
	// Any of "decrypted".
	StreamType string `json:"stream_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		StreamType    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallForkStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallForkStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallForkStartedRecordType string

const (
	CallForkStartedRecordTypeEvent CallForkStartedRecordType = "event"
)

type CallForkStopped struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.fork.stopped".
	EventType CallForkStoppedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time              `json:"occurred_at" format:"date-time"`
	Payload    CallForkStoppedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallForkStoppedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallForkStopped) RawJSON() string { return r.JSON.raw }
func (r *CallForkStopped) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallForkStoppedEventType string

const (
	CallForkStoppedEventTypeCallForkStopped CallForkStoppedEventType = "call.fork.stopped"
)

type CallForkStoppedPayload struct {
	// Unique ID for controlling the call.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Type of media streamed. It can be either 'raw' or 'decrypted'.
	//
	// Any of "decrypted".
	StreamType string `json:"stream_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		StreamType    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallForkStoppedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallForkStoppedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallForkStoppedRecordType string

const (
	CallForkStoppedRecordTypeEvent CallForkStoppedRecordType = "event"
)

type CallGatherEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.gather.ended".
	EventType CallGatherEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time              `json:"occurred_at" format:"date-time"`
	Payload    CallGatherEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallGatherEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGatherEnded) RawJSON() string { return r.JSON.raw }
func (r *CallGatherEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallGatherEndedEventType string

const (
	CallGatherEndedEventTypeCallGatherEnded CallGatherEndedEventType = "call.gather.ended"
)

type CallGatherEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The received DTMF digit or symbol.
	Digits string `json:"digits"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Reflects how command ended.
	//
	// Any of "valid", "invalid", "call_hangup", "cancelled", "cancelled_amd",
	// "timeout".
	Status string `json:"status"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		Digits        respjson.Field
		From          respjson.Field
		Status        respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGatherEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallGatherEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallGatherEndedRecordType string

const (
	CallGatherEndedRecordTypeEvent CallGatherEndedRecordType = "event"
)

type CallHangup struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.hangup".
	EventType CallHangupEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time         `json:"occurred_at" format:"date-time"`
	Payload    CallHangupPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallHangupRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHangup) RawJSON() string { return r.JSON.raw }
func (r *CallHangup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallHangupEventType string

const (
	CallHangupEventTypeCallHangup CallHangupEventType = "call.hangup"
)

type CallHangupPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// Call quality statistics aggregated from the CHANNEL_HANGUP_COMPLETE event. Only
	// includes metrics that are available (filters out nil values). Returns nil if no
	// metrics are available.
	CallQualityStats CallHangupPayloadCallQualityStats `json:"call_quality_stats" api:"nullable"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Custom headers set on answer command
	CustomHeaders []CustomSipHeader `json:"custom_headers"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// The reason the call was ended (`call_rejected`, `normal_clearing`,
	// `originator_cancel`, `timeout`, `time_limit`, `user_busy`, `not_found`,
	// `no_answer` or `unspecified`).
	//
	// Any of "call_rejected", "normal_clearing", "originator_cancel", "timeout",
	// "time_limit", "user_busy", "not_found", "no_answer", "unspecified".
	HangupCause string `json:"hangup_cause"`
	// The party who ended the call (`callee`, `caller`, `unknown`).
	//
	// Any of "caller", "callee", "unknown".
	HangupSource string `json:"hangup_source"`
	// The reason the call was ended (SIP response code). If the SIP response is
	// unavailable (in inbound calls for example) this is set to `unspecified`.
	SipHangupCause string `json:"sip_hangup_cause"`
	// User-to-User and Diversion headers from sip invite.
	SipHeaders []InboundSipHeader `json:"sip_headers"`
	// ISO 8601 datetime of when the call started.
	StartTime time.Time `json:"start_time" format:"date-time"`
	// State received from a command.
	//
	// Any of "hangup".
	State string `json:"state"`
	// Array of tags associated to number.
	Tags []string `json:"tags"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID    respjson.Field
		CallLegID        respjson.Field
		CallQualityStats respjson.Field
		CallSessionID    respjson.Field
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		CustomHeaders    respjson.Field
		From             respjson.Field
		HangupCause      respjson.Field
		HangupSource     respjson.Field
		SipHangupCause   respjson.Field
		SipHeaders       respjson.Field
		StartTime        respjson.Field
		State            respjson.Field
		Tags             respjson.Field
		To               respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHangupPayload) RawJSON() string { return r.JSON.raw }
func (r *CallHangupPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Call quality statistics aggregated from the CHANNEL_HANGUP_COMPLETE event. Only
// includes metrics that are available (filters out nil values). Returns nil if no
// metrics are available.
type CallHangupPayloadCallQualityStats struct {
	// Inbound call quality statistics.
	Inbound CallHangupPayloadCallQualityStatsInbound `json:"inbound"`
	// Outbound call quality statistics.
	Outbound CallHangupPayloadCallQualityStatsOutbound `json:"outbound"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Inbound     respjson.Field
		Outbound    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHangupPayloadCallQualityStats) RawJSON() string { return r.JSON.raw }
func (r *CallHangupPayloadCallQualityStats) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Inbound call quality statistics.
type CallHangupPayloadCallQualityStatsInbound struct {
	// Maximum jitter variance for inbound audio.
	JitterMaxVariance string `json:"jitter_max_variance"`
	// Number of packets used for jitter calculation on inbound audio.
	JitterPacketCount string `json:"jitter_packet_count"`
	// Mean Opinion Score (MOS) for inbound audio quality.
	Mos string `json:"mos"`
	// Total number of inbound audio packets.
	PacketCount string `json:"packet_count"`
	// Number of skipped inbound packets (packet loss).
	SkipPacketCount string `json:"skip_packet_count"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		JitterMaxVariance respjson.Field
		JitterPacketCount respjson.Field
		Mos               respjson.Field
		PacketCount       respjson.Field
		SkipPacketCount   respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHangupPayloadCallQualityStatsInbound) RawJSON() string { return r.JSON.raw }
func (r *CallHangupPayloadCallQualityStatsInbound) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outbound call quality statistics.
type CallHangupPayloadCallQualityStatsOutbound struct {
	// Total number of outbound audio packets.
	PacketCount string `json:"packet_count"`
	// Number of skipped outbound packets (packet loss).
	SkipPacketCount string `json:"skip_packet_count"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PacketCount     respjson.Field
		SkipPacketCount respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHangupPayloadCallQualityStatsOutbound) RawJSON() string { return r.JSON.raw }
func (r *CallHangupPayloadCallQualityStatsOutbound) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallHangupRecordType string

const (
	CallHangupRecordTypeEvent CallHangupRecordType = "event"
)

type CallInitiated struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.initiated".
	EventType CallInitiatedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time            `json:"occurred_at" format:"date-time"`
	Payload    CallInitiatedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallInitiatedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInitiated) RawJSON() string { return r.JSON.raw }
func (r *CallInitiated) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallInitiatedEventType string

const (
	CallInitiatedEventTypeCallInitiated CallInitiatedEventType = "call.initiated"
)

type CallInitiatedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// Call screening result.
	CallScreeningResult string `json:"call_screening_result"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// Caller id.
	CallerIDName string `json:"caller_id_name"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// The list of comma-separated codecs enabled for the connection.
	ConnectionCodecs string `json:"connection_codecs"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Custom headers from sip invite
	CustomHeaders []CustomSipHeader `json:"custom_headers"`
	// Whether the call is `incoming` or `outgoing`.
	//
	// Any of "incoming", "outgoing".
	Direction string `json:"direction"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// The list of comma-separated codecs offered by caller.
	OfferedCodecs string `json:"offered_codecs"`
	// SHAKEN/STIR attestation level.
	ShakenStirAttestation string `json:"shaken_stir_attestation"`
	// Whether attestation was successfully validated or not.
	ShakenStirValidated bool `json:"shaken_stir_validated"`
	// User-to-User and Diversion headers from sip invite.
	SipHeaders []InboundSipHeader `json:"sip_headers"`
	// ISO 8601 datetime of when the call started.
	StartTime time.Time `json:"start_time" format:"date-time"`
	// State received from a command.
	//
	// Any of "parked", "bridging".
	State string `json:"state"`
	// Array of tags associated to number.
	Tags []string `json:"tags"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID         respjson.Field
		CallLegID             respjson.Field
		CallScreeningResult   respjson.Field
		CallSessionID         respjson.Field
		CallerIDName          respjson.Field
		ClientState           respjson.Field
		ConnectionCodecs      respjson.Field
		ConnectionID          respjson.Field
		CustomHeaders         respjson.Field
		Direction             respjson.Field
		From                  respjson.Field
		OfferedCodecs         respjson.Field
		ShakenStirAttestation respjson.Field
		ShakenStirValidated   respjson.Field
		SipHeaders            respjson.Field
		StartTime             respjson.Field
		State                 respjson.Field
		Tags                  respjson.Field
		To                    respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInitiatedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallInitiatedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallInitiatedRecordType string

const (
	CallInitiatedRecordTypeEvent CallInitiatedRecordType = "event"
)

type CallLeftQueue struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.dequeued".
	EventType CallLeftQueueEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time            `json:"occurred_at" format:"date-time"`
	Payload    CallLeftQueuePayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallLeftQueueRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallLeftQueue) RawJSON() string { return r.JSON.raw }
func (r *CallLeftQueue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallLeftQueueEventType string

const (
	CallLeftQueueEventTypeCallDequeued CallLeftQueueEventType = "call.dequeued"
)

type CallLeftQueuePayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The name of the queue
	Queue string `json:"queue"`
	// Last position of the call in the queue.
	QueuePosition int64 `json:"queue_position"`
	// The reason for leaving the queue
	//
	// Any of "bridged", "bridging-in-process", "hangup", "leave", "timeout".
	Reason string `json:"reason"`
	// Time call spent in the queue in seconds.
	WaitTimeSecs int64 `json:"wait_time_secs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		Queue         respjson.Field
		QueuePosition respjson.Field
		Reason        respjson.Field
		WaitTimeSecs  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallLeftQueuePayload) RawJSON() string { return r.JSON.raw }
func (r *CallLeftQueuePayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallLeftQueueRecordType string

const (
	CallLeftQueueRecordTypeEvent CallLeftQueueRecordType = "event"
)

type CallMachineDetectionEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.machine.detection.ended".
	EventType CallMachineDetectionEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                        `json:"occurred_at" format:"date-time"`
	Payload    CallMachineDetectionEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallMachineDetectionEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachineDetectionEnded) RawJSON() string { return r.JSON.raw }
func (r *CallMachineDetectionEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallMachineDetectionEndedEventType string

const (
	CallMachineDetectionEndedEventTypeCallMachineDetectionEnded CallMachineDetectionEndedEventType = "call.machine.detection.ended"
)

type CallMachineDetectionEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Answering machine detection result.
	//
	// Any of "human", "machine", "not_sure".
	Result string `json:"result"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		Result        respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachineDetectionEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallMachineDetectionEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallMachineDetectionEndedRecordType string

const (
	CallMachineDetectionEndedRecordTypeEvent CallMachineDetectionEndedRecordType = "event"
)

type CallMachineGreetingEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.machine.greeting.ended".
	EventType CallMachineGreetingEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                       `json:"occurred_at" format:"date-time"`
	Payload    CallMachineGreetingEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallMachineGreetingEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachineGreetingEnded) RawJSON() string { return r.JSON.raw }
func (r *CallMachineGreetingEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallMachineGreetingEndedEventType string

const (
	CallMachineGreetingEndedEventTypeCallMachineGreetingEnded CallMachineGreetingEndedEventType = "call.machine.greeting.ended"
)

type CallMachineGreetingEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Answering machine greeting ended result.
	//
	// Any of "beep_detected", "ended", "not_sure".
	Result string `json:"result"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		Result        respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachineGreetingEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallMachineGreetingEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallMachineGreetingEndedRecordType string

const (
	CallMachineGreetingEndedRecordTypeEvent CallMachineGreetingEndedRecordType = "event"
)

type CallMachinePremiumDetectionEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.machine.premium.detection.ended".
	EventType CallMachinePremiumDetectionEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                               `json:"occurred_at" format:"date-time"`
	Payload    CallMachinePremiumDetectionEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallMachinePremiumDetectionEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumDetectionEnded) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumDetectionEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallMachinePremiumDetectionEndedEventType string

const (
	CallMachinePremiumDetectionEndedEventTypeCallMachinePremiumDetectionEnded CallMachinePremiumDetectionEndedEventType = "call.machine.premium.detection.ended"
)

type CallMachinePremiumDetectionEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Premium Answering Machine Detection result.
	//
	// Any of "human_residence", "human_business", "machine", "silence",
	// "fax_detected", "not_sure".
	Result string `json:"result"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		Result        respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumDetectionEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumDetectionEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallMachinePremiumDetectionEndedRecordType string

const (
	CallMachinePremiumDetectionEndedRecordTypeEvent CallMachinePremiumDetectionEndedRecordType = "event"
)

type CallMachinePremiumGreetingEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.machine.premium.greeting.ended".
	EventType CallMachinePremiumGreetingEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                              `json:"occurred_at" format:"date-time"`
	Payload    CallMachinePremiumGreetingEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallMachinePremiumGreetingEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumGreetingEnded) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumGreetingEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallMachinePremiumGreetingEndedEventType string

const (
	CallMachinePremiumGreetingEndedEventTypeCallMachinePremiumGreetingEnded CallMachinePremiumGreetingEndedEventType = "call.machine.premium.greeting.ended"
)

type CallMachinePremiumGreetingEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Premium Answering Machine Greeting Ended result. `prompt_ended` is only sent
	// when `answering_machine_detection` is `premium_ios_call_screening_detection` and
	// the iOS call-screening prompt ends without a beep.
	//
	// Any of "beep_detected", "no_beep_detected", "prompt_ended".
	Result string `json:"result"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		Result        respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumGreetingEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumGreetingEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallMachinePremiumGreetingEndedRecordType string

const (
	CallMachinePremiumGreetingEndedRecordTypeEvent CallMachinePremiumGreetingEndedRecordType = "event"
)

type CallPlaybackEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.playback.ended".
	EventType CallPlaybackEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                `json:"occurred_at" format:"date-time"`
	Payload    CallPlaybackEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallPlaybackEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPlaybackEnded) RawJSON() string { return r.JSON.raw }
func (r *CallPlaybackEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallPlaybackEndedEventType string

const (
	CallPlaybackEndedEventTypeCallPlaybackEnded CallPlaybackEndedEventType = "call.playback.ended"
)

type CallPlaybackEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The name of the audio media file being played back, if media_name has been used
	// to start.
	MediaName string `json:"media_name"`
	// The audio URL being played back, if audio_url has been used to start.
	MediaURL string `json:"media_url"`
	// Whether the stopped audio was in overlay mode or not.
	Overlay bool `json:"overlay"`
	// Reflects how command ended.
	//
	// Any of "file_not_found", "call_hangup", "unknown", "cancelled", "cancelled_amd",
	// "completed", "failed".
	Status string `json:"status"`
	// Provides details in case of failure.
	StatusDetail string `json:"status_detail"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		MediaName     respjson.Field
		MediaURL      respjson.Field
		Overlay       respjson.Field
		Status        respjson.Field
		StatusDetail  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPlaybackEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallPlaybackEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallPlaybackEndedRecordType string

const (
	CallPlaybackEndedRecordTypeEvent CallPlaybackEndedRecordType = "event"
)

type CallPlaybackStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.playback.started".
	EventType CallPlaybackStartedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                  `json:"occurred_at" format:"date-time"`
	Payload    CallPlaybackStartedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallPlaybackStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPlaybackStarted) RawJSON() string { return r.JSON.raw }
func (r *CallPlaybackStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallPlaybackStartedEventType string

const (
	CallPlaybackStartedEventTypeCallPlaybackStarted CallPlaybackStartedEventType = "call.playback.started"
)

type CallPlaybackStartedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The name of the audio media file being played back, if media_name has been used
	// to start.
	MediaName string `json:"media_name"`
	// The audio URL being played back, if audio_url has been used to start.
	MediaURL string `json:"media_url"`
	// Whether the audio is going to be played in overlay mode or not.
	Overlay bool `json:"overlay"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		MediaName     respjson.Field
		MediaURL      respjson.Field
		Overlay       respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPlaybackStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallPlaybackStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallPlaybackStartedRecordType string

const (
	CallPlaybackStartedRecordTypeEvent CallPlaybackStartedRecordType = "event"
)

type CallRecordingError struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.recording.error".
	EventType CallRecordingErrorEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                 `json:"occurred_at" format:"date-time"`
	Payload    CallRecordingErrorPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallRecordingErrorRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingError) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallRecordingErrorEventType string

const (
	CallRecordingErrorEventTypeCallRecordingError CallRecordingErrorEventType = "call.recording.error"
)

type CallRecordingErrorPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Indication that there was a problem recording the call.
	//
	// Any of "Failed to authorize with storage using custom credentials", "Invalid
	// credentials json", "Unsupported backend", "Internal server error", "Recording
	// redaction failed, so the recording was not saved.".
	Reason string `json:"reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		Reason        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingErrorPayload) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingErrorPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallRecordingErrorRecordType string

const (
	CallRecordingErrorRecordTypeEvent CallRecordingErrorRecordType = "event"
)

type CallRecordingSaved struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.recording.saved".
	EventType CallRecordingSavedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                 `json:"occurred_at" format:"date-time"`
	Payload    CallRecordingSavedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallRecordingSavedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingSaved) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingSaved) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallRecordingSavedEventType string

const (
	CallRecordingSavedEventTypeCallRecordingSaved CallRecordingSavedEventType = "call.recording.saved"
)

type CallRecordingSavedPayload struct {
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// Whether recording was recorded in `single` or `dual` channel.
	//
	// Any of "single", "dual".
	Channels string `json:"channels"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Recording URLs in requested format. The URL is valid for as long as the file
	// exists. For security purposes, this feature is activated on a per request basis.
	// Please contact customer support with your Account ID to request activation.
	PublicRecordingURLs CallRecordingSavedPayloadPublicRecordingURLs `json:"public_recording_urls"`
	// ISO 8601 datetime of when recording ended.
	RecordingEndedAt time.Time `json:"recording_ended_at" format:"date-time"`
	// ISO 8601 datetime of when recording started.
	RecordingStartedAt time.Time `json:"recording_started_at" format:"date-time"`
	// Recording URLs in requested format. These URLs are valid for 10 minutes. After
	// 10 minutes, you may retrieve recordings via API using Reports -> Call Recordings
	// documentation, or via Mission Control under Reporting -> Recordings.
	RecordingURLs CallRecordingSavedPayloadRecordingURLs `json:"recording_urls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallLegID           respjson.Field
		CallSessionID       respjson.Field
		Channels            respjson.Field
		ClientState         respjson.Field
		ConnectionID        respjson.Field
		PublicRecordingURLs respjson.Field
		RecordingEndedAt    respjson.Field
		RecordingStartedAt  respjson.Field
		RecordingURLs       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingSavedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingSavedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recording URLs in requested format. The URL is valid for as long as the file
// exists. For security purposes, this feature is activated on a per request basis.
// Please contact customer support with your Account ID to request activation.
type CallRecordingSavedPayloadPublicRecordingURLs struct {
	// Recording URL in requested `mp3` format.
	MP3 string `json:"mp3" api:"nullable"`
	// Recording URL in requested `wav` format.
	Wav string `json:"wav" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MP3         respjson.Field
		Wav         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingSavedPayloadPublicRecordingURLs) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingSavedPayloadPublicRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recording URLs in requested format. These URLs are valid for 10 minutes. After
// 10 minutes, you may retrieve recordings via API using Reports -> Call Recordings
// documentation, or via Mission Control under Reporting -> Recordings.
type CallRecordingSavedPayloadRecordingURLs struct {
	// Recording URL in requested `mp3` format.
	MP3 string `json:"mp3" api:"nullable"`
	// Recording URL in requested `wav` format.
	Wav string `json:"wav" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MP3         respjson.Field
		Wav         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingSavedPayloadRecordingURLs) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingSavedPayloadRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallRecordingSavedRecordType string

const (
	CallRecordingSavedRecordTypeEvent CallRecordingSavedRecordType = "event"
)

type CallRecordingTranscriptionSaved struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.recording.transcription.saved".
	EventType CallRecordingTranscriptionSavedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                              `json:"occurred_at" format:"date-time"`
	Payload    CallRecordingTranscriptionSavedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallRecordingTranscriptionSavedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingTranscriptionSaved) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingTranscriptionSaved) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallRecordingTranscriptionSavedEventType string

const (
	CallRecordingTranscriptionSavedEventTypeCallRecordingTranscriptionSaved CallRecordingTranscriptionSavedEventType = "call.recording.transcription.saved"
)

type CallRecordingTranscriptionSavedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// The type of calling party connection.
	//
	// Any of "pstn", "sip".
	CallingPartyType string `json:"calling_party_type"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the recording session and can be used to correlate webhook
	// events.
	RecordingID string `json:"recording_id"`
	// ID that is unique to the transcription process and can be used to correlate
	// webhook events.
	RecordingTranscriptionID string `json:"recording_transcription_id"`
	// The transcription status.
	//
	// Any of "completed".
	Status string `json:"status"`
	// The transcribed text
	TranscriptionText string `json:"transcription_text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID            respjson.Field
		CallLegID                respjson.Field
		CallSessionID            respjson.Field
		CallingPartyType         respjson.Field
		ClientState              respjson.Field
		ConnectionID             respjson.Field
		RecordingID              respjson.Field
		RecordingTranscriptionID respjson.Field
		Status                   respjson.Field
		TranscriptionText        respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingTranscriptionSavedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingTranscriptionSavedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallRecordingTranscriptionSavedRecordType string

const (
	CallRecordingTranscriptionSavedRecordTypeEvent CallRecordingTranscriptionSavedRecordType = "event"
)

type CallReferCompleted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.refer.completed".
	EventType CallReferCompletedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                 `json:"occurred_at" format:"date-time"`
	Payload    CallReferCompletedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallReferCompletedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferCompleted) RawJSON() string { return r.JSON.raw }
func (r *CallReferCompleted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallReferCompletedEventType string

const (
	CallReferCompletedEventTypeCallReferCompleted CallReferCompletedEventType = "call.refer.completed"
)

type CallReferCompletedPayload struct {
	// Unique ID for controlling the call.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// SIP NOTIFY event status for tracking the REFER attempt.
	SipNotifyResponse int64 `json:"sip_notify_response"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID     respjson.Field
		CallLegID         respjson.Field
		CallSessionID     respjson.Field
		ClientState       respjson.Field
		ConnectionID      respjson.Field
		From              respjson.Field
		SipNotifyResponse respjson.Field
		To                respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferCompletedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallReferCompletedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallReferCompletedRecordType string

const (
	CallReferCompletedRecordTypeEvent CallReferCompletedRecordType = "event"
)

type CallReferFailed struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.refer.failed".
	EventType CallReferFailedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time              `json:"occurred_at" format:"date-time"`
	Payload    CallReferFailedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallReferFailedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferFailed) RawJSON() string { return r.JSON.raw }
func (r *CallReferFailed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallReferFailedEventType string

const (
	CallReferFailedEventTypeCallReferFailed CallReferFailedEventType = "call.refer.failed"
)

type CallReferFailedPayload struct {
	// Unique ID for controlling the call.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// SIP NOTIFY event status for tracking the REFER attempt.
	SipNotifyResponse int64 `json:"sip_notify_response"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID     respjson.Field
		CallLegID         respjson.Field
		CallSessionID     respjson.Field
		ClientState       respjson.Field
		ConnectionID      respjson.Field
		From              respjson.Field
		SipNotifyResponse respjson.Field
		To                respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferFailedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallReferFailedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallReferFailedRecordType string

const (
	CallReferFailedRecordTypeEvent CallReferFailedRecordType = "event"
)

type CallReferStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.refer.started".
	EventType CallReferStartedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time               `json:"occurred_at" format:"date-time"`
	Payload    CallReferStartedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallReferStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferStarted) RawJSON() string { return r.JSON.raw }
func (r *CallReferStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallReferStartedEventType string

const (
	CallReferStartedEventTypeCallReferStarted CallReferStartedEventType = "call.refer.started"
)

type CallReferStartedPayload struct {
	// Unique ID for controlling the call.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// SIP NOTIFY event status for tracking the REFER attempt.
	SipNotifyResponse int64 `json:"sip_notify_response"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID     respjson.Field
		CallLegID         respjson.Field
		CallSessionID     respjson.Field
		ClientState       respjson.Field
		ConnectionID      respjson.Field
		From              respjson.Field
		SipNotifyResponse respjson.Field
		To                respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallReferStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallReferStartedRecordType string

const (
	CallReferStartedRecordTypeEvent CallReferStartedRecordType = "event"
)

type CallSiprecFailed struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "siprec.failed".
	EventType CallSiprecFailedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time               `json:"occurred_at" format:"date-time"`
	Payload    CallSiprecFailedPayload `json:"payload"`
	// Identifies the resource.
	//
	// Any of "event".
	RecordType CallSiprecFailedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecFailed) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecFailed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallSiprecFailedEventType string

const (
	CallSiprecFailedEventTypeSiprecFailed CallSiprecFailedEventType = "siprec.failed"
)

type CallSiprecFailedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Q850 reason why siprec session failed.
	FailureCause string `json:"failure_cause"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		FailureCause  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecFailedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecFailedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the resource.
type CallSiprecFailedRecordType string

const (
	CallSiprecFailedRecordTypeEvent CallSiprecFailedRecordType = "event"
)

type CallSiprecStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "siprec.started".
	EventType CallSiprecStartedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                `json:"occurred_at" format:"date-time"`
	Payload    CallSiprecStartedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallSiprecStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecStarted) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallSiprecStartedEventType string

const (
	CallSiprecStartedEventTypeSiprecStarted CallSiprecStartedEventType = "siprec.started"
)

type CallSiprecStartedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallSiprecStartedRecordType string

const (
	CallSiprecStartedRecordTypeEvent CallSiprecStartedRecordType = "event"
)

type CallSiprecStopped struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "siprec.stopped".
	EventType CallSiprecStoppedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                `json:"occurred_at" format:"date-time"`
	Payload    CallSiprecStoppedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallSiprecStoppedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecStopped) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecStopped) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallSiprecStoppedEventType string

const (
	CallSiprecStoppedEventTypeSiprecStopped CallSiprecStoppedEventType = "siprec.stopped"
)

type CallSiprecStoppedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Q850 reason why the SIPREC session was stopped.
	HangupCause string `json:"hangup_cause"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		HangupCause   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecStoppedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecStoppedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallSiprecStoppedRecordType string

const (
	CallSiprecStoppedRecordTypeEvent CallSiprecStoppedRecordType = "event"
)

type CallSpeakEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.speak.ended".
	EventType CallSpeakEndedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time             `json:"occurred_at" format:"date-time"`
	Payload    CallSpeakEndedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallSpeakEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSpeakEnded) RawJSON() string { return r.JSON.raw }
func (r *CallSpeakEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallSpeakEndedEventType string

const (
	CallSpeakEndedEventTypeCallSpeakEnded CallSpeakEndedEventType = "call.speak.ended"
)

type CallSpeakEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Reflects how the command ended.
	//
	// Any of "completed", "call_hangup", "cancelled_amd".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		Status        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSpeakEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallSpeakEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallSpeakEndedRecordType string

const (
	CallSpeakEndedRecordTypeEvent CallSpeakEndedRecordType = "event"
)

type CallSpeakStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.speak.started".
	EventType CallSpeakStartedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time               `json:"occurred_at" format:"date-time"`
	Payload    CallSpeakStartedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallSpeakStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSpeakStarted) RawJSON() string { return r.JSON.raw }
func (r *CallSpeakStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallSpeakStartedEventType string

const (
	CallSpeakStartedEventTypeCallSpeakStarted CallSpeakStartedEventType = "call.speak.started"
)

type CallSpeakStartedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSpeakStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallSpeakStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallSpeakStartedRecordType string

const (
	CallSpeakStartedRecordTypeEvent CallSpeakStartedRecordType = "event"
)

type CallStreamingFailed struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "streaming.failed".
	EventType CallStreamingFailedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                  `json:"occurred_at" format:"date-time"`
	Payload    CallStreamingFailedPayload `json:"payload"`
	// Identifies the resource.
	//
	// Any of "event".
	RecordType CallStreamingFailedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingFailed) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingFailed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallStreamingFailedEventType string

const (
	CallStreamingFailedEventTypeStreamingFailed CallStreamingFailedEventType = "streaming.failed"
)

type CallStreamingFailedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Why the stream failed. Known values: `connection_failed` (Telnyx couldn't open
	// the first connection to `stream_url`), `disconnected` (the connection dropped
	// and couldn't be restored), `disconnected_no_reconnect` (the connection closed
	// before streaming started and wasn't reconnected), and
	// `rtp_streaming_create_failed:` followed by details (bidirectional RTP streaming
	// couldn't be set up). Streams that process the call audio, such as Dialogflow or
	// translation streams, can also report `unsupported_codec`,
	// `unsupported_sampling`, `stt_error`, `tts_error`, and
	// `max_translation_failures`. New values may be added. See
	// [Stream failures](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming#stream-failures).
	FailureReason string `json:"failure_reason"`
	// Identifies the streaming.
	StreamID string `json:"stream_id" format:"uuid"`
	// Streaming parameters as they were originally given to the Call Control API.
	StreamParams CallStreamingFailedPayloadStreamParams `json:"stream_params"`
	// The type of stream connection the stream is performing.
	//
	// Any of "websocket", "dialogflow".
	StreamType string `json:"stream_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		FailureReason respjson.Field
		StreamID      respjson.Field
		StreamParams  respjson.Field
		StreamType    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingFailedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingFailedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Streaming parameters as they were originally given to the Call Control API.
type CallStreamingFailedPayloadStreamParams struct {
	// The destination WebSocket address where the stream is going to be delivered.
	StreamURL string `json:"stream_url"`
	// Specifies which track should be streamed.
	//
	// Any of "inbound_track", "outbound_track", "both_tracks".
	Track string `json:"track"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StreamURL   respjson.Field
		Track       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingFailedPayloadStreamParams) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingFailedPayloadStreamParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the resource.
type CallStreamingFailedRecordType string

const (
	CallStreamingFailedRecordTypeEvent CallStreamingFailedRecordType = "event"
)

type CallStreamingStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "streaming.started".
	EventType CallStreamingStartedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                   `json:"occurred_at" format:"date-time"`
	Payload    CallStreamingStartedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallStreamingStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingStarted) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallStreamingStartedEventType string

const (
	CallStreamingStartedEventTypeStreamingStarted CallStreamingStartedEventType = "streaming.started"
)

type CallStreamingStartedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Destination WebSocket address where the stream is going to be delivered.
	StreamURL string `json:"stream_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		StreamURL     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallStreamingStartedRecordType string

const (
	CallStreamingStartedRecordTypeEvent CallStreamingStartedRecordType = "event"
)

type CallStreamingStopped struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "streaming.stopped".
	EventType CallStreamingStoppedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                   `json:"occurred_at" format:"date-time"`
	Payload    CallStreamingStoppedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType CallStreamingStoppedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingStopped) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingStopped) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type CallStreamingStoppedEventType string

const (
	CallStreamingStoppedEventTypeStreamingStopped CallStreamingStoppedEventType = "streaming.stopped"
)

type CallStreamingStoppedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Destination WebSocket address where the stream is going to be delivered.
	StreamURL string `json:"stream_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		StreamURL     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingStoppedPayload) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingStoppedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type CallStreamingStoppedRecordType string

const (
	CallStreamingStoppedRecordTypeEvent CallStreamingStoppedRecordType = "event"
)

type CampaignStatusUpdate struct {
	// Brand ID associated with the campaign.
	BrandID string `json:"brandId"`
	// The ID of the campaign.
	CampaignID string `json:"campaignId"`
	// Unix timestamp when campaign was created.
	CreateDate string `json:"createDate"`
	// Alphanumeric identifier of the CSP associated with this campaign.
	CspID string `json:"cspId"`
	// Description of the event.
	Description string `json:"description"`
	// Indicates whether the campaign is registered with T-Mobile.
	IsTMobileRegistered bool `json:"isTMobileRegistered"`
	// The status of the campaign.
	//
	// Any of "ACCEPTED", "REJECTED", "DORMANT", "success", "failed".
	Status CampaignStatusUpdateStatus `json:"status"`
	// Any of "TELNYX_EVENT", "REGISTRATION", "MNO_REVIEW", "TELNYX_REVIEW",
	// "NUMBER_POOL_PROVISIONED", "NUMBER_POOL_DEPROVISIONED", "TCR_EVENT", "VERIFIED".
	Type CampaignStatusUpdateType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BrandID             respjson.Field
		CampaignID          respjson.Field
		CreateDate          respjson.Field
		CspID               respjson.Field
		Description         respjson.Field
		IsTMobileRegistered respjson.Field
		Status              respjson.Field
		Type                respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CampaignStatusUpdate) RawJSON() string { return r.JSON.raw }
func (r *CampaignStatusUpdate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The status of the campaign.
type CampaignStatusUpdateStatus string

const (
	CampaignStatusUpdateStatusAccepted CampaignStatusUpdateStatus = "ACCEPTED"
	CampaignStatusUpdateStatusRejected CampaignStatusUpdateStatus = "REJECTED"
	CampaignStatusUpdateStatusDormant  CampaignStatusUpdateStatus = "DORMANT"
	CampaignStatusUpdateStatusSuccess  CampaignStatusUpdateStatus = "success"
	CampaignStatusUpdateStatusFailed   CampaignStatusUpdateStatus = "failed"
)

type CampaignStatusUpdateType string

const (
	CampaignStatusUpdateTypeTelnyxEvent             CampaignStatusUpdateType = "TELNYX_EVENT"
	CampaignStatusUpdateTypeRegistration            CampaignStatusUpdateType = "REGISTRATION"
	CampaignStatusUpdateTypeMnoReview               CampaignStatusUpdateType = "MNO_REVIEW"
	CampaignStatusUpdateTypeTelnyxReview            CampaignStatusUpdateType = "TELNYX_REVIEW"
	CampaignStatusUpdateTypeNumberPoolProvisioned   CampaignStatusUpdateType = "NUMBER_POOL_PROVISIONED"
	CampaignStatusUpdateTypeNumberPoolDeprovisioned CampaignStatusUpdateType = "NUMBER_POOL_DEPROVISIONED"
	CampaignStatusUpdateTypeTcrEvent                CampaignStatusUpdateType = "TCR_EVENT"
	CampaignStatusUpdateTypeVerified                CampaignStatusUpdateType = "VERIFIED"
)

type ConferenceCreated struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.created".
	EventType ConferenceCreatedEventType `json:"event_type"`
	Payload   ConferenceCreatedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceCreatedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceCreated) RawJSON() string { return r.JSON.raw }
func (r *ConferenceCreated) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceCreatedEventType string

const (
	ConferenceCreatedEventTypeConferenceCreated ConferenceCreatedEventType = "conference.created"
)

type ConferenceCreatedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Conference ID that the participant joined.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConferenceID  respjson.Field
		ConnectionID  respjson.Field
		OccurredAt    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceCreatedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceCreatedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceCreatedRecordType string

const (
	ConferenceCreatedRecordTypeEvent ConferenceCreatedRecordType = "event"
)

type ConferenceEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.ended".
	EventType ConferenceEndedEventType `json:"event_type"`
	Payload   ConferenceEndedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceEnded) RawJSON() string { return r.JSON.raw }
func (r *ConferenceEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceEndedEventType string

const (
	ConferenceEndedEventTypeConferenceEnded ConferenceEndedEventType = "conference.ended"
)

type ConferenceEndedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Conference ID that the participant joined.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// Reason the conference ended.
	//
	// Any of "all_left", "host_left", "time_exceeded".
	Reason string `json:"reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConferenceID  respjson.Field
		ConnectionID  respjson.Field
		OccurredAt    respjson.Field
		Reason        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceEndedRecordType string

const (
	ConferenceEndedRecordTypeEvent ConferenceEndedRecordType = "event"
)

type ConferenceFloorChanged struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.floor.changed".
	EventType ConferenceFloorChangedEventType `json:"event_type"`
	Payload   ConferenceFloorChangedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceFloorChangedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceFloorChanged) RawJSON() string { return r.JSON.raw }
func (r *ConferenceFloorChanged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceFloorChangedEventType string

const (
	ConferenceFloorChangedEventTypeConferenceFloorChanged ConferenceFloorChangedEventType = "conference.floor.changed"
)

type ConferenceFloorChangedPayload struct {
	// Call Control ID of the new speaker.
	CallControlID string `json:"call_control_id"`
	// Call Leg ID of the new speaker.
	CallLegID string `json:"call_leg_id"`
	// Call Session ID of the new speaker.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Conference ID that had a speaker change event.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConferenceID  respjson.Field
		ConnectionID  respjson.Field
		OccurredAt    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceFloorChangedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceFloorChangedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceFloorChangedRecordType string

const (
	ConferenceFloorChangedRecordTypeEvent ConferenceFloorChangedRecordType = "event"
)

type ConferenceParticipantJoined struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.participant.joined".
	EventType ConferenceParticipantJoinedEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                          `json:"occurred_at" format:"date-time"`
	Payload    ConferenceParticipantJoinedPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceParticipantJoinedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantJoined) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantJoined) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceParticipantJoinedEventType string

const (
	ConferenceParticipantJoinedEventTypeConferenceParticipantJoined ConferenceParticipantJoinedEventType = "conference.participant.joined"
)

type ConferenceParticipantJoinedPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Conference ID that the participant joined.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConferenceID  respjson.Field
		ConnectionID  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantJoinedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantJoinedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceParticipantJoinedRecordType string

const (
	ConferenceParticipantJoinedRecordTypeEvent ConferenceParticipantJoinedRecordType = "event"
)

type ConferenceParticipantLeft struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.participant.left".
	EventType ConferenceParticipantLeftEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                        `json:"occurred_at" format:"date-time"`
	Payload    ConferenceParticipantLeftPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceParticipantLeftRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantLeft) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantLeft) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceParticipantLeftEventType string

const (
	ConferenceParticipantLeftEventTypeConferenceParticipantLeft ConferenceParticipantLeftEventType = "conference.participant.left"
)

type ConferenceParticipantLeftPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Conference ID that the participant joined.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConferenceID  respjson.Field
		ConnectionID  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantLeftPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantLeftPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceParticipantLeftRecordType string

const (
	ConferenceParticipantLeftRecordTypeEvent ConferenceParticipantLeftRecordType = "event"
)

type ConferenceParticipantPlaybackEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.participant.playback.ended".
	EventType ConferenceParticipantPlaybackEndedEventType `json:"event_type"`
	Payload   ConferenceParticipantPlaybackEndedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceParticipantPlaybackEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantPlaybackEnded) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantPlaybackEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceParticipantPlaybackEndedEventType string

const (
	ConferenceParticipantPlaybackEndedEventTypeConferenceParticipantPlaybackEnded ConferenceParticipantPlaybackEndedEventType = "conference.participant.playback.ended"
)

type ConferenceParticipantPlaybackEndedPayload struct {
	// Participant's call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// The name of the audio media file being played back, if media_name has been used
	// to start.
	MediaName string `json:"media_name"`
	// The audio URL being played back, if audio_url has been used to start.
	MediaURL string `json:"media_url"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID        respjson.Field
		CallLegID            respjson.Field
		CallSessionID        respjson.Field
		ClientState          respjson.Field
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		MediaName            respjson.Field
		MediaURL             respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantPlaybackEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantPlaybackEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceParticipantPlaybackEndedRecordType string

const (
	ConferenceParticipantPlaybackEndedRecordTypeEvent ConferenceParticipantPlaybackEndedRecordType = "event"
)

type ConferenceParticipantPlaybackStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.participant.playback.started".
	EventType ConferenceParticipantPlaybackStartedEventType `json:"event_type"`
	Payload   ConferenceParticipantPlaybackStartedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceParticipantPlaybackStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantPlaybackStarted) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantPlaybackStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceParticipantPlaybackStartedEventType string

const (
	ConferenceParticipantPlaybackStartedEventTypeConferenceParticipantPlaybackStarted ConferenceParticipantPlaybackStartedEventType = "conference.participant.playback.started"
)

type ConferenceParticipantPlaybackStartedPayload struct {
	// Participant's call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// The name of the audio media file being played back, if media_name has been used
	// to start.
	MediaName string `json:"media_name"`
	// The audio URL being played back, if audio_url has been used to start.
	MediaURL string `json:"media_url"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID        respjson.Field
		CallLegID            respjson.Field
		CallSessionID        respjson.Field
		ClientState          respjson.Field
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		MediaName            respjson.Field
		MediaURL             respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantPlaybackStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantPlaybackStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceParticipantPlaybackStartedRecordType string

const (
	ConferenceParticipantPlaybackStartedRecordTypeEvent ConferenceParticipantPlaybackStartedRecordType = "event"
)

type ConferenceParticipantSpeakEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.participant.speak.ended".
	EventType ConferenceParticipantSpeakEndedEventType `json:"event_type"`
	Payload   ConferenceParticipantSpeakEndedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceParticipantSpeakEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantSpeakEnded) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantSpeakEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceParticipantSpeakEndedEventType string

const (
	ConferenceParticipantSpeakEndedEventTypeConferenceParticipantSpeakEnded ConferenceParticipantSpeakEndedEventType = "conference.participant.speak.ended"
)

type ConferenceParticipantSpeakEndedPayload struct {
	// Participant's call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID        respjson.Field
		CallLegID            respjson.Field
		CallSessionID        respjson.Field
		ClientState          respjson.Field
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantSpeakEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantSpeakEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceParticipantSpeakEndedRecordType string

const (
	ConferenceParticipantSpeakEndedRecordTypeEvent ConferenceParticipantSpeakEndedRecordType = "event"
)

type ConferenceParticipantSpeakStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.participant.speak.started".
	EventType ConferenceParticipantSpeakStartedEventType `json:"event_type"`
	Payload   ConferenceParticipantSpeakStartedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceParticipantSpeakStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantSpeakStarted) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantSpeakStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceParticipantSpeakStartedEventType string

const (
	ConferenceParticipantSpeakStartedEventTypeConferenceParticipantSpeakStarted ConferenceParticipantSpeakStartedEventType = "conference.participant.speak.started"
)

type ConferenceParticipantSpeakStartedPayload struct {
	// Participant's call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID        respjson.Field
		CallLegID            respjson.Field
		CallSessionID        respjson.Field
		ClientState          respjson.Field
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantSpeakStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantSpeakStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceParticipantSpeakStartedRecordType string

const (
	ConferenceParticipantSpeakStartedRecordTypeEvent ConferenceParticipantSpeakStartedRecordType = "event"
)

type ConferencePlaybackEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.playback.ended".
	EventType ConferencePlaybackEndedEventType `json:"event_type"`
	Payload   ConferencePlaybackEndedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferencePlaybackEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferencePlaybackEnded) RawJSON() string { return r.JSON.raw }
func (r *ConferencePlaybackEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferencePlaybackEndedEventType string

const (
	ConferencePlaybackEndedEventTypeConferencePlaybackEnded ConferencePlaybackEndedEventType = "conference.playback.ended"
)

type ConferencePlaybackEndedPayload struct {
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// The name of the audio media file being played back, if media_name has been used
	// to start.
	MediaName string `json:"media_name"`
	// The audio URL being played back, if audio_url has been used to start.
	MediaURL string `json:"media_url"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		MediaName            respjson.Field
		MediaURL             respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferencePlaybackEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferencePlaybackEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferencePlaybackEndedRecordType string

const (
	ConferencePlaybackEndedRecordTypeEvent ConferencePlaybackEndedRecordType = "event"
)

type ConferencePlaybackStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.playback.started".
	EventType ConferencePlaybackStartedEventType `json:"event_type"`
	Payload   ConferencePlaybackStartedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferencePlaybackStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferencePlaybackStarted) RawJSON() string { return r.JSON.raw }
func (r *ConferencePlaybackStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferencePlaybackStartedEventType string

const (
	ConferencePlaybackStartedEventTypeConferencePlaybackStarted ConferencePlaybackStartedEventType = "conference.playback.started"
)

type ConferencePlaybackStartedPayload struct {
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// The name of the audio media file being played back, if media_name has been used
	// to start.
	MediaName string `json:"media_name"`
	// The audio URL being played back, if audio_url has been used to start.
	MediaURL string `json:"media_url"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		MediaName            respjson.Field
		MediaURL             respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferencePlaybackStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferencePlaybackStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferencePlaybackStartedRecordType string

const (
	ConferencePlaybackStartedRecordTypeEvent ConferencePlaybackStartedRecordType = "event"
)

type ConferenceRecordingSaved struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.recording.saved".
	EventType ConferenceRecordingSavedEventType `json:"event_type"`
	Payload   ConferenceRecordingSavedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceRecordingSavedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceRecordingSaved) RawJSON() string { return r.JSON.raw }
func (r *ConferenceRecordingSaved) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceRecordingSavedEventType string

const (
	ConferenceRecordingSavedEventTypeConferenceRecordingSaved ConferenceRecordingSavedEventType = "conference.recording.saved"
)

type ConferenceRecordingSavedPayload struct {
	// Participant's call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// Whether recording was recorded in `single` or `dual` channel.
	//
	// Any of "single", "dual".
	Channels string `json:"channels"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// ID of the conference that is being recorded.
	ConferenceID string `json:"conference_id" format:"uuid"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The audio file format used when storing the call recording. Can be either `mp3`
	// or `wav`.
	//
	// Any of "wav", "mp3".
	Format string `json:"format"`
	// Recording URLs in requested format. The URL is valid for as long as the file
	// exists. For security purposes, this feature is activated on a per request basis.
	// Please contact customer support with your Account ID to request activation.
	PublicRecordingURLs ConferenceRecordingSavedPayloadPublicRecordingURLs `json:"public_recording_urls"`
	// ISO 8601 datetime of when recording ended.
	RecordingEndedAt time.Time `json:"recording_ended_at" format:"date-time"`
	// ID of the conference recording.
	RecordingID string `json:"recording_id" format:"uuid"`
	// ISO 8601 datetime of when recording started.
	RecordingStartedAt time.Time `json:"recording_started_at" format:"date-time"`
	// Recording URLs in requested format. These URLs are valid for 10 minutes. After
	// 10 minutes, you may retrieve recordings via API using Reports -> Call Recordings
	// documentation, or via Mission Control under Reporting -> Recordings.
	RecordingURLs ConferenceRecordingSavedPayloadRecordingURLs `json:"recording_urls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID       respjson.Field
		CallSessionID       respjson.Field
		Channels            respjson.Field
		ClientState         respjson.Field
		ConferenceID        respjson.Field
		ConnectionID        respjson.Field
		Format              respjson.Field
		PublicRecordingURLs respjson.Field
		RecordingEndedAt    respjson.Field
		RecordingID         respjson.Field
		RecordingStartedAt  respjson.Field
		RecordingURLs       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceRecordingSavedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceRecordingSavedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recording URLs in requested format. The URL is valid for as long as the file
// exists. For security purposes, this feature is activated on a per request basis.
// Please contact customer support with your Account ID to request activation.
type ConferenceRecordingSavedPayloadPublicRecordingURLs struct {
	// Recording URL in requested `mp3` format.
	MP3 string `json:"mp3" api:"nullable"`
	// Recording URL in requested `wav` format.
	Wav string `json:"wav" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MP3         respjson.Field
		Wav         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceRecordingSavedPayloadPublicRecordingURLs) RawJSON() string { return r.JSON.raw }
func (r *ConferenceRecordingSavedPayloadPublicRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recording URLs in requested format. These URLs are valid for 10 minutes. After
// 10 minutes, you may retrieve recordings via API using Reports -> Call Recordings
// documentation, or via Mission Control under Reporting -> Recordings.
type ConferenceRecordingSavedPayloadRecordingURLs struct {
	// Recording URL in requested `mp3` format.
	MP3 string `json:"mp3" api:"nullable"`
	// Recording URL in requested `wav` format.
	Wav string `json:"wav" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MP3         respjson.Field
		Wav         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceRecordingSavedPayloadRecordingURLs) RawJSON() string { return r.JSON.raw }
func (r *ConferenceRecordingSavedPayloadRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceRecordingSavedRecordType string

const (
	ConferenceRecordingSavedRecordTypeEvent ConferenceRecordingSavedRecordType = "event"
)

type ConferenceSpeakEnded struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.speak.ended".
	EventType ConferenceSpeakEndedEventType `json:"event_type"`
	Payload   ConferenceSpeakEndedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceSpeakEndedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceSpeakEnded) RawJSON() string { return r.JSON.raw }
func (r *ConferenceSpeakEnded) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceSpeakEndedEventType string

const (
	ConferenceSpeakEndedEventTypeConferenceSpeakEnded ConferenceSpeakEndedEventType = "conference.speak.ended"
)

type ConferenceSpeakEndedPayload struct {
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceSpeakEndedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceSpeakEndedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceSpeakEndedRecordType string

const (
	ConferenceSpeakEndedRecordTypeEvent ConferenceSpeakEndedRecordType = "event"
)

type ConferenceSpeakStarted struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "conference.speak.started".
	EventType ConferenceSpeakStartedEventType `json:"event_type"`
	Payload   ConferenceSpeakStartedPayload   `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType ConferenceSpeakStartedRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceSpeakStarted) RawJSON() string { return r.JSON.raw }
func (r *ConferenceSpeakStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type ConferenceSpeakStartedEventType string

const (
	ConferenceSpeakStartedEventTypeConferenceSpeakStarted ConferenceSpeakStartedEventType = "conference.speak.started"
)

type ConferenceSpeakStartedPayload struct {
	// ID of the conference the text was spoken in.
	ConferenceID string `json:"conference_id"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID that is unique to the call session that started the conference.
	CreatorCallSessionID string `json:"creator_call_session_id"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConferenceID         respjson.Field
		ConnectionID         respjson.Field
		CreatorCallSessionID respjson.Field
		OccurredAt           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceSpeakStartedPayload) RawJSON() string { return r.JSON.raw }
func (r *ConferenceSpeakStartedPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type ConferenceSpeakStartedRecordType string

const (
	ConferenceSpeakStartedRecordTypeEvent ConferenceSpeakStartedRecordType = "event"
)

type FaxDelivered struct {
	Data FaxDeliveredData `json:"data"`
	// Metadata about the webhook delivery.
	Meta FaxDeliveredMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxDelivered) RawJSON() string { return r.JSON.raw }
func (r *FaxDelivered) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxDeliveredData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "fax.delivered".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time               `json:"occurred_at" format:"date-time"`
	Payload    FaxDeliveredDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxDeliveredData) RawJSON() string { return r.JSON.raw }
func (r *FaxDeliveredData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxDeliveredDataPayload struct {
	// The duration of the call in seconds.
	CallDurationSecs int64 `json:"call_duration_secs"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// The ID of the connection used to send the fax.
	ConnectionID string `json:"connection_id"`
	// The direction of the fax.
	//
	// Any of "inbound", "outbound".
	Direction string `json:"direction"`
	// Identifies the fax.
	FaxID string `json:"fax_id" format:"uuid"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName string `json:"media_name"`
	// The original URL to the PDF used for the fax's media. If media_name was
	// supplied, this is omitted
	OriginalMediaURL string `json:"original_media_url"`
	// Number of transferred pages
	PageCount int64 `json:"page_count"`
	// The status of the fax.
	//
	// Any of "delivered".
	Status string `json:"status"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to"`
	// Identifier of the user to whom the fax belongs
	UserID string `json:"user_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallDurationSecs respjson.Field
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		Direction        respjson.Field
		FaxID            respjson.Field
		From             respjson.Field
		MediaName        respjson.Field
		OriginalMediaURL respjson.Field
		PageCount        respjson.Field
		Status           respjson.Field
		To               respjson.Field
		UserID           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxDeliveredDataPayload) RawJSON() string { return r.JSON.raw }
func (r *FaxDeliveredDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about the webhook delivery.
type FaxDeliveredMeta struct {
	// The delivery attempt number.
	Attempt int64 `json:"attempt"`
	// The URL the webhook was delivered to.
	DeliveredTo string `json:"delivered_to" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxDeliveredMeta) RawJSON() string { return r.JSON.raw }
func (r *FaxDeliveredMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxFailed struct {
	Data FaxFailedData `json:"data"`
	// Metadata about the webhook delivery.
	Meta FaxFailedMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxFailed) RawJSON() string { return r.JSON.raw }
func (r *FaxFailed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxFailedData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "fax.failed".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time            `json:"occurred_at" format:"date-time"`
	Payload    FaxFailedDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxFailedData) RawJSON() string { return r.JSON.raw }
func (r *FaxFailedData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxFailedDataPayload struct {
	// State received from a command.
	ClientState string `json:"client_state"`
	// The ID of the connection used to send the fax.
	ConnectionID string `json:"connection_id"`
	// The direction of the fax.
	//
	// Any of "inbound", "outbound".
	Direction string `json:"direction"`
	// Customer-facing cause of the fax failure. Mapped from the more granular
	// `internal_failure_reason`. For the possible values, see
	// [Possible failure reasons](https://developers.telnyx.com/docs/programmable-fax/send-a-fax-api#possible-failure-reasons).
	FailureReason string `json:"failure_reason"`
	// Identifies the fax.
	FaxID string `json:"fax_id" format:"uuid"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from"`
	// Internal, more granular cause of the fax failure. Useful for deeper debugging
	// beyond the customer-facing `failure_reason`.
	InternalFailureReason string `json:"internal_failure_reason"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName string `json:"media_name"`
	// The original URL to the PDF used for the fax's media. If media_name was
	// supplied, this is omitted
	OriginalMediaURL string `json:"original_media_url"`
	// The status of the fax.
	//
	// Any of "failed".
	Status string `json:"status"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to"`
	// Identifier of the user to whom the fax belongs
	UserID string `json:"user_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClientState           respjson.Field
		ConnectionID          respjson.Field
		Direction             respjson.Field
		FailureReason         respjson.Field
		FaxID                 respjson.Field
		From                  respjson.Field
		InternalFailureReason respjson.Field
		MediaName             respjson.Field
		OriginalMediaURL      respjson.Field
		Status                respjson.Field
		To                    respjson.Field
		UserID                respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxFailedDataPayload) RawJSON() string { return r.JSON.raw }
func (r *FaxFailedDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about the webhook delivery.
type FaxFailedMeta struct {
	// The delivery attempt number.
	Attempt int64 `json:"attempt"`
	// The URL the webhook was delivered to.
	DeliveredTo string `json:"delivered_to" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxFailedMeta) RawJSON() string { return r.JSON.raw }
func (r *FaxFailedMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxMediaProcessed struct {
	Data FaxMediaProcessedData `json:"data"`
	// Metadata about the webhook delivery.
	Meta FaxMediaProcessedMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxMediaProcessed) RawJSON() string { return r.JSON.raw }
func (r *FaxMediaProcessed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxMediaProcessedData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "fax.media.processed".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                    `json:"occurred_at" format:"date-time"`
	Payload    FaxMediaProcessedDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxMediaProcessedData) RawJSON() string { return r.JSON.raw }
func (r *FaxMediaProcessedData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxMediaProcessedDataPayload struct {
	// State received from a command.
	ClientState string `json:"client_state"`
	// The ID of the connection used to send the fax.
	ConnectionID string `json:"connection_id"`
	// The direction of the fax.
	//
	// Any of "inbound", "outbound".
	Direction string `json:"direction"`
	// Identifies the fax.
	FaxID string `json:"fax_id" format:"uuid"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName string `json:"media_name"`
	// The original URL to the PDF used for the fax's media. If media_name was
	// supplied, this is omitted
	OriginalMediaURL string `json:"original_media_url"`
	// The status of the fax.
	//
	// Any of "media.processed".
	Status string `json:"status"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to"`
	// Identifier of the user to whom the fax belongs
	UserID string `json:"user_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		Direction        respjson.Field
		FaxID            respjson.Field
		From             respjson.Field
		MediaName        respjson.Field
		OriginalMediaURL respjson.Field
		Status           respjson.Field
		To               respjson.Field
		UserID           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxMediaProcessedDataPayload) RawJSON() string { return r.JSON.raw }
func (r *FaxMediaProcessedDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about the webhook delivery.
type FaxMediaProcessedMeta struct {
	// The delivery attempt number.
	Attempt int64 `json:"attempt"`
	// The URL the webhook was delivered to.
	DeliveredTo string `json:"delivered_to" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxMediaProcessedMeta) RawJSON() string { return r.JSON.raw }
func (r *FaxMediaProcessedMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxQueued struct {
	Data FaxQueuedData `json:"data"`
	// Metadata about the webhook delivery.
	Meta FaxQueuedMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxQueued) RawJSON() string { return r.JSON.raw }
func (r *FaxQueued) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxQueuedData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "fax.queued".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time            `json:"occurred_at" format:"date-time"`
	Payload    FaxQueuedDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxQueuedData) RawJSON() string { return r.JSON.raw }
func (r *FaxQueuedData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxQueuedDataPayload struct {
	// State received from a command.
	ClientState string `json:"client_state"`
	// The ID of the connection used to send the fax.
	ConnectionID string `json:"connection_id"`
	// The direction of the fax.
	//
	// Any of "inbound", "outbound".
	Direction string `json:"direction"`
	// Identifies the fax.
	FaxID string `json:"fax_id" format:"uuid"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName string `json:"media_name"`
	// The original URL to the PDF used for the fax's media. If media_name was
	// supplied, this is omitted
	OriginalMediaURL string `json:"original_media_url"`
	// The status of the fax.
	//
	// Any of "queued".
	Status string `json:"status"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to"`
	// Identifier of the user to whom the fax belongs
	UserID string `json:"user_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		Direction        respjson.Field
		FaxID            respjson.Field
		From             respjson.Field
		MediaName        respjson.Field
		OriginalMediaURL respjson.Field
		Status           respjson.Field
		To               respjson.Field
		UserID           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxQueuedDataPayload) RawJSON() string { return r.JSON.raw }
func (r *FaxQueuedDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about the webhook delivery.
type FaxQueuedMeta struct {
	// The delivery attempt number.
	Attempt int64 `json:"attempt"`
	// The URL the webhook was delivered to.
	DeliveredTo string `json:"delivered_to" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxQueuedMeta) RawJSON() string { return r.JSON.raw }
func (r *FaxQueuedMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxSendingStarted struct {
	Data FaxSendingStartedData `json:"data"`
	// Metadata about the webhook delivery.
	Meta FaxSendingStartedMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxSendingStarted) RawJSON() string { return r.JSON.raw }
func (r *FaxSendingStarted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxSendingStartedData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "fax.sending.started".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                    `json:"occurred_at" format:"date-time"`
	Payload    FaxSendingStartedDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxSendingStartedData) RawJSON() string { return r.JSON.raw }
func (r *FaxSendingStartedData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FaxSendingStartedDataPayload struct {
	// State received from a command.
	ClientState string `json:"client_state"`
	// The ID of the connection used to send the fax.
	ConnectionID string `json:"connection_id"`
	// The direction of the fax.
	//
	// Any of "inbound", "outbound".
	Direction string `json:"direction"`
	// Identifies the fax.
	FaxID string `json:"fax_id" format:"uuid"`
	// The phone number, in E.164 format, the fax will be sent from.
	From string `json:"from"`
	// The media_name used for the fax's media. Must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. Supported
	// formats: PDF, TIFF, JPEG, PNG, DOC, DOCX, RTF, and TXT. media_name and
	// media_url/contents can't be submitted together.
	MediaName string `json:"media_name"`
	// The original URL to the PDF used for the fax's media. If media_name was
	// supplied, this is omitted
	OriginalMediaURL string `json:"original_media_url"`
	// The status of the fax.
	//
	// Any of "sending".
	Status string `json:"status"`
	// The phone number, in E.164 format, the fax will be sent to or SIP URI
	To string `json:"to"`
	// Identifier of the user to whom the fax belongs
	UserID string `json:"user_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		Direction        respjson.Field
		FaxID            respjson.Field
		From             respjson.Field
		MediaName        respjson.Field
		OriginalMediaURL respjson.Field
		Status           respjson.Field
		To               respjson.Field
		UserID           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxSendingStartedDataPayload) RawJSON() string { return r.JSON.raw }
func (r *FaxSendingStartedDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about the webhook delivery.
type FaxSendingStartedMeta struct {
	// The delivery attempt number.
	Attempt int64 `json:"attempt"`
	// The URL the webhook was delivered to.
	DeliveredTo string `json:"delivered_to" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FaxSendingStartedMeta) RawJSON() string { return r.JSON.raw }
func (r *FaxSendingStartedMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InboundMessage struct {
	// Any of "inbound".
	Direction string `json:"direction"`
	// Any of "received".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Direction   respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	ThreadMessage
}

// Returns the unmodified JSON received from the API
func (r InboundMessage) RawJSON() string { return r.JSON.raw }
func (r *InboundMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InboundSipHeader struct {
	// The name of the header received from the SIP INVITE.
	//
	// Any of "User-to-User", "Diversion".
	Name InboundSipHeaderName `json:"name" api:"required"`
	// The value of the header.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundSipHeader) RawJSON() string { return r.JSON.raw }
func (r *InboundSipHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The name of the header received from the SIP INVITE.
type InboundSipHeaderName string

const (
	InboundSipHeaderNameUserToUser InboundSipHeaderName = "User-to-User"
	InboundSipHeaderNameDiversion  InboundSipHeaderName = "Diversion"
)

type MessagingInboundMessage struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "message.received".
	EventType MessagingInboundMessageEventType `json:"event_type"`
	// ISO 8601 formatted date indicating when the resource was created.
	OccurredAt time.Time                      `json:"occurred_at" format:"date-time"`
	Payload    MessagingInboundMessagePayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType MessagingInboundMessageRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessage) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type MessagingInboundMessageEventType string

const (
	MessagingInboundMessageEventTypeMessageReceived MessagingInboundMessageEventType = "message.received"
)

// Identifies the type of the resource.
type MessagingInboundMessageRecordType string

const (
	MessagingInboundMessageRecordTypeEvent MessagingInboundMessageRecordType = "event"
)

type NumberOrderStatusUpdate struct {
	Data NumberOrderStatusUpdateData `json:"data" api:"required"`
	Meta NumberOrderStatusUpdateMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberOrderStatusUpdate) RawJSON() string { return r.JSON.raw }
func (r *NumberOrderStatusUpdate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberOrderStatusUpdateData struct {
	// Unique identifier for the event
	ID string `json:"id" api:"required" format:"uuid"`
	// The type of event being sent
	//
	// Any of "number_order.complete".
	EventType string `json:"event_type" api:"required"`
	// ISO 8601 timestamp of when the event occurred
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Number order data delivered in a webhook. Server-generated fields are valid in
	// this outbound webhook request.
	Payload NumberOrderStatusUpdateDataPayload `json:"payload" api:"required"`
	// Type of record
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberOrderStatusUpdateData) RawJSON() string { return r.JSON.raw }
func (r *NumberOrderStatusUpdateData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Number order data delivered in a webhook. Server-generated fields are valid in
// this outbound webhook request.
type NumberOrderStatusUpdateDataPayload struct {
	ID string `json:"id" format:"uuid"`
	// Identifies the messaging profile associated with the phone number.
	BillingGroupID string `json:"billing_group_id"`
	// Identifies the connection associated with this phone number.
	ConnectionID string `json:"connection_id"`
	// An ISO 8901 datetime string denoting when the number order was created.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// A customer reference string for customer look ups.
	CustomerReference string `json:"customer_reference"`
	// Identifies the messaging profile associated with the phone number.
	MessagingProfileID string                                          `json:"messaging_profile_id"`
	PhoneNumbers       []NumberOrderStatusUpdateDataPayloadPhoneNumber `json:"phone_numbers"`
	// The count of phone numbers in the number order.
	PhoneNumbersCount int64  `json:"phone_numbers_count"`
	RecordType        string `json:"record_type"`
	// True if all requirements are met for every phone number, false otherwise.
	RequirementsMet bool `json:"requirements_met"`
	// The status of the order.
	//
	// Any of "pending", "success", "failure".
	Status             string   `json:"status"`
	SubNumberOrdersIDs []string `json:"sub_number_orders_ids"`
	// An ISO 8901 datetime string for when the number order was updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		BillingGroupID     respjson.Field
		ConnectionID       respjson.Field
		CreatedAt          respjson.Field
		CustomerReference  respjson.Field
		MessagingProfileID respjson.Field
		PhoneNumbers       respjson.Field
		PhoneNumbersCount  respjson.Field
		RecordType         respjson.Field
		RequirementsMet    respjson.Field
		Status             respjson.Field
		SubNumberOrdersIDs respjson.Field
		UpdatedAt          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberOrderStatusUpdateDataPayload) RawJSON() string { return r.JSON.raw }
func (r *NumberOrderStatusUpdateDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The unique phone numbers given as arguments in the job creation.
type NumberOrderStatusUpdateDataPayloadPhoneNumber struct {
	ID       string `json:"id" format:"uuid"`
	BundleID string `json:"bundle_id" format:"uuid"`
	// Country code of the phone number
	CountryCode string `json:"country_code"`
	// The ISO 3166-1 alpha-2 country code of the phone number.
	CountryISOAlpha2 string `json:"country_iso_alpha2"`
	PhoneNumber      string `json:"phone_number"`
	// Phone number type
	//
	// Any of "local", "mobile", "national", "shared_cost", "toll_free".
	PhoneNumberType        string                                                                `json:"phone_number_type"`
	RecordType             string                                                                `json:"record_type"`
	RegulatoryRequirements []NumberOrderStatusUpdateDataPayloadPhoneNumbersRegulatoryRequirement `json:"regulatory_requirements"`
	// True if all requirements are met for a phone number, false otherwise.
	RequirementsMet bool `json:"requirements_met"`
	// Status of document requirements (if applicable)
	//
	// Any of "pending", "approved", "cancelled", "deleted",
	// "requirement-info-exception", "requirement-info-pending",
	// "requirement-info-under-review".
	RequirementsStatus string `json:"requirements_status"`
	// The status of the phone number in the order.
	//
	// Any of "pending", "success", "failure".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		BundleID               respjson.Field
		CountryCode            respjson.Field
		CountryISOAlpha2       respjson.Field
		PhoneNumber            respjson.Field
		PhoneNumberType        respjson.Field
		RecordType             respjson.Field
		RegulatoryRequirements respjson.Field
		RequirementsMet        respjson.Field
		RequirementsStatus     respjson.Field
		Status                 respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberOrderStatusUpdateDataPayloadPhoneNumber) RawJSON() string { return r.JSON.raw }
func (r *NumberOrderStatusUpdateDataPayloadPhoneNumber) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Regulatory requirement data delivered in a number order webhook.
type NumberOrderStatusUpdateDataPayloadPhoneNumbersRegulatoryRequirement struct {
	// Any of "textual", "datetime", "address", "document".
	FieldType string `json:"field_type"`
	// The value of the requirement, this could be an id to a resource or a string
	// value.
	FieldValue string `json:"field_value"`
	RecordType string `json:"record_type"`
	// Unique id for a requirement.
	RequirementID string `json:"requirement_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldType     respjson.Field
		FieldValue    respjson.Field
		RecordType    respjson.Field
		RequirementID respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberOrderStatusUpdateDataPayloadPhoneNumbersRegulatoryRequirement) RawJSON() string {
	return r.JSON.raw
}
func (r *NumberOrderStatusUpdateDataPayloadPhoneNumbersRegulatoryRequirement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberOrderStatusUpdateMeta struct {
	// Webhook delivery attempt number
	Attempt int64 `json:"attempt" api:"required"`
	// URL where the webhook was delivered
	DeliveredTo string `json:"delivered_to" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberOrderStatusUpdateMeta) RawJSON() string { return r.JSON.raw }
func (r *NumberOrderStatusUpdateMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutboundMessage struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "message.sent", "message.finalized", "message.read".
	EventType OutboundMessageEventType `json:"event_type"`
	// ISO 8601 formatted date indicating when the resource was created.
	OccurredAt time.Time              `json:"occurred_at" format:"date-time"`
	Payload    OutboundMessagePayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType OutboundMessageRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessage) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type OutboundMessageEventType string

const (
	OutboundMessageEventTypeMessageSent      OutboundMessageEventType = "message.sent"
	OutboundMessageEventTypeMessageFinalized OutboundMessageEventType = "message.finalized"
	OutboundMessageEventTypeMessageRead      OutboundMessageEventType = "message.read"
)

// Identifies the type of the resource.
type OutboundMessageRecordType string

const (
	OutboundMessageRecordTypeEvent OutboundMessageRecordType = "event"
)

type ReplacedLinkClick struct {
	// The message ID associated with the clicked link.
	MessageID string `json:"message_id" format:"uuid"`
	// Identifies the type of the resource.
	RecordType string `json:"record_type"`
	// ISO 8601 formatted date indicating when the message request was received.
	TimeClicked time.Time `json:"time_clicked" format:"date-time"`
	// Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short
	// code).
	To string `json:"to"`
	// The original link that was sent in the message.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MessageID   respjson.Field
		RecordType  respjson.Field
		TimeClicked respjson.Field
		To          respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReplacedLinkClick) RawJSON() string { return r.JSON.raw }
func (r *ReplacedLinkClick) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Transcription struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.transcription".
	EventType TranscriptionEventType `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time            `json:"occurred_at" format:"date-time"`
	Payload    TranscriptionPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType TranscriptionRecordType `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Transcription) RawJSON() string { return r.JSON.raw }
func (r *Transcription) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of event being delivered.
type TranscriptionEventType string

const (
	TranscriptionEventTypeCallTranscription TranscriptionEventType = "call.transcription"
)

type TranscriptionPayload struct {
	// Unique identifier and token for controlling the call.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID      string                                `json:"connection_id"`
	TranscriptionData TranscriptionPayloadTranscriptionData `json:"transcription_data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID     respjson.Field
		CallLegID         respjson.Field
		CallSessionID     respjson.Field
		ClientState       respjson.Field
		ConnectionID      respjson.Field
		TranscriptionData respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionPayload) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TranscriptionPayloadTranscriptionData struct {
	// Speech recognition confidence level. `cohere/ar-stt` returns `null` here rather
	// than omitting the field.
	Confidence float64 `json:"confidence" api:"nullable"`
	// When false, it means that this is an interim result.
	IsFinal bool `json:"is_final"`
	// Recognized text.
	Transcript string `json:"transcript"`
	// Indicates which leg of the call has been transcribed. This is only available
	// when `transcription_engine` is set to `B`.
	//
	// Any of "inbound", "outbound".
	TranscriptionTrack string `json:"transcription_track"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Confidence         respjson.Field
		IsFinal            respjson.Field
		Transcript         respjson.Field
		TranscriptionTrack respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionPayloadTranscriptionData) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionPayloadTranscriptionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type TranscriptionRecordType string

const (
	TranscriptionRecordTypeEvent TranscriptionRecordType = "event"
)

type WhatsappAccountUpdate struct {
	Data WhatsappAccountUpdateData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappAccountUpdate) RawJSON() string { return r.JSON.raw }
func (r *WhatsappAccountUpdate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappAccountUpdateData struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Any of "whatsapp.account.update".
	EventType  string                           `json:"event_type" api:"required"`
	OccurredAt time.Time                        `json:"occurred_at" api:"required" format:"date-time"`
	Payload    WhatsappAccountUpdateDataPayload `json:"payload" api:"required"`
	// Any of "event".
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappAccountUpdateData) RawJSON() string { return r.JSON.raw }
func (r *WhatsappAccountUpdateData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappAccountUpdateDataPayload struct {
	// Account event reported by Meta. Coexistence lifecycle values include
	// `ACCOUNT_OFFBOARDED`, `ACCOUNT_RECONNECTED`, and `PARTNER_REMOVED`. Preserve
	// unknown values for forward compatibility.
	Event string `json:"event" api:"required"`
	// Any of "whatsapp_account".
	RecordType string `json:"record_type" api:"required"`
	// Meta WhatsApp Business Account identifier.
	WabaID string `json:"waba_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		RecordType  respjson.Field
		WabaID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappAccountUpdateDataPayload) RawJSON() string { return r.JSON.raw }
func (r *WhatsappAccountUpdateDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageEcho struct {
	Data WhatsappMessageEchoData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageEcho) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageEcho) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageEchoData struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Any of "message.echo".
	EventType  string                         `json:"event_type" api:"required"`
	OccurredAt time.Time                      `json:"occurred_at" api:"required" format:"date-time"`
	Payload    WhatsappMessageEchoDataPayload `json:"payload" api:"required"`
	// Any of "event".
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageEchoData) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageEchoData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageEchoDataPayload struct {
	// Telnyx identifier for the mirrored message.
	ID string `json:"id" api:"required" format:"uuid"`
	// Mirrored WhatsApp message content. The content property matches the value of
	// `type`.
	Body WhatsappMessageEchoDataPayloadBody `json:"body" api:"required"`
	// No charge is created for a Business app message echo.
	Cost WhatsappMessageEchoDataPayloadCost `json:"cost" api:"required"`
	// Indicates that the business sent the message to the WhatsApp user.
	//
	// Any of "outbound".
	Direction          string                             `json:"direction" api:"required"`
	Errors             []MessagingError0b38e7044b         `json:"errors" api:"required"`
	From               WhatsappMessageEchoDataPayloadFrom `json:"from" api:"required"`
	MessagingProfileID string                             `json:"messaging_profile_id" api:"required" format:"uuid"`
	OrganizationID     string                             `json:"organization_id" api:"required" format:"uuid"`
	// Identifies the WhatsApp Business app as the source of the message.
	//
	// Any of "whatsapp_business_app".
	Origin string `json:"origin" api:"required"`
	// Any of "message".
	RecordType string `json:"record_type" api:"required"`
	// WhatsApp user who received the Business app message.
	To string `json:"to" api:"required"`
	// Any of "WHATSAPP".
	Type               string    `json:"type" api:"required"`
	ReceivedAt         time.Time `json:"received_at" format:"date-time"`
	Tags               []string  `json:"tags"`
	WebhookFailoverURL string    `json:"webhook_failover_url" api:"nullable" format:"uri"`
	WebhookURL         string    `json:"webhook_url" api:"nullable" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Body               respjson.Field
		Cost               respjson.Field
		Direction          respjson.Field
		Errors             respjson.Field
		From               respjson.Field
		MessagingProfileID respjson.Field
		OrganizationID     respjson.Field
		Origin             respjson.Field
		RecordType         respjson.Field
		To                 respjson.Field
		Type               respjson.Field
		ReceivedAt         respjson.Field
		Tags               respjson.Field
		WebhookFailoverURL respjson.Field
		WebhookURL         respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageEchoDataPayload) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageEchoDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Mirrored WhatsApp message content. The content property matches the value of
// `type`.
type WhatsappMessageEchoDataPayloadBody struct {
	// Telnyx identifier for the mirrored message.
	ID string `json:"id" api:"required" format:"uuid"`
	// Meta WhatsApp message identifier, also known as a wamid.
	ForeignID string `json:"foreign_id" api:"required"`
	// Unix timestamp supplied by Meta.
	Timestamp string `json:"timestamp" api:"required"`
	// WhatsApp message content type.
	Type string `json:"type" api:"required"`
	// WhatsApp user who received the message.
	From string `json:"from"`
	// Opaque recipient identifier when Meta does not supply a phone number.
	FromUserID  string         `json:"from_user_id"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ForeignID   respjson.Field
		Timestamp   respjson.Field
		Type        respjson.Field
		From        respjson.Field
		FromUserID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageEchoDataPayloadBody) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageEchoDataPayloadBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// No charge is created for a Business app message echo.
type WhatsappMessageEchoDataPayloadCost struct {
	Amount   string `json:"amount" api:"nullable"`
	Currency string `json:"currency" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageEchoDataPayloadCost) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageEchoDataPayloadCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageEchoDataPayloadFrom struct {
	// Coexistence-enabled business phone number in E.164 format.
	PhoneNumber string `json:"phone_number" api:"required"`
	Carrier     string `json:"carrier"`
	LineType    string `json:"line_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PhoneNumber respjson.Field
		Carrier     respjson.Field
		LineType    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageEchoDataPayloadFrom) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageEchoDataPayloadFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherEndedWebhookEvent struct {
	Data CallAIGatherEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherMessageHistoryUpdatedWebhookEvent struct {
	Data CallAIGatherMessageHistoryUpdated `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherMessageHistoryUpdatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherMessageHistoryUpdatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAIGatherPartialResultsWebhookEvent struct {
	Data CallAIGatherPartialResults `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAIGatherPartialResultsWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallAIGatherPartialResultsWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ArtifactCompletedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID string `json:"id" api:"required"`
	// Completed artifact, including its generated content.
	Data ArtifactCompletedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "artifact.completed".
	Event ArtifactCompletedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ArtifactCompletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ArtifactCompletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Completed artifact, including its generated content.
type ArtifactCompletedWebhookEventData struct {
	// Id of the completed artifact.
	ArtifactID string `json:"artifact_id" api:"required"`
	// Generated artifact content.
	Content ArtifactCompletedWebhookEventDataContent `json:"content" api:"required"`
	// Model that generated the artifact.
	ModelProvenance ArtifactCompletedWebhookEventDataModelProvenance `json:"model_provenance" api:"required"`
	// The prompt that produced this artifact, or null for a named type. Non-null only
	// when `type` is `custom`; the five named types always return `null`.
	Prompt string `json:"prompt" api:"required"`
	// The meeting session this event belongs to.
	SessionID string `json:"session_id" api:"required"`
	// Type of the completed artifact.
	//
	// Any of "summary", "action_items", "decisions", "topics", "open_questions",
	// "custom".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ArtifactID      respjson.Field
		Content         respjson.Field
		ModelProvenance respjson.Field
		Prompt          respjson.Field
		SessionID       respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ArtifactCompletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *ArtifactCompletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Generated artifact content.
type ArtifactCompletedWebhookEventDataContent struct {
	// Generated artifact text.
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ArtifactCompletedWebhookEventDataContent) RawJSON() string { return r.JSON.raw }
func (r *ArtifactCompletedWebhookEventDataContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Model that generated the artifact.
type ArtifactCompletedWebhookEventDataModelProvenance struct {
	Model    string `json:"model" api:"required"`
	Provider string `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model       respjson.Field
		Provider    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ArtifactCompletedWebhookEventDataModelProvenance) RawJSON() string { return r.JSON.raw }
func (r *ArtifactCompletedWebhookEventDataModelProvenance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type ArtifactCompletedWebhookEventEvent string

const (
	ArtifactCompletedWebhookEventEventArtifactCompleted ArtifactCompletedWebhookEventEvent = "artifact.completed"
)

type ArtifactFailedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID string `json:"id" api:"required"`
	// Failed artifact reference and reason.
	Data ArtifactFailedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "artifact.failed".
	Event ArtifactFailedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ArtifactFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ArtifactFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Failed artifact reference and reason.
type ArtifactFailedWebhookEventData struct {
	// Id of the failed artifact.
	ArtifactID string `json:"artifact_id" api:"required"`
	// The meeting session this event belongs to.
	SessionID string `json:"session_id" api:"required"`
	// Type of the failed artifact.
	//
	// Any of "summary", "action_items", "decisions", "topics", "open_questions",
	// "custom".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ArtifactID  respjson.Field
		SessionID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ArtifactFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *ArtifactFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type ArtifactFailedWebhookEventEvent string

const (
	ArtifactFailedWebhookEventEventArtifactFailed ArtifactFailedWebhookEventEvent = "artifact.failed"
)

type CallAnalyzedWebhookEvent struct {
	Data CallAnalyzedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallAnalyzedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnalyzedWebhookEventData struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.analyzed".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                           `json:"occurred_at" format:"date-time"`
	Payload    CallAnalyzedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallAnalyzedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnalyzedWebhookEventDataPayload struct {
	// Unique identifier of the assistant involved in the call.
	AssistantID string `json:"assistant_id"`
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call leg.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session (group of related call legs).
	CallSessionID string `json:"call_session_id"`
	// Base64-encoded state received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// ID unique to the conversation generated for the call.
	ConversationID string `json:"conversation_id"`
	// The conversation's generated insights, when insight generation was enabled for
	// the assistant and has completed. Each entry carries a `status` and the generated
	// `conversation_insights` results. An empty array when the conversation has no
	// generated insights; null when insight data could not be retrieved.
	ConversationInsights []CallAnalyzedWebhookEventDataPayloadConversationInsight `json:"conversation_insights" api:"nullable"`
	// The session's cost breakdown from Session Analysis, covering every product
	// billed on the call: the AI Voice Assistant engine minutes
	// (`ai-voice-assistant`), LLM inference tokens (`inference`), and call-control,
	// SIP trunking, and recording lines. If cost data could not be retrieved after
	// retries, this field carries the placeholder string `No cost data available.`
	// instead of an object.
	Cost CallAnalyzedWebhookEventDataPayloadCostUnion `json:"cost"`
	// Duration of the conversation in seconds.
	DurationSec int64 `json:"duration_sec"`
	// The caller's number or identifier.
	From string `json:"from"`
	// The large language model used during the conversation.
	LlmModel string `json:"llm_model"`
	// Reason the conversation ended.
	Reason string `json:"reason" api:"nullable"`
	// Recordings created for the call. An empty array when the call had no recordings;
	// null when recording data could not be retrieved.
	Recordings []CallAnalyzedWebhookEventDataPayloadRecording `json:"recordings" api:"nullable"`
	// The speech-to-text model used in the conversation.
	SttModel string `json:"stt_model"`
	// The callee's number or SIP address.
	To string `json:"to"`
	// The model ID used for text-to-speech synthesis.
	TtsModelID string `json:"tts_model_id"`
	// The text-to-speech provider used in the call.
	TtsProvider string `json:"tts_provider"`
	// Voice ID used for TTS.
	TtsVoiceID string `json:"tts_voice_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssistantID          respjson.Field
		CallControlID        respjson.Field
		CallLegID            respjson.Field
		CallSessionID        respjson.Field
		ClientState          respjson.Field
		ConnectionID         respjson.Field
		ConversationID       respjson.Field
		ConversationInsights respjson.Field
		Cost                 respjson.Field
		DurationSec          respjson.Field
		From                 respjson.Field
		LlmModel             respjson.Field
		Reason               respjson.Field
		Recordings           respjson.Field
		SttModel             respjson.Field
		To                   respjson.Field
		TtsModelID           respjson.Field
		TtsProvider          respjson.Field
		TtsVoiceID           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallAnalyzedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnalyzedWebhookEventDataPayloadConversationInsight struct {
	// Generated insight results.
	ConversationInsights []CallAnalyzedWebhookEventDataPayloadConversationInsightsConversationInsight `json:"conversation_insights" api:"nullable"`
	// Status of insight generation for this entry.
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationInsights respjson.Field
		Status               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayloadConversationInsight) RawJSON() string { return r.JSON.raw }
func (r *CallAnalyzedWebhookEventDataPayloadConversationInsight) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnalyzedWebhookEventDataPayloadConversationInsightsConversationInsight struct {
	// Identifier of the insight template the result was generated from.
	InsightID string `json:"insight_id"`
	// The generated insight result.
	Result string `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InsightID   respjson.Field
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayloadConversationInsightsConversationInsight) RawJSON() string {
	return r.JSON.raw
}
func (r *CallAnalyzedWebhookEventDataPayloadConversationInsightsConversationInsight) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CallAnalyzedWebhookEventDataPayloadCostUnion contains all possible properties
// and values from [CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown],
// [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type CallAnalyzedWebhookEventDataPayloadCostUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant
	// [CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown].
	Breakdown []CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown `json:"breakdown"`
	// This field is from variant
	// [CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown].
	Currency string `json:"currency"`
	// This field is from variant
	// [CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown].
	Total string `json:"total"`
	JSON  struct {
		OfString  respjson.Field
		Breakdown respjson.Field
		Currency  respjson.Field
		Total     respjson.Field
		raw       string
	} `json:"-"`
}

func (u CallAnalyzedWebhookEventDataPayloadCostUnion) AsCallCostBreakdown() (v CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CallAnalyzedWebhookEventDataPayloadCostUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CallAnalyzedWebhookEventDataPayloadCostUnion) RawJSON() string { return u.JSON.raw }

func (r *CallAnalyzedWebhookEventDataPayloadCostUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The itemized cost of the call.
type CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown struct {
	// Cost lines grouped by product.
	Breakdown []CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown `json:"breakdown"`
	// The currency of the cost amounts.
	Currency string `json:"currency"`
	// The total cost of the call, summed across every product in the breakdown.
	Total string `json:"total"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Breakdown   respjson.Field
		Currency    respjson.Field
		Total       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown) RawJSON() string { return r.JSON.raw }
func (r *CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown struct {
	// Total cost for this product across the call, in the currency given by
	// `cost.currency`.
	Cost string `json:"cost"`
	// The Telnyx product the cost line belongs to (for example `ai-voice-assistant`,
	// `inference`, `callcontrol-cdrs`, `siptrunking-cdrs`, `recording-cdrs`).
	Product string `json:"product"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cost        respjson.Field
		Product     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown) RawJSON() string {
	return r.JSON.raw
}
func (r *CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnalyzedWebhookEventDataPayloadRecording struct {
	// Unique identifier of the recording.
	ID string `json:"id"`
	// The recording channel configuration.
	Channels string `json:"channels"`
	// Download URL per format. URLs are pre-signed and expire.
	DownloadURLs CallAnalyzedWebhookEventDataPayloadRecordingsDownloadURLs `json:"download_urls"`
	// ISO 8601 datetime of when the recording ended.
	EndTime time.Time `json:"end_time" format:"date-time"`
	// The recording file format.
	Format string `json:"format"`
	// ISO 8601 datetime of when the recording started.
	StartTime time.Time `json:"start_time" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Channels     respjson.Field
		DownloadURLs respjson.Field
		EndTime      respjson.Field
		Format       respjson.Field
		StartTime    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayloadRecording) RawJSON() string { return r.JSON.raw }
func (r *CallAnalyzedWebhookEventDataPayloadRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Download URL per format. URLs are pre-signed and expire.
type CallAnalyzedWebhookEventDataPayloadRecordingsDownloadURLs struct {
	// Pre-signed URL for the mp3 recording file.
	MP3 string `json:"mp3"`
	// Pre-signed URL for the wav recording file.
	Wav string `json:"wav"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MP3         respjson.Field
		Wav         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnalyzedWebhookEventDataPayloadRecordingsDownloadURLs) RawJSON() string {
	return r.JSON.raw
}
func (r *CallAnalyzedWebhookEventDataPayloadRecordingsDownloadURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallAnsweredWebhookEvent struct {
	Data CallAnswered `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallAnsweredWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallAnsweredWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallBridgedWebhookEvent struct {
	Data CallBridged `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallBridgedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallBridgedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationCreatedWebhookEvent struct {
	// A conversation has been created for the call. Use the conversation ID to
	// correlate subsequent conversation events.
	Data CallConversationCreatedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationCreatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallConversationCreatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A conversation has been created for the call. Use the conversation ID to
// correlate subsequent conversation events.
type CallConversationCreatedWebhookEventData struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// Timestamp when the event was created in the system.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The type of event being delivered.
	//
	// Any of "call.conversation.created".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                      `json:"occurred_at" format:"date-time"`
	Payload    CallConversationCreatedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationCreatedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallConversationCreatedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationCreatedWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call leg.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session (group of related call legs).
	CallSessionID string `json:"call_session_id"`
	// The type of calling party connection.
	//
	// Any of "pstn", "sip".
	CallingPartyType string `json:"calling_party_type"`
	// Base64-encoded state received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Unique identifier of the conversation created for this call.
	ConversationID string `json:"conversation_id" format:"uuid"`
	// The caller's number or identifier.
	From string `json:"from"`
	// The callee's number or SIP address.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID    respjson.Field
		CallLegID        respjson.Field
		CallSessionID    respjson.Field
		CallingPartyType respjson.Field
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		ConversationID   respjson.Field
		From             respjson.Field
		To               respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationCreatedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallConversationCreatedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationEndedWebhookEvent struct {
	Data CallConversationEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallConversationEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationInsightsGeneratedWebhookEvent struct {
	Data CallConversationInsightsGenerated `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationInsightsGeneratedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallConversationInsightsGeneratedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationMessagesAddedWebhookEvent struct {
	// Sent once per conversation turn with the messages added since the previous one,
	// when the AI assistant has `telephony_settings.send_conversation_message_events`
	// enabled. A lighter alternative to `call.ai_gather.message_history_updated`,
	// which carries the full history each time.
	Data CallConversationMessagesAddedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationMessagesAddedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallConversationMessagesAddedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent once per conversation turn with the messages added since the previous one,
// when the AI assistant has `telephony_settings.send_conversation_message_events`
// enabled. A lighter alternative to `call.ai_gather.message_history_updated`,
// which carries the full history each time.
type CallConversationMessagesAddedWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.conversation.messages_added".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                            `json:"occurred_at" format:"date-time"`
	Payload    CallConversationMessagesAddedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationMessagesAddedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallConversationMessagesAddedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationMessagesAddedWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Telnyx connection ID used in the call.
	ConnectionID string `json:"connection_id"`
	// ID of the AI assistant conversation. The same ID is sent in
	// `call.conversation.created` and `call.conversation.ended`.
	ConversationID string `json:"conversation_id" format:"uuid"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// The messages added to the conversation since the previous
	// `call.conversation.messages_added` webhook, in order. The webhook is only sent
	// when data retention is enabled for the assistant.
	Messages []CallConversationMessagesAddedWebhookEventDataPayloadMessage `json:"messages"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID  respjson.Field
		CallLegID      respjson.Field
		CallSessionID  respjson.Field
		ClientState    respjson.Field
		ConnectionID   respjson.Field
		ConversationID respjson.Field
		From           respjson.Field
		Messages       respjson.Field
		To             respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationMessagesAddedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallConversationMessagesAddedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationMessagesAddedWebhookEventDataPayloadMessage struct {
	// The text of the message. Absent on an assistant message that only calls tools.
	Content string `json:"content"`
	// Per-message details such as the speech-to-text model or latency measurements.
	// Informational: its keys are not a stable contract.
	Metadata map[string]any `json:"metadata"`
	// The author of the message.
	//
	// Any of "user", "assistant", "tool".
	Role string `json:"role"`
	// The `id` of the tool call this message answers. Only present on `tool` messages.
	ToolCallID string `json:"tool_call_id"`
	// Tools the assistant called. Only present on `assistant` messages that call
	// tools.
	ToolCalls []CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCall `json:"tool_calls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Metadata    respjson.Field
		Role        respjson.Field
		ToolCallID  respjson.Field
		ToolCalls   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationMessagesAddedWebhookEventDataPayloadMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *CallConversationMessagesAddedWebhookEventDataPayloadMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCall struct {
	// Identifier of the tool call, referenced by the matching tool result's
	// `tool_call_id`.
	ID       string                                                                        `json:"id"`
	Function CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCallsFunction `json:"function"`
	// The type of tool call.
	//
	// Any of "function".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Function    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCall) RawJSON() string {
	return r.JSON.raw
}
func (r *CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCallsFunction struct {
	// The arguments passed to the tool, as a JSON-encoded string.
	Arguments string `json:"arguments"`
	// The name of the tool that was called.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Arguments   respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCallsFunction) RawJSON() string {
	return r.JSON.raw
}
func (r *CallConversationMessagesAddedWebhookEventDataPayloadMessagesToolCallsFunction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationStartFailedWebhookEvent struct {
	// The AI assistant requested for the call could not be started, so no conversation
	// was created. No `call.conversation.created` or `call.conversation.ended` is sent
	// for this attempt.
	Data CallConversationStartFailedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationStartFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallConversationStartFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The AI assistant requested for the call could not be started, so no conversation
// was created. No `call.conversation.created` or `call.conversation.ended` is sent
// for this attempt.
type CallConversationStartFailedWebhookEventData struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// Timestamp when the event was created in the system.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The type of event being delivered.
	//
	// Any of "call.conversation.start_failed".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                          `json:"occurred_at" format:"date-time"`
	Payload    CallConversationStartFailedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationStartFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallConversationStartFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallConversationStartFailedWebhookEventDataPayload struct {
	// Identifier of the AI assistant that failed to start.
	AssistantID string `json:"assistant_id"`
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call leg.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session (group of related call legs).
	CallSessionID string `json:"call_session_id"`
	// The type of calling party connection.
	//
	// Any of "pstn", "sip".
	CallingPartyType string `json:"calling_party_type"`
	// Base64-encoded state received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The caller's number or identifier.
	From string `json:"from"`
	// Why the conversation could not be started. `invalid_request`: the assistant
	// request was rejected, for example because the assistant ID does not exist.
	// `service_error`: the assistant could not be started because of an error on the
	// Telnyx side.
	//
	// Any of "invalid_request", "service_error".
	Reason string `json:"reason"`
	// The callee's number or SIP address.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssistantID      respjson.Field
		CallControlID    respjson.Field
		CallLegID        respjson.Field
		CallSessionID    respjson.Field
		CallingPartyType respjson.Field
		ClientState      respjson.Field
		ConnectionID     respjson.Field
		From             respjson.Field
		Reason           respjson.Field
		To               respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallConversationStartFailedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallConversationStartFailedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallCostWebhookEvent struct {
	Data CallCostWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallCostWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallCostWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallCostWebhookEventData struct {
	// Unique identifier of the event.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.cost".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                       `json:"occurred_at" format:"date-time"`
	Payload    CallCostWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallCostWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallCostWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallCostWebhookEventDataPayload struct {
	// The longest billed duration across all cost parts, in seconds.
	BilledDurationSecs int64 `json:"billed_duration_secs" api:"nullable"`
	// Identifies the billing group associated with the call.
	BillingGroupID string `json:"billing_group_id" api:"nullable"`
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command. Base64-encoded.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Breakdown of costs by call part.
	CostParts []CallCostWebhookEventDataPayloadCostPart `json:"cost_parts"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// The status of the cost calculation (`success` or `error`).
	//
	// Any of "success", "error".
	Status string `json:"status"`
	// The total cost of the call.
	TotalCost string `json:"total_cost" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BilledDurationSecs respjson.Field
		BillingGroupID     respjson.Field
		CallControlID      respjson.Field
		CallLegID          respjson.Field
		CallSessionID      respjson.Field
		ClientState        respjson.Field
		ConnectionID       respjson.Field
		CostParts          respjson.Field
		OccurredAt         respjson.Field
		Status             respjson.Field
		TotalCost          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallCostWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallCostWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallCostWebhookEventDataPayloadCostPart struct {
	// The billed duration in seconds for this part of the call.
	BilledDurationSecs int64 `json:"billed_duration_secs"`
	// The product component this cost applies to. Values are determined by the billing
	// system (e.g. sip-trunking, call-control, call-recording). Not a fixed set — new
	// values may appear as products evolve.
	CallPart string `json:"call_part"`
	// The cost for this part of the call.
	Cost string `json:"cost"`
	// The currency of the cost.
	Currency string `json:"currency"`
	// The per-minute rate applied.
	Rate string `json:"rate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BilledDurationSecs respjson.Field
		CallPart           respjson.Field
		Cost               respjson.Field
		Currency           respjson.Field
		Rate               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallCostWebhookEventDataPayloadCostPart) RawJSON() string { return r.JSON.raw }
func (r *CallCostWebhookEventDataPayloadCostPart) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDeepfakeDetectionErrorWebhookEvent struct {
	Data CallDeepfakeDetectionErrorWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDeepfakeDetectionErrorWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallDeepfakeDetectionErrorWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDeepfakeDetectionErrorWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.deepfake_detection.error".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                         `json:"occurred_at" format:"date-time"`
	Payload    CallDeepfakeDetectionErrorWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDeepfakeDetectionErrorWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallDeepfakeDetectionErrorWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDeepfakeDetectionErrorWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id" format:"uuid"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id" format:"uuid"`
	// State received from a command.
	ClientState string `json:"client_state" api:"nullable"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// The error that occurred. 'detection_timeout' = no DFD response received,
	// 'rtp_timeout' = no RTP audio received, 'dfd_connection_error'/'dfd_stream_error'
	// = service connectivity issues.
	//
	// Any of "detection_timeout", "rtp_timeout", "dfd_connection_error",
	// "dfd_stream_error".
	ErrorMessage string `json:"error_message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		ErrorMessage  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDeepfakeDetectionErrorWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallDeepfakeDetectionErrorWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDeepfakeDetectionResultWebhookEvent struct {
	Data CallDeepfakeDetectionResultWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDeepfakeDetectionResultWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallDeepfakeDetectionResultWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDeepfakeDetectionResultWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.deepfake_detection.result".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                          `json:"occurred_at" format:"date-time"`
	Payload    CallDeepfakeDetectionResultWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDeepfakeDetectionResultWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallDeepfakeDetectionResultWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDeepfakeDetectionResultWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id" format:"uuid"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id" format:"uuid"`
	// State received from a command.
	ClientState string `json:"client_state" api:"nullable"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Percentage (0-100) indicating how consistently the model classified the audio
	// across frames. High consistency (>90%) means confident classification
	// throughout; low consistency suggests mixed signals. Null for silence_timeout.
	Consistency float64 `json:"consistency" api:"nullable"`
	// Detection outcome. 'real' = human voice, 'fake' = AI-generated voice,
	// 'silence_timeout' = no analyzable speech detected before timeout.
	//
	// Any of "real", "fake", "silence_timeout".
	Result string `json:"result"`
	// Probability that the audio is AI-generated, from 0.0 (likely real) to 1.0
	// (likely deepfake). Based on the model's aggregated confidence across analyzed
	// audio frames. Null for silence_timeout.
	Score float64 `json:"score" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		Consistency   respjson.Field
		Result        respjson.Field
		Score         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDeepfakeDetectionResultWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallDeepfakeDetectionResultWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallDtmfReceivedWebhookEvent struct {
	Data CallDtmfReceived `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallDtmfReceivedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallDtmfReceivedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallEnqueuedWebhookEvent struct {
	Data CallEnqueued `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallEnqueuedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallEnqueuedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallForkStartedWebhookEvent struct {
	Data CallForkStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallForkStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallForkStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallForkStoppedWebhookEvent struct {
	Data CallForkStopped `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallForkStoppedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallForkStoppedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallGatherEndedWebhookEvent struct {
	Data CallGatherEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGatherEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallGatherEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallHangupWebhookEvent struct {
	Data CallHangup `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHangupWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallHangupWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallHoldWebhookEvent struct {
	Data CallHoldWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHoldWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallHoldWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallHoldWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.hold".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                       `json:"occurred_at" format:"date-time"`
	Payload    CallHoldWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHoldWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallHoldWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallHoldWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallHoldWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallHoldWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallInitiatedWebhookEvent struct {
	Data CallInitiated `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInitiatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallInitiatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallLeftQueueWebhookEvent struct {
	Data CallLeftQueue `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallLeftQueueWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallLeftQueueWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachineDetectionEndedWebhookEvent struct {
	Data CallMachineDetectionEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachineDetectionEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallMachineDetectionEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachineGreetingEndedWebhookEvent struct {
	Data CallMachineGreetingEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachineGreetingEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallMachineGreetingEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumCallScreeningDetectedWebhookEvent struct {
	Data CallMachinePremiumCallScreeningDetectedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumCallScreeningDetectedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumCallScreeningDetectedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumCallScreeningDetectedWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.machine.premium.call_screening.detected".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                                      `json:"occurred_at" format:"date-time"`
	Payload    CallMachinePremiumCallScreeningDetectedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumCallScreeningDetectedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumCallScreeningDetectedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumCallScreeningDetectedWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Apple Call Screening detection result. Sent when an Apple Call Screening tone is
	// detected; Premium Answering Machine Detection is restarted on the screened call
	// afterwards.
	//
	// Any of "screening".
	Result string `json:"result"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		Result        respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumCallScreeningDetectedWebhookEventDataPayload) RawJSON() string {
	return r.JSON.raw
}
func (r *CallMachinePremiumCallScreeningDetectedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumDetectionEndedWebhookEvent struct {
	Data CallMachinePremiumDetectionEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumDetectionEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumDetectionEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumDetectionStartedWebhookEvent struct {
	Data CallMachinePremiumDetectionStartedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumDetectionStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumDetectionStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumDetectionStartedWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.machine.premium.detection.started".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                                                 `json:"occurred_at" format:"date-time"`
	Payload    CallMachinePremiumDetectionStartedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumDetectionStartedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumDetectionStartedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumDetectionStartedWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumDetectionStartedWebhookEventDataPayload) RawJSON() string {
	return r.JSON.raw
}
func (r *CallMachinePremiumDetectionStartedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallMachinePremiumGreetingEndedWebhookEvent struct {
	Data CallMachinePremiumGreetingEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallMachinePremiumGreetingEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallMachinePremiumGreetingEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPaymentCompletedWebhookEvent struct {
	Data CallPaymentCompletedWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPaymentCompletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallPaymentCompletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPaymentCompletedWebhookEventData struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.payment.completed".
	EventType string `json:"event_type"`
	// ISO 8601 datetime when the event occurred.
	OccurredAt time.Time                                   `json:"occurred_at" format:"date-time"`
	Payload    CallPaymentCompletedWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPaymentCompletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallPaymentCompletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPaymentCompletedWebhookEventDataPayload struct {
	// Masked bank account number with only the last two digits visible.
	BankAccountNumber string `json:"bank_account_number"`
	// Bank account type, when available.
	BankAccountType string `json:"bank_account_type"`
	// Bank routing number collected from the caller.
	BankRoutingNumber string `json:"bank_routing_number"`
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID unique to the call leg.
	CallLegID string `json:"call_leg_id"`
	// ID shared by related call legs in the same call session.
	CallSessionID string `json:"call_session_id"`
	// Charge identifier returned for a successful charge transaction.
	ChargeID string `json:"charge_id"`
	// Base64-encoded state received from the command.
	ClientState string `json:"client_state"`
	// Call Control App ID used in the call.
	ConnectionID string `json:"connection_id"`
	// Additional connector error information, when supplied by the processor.
	ConnectorError CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion `json:"connector_error"`
	// Card expiration date in MMYY format.
	ExpirationDate string `json:"expiration_date"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Error code returned by the payment connector or processor.
	PayErrorCode string `json:"pay_error_code"`
	// Masked card number with only the last four digits visible.
	PaymentCardNumber string `json:"payment_card_number"`
	// Billing postal code collected from the caller.
	PaymentCardPostalCode string `json:"payment_card_postal_code"`
	// Detected card type. Present only for the recognized card brands listed below.
	//
	// Any of "visa", "mastercard", "amex", "optima", "discover", "diners-club", "jcb",
	// "maestro", "enroute".
	PaymentCardType string `json:"payment_card_type"`
	// Payment confirmation code returned by the processor, when available.
	PaymentConfirmationCode string `json:"payment_confirmation_code"`
	// Name of the Pay connector used.
	PaymentConnector string `json:"payment_connector"`
	// Step-level or processor error associated with the final result.
	PaymentError string `json:"payment_error"`
	// Payment method being collected.
	//
	// Any of "credit-card", "ach-debit".
	PaymentMethod string `json:"payment_method"`
	// Final Pay session result.
	//
	// Any of "success", "payment-connector-error", "internal-error",
	// "too-many-failed-attempts", "cancelled".
	Result string `json:"result"`
	// Fully masked card security code.
	SecurityCode string `json:"security_code"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// Token identifier returned for a successful tokenize transaction.
	TokenID string `json:"token_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BankAccountNumber       respjson.Field
		BankAccountType         respjson.Field
		BankRoutingNumber       respjson.Field
		CallControlID           respjson.Field
		CallLegID               respjson.Field
		CallSessionID           respjson.Field
		ChargeID                respjson.Field
		ClientState             respjson.Field
		ConnectionID            respjson.Field
		ConnectorError          respjson.Field
		ExpirationDate          respjson.Field
		From                    respjson.Field
		PayErrorCode            respjson.Field
		PaymentCardNumber       respjson.Field
		PaymentCardPostalCode   respjson.Field
		PaymentCardType         respjson.Field
		PaymentConfirmationCode respjson.Field
		PaymentConnector        respjson.Field
		PaymentError            respjson.Field
		PaymentMethod           respjson.Field
		Result                  respjson.Field
		SecurityCode            respjson.Field
		To                      respjson.Field
		TokenID                 respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPaymentCompletedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallPaymentCompletedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion contains all
// possible properties and values from [string], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString
// OfCallPaymentCompletedWebhookEventDataPayloadConnectorErrorConnectorErrorDetail]
type CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfCallPaymentCompletedWebhookEventDataPayloadConnectorErrorConnectorErrorDetail any `json:",inline"`
	JSON                                                                            struct {
		OfString                                                                        respjson.Field
		OfCallPaymentCompletedWebhookEventDataPayloadConnectorErrorConnectorErrorDetail respjson.Field
		raw                                                                             string
	} `json:"-"`
}

func (u CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion) AsConnectorErrorDetails() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPaymentProgressWebhookEvent struct {
	Data CallPaymentProgressWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPaymentProgressWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallPaymentProgressWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPaymentProgressWebhookEventData struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.payment.progress".
	EventType string `json:"event_type"`
	// ISO 8601 datetime when the event occurred.
	OccurredAt time.Time                                  `json:"occurred_at" format:"date-time"`
	Payload    CallPaymentProgressWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPaymentProgressWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallPaymentProgressWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPaymentProgressWebhookEventDataPayload struct {
	// Current 1-based attempt number for the step.
	Attempt int64 `json:"attempt"`
	// Masked bank account number with only the last two digits visible.
	BankAccountNumber string `json:"bank_account_number"`
	// Bank account type, when available.
	BankAccountType string `json:"bank_account_type"`
	// Bank routing number collected from the caller.
	BankRoutingNumber string `json:"bank_routing_number"`
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID unique to the call leg.
	CallLegID string `json:"call_leg_id"`
	// ID shared by related call legs in the same call session.
	CallSessionID string `json:"call_session_id"`
	// Base64-encoded state received from the command.
	ClientState string `json:"client_state"`
	// Call Control App ID used in the call.
	ConnectionID string `json:"connection_id"`
	// Step-level error when payment collection fails.
	//
	// Any of "timeout", "invalid-card-number", "invalid-card-type", "invalid-date",
	// "invalid-security-code", "invalid-postal-code", "invalid-bank-routing-number",
	// "invalid-bank-account-number", "input-matching-failed".
	ErrorType string `json:"error_type"`
	// Card expiration date in MMYY format.
	ExpirationDate string `json:"expiration_date"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Masked card number with only the last four digits visible.
	PaymentCardNumber string `json:"payment_card_number"`
	// Billing postal code collected from the caller.
	PaymentCardPostalCode string `json:"payment_card_postal_code"`
	// Detected card type. Present only for the recognized card brands listed below.
	//
	// Any of "visa", "mastercard", "amex", "optima", "discover", "diners-club", "jcb",
	// "maestro", "enroute".
	PaymentCardType string `json:"payment_card_type"`
	// Name of the Pay connector used.
	PaymentConnector string `json:"payment_connector"`
	// Payment method being collected.
	//
	// Any of "credit-card", "ach-debit".
	PaymentMethod string `json:"payment_method"`
	// Status of the current payment step.
	//
	// Any of "completed", "failed", "processing".
	PaymentStatus string `json:"payment_status"`
	// Current payment collection or processing step.
	//
	// Any of "payment-card-number", "expiration-date", "postal-code", "security-code",
	// "bank-routing-number", "bank-account-number", "payment-processing".
	PaymentStep string `json:"payment_step"`
	// Fully masked card security code.
	SecurityCode string `json:"security_code"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt               respjson.Field
		BankAccountNumber     respjson.Field
		BankAccountType       respjson.Field
		BankRoutingNumber     respjson.Field
		CallControlID         respjson.Field
		CallLegID             respjson.Field
		CallSessionID         respjson.Field
		ClientState           respjson.Field
		ConnectionID          respjson.Field
		ErrorType             respjson.Field
		ExpirationDate        respjson.Field
		From                  respjson.Field
		PaymentCardNumber     respjson.Field
		PaymentCardPostalCode respjson.Field
		PaymentCardType       respjson.Field
		PaymentConnector      respjson.Field
		PaymentMethod         respjson.Field
		PaymentStatus         respjson.Field
		PaymentStep           respjson.Field
		SecurityCode          respjson.Field
		To                    respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPaymentProgressWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallPaymentProgressWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPlaybackEndedWebhookEvent struct {
	Data CallPlaybackEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPlaybackEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallPlaybackEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallPlaybackStartedWebhookEvent struct {
	Data CallPlaybackStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallPlaybackStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallPlaybackStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallRecordingErrorWebhookEvent struct {
	Data CallRecordingError `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingErrorWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingErrorWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallRecordingSavedWebhookEvent struct {
	Data CallRecordingSaved `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingSavedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingSavedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallRecordingTranscriptionSavedWebhookEvent struct {
	Data CallRecordingTranscriptionSaved `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallRecordingTranscriptionSavedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallRecordingTranscriptionSavedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallReferCompletedWebhookEvent struct {
	Data CallReferCompleted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferCompletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallReferCompletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallReferFailedWebhookEvent struct {
	Data CallReferFailed `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallReferFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallReferStartedWebhookEvent struct {
	Data CallReferStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReferStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallReferStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallSiprecFailedWebhookEvent struct {
	Data CallSiprecFailed `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallSiprecStartedWebhookEvent struct {
	Data CallSiprecStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallSiprecStoppedWebhookEvent struct {
	Data CallSiprecStopped `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSiprecStoppedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallSiprecStoppedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallSpeakEndedWebhookEvent struct {
	Data CallSpeakEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSpeakEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallSpeakEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallSpeakStartedWebhookEvent struct {
	Data CallSpeakStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallSpeakStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallSpeakStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallStreamingFailedWebhookEvent struct {
	Data CallStreamingFailed `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallStreamingStartedWebhookEvent struct {
	Data CallStreamingStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallStreamingStoppedWebhookEvent struct {
	Data CallStreamingStopped `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallStreamingStoppedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallStreamingStoppedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallUnholdWebhookEvent struct {
	Data CallUnholdWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallUnholdWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *CallUnholdWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallUnholdWebhookEventData struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered.
	//
	// Any of "call.unhold".
	EventType string `json:"event_type"`
	// ISO 8601 datetime of when the event occurred.
	OccurredAt time.Time                         `json:"occurred_at" format:"date-time"`
	Payload    CallUnholdWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallUnholdWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *CallUnholdWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallUnholdWebhookEventDataPayload struct {
	// Call ID used to issue commands via Call Control API.
	CallControlID string `json:"call_control_id"`
	// ID that is unique to the call and can be used to correlate webhook events.
	CallLegID string `json:"call_leg_id"`
	// ID that is unique to the call session and can be used to correlate webhook
	// events. Call session is a group of related call legs that logically belong to
	// the same phone call, e.g. an inbound and outbound leg of a transferred call.
	CallSessionID string `json:"call_session_id"`
	// State received from a command.
	ClientState string `json:"client_state"`
	// Call Control App ID (formerly Telnyx connection ID) used in the call.
	ConnectionID string `json:"connection_id"`
	// Number or SIP URI placing the call.
	From string `json:"from"`
	// Destination number or SIP URI of the call.
	To string `json:"to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallControlID respjson.Field
		CallLegID     respjson.Field
		CallSessionID respjson.Field
		ClientState   respjson.Field
		ConnectionID  respjson.Field
		From          respjson.Field
		To            respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallUnholdWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *CallUnholdWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceCreatedWebhookEvent struct {
	Data ConferenceCreated `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceCreatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceCreatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceEndedWebhookEvent struct {
	Data ConferenceEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceParticipantJoinedWebhookEvent struct {
	Data ConferenceParticipantJoined `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantJoinedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantJoinedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceParticipantLeftWebhookEvent struct {
	Data ConferenceParticipantLeft `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantLeftWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantLeftWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceParticipantPlaybackEndedWebhookEvent struct {
	Data ConferenceParticipantPlaybackEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantPlaybackEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantPlaybackEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceParticipantPlaybackStartedWebhookEvent struct {
	Data ConferenceParticipantPlaybackStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantPlaybackStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantPlaybackStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceParticipantSpeakEndedWebhookEvent struct {
	Data ConferenceParticipantSpeakEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantSpeakEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantSpeakEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceParticipantSpeakStartedWebhookEvent struct {
	Data ConferenceParticipantSpeakStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceParticipantSpeakStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceParticipantSpeakStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferencePlaybackEndedWebhookEvent struct {
	Data ConferencePlaybackEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferencePlaybackEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferencePlaybackEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferencePlaybackStartedWebhookEvent struct {
	Data ConferencePlaybackStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferencePlaybackStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferencePlaybackStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceRecordingSavedWebhookEvent struct {
	Data ConferenceRecordingSaved `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceRecordingSavedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceRecordingSavedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceSpeakEndedWebhookEvent struct {
	Data ConferenceSpeakEnded `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceSpeakEndedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceSpeakEndedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ConferenceSpeakStartedWebhookEvent struct {
	Data ConferenceSpeakStarted `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConferenceSpeakStartedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ConferenceSpeakStartedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeliveryUpdateWebhookEvent struct {
	Data OutboundMessage                `json:"data"`
	Meta DeliveryUpdateWebhookEventMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeliveryUpdateWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *DeliveryUpdateWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeliveryUpdateWebhookEventMeta struct {
	// Number of attempts to deliver the webhook event.
	Attempt int64 `json:"attempt"`
	// The webhook URL the event was delivered to.
	DeliveredTo string `json:"delivered_to" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeliveryUpdateWebhookEventMeta) RawJSON() string { return r.JSON.raw }
func (r *DeliveryUpdateWebhookEventMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HostedNumberOrderEventWebhookEvent struct {
	Data HostedNumberOrderEventWebhookEventData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HostedNumberOrderEventWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *HostedNumberOrderEventWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HostedNumberOrderEventWebhookEventData struct {
	// Unique identifier for the event.
	ID string `json:"id" format:"uuid"`
	// The type of event being delivered. Internal transfer events are only emitted for
	// orders where the numbers are already active on another Telnyx account.
	//
	// Any of "messaging_hosted_numbers_orders.created",
	// "messaging_hosted_numbers_orders.updated",
	// "messaging_hosted_numbers_orders.deleted",
	// "messaging_hosted_numbers_orders.internal_transfer_detected",
	// "messaging_hosted_numbers_orders.internal_transfer_approval_requested",
	// "messaging_hosted_numbers_orders.internal_transfer_approved",
	// "messaging_hosted_numbers_orders.internal_transfer_rejected",
	// "messaging_hosted_numbers_orders.internal_transfer_auto_approved".
	EventType string `json:"event_type"`
	// ISO 8601 formatted date indicating when the event was generated.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// Payload delivered with every messaging*hosted_numbers_orders.\* event.
	// `approval_deadline` and `decision` are meaningful only for
	// `internal_transfer*\*` events.
	Payload HostedNumberOrderEventWebhookEventDataPayload `json:"payload"`
	// Identifies the type of the resource.
	//
	// Any of "event".
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HostedNumberOrderEventWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *HostedNumberOrderEventWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Payload delivered with every messaging*hosted_numbers_orders.\* event.
// `approval_deadline` and `decision` are meaningful only for
// `internal_transfer*\*` events.
type HostedNumberOrderEventWebhookEventDataPayload struct {
	// Unix timestamp (seconds) by which the losing organization must respond before
	// auto-approval. Populated on internal-transfer events once an approval window has
	// been issued.
	ApprovalDeadline int64 `json:"approval_deadline" api:"nullable"`
	// Approval decision for the internal transfer. Defaults to `pending` for
	// non-internal-transfer events.
	//
	// Any of "pending", "approved", "rejected".
	Decision string                                                `json:"decision"`
	Numbers  []HostedNumberOrderEventWebhookEventDataPayloadNumber `json:"numbers"`
	// The ID of the hosted number order.
	OrderID string `json:"order_id" format:"uuid"`
	// Current status of the order.
	//
	// Any of "pending", "provisioning", "successful", "failed", "deleted",
	// "carrier_rejected", "compliance_review_failed", "incomplete_documentation",
	// "incorrect_billing_information", "ineligible_carrier", "loa_file_invalid",
	// "loa_file_successful".
	OrderStatus string `json:"order_status"`
	// The messaging profile associated with the order.
	ProfileID string `json:"profile_id" format:"uuid"`
	// The organization that owns the order.
	UserID string `json:"user_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApprovalDeadline respjson.Field
		Decision         respjson.Field
		Numbers          respjson.Field
		OrderID          respjson.Field
		OrderStatus      respjson.Field
		ProfileID        respjson.Field
		UserID           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HostedNumberOrderEventWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *HostedNumberOrderEventWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HostedNumberOrderEventWebhookEventDataPayloadNumber struct {
	// Current status of this phone number within the order.
	//
	// Any of "deleted", "failed", "failed_activation", "failed_carrier_rejected",
	// "failed_ineligible_carrier", "failed_number_already_hosted",
	// "failed_number_not_found", "failed_ownership_verification", "failed_timeout",
	// "ownership_successful", "pending", "provisioning", "successful".
	Status string `json:"status"`
	// Phone number in +E.164 format.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HostedNumberOrderEventWebhookEventDataPayloadNumber) RawJSON() string { return r.JSON.raw }
func (r *HostedNumberOrderEventWebhookEventDataPayloadNumber) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InboundMessageWebhookEvent struct {
	Data MessagingInboundMessage `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundMessageWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *InboundMessageWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationExternalVerificationStatusChangedWebhookEvent struct {
	Data NumberReputationExternalVerificationStatusChangedWebhookEventData `json:"data" api:"required"`
	Meta NumberReputationExternalVerificationStatusChangedWebhookEventMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationExternalVerificationStatusChangedWebhookEvent) RawJSON() string {
	return r.JSON.raw
}
func (r *NumberReputationExternalVerificationStatusChangedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationExternalVerificationStatusChangedWebhookEventData struct {
	// Identifies the event; the same id is reused if the event is redelivered.
	ID string `json:"id" api:"required" format:"uuid"`
	// Any of "number_reputation.external_verification.status_changed".
	EventType  string                                                                   `json:"event_type" api:"required"`
	OccurredAt time.Time                                                                `json:"occurred_at" api:"required" format:"date-time"`
	Payload    NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload `json:"payload" api:"required"`
	// Any of "event".
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationExternalVerificationStatusChangedWebhookEventData) RawJSON() string {
	return r.JSON.raw
}
func (r *NumberReputationExternalVerificationStatusChangedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload struct {
	EnterpriseID string `json:"enterprise_id" api:"required" format:"uuid"`
	// Any of "reputation_external_verification".
	RecordType string `json:"record_type" api:"required"`
	// When the review decision was made. Always set: this event is only sent after a
	// review.
	ReviewedAt time.Time `json:"reviewed_at" api:"required" format:"date-time"`
	// The review outcome. `pending` is never delivered: the event is sent only once
	// the proof is reviewed.
	//
	// Any of "approved", "rejected".
	Status string `json:"status" api:"required"`
	// Set only when `status` is `rejected`.
	RejectionReason string `json:"rejection_reason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EnterpriseID    respjson.Field
		RecordType      respjson.Field
		ReviewedAt      respjson.Field
		Status          respjson.Field
		RejectionReason respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload) RawJSON() string {
	return r.JSON.raw
}
func (r *NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationExternalVerificationStatusChangedWebhookEventMeta struct {
	Attempt     int64  `json:"attempt" api:"required"`
	DeliveredTo string `json:"delivered_to" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationExternalVerificationStatusChangedWebhookEventMeta) RawJSON() string {
	return r.JSON.raw
}
func (r *NumberReputationExternalVerificationStatusChangedWebhookEventMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberFlaggedWebhookEvent struct {
	Data NumberReputationNumberFlaggedWebhookEventData `json:"data" api:"required"`
	Meta NumberReputationNumberFlaggedWebhookEventMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberFlaggedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberFlaggedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberFlaggedWebhookEventData struct {
	// Identifies the event; the same id is reused if the event is redelivered.
	ID string `json:"id" api:"required" format:"uuid"`
	// Any of "number_reputation.number.flagged".
	EventType  string                                               `json:"event_type" api:"required"`
	OccurredAt time.Time                                            `json:"occurred_at" api:"required" format:"date-time"`
	Payload    NumberReputationNumberFlaggedWebhookEventDataPayload `json:"payload" api:"required"`
	// Any of "event".
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberFlaggedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberFlaggedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberFlaggedWebhookEventDataPayload struct {
	// Confirm ownership before this time or the number is removed (carrier change) or
	// flagged (re-verification).
	ConfirmBy    time.Time `json:"confirm_by" api:"required" format:"date-time"`
	EnterpriseID string    `json:"enterprise_id" api:"required" format:"uuid"`
	// `carrier_changed`: the number moved to a different carrier.
	// `reverification_due`: the periodic ownership re-verification is due.
	//
	// Any of "carrier_changed", "reverification_due".
	FlagReason string `json:"flag_reason" api:"required"`
	// Any of "pending_confirmation".
	OwnershipStatus string `json:"ownership_status" api:"required"`
	PhoneNumber     string `json:"phone_number" api:"required"`
	// Any of "reputation_phone_number".
	RecordType string `json:"record_type" api:"required"`
	// Where the phone number is hosted. `telnyx`: in your Telnyx inventory.
	// `external`: a number you own that is hosted with another provider.
	//
	// Any of "telnyx", "external".
	Source ReputationNumberSource `json:"source" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfirmBy       respjson.Field
		EnterpriseID    respjson.Field
		FlagReason      respjson.Field
		OwnershipStatus respjson.Field
		PhoneNumber     respjson.Field
		RecordType      respjson.Field
		Source          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberFlaggedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberFlaggedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberFlaggedWebhookEventMeta struct {
	Attempt     int64  `json:"attempt" api:"required"`
	DeliveredTo string `json:"delivered_to" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberFlaggedWebhookEventMeta) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberFlaggedWebhookEventMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberRemovedWebhookEvent struct {
	Data NumberReputationNumberRemovedWebhookEventData `json:"data" api:"required"`
	Meta NumberReputationNumberRemovedWebhookEventMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberRemovedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberRemovedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberRemovedWebhookEventData struct {
	// Identifies the event; the same id is reused if the event is redelivered.
	ID string `json:"id" api:"required" format:"uuid"`
	// Any of "number_reputation.number.removed".
	EventType  string                                               `json:"event_type" api:"required"`
	OccurredAt time.Time                                            `json:"occurred_at" api:"required" format:"date-time"`
	Payload    NumberReputationNumberRemovedWebhookEventDataPayload `json:"payload" api:"required"`
	// Any of "event".
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberRemovedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberRemovedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberRemovedWebhookEventDataPayload struct {
	EnterpriseID string `json:"enterprise_id" api:"required" format:"uuid"`
	// Any of "removed".
	OwnershipStatus string `json:"ownership_status" api:"required"`
	PhoneNumber     string `json:"phone_number" api:"required"`
	// Any of "reputation_phone_number".
	RecordType string `json:"record_type" api:"required"`
	// `ported_away`: you confirmed you no longer own it after a carrier change.
	// `unconfirmed_ownership`: the confirmation deadline passed. `reassigned`: the
	// number was reported as permanently disconnected. `customer_reported`: you
	// reported that you no longer own it. Removing a number yourself with `DELETE`
	// sends no event.
	//
	// Any of "ported_away", "unconfirmed_ownership", "reassigned",
	// "customer_reported".
	RemovalReason string    `json:"removal_reason" api:"required"`
	RemovedAt     time.Time `json:"removed_at" api:"required" format:"date-time"`
	// Where the phone number is hosted. `telnyx`: in your Telnyx inventory.
	// `external`: a number you own that is hosted with another provider.
	//
	// Any of "telnyx", "external".
	Source ReputationNumberSource `json:"source" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EnterpriseID    respjson.Field
		OwnershipStatus respjson.Field
		PhoneNumber     respjson.Field
		RecordType      respjson.Field
		RemovalReason   respjson.Field
		RemovedAt       respjson.Field
		Source          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberRemovedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberRemovedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberReputationNumberRemovedWebhookEventMeta struct {
	Attempt     int64  `json:"attempt" api:"required"`
	DeliveredTo string `json:"delivered_to" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberReputationNumberRemovedWebhookEventMeta) RawJSON() string { return r.JSON.raw }
func (r *NumberReputationNumberRemovedWebhookEventMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecordingDeletedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID   string                           `json:"id" api:"required"`
	Data RecordingDeletedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "recording.deleted".
	Event RecordingDeletedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingDeletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *RecordingDeletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecordingDeletedWebhookEventData struct {
	// When the recording became due for deletion.
	DeleteAfter time.Time `json:"delete_after" api:"required" format:"date-time"`
	// When the deletion completed.
	DeletedAt time.Time          `json:"deleted_at" api:"required" format:"date-time"`
	Reason    constant.Retention `json:"reason" default:"retention"`
	SessionID string             `json:"session_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeleteAfter respjson.Field
		DeletedAt   respjson.Field
		Reason      respjson.Field
		SessionID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingDeletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *RecordingDeletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type RecordingDeletedWebhookEventEvent string

const (
	RecordingDeletedWebhookEventEventRecordingDeleted RecordingDeletedWebhookEventEvent = "recording.deleted"
)

type RecordingDeletionFailedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID   string                                  `json:"id" api:"required"`
	Data RecordingDeletionFailedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "recording.deletion_failed".
	Event RecordingDeletionFailedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingDeletionFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *RecordingDeletionFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecordingDeletionFailedWebhookEventData struct {
	// When the recording became due for deletion.
	DeleteAfter time.Time `json:"delete_after" api:"required" format:"date-time"`
	// Any of "provider_error_4xx", "provider_error_5xx", "provider_error_network",
	// "provider_deletion_unsupported", "storage_access_denied", "storage_unavailable",
	// "storage_not_configured", "recording_lookup_unavailable", "export_pending",
	// "object_changed", "unexpected_object_key", "service_destination_unsupported".
	FailureReason string             `json:"failure_reason" api:"required"`
	Reason        constant.Retention `json:"reason" default:"retention"`
	SessionID     string             `json:"session_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeleteAfter   respjson.Field
		FailureReason respjson.Field
		Reason        respjson.Field
		SessionID     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingDeletionFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *RecordingDeletionFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type RecordingDeletionFailedWebhookEventEvent string

const (
	RecordingDeletionFailedWebhookEventEventRecordingDeletionFailed RecordingDeletionFailedWebhookEventEvent = "recording.deletion_failed"
)

type RecordingExportFailedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID   string                                `json:"id" api:"required"`
	Data RecordingExportFailedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "recording.export_failed".
	Event RecordingExportFailedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingExportFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *RecordingExportFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecordingExportFailedWebhookEventData struct {
	Bucket string `json:"bucket" api:"required"`
	Key    string `json:"key" api:"required"`
	// Any of "invalid_target", "invalid_media", "source_changed",
	// "source_unavailable", "too_large", "storage_unavailable", "object_conflict",
	// "verification_failed", "worker_lost", "internal_error".
	Reason    string         `json:"reason" api:"required"`
	Region    string         `json:"region" api:"required"`
	SessionID string         `json:"session_id" api:"required"`
	Type      constant.Video `json:"type" default:"video"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bucket      respjson.Field
		Key         respjson.Field
		Reason      respjson.Field
		Region      respjson.Field
		SessionID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingExportFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *RecordingExportFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type RecordingExportFailedWebhookEventEvent string

const (
	RecordingExportFailedWebhookEventEventRecordingExportFailed RecordingExportFailedWebhookEventEvent = "recording.export_failed"
)

type RecordingExportedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID   string                            `json:"id" api:"required"`
	Data RecordingExportedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "recording.exported".
	Event RecordingExportedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingExportedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *RecordingExportedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RecordingExportedWebhookEventData struct {
	Bucket    string         `json:"bucket" api:"required"`
	Bytes     int64          `json:"bytes" api:"required"`
	Key       string         `json:"key" api:"required"`
	Region    string         `json:"region" api:"required"`
	SessionID string         `json:"session_id" api:"required"`
	Sha256    string         `json:"sha256" api:"required"`
	Type      constant.Video `json:"type" default:"video"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bucket      respjson.Field
		Bytes       respjson.Field
		Key         respjson.Field
		Region      respjson.Field
		SessionID   respjson.Field
		Sha256      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RecordingExportedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *RecordingExportedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type RecordingExportedWebhookEventEvent string

const (
	RecordingExportedWebhookEventEventRecordingExported RecordingExportedWebhookEventEvent = "recording.exported"
)

type ReplacedLinkClickWebhookEvent struct {
	Data ReplacedLinkClick `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReplacedLinkClickWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ReplacedLinkClickWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SessionStatusChangedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID string `json:"id" api:"required"`
	// Status transition details.
	Data SessionStatusChangedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "session.status_changed".
	Event SessionStatusChangedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionStatusChangedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *SessionStatusChangedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status transition details.
type SessionStatusChangedWebhookEventData struct {
	// Whether the session is recording at this lifecycle edge.
	Recording bool `json:"recording" api:"required"`
	// The meeting session this event belongs to.
	SessionID string `json:"session_id" api:"required"`
	// The new session status.
	Status string `json:"status" api:"required"`
	// Additional detail about the status (for example `cancelled`), or null.
	StatusDetail string `json:"status_detail" api:"required"`
	// Previous lifecycle status, when supplied.
	//
	// Any of "scheduled", "joining", "waiting_for_admission", "active", "leaving",
	// "ended", "failed", "admission_denied".
	PreviousStatus string `json:"previous_status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Recording      respjson.Field
		SessionID      respjson.Field
		Status         respjson.Field
		StatusDetail   respjson.Field
		PreviousStatus respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionStatusChangedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *SessionStatusChangedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type SessionStatusChangedWebhookEventEvent string

const (
	SessionStatusChangedWebhookEventEventSessionStatusChanged SessionStatusChangedWebhookEventEvent = "session.status_changed"
)

type TranscriptCompletedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID string `json:"id" api:"required"`
	// Finalized transcript details.
	Data TranscriptCompletedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "transcript.completed".
	Event TranscriptCompletedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptCompletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *TranscriptCompletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Finalized transcript details.
type TranscriptCompletedWebhookEventData struct {
	// Session end time, or null when unavailable.
	EndedAt time.Time `json:"ended_at" api:"required" format:"date-time"`
	// Last transcript segment sequence number, or null for an empty transcript.
	LastSeq int64 `json:"last_seq" api:"required"`
	// Number of transcript segments observed during finalization.
	SegmentCount int64 `json:"segment_count" api:"required"`
	// The meeting session this event belongs to.
	SessionID string `json:"session_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndedAt      respjson.Field
		LastSeq      respjson.Field
		SegmentCount respjson.Field
		SessionID    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptCompletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *TranscriptCompletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type TranscriptCompletedWebhookEventEvent string

const (
	TranscriptCompletedWebhookEventEventTranscriptCompleted TranscriptCompletedWebhookEventEvent = "transcript.completed"
)

type TranscriptDeletedWebhookEvent struct {
	// Unique event id; deduplicate deliveries on it.
	ID   string                            `json:"id" api:"required"`
	Data TranscriptDeletedWebhookEventData `json:"data" api:"required"`
	// Event type.
	//
	// Any of "transcript.deleted".
	Event TranscriptDeletedWebhookEventEvent `json:"event" api:"required"`
	// When the event occurred.
	OccurredAt time.Time `json:"occurred_at" api:"required" format:"date-time"`
	// Envelope version.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Data        respjson.Field
		Event       respjson.Field
		OccurredAt  respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptDeletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *TranscriptDeletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TranscriptDeletedWebhookEventData struct {
	// When the transcript was deleted.
	DeletedAt time.Time `json:"deleted_at" api:"required" format:"date-time"`
	// Transcript segments removed.
	SegmentCount int64  `json:"segment_count" api:"required"`
	SessionID    string `json:"session_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeletedAt    respjson.Field
		SegmentCount respjson.Field
		SessionID    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptDeletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *TranscriptDeletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event type.
type TranscriptDeletedWebhookEventEvent string

const (
	TranscriptDeletedWebhookEventEventTranscriptDeleted TranscriptDeletedWebhookEventEvent = "transcript.deleted"
)

type TranscriptionWebhookEvent struct {
	Data Transcription `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappWabaAddedWebhookEvent struct {
	Data WhatsappWabaAddedWebhookEventData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappWabaAddedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *WhatsappWabaAddedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappWabaAddedWebhookEventData struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Any of "whatsapp.waba_added".
	EventType  string                                   `json:"event_type" api:"required"`
	OccurredAt time.Time                                `json:"occurred_at" api:"required" format:"date-time"`
	Payload    WhatsappWabaAddedWebhookEventDataPayload `json:"payload" api:"required"`
	// Any of "event".
	RecordType string `json:"record_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		EventType   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		RecordType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappWabaAddedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *WhatsappWabaAddedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappWabaAddedWebhookEventDataPayload struct {
	// Signup session ID.
	EventID string `json:"event_id" api:"required"`
	// Any of "waba_account_added".
	RecordType string `json:"record_type" api:"required"`
	// Signup session outcome.
	//
	// Any of "SUCCESS", "FAILURE".
	Status string `json:"status" api:"required"`
	// Meta WhatsApp Business Account identifier.
	WabaID string `json:"waba_id" api:"required"`
	// Errors recorded during provisioning.
	Errors []string `json:"errors"`
	// ID of the hosted signup URL that produced the session. Omitted for sessions not
	// started from a hosted signup URL.
	HostedSignupID string `json:"hosted_signup_id"`
	// Phone numbers found on the WABA. Omitted for standard sessions started with a
	// phone_number_id, and for sessions that fail before Telnyx fetches the numbers.
	PhoneNumbers []string `json:"phone_numbers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventID        respjson.Field
		RecordType     respjson.Field
		Status         respjson.Field
		WabaID         respjson.Field
		Errors         respjson.Field
		HostedSignupID respjson.Field
		PhoneNumbers   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappWabaAddedWebhookEventDataPayload) RawJSON() string { return r.JSON.raw }
func (r *WhatsappWabaAddedWebhookEventDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnion contains all possible properties and values from
// [CallAIGatherEndedWebhookEvent],
// [CallAIGatherMessageHistoryUpdatedWebhookEvent],
// [CallAIGatherPartialResultsWebhookEvent], [ArtifactCompletedWebhookEvent],
// [ArtifactFailedWebhookEvent], [CallAnalyzedWebhookEvent],
// [CallAnsweredWebhookEvent], [CallBridgedWebhookEvent],
// [CallConversationCreatedWebhookEvent], [CallConversationEndedWebhookEvent],
// [CallConversationInsightsGeneratedWebhookEvent],
// [CallConversationMessagesAddedWebhookEvent],
// [CallConversationStartFailedWebhookEvent], [CallCostWebhookEvent],
// [CallDeepfakeDetectionErrorWebhookEvent],
// [CallDeepfakeDetectionResultWebhookEvent], [CallDtmfReceivedWebhookEvent],
// [CallEnqueuedWebhookEvent], [CallForkStartedWebhookEvent],
// [CallForkStoppedWebhookEvent], [CallGatherEndedWebhookEvent],
// [CallHangupWebhookEvent], [CallHoldWebhookEvent], [CallInitiatedWebhookEvent],
// [CallLeftQueueWebhookEvent], [CallMachineDetectionEndedWebhookEvent],
// [CallMachineGreetingEndedWebhookEvent],
// [CallMachinePremiumCallScreeningDetectedWebhookEvent],
// [CallMachinePremiumDetectionEndedWebhookEvent],
// [CallMachinePremiumDetectionStartedWebhookEvent],
// [CallMachinePremiumGreetingEndedWebhookEvent],
// [CallPaymentCompletedWebhookEvent], [CallPaymentProgressWebhookEvent],
// [CallPlaybackEndedWebhookEvent], [CallPlaybackStartedWebhookEvent],
// [CallRecordingErrorWebhookEvent], [CallRecordingSavedWebhookEvent],
// [CallRecordingTranscriptionSavedWebhookEvent], [CallReferCompletedWebhookEvent],
// [CallReferFailedWebhookEvent], [CallReferStartedWebhookEvent],
// [CallSiprecFailedWebhookEvent], [CallSiprecStartedWebhookEvent],
// [CallSiprecStoppedWebhookEvent], [CallSpeakEndedWebhookEvent],
// [CallSpeakStartedWebhookEvent], [CallStreamingFailedWebhookEvent],
// [CallStreamingStartedWebhookEvent], [CallStreamingStoppedWebhookEvent],
// [CallUnholdWebhookEvent], [CampaignStatusUpdate],
// [ConferenceCreatedWebhookEvent], [ConferenceEndedWebhookEvent],
// [ConferenceFloorChanged], [ConferenceParticipantJoinedWebhookEvent],
// [ConferenceParticipantLeftWebhookEvent],
// [ConferenceParticipantPlaybackEndedWebhookEvent],
// [ConferenceParticipantPlaybackStartedWebhookEvent],
// [ConferenceParticipantSpeakEndedWebhookEvent],
// [ConferenceParticipantSpeakStartedWebhookEvent],
// [ConferencePlaybackEndedWebhookEvent], [ConferencePlaybackStartedWebhookEvent],
// [ConferenceRecordingSavedWebhookEvent], [ConferenceSpeakEndedWebhookEvent],
// [ConferenceSpeakStartedWebhookEvent], [DeliveryUpdateWebhookEvent],
// [FaxDelivered], [FaxFailed], [FaxMediaProcessed], [FaxQueued],
// [FaxSendingStarted], [HostedNumberOrderEventWebhookEvent],
// [InboundMessageWebhookEvent], [NumberOrderStatusUpdate],
// [NumberReputationExternalVerificationStatusChangedWebhookEvent],
// [NumberReputationNumberFlaggedWebhookEvent],
// [NumberReputationNumberRemovedWebhookEvent], [RecordingDeletedWebhookEvent],
// [RecordingDeletionFailedWebhookEvent], [RecordingExportFailedWebhookEvent],
// [RecordingExportedWebhookEvent], [ReplacedLinkClickWebhookEvent],
// [SessionStatusChangedWebhookEvent], [TranscriptCompletedWebhookEvent],
// [TranscriptDeletedWebhookEvent], [TranscriptionWebhookEvent],
// [WhatsappAccountUpdate], [WhatsappMessageEcho], [WhatsappWabaAddedWebhookEvent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type UnsafeUnwrapWebhookEventUnion struct {
	// This field is a union of [CallAIGatherEnded],
	// [CallAIGatherMessageHistoryUpdated], [CallAIGatherPartialResults],
	// [ArtifactCompletedWebhookEventData], [ArtifactFailedWebhookEventData],
	// [CallAnalyzedWebhookEventData], [CallAnswered], [CallBridged],
	// [CallConversationCreatedWebhookEventData], [CallConversationEnded],
	// [CallConversationInsightsGenerated],
	// [CallConversationMessagesAddedWebhookEventData],
	// [CallConversationStartFailedWebhookEventData], [CallCostWebhookEventData],
	// [CallDeepfakeDetectionErrorWebhookEventData],
	// [CallDeepfakeDetectionResultWebhookEventData], [CallDtmfReceived],
	// [CallEnqueued], [CallForkStarted], [CallForkStopped], [CallGatherEnded],
	// [CallHangup], [CallHoldWebhookEventData], [CallInitiated], [CallLeftQueue],
	// [CallMachineDetectionEnded], [CallMachineGreetingEnded],
	// [CallMachinePremiumCallScreeningDetectedWebhookEventData],
	// [CallMachinePremiumDetectionEnded],
	// [CallMachinePremiumDetectionStartedWebhookEventData],
	// [CallMachinePremiumGreetingEnded], [CallPaymentCompletedWebhookEventData],
	// [CallPaymentProgressWebhookEventData], [CallPlaybackEnded],
	// [CallPlaybackStarted], [CallRecordingError], [CallRecordingSaved],
	// [CallRecordingTranscriptionSaved], [CallReferCompleted], [CallReferFailed],
	// [CallReferStarted], [CallSiprecFailed], [CallSiprecStarted],
	// [CallSiprecStopped], [CallSpeakEnded], [CallSpeakStarted],
	// [CallStreamingFailed], [CallStreamingStarted], [CallStreamingStopped],
	// [CallUnholdWebhookEventData], [ConferenceCreated], [ConferenceEnded],
	// [ConferenceParticipantJoined], [ConferenceParticipantLeft],
	// [ConferenceParticipantPlaybackEnded], [ConferenceParticipantPlaybackStarted],
	// [ConferenceParticipantSpeakEnded], [ConferenceParticipantSpeakStarted],
	// [ConferencePlaybackEnded], [ConferencePlaybackStarted],
	// [ConferenceRecordingSaved], [ConferenceSpeakEnded], [ConferenceSpeakStarted],
	// [OutboundMessage], [FaxDeliveredData], [FaxFailedData], [FaxMediaProcessedData],
	// [FaxQueuedData], [FaxSendingStartedData],
	// [HostedNumberOrderEventWebhookEventData], [MessagingInboundMessage],
	// [NumberOrderStatusUpdateData],
	// [NumberReputationExternalVerificationStatusChangedWebhookEventData],
	// [NumberReputationNumberFlaggedWebhookEventData],
	// [NumberReputationNumberRemovedWebhookEventData],
	// [RecordingDeletedWebhookEventData], [RecordingDeletionFailedWebhookEventData],
	// [RecordingExportFailedWebhookEventData], [RecordingExportedWebhookEventData],
	// [ReplacedLinkClick], [SessionStatusChangedWebhookEventData],
	// [TranscriptCompletedWebhookEventData], [TranscriptDeletedWebhookEventData],
	// [Transcription], [WhatsappAccountUpdateData], [WhatsappMessageEchoData],
	// [WhatsappWabaAddedWebhookEventData]
	Data       UnsafeUnwrapWebhookEventUnionData `json:"data"`
	ID         string                            `json:"id"`
	Event      string                            `json:"event"`
	OccurredAt time.Time                         `json:"occurred_at"`
	Version    string                            `json:"version"`
	// This field is from variant [CampaignStatusUpdate].
	BrandID string `json:"brandId"`
	// This field is from variant [CampaignStatusUpdate].
	CampaignID string `json:"campaignId"`
	// This field is from variant [CampaignStatusUpdate].
	CreateDate string `json:"createDate"`
	// This field is from variant [CampaignStatusUpdate].
	CspID string `json:"cspId"`
	// This field is from variant [CampaignStatusUpdate].
	Description string `json:"description"`
	// This field is from variant [CampaignStatusUpdate].
	IsTMobileRegistered bool `json:"isTMobileRegistered"`
	// This field is from variant [CampaignStatusUpdate].
	Status CampaignStatusUpdateStatus `json:"status"`
	// This field is from variant [CampaignStatusUpdate].
	Type CampaignStatusUpdateType `json:"type"`
	// This field is from variant [ConferenceFloorChanged].
	EventType ConferenceFloorChangedEventType `json:"event_type"`
	// This field is from variant [ConferenceFloorChanged].
	Payload ConferenceFloorChangedPayload `json:"payload"`
	// This field is from variant [ConferenceFloorChanged].
	RecordType ConferenceFloorChangedRecordType `json:"record_type"`
	// This field is a union of [DeliveryUpdateWebhookEventMeta], [FaxDeliveredMeta],
	// [FaxFailedMeta], [FaxMediaProcessedMeta], [FaxQueuedMeta],
	// [FaxSendingStartedMeta], [NumberOrderStatusUpdateMeta],
	// [NumberReputationExternalVerificationStatusChangedWebhookEventMeta],
	// [NumberReputationNumberFlaggedWebhookEventMeta],
	// [NumberReputationNumberRemovedWebhookEventMeta]
	Meta UnsafeUnwrapWebhookEventUnionMeta `json:"meta"`
	JSON struct {
		Data                respjson.Field
		ID                  respjson.Field
		Event               respjson.Field
		OccurredAt          respjson.Field
		Version             respjson.Field
		BrandID             respjson.Field
		CampaignID          respjson.Field
		CreateDate          respjson.Field
		CspID               respjson.Field
		Description         respjson.Field
		IsTMobileRegistered respjson.Field
		Status              respjson.Field
		Type                respjson.Field
		EventType           respjson.Field
		Payload             respjson.Field
		RecordType          respjson.Field
		Meta                respjson.Field
		raw                 string
	} `json:"-"`
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallAIGatherEndedEvent() (v CallAIGatherEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallAIGatherMessageHistoryUpdatedEvent() (v CallAIGatherMessageHistoryUpdatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallAIGatherPartialResultsEvent() (v CallAIGatherPartialResultsWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsArtifactCompletedWebhookEvent() (v ArtifactCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsArtifactFailedWebhookEvent() (v ArtifactFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallAnalyzedEvent() (v CallAnalyzedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallAnsweredEvent() (v CallAnsweredWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallBridgedEvent() (v CallBridgedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallConversationCreatedEvent() (v CallConversationCreatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallConversationEndedEvent() (v CallConversationEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallConversationInsightsGeneratedEvent() (v CallConversationInsightsGeneratedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallConversationMessagesAddedEvent() (v CallConversationMessagesAddedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallConversationStartFailedEvent() (v CallConversationStartFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallCostEvent() (v CallCostWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallDeepfakeDetectionErrorEvent() (v CallDeepfakeDetectionErrorWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallDeepfakeDetectionResultEvent() (v CallDeepfakeDetectionResultWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallDtmfReceivedEvent() (v CallDtmfReceivedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallEnqueuedEvent() (v CallEnqueuedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallForkStartedEvent() (v CallForkStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallForkStoppedEvent() (v CallForkStoppedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallGatherEndedEvent() (v CallGatherEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallHangupEvent() (v CallHangupWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallHoldEvent() (v CallHoldWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallInitiatedEvent() (v CallInitiatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallLeftQueueEvent() (v CallLeftQueueWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallMachineDetectionEndedEvent() (v CallMachineDetectionEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallMachineGreetingEndedEvent() (v CallMachineGreetingEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallMachinePremiumCallScreeningDetectedEvent() (v CallMachinePremiumCallScreeningDetectedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallMachinePremiumDetectionEndedEvent() (v CallMachinePremiumDetectionEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallMachinePremiumDetectionStartedEvent() (v CallMachinePremiumDetectionStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallMachinePremiumGreetingEndedEvent() (v CallMachinePremiumGreetingEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallPaymentCompletedEvent() (v CallPaymentCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallPaymentProgressEvent() (v CallPaymentProgressWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallPlaybackEndedEvent() (v CallPlaybackEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallPlaybackStartedEvent() (v CallPlaybackStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallRecordingErrorEvent() (v CallRecordingErrorWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallRecordingSavedEvent() (v CallRecordingSavedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallRecordingTranscriptionSavedEvent() (v CallRecordingTranscriptionSavedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallReferCompletedEvent() (v CallReferCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallReferFailedEvent() (v CallReferFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallReferStartedEvent() (v CallReferStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsSiprecFailedEvent() (v CallSiprecFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsSiprecStartedEvent() (v CallSiprecStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsSiprecStoppedEvent() (v CallSiprecStoppedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallSpeakEndedEvent() (v CallSpeakEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallSpeakStartedEvent() (v CallSpeakStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsStreamingFailedEvent() (v CallStreamingFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsStreamingStartedEvent() (v CallStreamingStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsStreamingStoppedEvent() (v CallStreamingStoppedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCallUnholdEvent() (v CallUnholdWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsCampaignStatusUpdateEvent() (v CampaignStatusUpdate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceCreatedEvent() (v ConferenceCreatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceEndedEvent() (v ConferenceEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceFloorChanged() (v ConferenceFloorChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceParticipantJoinedEvent() (v ConferenceParticipantJoinedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceParticipantLeftEvent() (v ConferenceParticipantLeftWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceParticipantPlaybackEndedEvent() (v ConferenceParticipantPlaybackEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceParticipantPlaybackStartedEvent() (v ConferenceParticipantPlaybackStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceParticipantSpeakEndedEvent() (v ConferenceParticipantSpeakEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceParticipantSpeakStartedEvent() (v ConferenceParticipantSpeakStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferencePlaybackEndedEvent() (v ConferencePlaybackEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferencePlaybackStartedEvent() (v ConferencePlaybackStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceRecordingSavedEvent() (v ConferenceRecordingSavedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceSpeakEndedEvent() (v ConferenceSpeakEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsConferenceSpeakStartedEvent() (v ConferenceSpeakStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsDeliveryUpdateWebhookEvent() (v DeliveryUpdateWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsFaxDelivered() (v FaxDelivered) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsFaxFailed() (v FaxFailed) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsFaxMediaProcessed() (v FaxMediaProcessed) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsFaxQueued() (v FaxQueued) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsFaxSendingStarted() (v FaxSendingStarted) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsHostedNumberOrderEventWebhookEvent() (v HostedNumberOrderEventWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsInboundMessageWebhookEvent() (v InboundMessageWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsNumberOrderEvent() (v NumberOrderStatusUpdate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsNumberReputationExternalVerificationStatusChangedWebhookEvent() (v NumberReputationExternalVerificationStatusChangedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsNumberReputationNumberFlaggedWebhookEvent() (v NumberReputationNumberFlaggedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsNumberReputationNumberRemovedWebhookEvent() (v NumberReputationNumberRemovedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsRecordingDeletedWebhookEvent() (v RecordingDeletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsRecordingDeletionFailedWebhookEvent() (v RecordingDeletionFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsRecordingExportFailedWebhookEvent() (v RecordingExportFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsRecordingExportedWebhookEvent() (v RecordingExportedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsReplacedLinkClickWebhookEvent() (v ReplacedLinkClickWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsSessionStatusChangedWebhookEvent() (v SessionStatusChangedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsTranscriptCompletedWebhookEvent() (v TranscriptCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsTranscriptDeletedWebhookEvent() (v TranscriptDeletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsTranscriptionEvent() (v TranscriptionWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsWhatsappAccountUpdate() (v WhatsappAccountUpdate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsWhatsappMessageEcho() (v WhatsappMessageEcho) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnsafeUnwrapWebhookEventUnion) AsWhatsappWabaAddedWebhookEvent() (v WhatsappWabaAddedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u UnsafeUnwrapWebhookEventUnion) RawJSON() string { return u.JSON.raw }

func (r *UnsafeUnwrapWebhookEventUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionData is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionData provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionData struct {
	ID         string    `json:"id"`
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	// This field is a union of [CallAIGatherEndedPayload],
	// [CallAIGatherMessageHistoryUpdatedPayload], [CallAIGatherPartialResultsPayload],
	// [CallAnalyzedWebhookEventDataPayload], [CallAnsweredPayload],
	// [CallBridgedPayload], [CallConversationCreatedWebhookEventDataPayload],
	// [CallConversationEndedPayload], [CallConversationInsightsGeneratedPayload],
	// [CallConversationMessagesAddedWebhookEventDataPayload],
	// [CallConversationStartFailedWebhookEventDataPayload],
	// [CallCostWebhookEventDataPayload],
	// [CallDeepfakeDetectionErrorWebhookEventDataPayload],
	// [CallDeepfakeDetectionResultWebhookEventDataPayload], [CallDtmfReceivedPayload],
	// [CallEnqueuedPayload], [CallForkStartedPayload], [CallForkStoppedPayload],
	// [CallGatherEndedPayload], [CallHangupPayload],
	// [CallHoldWebhookEventDataPayload], [CallInitiatedPayload],
	// [CallLeftQueuePayload], [CallMachineDetectionEndedPayload],
	// [CallMachineGreetingEndedPayload],
	// [CallMachinePremiumCallScreeningDetectedWebhookEventDataPayload],
	// [CallMachinePremiumDetectionEndedPayload],
	// [CallMachinePremiumDetectionStartedWebhookEventDataPayload],
	// [CallMachinePremiumGreetingEndedPayload],
	// [CallPaymentCompletedWebhookEventDataPayload],
	// [CallPaymentProgressWebhookEventDataPayload], [CallPlaybackEndedPayload],
	// [CallPlaybackStartedPayload], [CallRecordingErrorPayload],
	// [CallRecordingSavedPayload], [CallRecordingTranscriptionSavedPayload],
	// [CallReferCompletedPayload], [CallReferFailedPayload],
	// [CallReferStartedPayload], [CallSiprecFailedPayload],
	// [CallSiprecStartedPayload], [CallSiprecStoppedPayload], [CallSpeakEndedPayload],
	// [CallSpeakStartedPayload], [CallStreamingFailedPayload],
	// [CallStreamingStartedPayload], [CallStreamingStoppedPayload],
	// [CallUnholdWebhookEventDataPayload], [ConferenceCreatedPayload],
	// [ConferenceEndedPayload], [ConferenceParticipantJoinedPayload],
	// [ConferenceParticipantLeftPayload], [ConferenceParticipantPlaybackEndedPayload],
	// [ConferenceParticipantPlaybackStartedPayload],
	// [ConferenceParticipantSpeakEndedPayload],
	// [ConferenceParticipantSpeakStartedPayload], [ConferencePlaybackEndedPayload],
	// [ConferencePlaybackStartedPayload], [ConferenceRecordingSavedPayload],
	// [ConferenceSpeakEndedPayload], [ConferenceSpeakStartedPayload],
	// [OutboundMessagePayload], [FaxDeliveredDataPayload], [FaxFailedDataPayload],
	// [FaxMediaProcessedDataPayload], [FaxQueuedDataPayload],
	// [FaxSendingStartedDataPayload], [HostedNumberOrderEventWebhookEventDataPayload],
	// [MessagingInboundMessagePayload], [NumberOrderStatusUpdateDataPayload],
	// [NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload],
	// [NumberReputationNumberFlaggedWebhookEventDataPayload],
	// [NumberReputationNumberRemovedWebhookEventDataPayload], [TranscriptionPayload],
	// [WhatsappAccountUpdateDataPayload], [WhatsappMessageEchoDataPayload],
	// [WhatsappWabaAddedWebhookEventDataPayload]
	Payload    UnsafeUnwrapWebhookEventUnionDataPayload `json:"payload"`
	RecordType string                                   `json:"record_type"`
	ArtifactID string                                   `json:"artifact_id"`
	// This field is from variant [ArtifactCompletedWebhookEventData].
	Content ArtifactCompletedWebhookEventDataContent `json:"content"`
	// This field is from variant [ArtifactCompletedWebhookEventData].
	ModelProvenance ArtifactCompletedWebhookEventDataModelProvenance `json:"model_provenance"`
	// This field is from variant [ArtifactCompletedWebhookEventData].
	Prompt      string    `json:"prompt"`
	SessionID   string    `json:"session_id"`
	Type        string    `json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	DeleteAfter time.Time `json:"delete_after"`
	DeletedAt   time.Time `json:"deleted_at"`
	Reason      string    `json:"reason"`
	// This field is from variant [RecordingDeletionFailedWebhookEventData].
	FailureReason string `json:"failure_reason"`
	Bucket        string `json:"bucket"`
	Key           string `json:"key"`
	Region        string `json:"region"`
	// This field is from variant [RecordingExportedWebhookEventData].
	Bytes int64 `json:"bytes"`
	// This field is from variant [RecordingExportedWebhookEventData].
	Sha256 string `json:"sha256"`
	// This field is from variant [ReplacedLinkClick].
	MessageID string `json:"message_id"`
	// This field is from variant [ReplacedLinkClick].
	TimeClicked time.Time `json:"time_clicked"`
	// This field is from variant [ReplacedLinkClick].
	To string `json:"to"`
	// This field is from variant [ReplacedLinkClick].
	URL string `json:"url"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	Recording bool `json:"recording"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	Status string `json:"status"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	StatusDetail string `json:"status_detail"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	PreviousStatus string `json:"previous_status"`
	// This field is from variant [TranscriptCompletedWebhookEventData].
	EndedAt time.Time `json:"ended_at"`
	// This field is from variant [TranscriptCompletedWebhookEventData].
	LastSeq      int64 `json:"last_seq"`
	SegmentCount int64 `json:"segment_count"`
	JSON         struct {
		ID              respjson.Field
		EventType       respjson.Field
		OccurredAt      respjson.Field
		Payload         respjson.Field
		RecordType      respjson.Field
		ArtifactID      respjson.Field
		Content         respjson.Field
		ModelProvenance respjson.Field
		Prompt          respjson.Field
		SessionID       respjson.Field
		Type            respjson.Field
		CreatedAt       respjson.Field
		DeleteAfter     respjson.Field
		DeletedAt       respjson.Field
		Reason          respjson.Field
		FailureReason   respjson.Field
		Bucket          respjson.Field
		Key             respjson.Field
		Region          respjson.Field
		Bytes           respjson.Field
		Sha256          respjson.Field
		MessageID       respjson.Field
		TimeClicked     respjson.Field
		To              respjson.Field
		URL             respjson.Field
		Recording       respjson.Field
		Status          respjson.Field
		StatusDetail    respjson.Field
		PreviousStatus  respjson.Field
		EndedAt         respjson.Field
		LastSeq         respjson.Field
		SegmentCount    respjson.Field
		raw             string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayload is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayload
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayload struct {
	CallControlID string `json:"call_control_id"`
	CallLegID     string `json:"call_leg_id"`
	CallSessionID string `json:"call_session_id"`
	ClientState   string `json:"client_state"`
	ConnectionID  string `json:"connection_id"`
	// This field is a union of [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string],
	// [OutboundMessagePayloadFrom], [string], [string], [string], [string], [string],
	// [MessagingInboundMessagePayloadFrom], [WhatsappMessageEchoDataPayloadFrom]
	From UnsafeUnwrapWebhookEventUnionDataPayloadFrom `json:"from"`
	// This field is a union of [[]CallAIGatherEndedPayloadMessageHistory],
	// [[]CallAIGatherMessageHistoryUpdatedPayloadMessageHistory],
	// [[]CallAIGatherPartialResultsPayloadMessageHistory]
	MessageHistory UnsafeUnwrapWebhookEventUnionDataPayloadMessageHistory `json:"message_history"`
	// This field is a union of [map[string]any], [string], [string], [string],
	// [string], [string], [string], [string]
	Result UnsafeUnwrapWebhookEventUnionDataPayloadResult `json:"result"`
	Status string                                         `json:"status"`
	// This field is a union of [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string],
	// [[]OutboundMessagePayloadTo], [string], [string], [string], [string], [string],
	// [MessagingInboundMessagePayloadToUnion], [string]
	To UnsafeUnwrapWebhookEventUnionDataPayloadTo `json:"to"`
	// This field is from variant [CallAIGatherPartialResultsPayload].
	PartialResults map[string]any `json:"partial_results"`
	AssistantID    string         `json:"assistant_id"`
	ConversationID string         `json:"conversation_id"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayload].
	ConversationInsights []CallAnalyzedWebhookEventDataPayloadConversationInsight `json:"conversation_insights"`
	// This field is a union of [CallAnalyzedWebhookEventDataPayloadCostUnion],
	// [OutboundMessagePayloadCost], [MessagingInboundMessagePayloadCost],
	// [WhatsappMessageEchoDataPayloadCost]
	Cost        UnsafeUnwrapWebhookEventUnionDataPayloadCost `json:"cost"`
	DurationSec int64                                        `json:"duration_sec"`
	LlmModel    string                                       `json:"llm_model"`
	Reason      string                                       `json:"reason"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayload].
	Recordings       []CallAnalyzedWebhookEventDataPayloadRecording `json:"recordings"`
	SttModel         string                                         `json:"stt_model"`
	TtsModelID       string                                         `json:"tts_model_id"`
	TtsProvider      string                                         `json:"tts_provider"`
	TtsVoiceID       string                                         `json:"tts_voice_id"`
	CustomHeaders    []CustomSipHeader                              `json:"custom_headers"`
	SipHeaders       []InboundSipHeader                             `json:"sip_headers"`
	StartTime        time.Time                                      `json:"start_time"`
	State            string                                         `json:"state"`
	Tags             []string                                       `json:"tags"`
	CallingPartyType string                                         `json:"calling_party_type"`
	// This field is a union of [[]CallConversationEndedPayloadMessage],
	// [[]CallConversationMessagesAddedWebhookEventDataPayloadMessage]
	Messages UnsafeUnwrapWebhookEventUnionDataPayloadMessages `json:"messages"`
	// This field is from variant [CallConversationInsightsGeneratedPayload].
	InsightGroupID string `json:"insight_group_id"`
	// This field is from variant [CallConversationInsightsGeneratedPayload].
	Results []CallConversationInsightsGeneratedPayloadResult `json:"results"`
	// This field is from variant [CallCostWebhookEventDataPayload].
	BilledDurationSecs int64  `json:"billed_duration_secs"`
	BillingGroupID     string `json:"billing_group_id"`
	// This field is from variant [CallCostWebhookEventDataPayload].
	CostParts  []CallCostWebhookEventDataPayloadCostPart `json:"cost_parts"`
	OccurredAt time.Time                                 `json:"occurred_at"`
	// This field is from variant [CallCostWebhookEventDataPayload].
	TotalCost string `json:"total_cost"`
	// This field is from variant [CallDeepfakeDetectionErrorWebhookEventDataPayload].
	ErrorMessage string `json:"error_message"`
	// This field is from variant [CallDeepfakeDetectionResultWebhookEventDataPayload].
	Consistency float64 `json:"consistency"`
	// This field is from variant [CallDeepfakeDetectionResultWebhookEventDataPayload].
	Score float64 `json:"score"`
	// This field is from variant [CallDtmfReceivedPayload].
	Digit string `json:"digit"`
	// This field is from variant [CallEnqueuedPayload].
	CurrentPosition int64  `json:"current_position"`
	Queue           string `json:"queue"`
	// This field is from variant [CallEnqueuedPayload].
	QueueAvgWaitTimeSecs int64  `json:"queue_avg_wait_time_secs"`
	StreamType           string `json:"stream_type"`
	// This field is from variant [CallGatherEndedPayload].
	Digits string `json:"digits"`
	// This field is from variant [CallHangupPayload].
	CallQualityStats CallHangupPayloadCallQualityStats `json:"call_quality_stats"`
	HangupCause      string                            `json:"hangup_cause"`
	// This field is from variant [CallHangupPayload].
	HangupSource string `json:"hangup_source"`
	// This field is from variant [CallHangupPayload].
	SipHangupCause string `json:"sip_hangup_cause"`
	// This field is from variant [CallInitiatedPayload].
	CallScreeningResult string `json:"call_screening_result"`
	// This field is from variant [CallInitiatedPayload].
	CallerIDName string `json:"caller_id_name"`
	// This field is from variant [CallInitiatedPayload].
	ConnectionCodecs string `json:"connection_codecs"`
	Direction        string `json:"direction"`
	// This field is from variant [CallInitiatedPayload].
	OfferedCodecs string `json:"offered_codecs"`
	// This field is from variant [CallInitiatedPayload].
	ShakenStirAttestation string `json:"shaken_stir_attestation"`
	// This field is from variant [CallInitiatedPayload].
	ShakenStirValidated bool `json:"shaken_stir_validated"`
	// This field is from variant [CallLeftQueuePayload].
	QueuePosition int64 `json:"queue_position"`
	// This field is from variant [CallLeftQueuePayload].
	WaitTimeSecs      int64  `json:"wait_time_secs"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountType   string `json:"bank_account_type"`
	BankRoutingNumber string `json:"bank_routing_number"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	ChargeID string `json:"charge_id"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	ConnectorError CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion `json:"connector_error"`
	ExpirationDate string                                                         `json:"expiration_date"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	PayErrorCode          string `json:"pay_error_code"`
	PaymentCardNumber     string `json:"payment_card_number"`
	PaymentCardPostalCode string `json:"payment_card_postal_code"`
	PaymentCardType       string `json:"payment_card_type"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	PaymentConfirmationCode string `json:"payment_confirmation_code"`
	PaymentConnector        string `json:"payment_connector"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	PaymentError  string `json:"payment_error"`
	PaymentMethod string `json:"payment_method"`
	SecurityCode  string `json:"security_code"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	TokenID string `json:"token_id"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	Attempt int64 `json:"attempt"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	ErrorType string `json:"error_type"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	PaymentStatus string `json:"payment_status"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	PaymentStep string `json:"payment_step"`
	MediaName   string `json:"media_name"`
	MediaURL    string `json:"media_url"`
	Overlay     bool   `json:"overlay"`
	// This field is from variant [CallPlaybackEndedPayload].
	StatusDetail string `json:"status_detail"`
	Channels     string `json:"channels"`
	// This field is a union of [CallRecordingSavedPayloadPublicRecordingURLs],
	// [ConferenceRecordingSavedPayloadPublicRecordingURLs]
	PublicRecordingURLs UnsafeUnwrapWebhookEventUnionDataPayloadPublicRecordingURLs `json:"public_recording_urls"`
	RecordingEndedAt    time.Time                                                   `json:"recording_ended_at"`
	RecordingStartedAt  time.Time                                                   `json:"recording_started_at"`
	// This field is a union of [CallRecordingSavedPayloadRecordingURLs],
	// [ConferenceRecordingSavedPayloadRecordingURLs]
	RecordingURLs UnsafeUnwrapWebhookEventUnionDataPayloadRecordingURLs `json:"recording_urls"`
	RecordingID   string                                                `json:"recording_id"`
	// This field is from variant [CallRecordingTranscriptionSavedPayload].
	RecordingTranscriptionID string `json:"recording_transcription_id"`
	// This field is from variant [CallRecordingTranscriptionSavedPayload].
	TranscriptionText string `json:"transcription_text"`
	SipNotifyResponse int64  `json:"sip_notify_response"`
	// This field is from variant [CallSiprecFailedPayload].
	FailureCause  string `json:"failure_cause"`
	FailureReason string `json:"failure_reason"`
	// This field is from variant [CallStreamingFailedPayload].
	StreamID string `json:"stream_id"`
	// This field is from variant [CallStreamingFailedPayload].
	StreamParams         CallStreamingFailedPayloadStreamParams `json:"stream_params"`
	StreamURL            string                                 `json:"stream_url"`
	ConferenceID         string                                 `json:"conference_id"`
	CreatorCallSessionID string                                 `json:"creator_call_session_id"`
	// This field is from variant [ConferenceRecordingSavedPayload].
	Format string `json:"format"`
	ID     string `json:"id"`
	// This field is a union of [OutboundMessagePayloadBody],
	// [MessagingInboundMessagePayloadBody], [WhatsappMessageEchoDataPayloadBody]
	Body UnsafeUnwrapWebhookEventUnionDataPayloadBody `json:"body"`
	// This field is a union of [[]OutboundMessagePayloadCc],
	// [[]MessagingInboundMessagePayloadCc]
	Cc UnsafeUnwrapWebhookEventUnionDataPayloadCc `json:"cc"`
	// This field is from variant [OutboundMessagePayload].
	ChildMessageID string    `json:"child_message_id"`
	CompletedAt    time.Time `json:"completed_at"`
	// This field is a union of [OutboundMessagePayloadCostBreakdown],
	// [MessagingInboundMessagePayloadCostBreakdown]
	CostBreakdown UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdown `json:"cost_breakdown"`
	Encoding      string                                                `json:"encoding"`
	// This field is a union of [[]MessagingError0b38e7044b],
	// [[]MessagingError0b38e7044b], [[]MessagingError0b38e7044b], [[]string]
	Errors UnsafeUnwrapWebhookEventUnionDataPayloadErrors `json:"errors"`
	// This field is a union of [[]OutboundMessagePayloadMedia],
	// [[]MessagingInboundMessagePayloadMedia]
	Media              UnsafeUnwrapWebhookEventUnionDataPayloadMedia `json:"media"`
	MessagingProfileID string                                        `json:"messaging_profile_id"`
	NumChars           int64                                         `json:"num_chars"`
	OrganizationID     string                                        `json:"organization_id"`
	// This field is from variant [OutboundMessagePayload].
	ParentMessageID string    `json:"parent_message_id"`
	Parts           int64     `json:"parts"`
	ReceivedAt      time.Time `json:"received_at"`
	RecordType      string    `json:"record_type"`
	SentAt          time.Time `json:"sent_at"`
	// This field is from variant [OutboundMessagePayload].
	SmartEncodingApplied  bool   `json:"smart_encoding_applied"`
	Subject               string `json:"subject"`
	TcrCampaignBillable   bool   `json:"tcr_campaign_billable"`
	TcrCampaignID         string `json:"tcr_campaign_id"`
	TcrCampaignRegistered string `json:"tcr_campaign_registered"`
	// This field is from variant [OutboundMessagePayload].
	TemplateID string `json:"template_id"`
	// This field is from variant [OutboundMessagePayload].
	TemplateName string    `json:"template_name"`
	Text         string    `json:"text"`
	Type         string    `json:"type"`
	ValidUntil   time.Time `json:"valid_until"`
	// This field is from variant [OutboundMessagePayload].
	WaitSeconds        float64 `json:"wait_seconds"`
	WebhookFailoverURL string  `json:"webhook_failover_url"`
	WebhookURL         string  `json:"webhook_url"`
	// This field is from variant [FaxDeliveredDataPayload].
	CallDurationSecs int64  `json:"call_duration_secs"`
	FaxID            string `json:"fax_id"`
	OriginalMediaURL string `json:"original_media_url"`
	// This field is from variant [FaxDeliveredDataPayload].
	PageCount int64  `json:"page_count"`
	UserID    string `json:"user_id"`
	// This field is from variant [FaxFailedDataPayload].
	InternalFailureReason string `json:"internal_failure_reason"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	ApprovalDeadline int64 `json:"approval_deadline"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	Decision string `json:"decision"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	Numbers []HostedNumberOrderEventWebhookEventDataPayloadNumber `json:"numbers"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	OrderID string `json:"order_id"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	OrderStatus string `json:"order_status"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	ProfileID string `json:"profile_id"`
	// This field is from variant [MessagingInboundMessagePayload].
	AutoresponseType string `json:"autoresponse_type"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	CustomerReference string `json:"customer_reference"`
	// This field is a union of [[]NumberOrderStatusUpdateDataPayloadPhoneNumber],
	// [[]string]
	PhoneNumbers UnsafeUnwrapWebhookEventUnionDataPayloadPhoneNumbers `json:"phone_numbers"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	PhoneNumbersCount int64 `json:"phone_numbers_count"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	RequirementsMet bool `json:"requirements_met"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	SubNumberOrdersIDs []string `json:"sub_number_orders_ids"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	UpdatedAt    time.Time `json:"updated_at"`
	EnterpriseID string    `json:"enterprise_id"`
	// This field is from variant
	// [NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload].
	ReviewedAt time.Time `json:"reviewed_at"`
	// This field is from variant
	// [NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload].
	RejectionReason string `json:"rejection_reason"`
	// This field is from variant
	// [NumberReputationNumberFlaggedWebhookEventDataPayload].
	ConfirmBy time.Time `json:"confirm_by"`
	// This field is from variant
	// [NumberReputationNumberFlaggedWebhookEventDataPayload].
	FlagReason      string `json:"flag_reason"`
	OwnershipStatus string `json:"ownership_status"`
	PhoneNumber     string `json:"phone_number"`
	// This field is from variant
	// [NumberReputationNumberFlaggedWebhookEventDataPayload].
	Source ReputationNumberSource `json:"source"`
	// This field is from variant
	// [NumberReputationNumberRemovedWebhookEventDataPayload].
	RemovalReason string `json:"removal_reason"`
	// This field is from variant
	// [NumberReputationNumberRemovedWebhookEventDataPayload].
	RemovedAt time.Time `json:"removed_at"`
	// This field is from variant [TranscriptionPayload].
	TranscriptionData TranscriptionPayloadTranscriptionData `json:"transcription_data"`
	// This field is from variant [WhatsappAccountUpdateDataPayload].
	Event  string `json:"event"`
	WabaID string `json:"waba_id"`
	// This field is from variant [WhatsappMessageEchoDataPayload].
	Origin string `json:"origin"`
	// This field is from variant [WhatsappWabaAddedWebhookEventDataPayload].
	EventID string `json:"event_id"`
	// This field is from variant [WhatsappWabaAddedWebhookEventDataPayload].
	HostedSignupID string `json:"hosted_signup_id"`
	JSON           struct {
		CallControlID            respjson.Field
		CallLegID                respjson.Field
		CallSessionID            respjson.Field
		ClientState              respjson.Field
		ConnectionID             respjson.Field
		From                     respjson.Field
		MessageHistory           respjson.Field
		Result                   respjson.Field
		Status                   respjson.Field
		To                       respjson.Field
		PartialResults           respjson.Field
		AssistantID              respjson.Field
		ConversationID           respjson.Field
		ConversationInsights     respjson.Field
		Cost                     respjson.Field
		DurationSec              respjson.Field
		LlmModel                 respjson.Field
		Reason                   respjson.Field
		Recordings               respjson.Field
		SttModel                 respjson.Field
		TtsModelID               respjson.Field
		TtsProvider              respjson.Field
		TtsVoiceID               respjson.Field
		CustomHeaders            respjson.Field
		SipHeaders               respjson.Field
		StartTime                respjson.Field
		State                    respjson.Field
		Tags                     respjson.Field
		CallingPartyType         respjson.Field
		Messages                 respjson.Field
		InsightGroupID           respjson.Field
		Results                  respjson.Field
		BilledDurationSecs       respjson.Field
		BillingGroupID           respjson.Field
		CostParts                respjson.Field
		OccurredAt               respjson.Field
		TotalCost                respjson.Field
		ErrorMessage             respjson.Field
		Consistency              respjson.Field
		Score                    respjson.Field
		Digit                    respjson.Field
		CurrentPosition          respjson.Field
		Queue                    respjson.Field
		QueueAvgWaitTimeSecs     respjson.Field
		StreamType               respjson.Field
		Digits                   respjson.Field
		CallQualityStats         respjson.Field
		HangupCause              respjson.Field
		HangupSource             respjson.Field
		SipHangupCause           respjson.Field
		CallScreeningResult      respjson.Field
		CallerIDName             respjson.Field
		ConnectionCodecs         respjson.Field
		Direction                respjson.Field
		OfferedCodecs            respjson.Field
		ShakenStirAttestation    respjson.Field
		ShakenStirValidated      respjson.Field
		QueuePosition            respjson.Field
		WaitTimeSecs             respjson.Field
		BankAccountNumber        respjson.Field
		BankAccountType          respjson.Field
		BankRoutingNumber        respjson.Field
		ChargeID                 respjson.Field
		ConnectorError           respjson.Field
		ExpirationDate           respjson.Field
		PayErrorCode             respjson.Field
		PaymentCardNumber        respjson.Field
		PaymentCardPostalCode    respjson.Field
		PaymentCardType          respjson.Field
		PaymentConfirmationCode  respjson.Field
		PaymentConnector         respjson.Field
		PaymentError             respjson.Field
		PaymentMethod            respjson.Field
		SecurityCode             respjson.Field
		TokenID                  respjson.Field
		Attempt                  respjson.Field
		ErrorType                respjson.Field
		PaymentStatus            respjson.Field
		PaymentStep              respjson.Field
		MediaName                respjson.Field
		MediaURL                 respjson.Field
		Overlay                  respjson.Field
		StatusDetail             respjson.Field
		Channels                 respjson.Field
		PublicRecordingURLs      respjson.Field
		RecordingEndedAt         respjson.Field
		RecordingStartedAt       respjson.Field
		RecordingURLs            respjson.Field
		RecordingID              respjson.Field
		RecordingTranscriptionID respjson.Field
		TranscriptionText        respjson.Field
		SipNotifyResponse        respjson.Field
		FailureCause             respjson.Field
		FailureReason            respjson.Field
		StreamID                 respjson.Field
		StreamParams             respjson.Field
		StreamURL                respjson.Field
		ConferenceID             respjson.Field
		CreatorCallSessionID     respjson.Field
		Format                   respjson.Field
		ID                       respjson.Field
		Body                     respjson.Field
		Cc                       respjson.Field
		ChildMessageID           respjson.Field
		CompletedAt              respjson.Field
		CostBreakdown            respjson.Field
		Encoding                 respjson.Field
		Errors                   respjson.Field
		Media                    respjson.Field
		MessagingProfileID       respjson.Field
		NumChars                 respjson.Field
		OrganizationID           respjson.Field
		ParentMessageID          respjson.Field
		Parts                    respjson.Field
		ReceivedAt               respjson.Field
		RecordType               respjson.Field
		SentAt                   respjson.Field
		SmartEncodingApplied     respjson.Field
		Subject                  respjson.Field
		TcrCampaignBillable      respjson.Field
		TcrCampaignID            respjson.Field
		TcrCampaignRegistered    respjson.Field
		TemplateID               respjson.Field
		TemplateName             respjson.Field
		Text                     respjson.Field
		Type                     respjson.Field
		ValidUntil               respjson.Field
		WaitSeconds              respjson.Field
		WebhookFailoverURL       respjson.Field
		WebhookURL               respjson.Field
		CallDurationSecs         respjson.Field
		FaxID                    respjson.Field
		OriginalMediaURL         respjson.Field
		PageCount                respjson.Field
		UserID                   respjson.Field
		InternalFailureReason    respjson.Field
		ApprovalDeadline         respjson.Field
		Decision                 respjson.Field
		Numbers                  respjson.Field
		OrderID                  respjson.Field
		OrderStatus              respjson.Field
		ProfileID                respjson.Field
		AutoresponseType         respjson.Field
		CreatedAt                respjson.Field
		CustomerReference        respjson.Field
		PhoneNumbers             respjson.Field
		PhoneNumbersCount        respjson.Field
		RequirementsMet          respjson.Field
		SubNumberOrdersIDs       respjson.Field
		UpdatedAt                respjson.Field
		EnterpriseID             respjson.Field
		ReviewedAt               respjson.Field
		RejectionReason          respjson.Field
		ConfirmBy                respjson.Field
		FlagReason               respjson.Field
		OwnershipStatus          respjson.Field
		PhoneNumber              respjson.Field
		Source                   respjson.Field
		RemovalReason            respjson.Field
		RemovedAt                respjson.Field
		TranscriptionData        respjson.Field
		Event                    respjson.Field
		WabaID                   respjson.Field
		Origin                   respjson.Field
		EventID                  respjson.Field
		HostedSignupID           respjson.Field
		raw                      string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadFrom is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadFrom
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type UnsafeUnwrapWebhookEventUnionDataPayloadFrom struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [OutboundMessagePayloadFrom].
	AgentID string `json:"agent_id"`
	// This field is from variant [OutboundMessagePayloadFrom].
	AgentName   string `json:"agent_name"`
	Carrier     string `json:"carrier"`
	LineType    string `json:"line_type"`
	PhoneNumber string `json:"phone_number"`
	// This field is from variant [MessagingInboundMessagePayloadFrom].
	Status string `json:"status"`
	JSON   struct {
		OfString    respjson.Field
		AgentID     respjson.Field
		AgentName   respjson.Field
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		raw         string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadMessageHistory is an implicit subunion
// of [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadMessageHistory provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCallAIGatherEndedPayloadMessageHistoryArray
// OfCallAIGatherMessageHistoryUpdatedPayloadMessageHistoryArray
// OfCallAIGatherPartialResultsPayloadMessageHistoryArray]
type UnsafeUnwrapWebhookEventUnionDataPayloadMessageHistory struct {
	// This field will be present if the value is a
	// [[]CallAIGatherEndedPayloadMessageHistory] instead of an object.
	OfCallAIGatherEndedPayloadMessageHistoryArray []CallAIGatherEndedPayloadMessageHistory `json:",inline"`
	// This field will be present if the value is a
	// [[]CallAIGatherMessageHistoryUpdatedPayloadMessageHistory] instead of an object.
	OfCallAIGatherMessageHistoryUpdatedPayloadMessageHistoryArray []CallAIGatherMessageHistoryUpdatedPayloadMessageHistory `json:",inline"`
	// This field will be present if the value is a
	// [[]CallAIGatherPartialResultsPayloadMessageHistory] instead of an object.
	OfCallAIGatherPartialResultsPayloadMessageHistoryArray []CallAIGatherPartialResultsPayloadMessageHistory `json:",inline"`
	JSON                                                   struct {
		OfCallAIGatherEndedPayloadMessageHistoryArray                 respjson.Field
		OfCallAIGatherMessageHistoryUpdatedPayloadMessageHistoryArray respjson.Field
		OfCallAIGatherPartialResultsPayloadMessageHistoryArray        respjson.Field
		raw                                                           string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadMessageHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadResult is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadResult
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCallAIGatherEndedPayloadResult
// OfCallPaymentCompletedWebhookEventDataPayloadResult]
type UnsafeUnwrapWebhookEventUnionDataPayloadResult struct {
	// This field will be present if the value is a [any] instead of an object.
	OfCallAIGatherEndedPayloadResult any `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfCallPaymentCompletedWebhookEventDataPayloadResult string `json:",inline"`
	JSON                                                struct {
		OfCallAIGatherEndedPayloadResult                    respjson.Field
		OfCallPaymentCompletedWebhookEventDataPayloadResult respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadTo is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadTo
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfOutboundMessagePayloadToArray OfRecipientList]
type UnsafeUnwrapWebhookEventUnionDataPayloadTo struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [[]OutboundMessagePayloadTo]
	// instead of an object.
	OfOutboundMessagePayloadToArray []OutboundMessagePayloadTo `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadToRecipientListItem] instead of an object.
	OfRecipientList []MessagingInboundMessagePayloadToRecipientListItem `json:",inline"`
	JSON            struct {
		OfString                        respjson.Field
		OfOutboundMessagePayloadToArray respjson.Field
		OfRecipientList                 respjson.Field
		raw                             string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadCost is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadCost
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type UnsafeUnwrapWebhookEventUnionDataPayloadCost struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayloadCostUnion].
	Breakdown []CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown `json:"breakdown"`
	Currency  string                                                              `json:"currency"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayloadCostUnion].
	Total  string `json:"total"`
	Amount string `json:"amount"`
	JSON   struct {
		OfString  respjson.Field
		Breakdown respjson.Field
		Currency  respjson.Field
		Total     respjson.Field
		Amount    respjson.Field
		raw       string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadMessages is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadMessages provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCallConversationEndedPayloadMessages
// OfCallConversationMessagesAddedWebhookEventDataPayloadMessages]
type UnsafeUnwrapWebhookEventUnionDataPayloadMessages struct {
	// This field will be present if the value is a
	// [[]CallConversationEndedPayloadMessage] instead of an object.
	OfCallConversationEndedPayloadMessages []CallConversationEndedPayloadMessage `json:",inline"`
	// This field will be present if the value is a
	// [[]CallConversationMessagesAddedWebhookEventDataPayloadMessage] instead of an
	// object.
	OfCallConversationMessagesAddedWebhookEventDataPayloadMessages []CallConversationMessagesAddedWebhookEventDataPayloadMessage `json:",inline"`
	JSON                                                           struct {
		OfCallConversationEndedPayloadMessages                         respjson.Field
		OfCallConversationMessagesAddedWebhookEventDataPayloadMessages respjson.Field
		raw                                                            string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadMessages) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadPublicRecordingURLs is an implicit
// subunion of [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadPublicRecordingURLs provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayloadPublicRecordingURLs struct {
	MP3  string `json:"mp3"`
	Wav  string `json:"wav"`
	JSON struct {
		MP3 respjson.Field
		Wav respjson.Field
		raw string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadPublicRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadRecordingURLs is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadRecordingURLs provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayloadRecordingURLs struct {
	MP3  string `json:"mp3"`
	Wav  string `json:"wav"`
	JSON struct {
		MP3 respjson.Field
		Wav respjson.Field
		raw string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadBody is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadBody
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayloadBody struct {
	// This field is a union of [string], [MessagingInboundMessagePayloadBodyTextUnion]
	Text UnsafeUnwrapWebhookEventUnionDataPayloadBodyText `json:"text"`
	ID   string                                           `json:"id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Edit       MessagingInboundMessagePayloadBodyEdit `json:"edit"`
	ForeignID  string                                 `json:"foreign_id"`
	From       string                                 `json:"from"`
	FromUserID string                                 `json:"from_user_id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Location MessagingInboundMessagePayloadBodyLocation `json:"location"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Revoke MessagingInboundMessagePayloadBodyRevoke `json:"revoke"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	SuggestionResponse MessagingInboundMessagePayloadBodySuggestionResponse `json:"suggestion_response"`
	Timestamp          string                                               `json:"timestamp"`
	Type               string                                               `json:"type"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	UserFile MessagingInboundMessagePayloadBodyUserFile `json:"user_file"`
	JSON     struct {
		Text               respjson.Field
		ID                 respjson.Field
		Edit               respjson.Field
		ForeignID          respjson.Field
		From               respjson.Field
		FromUserID         respjson.Field
		Location           respjson.Field
		Revoke             respjson.Field
		SuggestionResponse respjson.Field
		Timestamp          respjson.Field
		Type               respjson.Field
		UserFile           respjson.Field
		raw                string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadBodyText is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadBodyText provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type UnsafeUnwrapWebhookEventUnionDataPayloadBodyText struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [MessagingInboundMessagePayloadBodyTextUnion].
	Body string `json:"body"`
	JSON struct {
		OfString respjson.Field
		Body     respjson.Field
		raw      string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadBodyText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadCc is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadCc
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadCcArray
// OfMessagingInboundMessagePayloadCcArray]
type UnsafeUnwrapWebhookEventUnionDataPayloadCc struct {
	// This field will be present if the value is a [[]OutboundMessagePayloadCc]
	// instead of an object.
	OfOutboundMessagePayloadCcArray []OutboundMessagePayloadCc `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadCc] instead of an object.
	OfMessagingInboundMessagePayloadCcArray []MessagingInboundMessagePayloadCc `json:",inline"`
	JSON                                    struct {
		OfOutboundMessagePayloadCcArray         respjson.Field
		OfMessagingInboundMessagePayloadCcArray respjson.Field
		raw                                     string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadCc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdown is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdown provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdown struct {
	// This field is a union of [OutboundMessagePayloadCostBreakdownCarrierFee],
	// [MessagingInboundMessagePayloadCostBreakdownCarrierFee]
	CarrierFee UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee `json:"carrier_fee"`
	// This field is a union of [OutboundMessagePayloadCostBreakdownRate],
	// [MessagingInboundMessagePayloadCostBreakdownRate]
	Rate UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownRate `json:"rate"`
	JSON struct {
		CarrierFee respjson.Field
		Rate       respjson.Field
		raw        string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee is an implicit
// subunion of [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownRate is an implicit
// subunion of [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownRate provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownRate struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadCostBreakdownRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadErrors is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadErrors
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfMessagingError0b38e7044bArray OfStringArray]
type UnsafeUnwrapWebhookEventUnionDataPayloadErrors struct {
	// This field will be present if the value is a [[]MessagingError0b38e7044b]
	// instead of an object.
	OfMessagingError0b38e7044bArray []MessagingError0b38e7044b `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfMessagingError0b38e7044bArray respjson.Field
		OfStringArray                   respjson.Field
		raw                             string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadErrors) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadMedia is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionDataPayloadMedia
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadMedia
// OfMessagingInboundMessagePayloadMedia]
type UnsafeUnwrapWebhookEventUnionDataPayloadMedia struct {
	// This field will be present if the value is a [[]OutboundMessagePayloadMedia]
	// instead of an object.
	OfOutboundMessagePayloadMedia []OutboundMessagePayloadMedia `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadMedia] instead of an object.
	OfMessagingInboundMessagePayloadMedia []MessagingInboundMessagePayloadMedia `json:",inline"`
	JSON                                  struct {
		OfOutboundMessagePayloadMedia         respjson.Field
		OfMessagingInboundMessagePayloadMedia respjson.Field
		raw                                   string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionDataPayloadPhoneNumbers is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion].
// UnsafeUnwrapWebhookEventUnionDataPayloadPhoneNumbers provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfNumberOrderStatusUpdateDataPayloadPhoneNumbers OfStringArray]
type UnsafeUnwrapWebhookEventUnionDataPayloadPhoneNumbers struct {
	// This field will be present if the value is a
	// [[]NumberOrderStatusUpdateDataPayloadPhoneNumber] instead of an object.
	OfNumberOrderStatusUpdateDataPayloadPhoneNumbers []NumberOrderStatusUpdateDataPayloadPhoneNumber `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfNumberOrderStatusUpdateDataPayloadPhoneNumbers respjson.Field
		OfStringArray                                    respjson.Field
		raw                                              string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionDataPayloadPhoneNumbers) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnsafeUnwrapWebhookEventUnionMeta is an implicit subunion of
// [UnsafeUnwrapWebhookEventUnion]. UnsafeUnwrapWebhookEventUnionMeta provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnsafeUnwrapWebhookEventUnion].
type UnsafeUnwrapWebhookEventUnionMeta struct {
	Attempt     int64  `json:"attempt"`
	DeliveredTo string `json:"delivered_to"`
	JSON        struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		raw         string
	} `json:"-"`
}

func (r *UnsafeUnwrapWebhookEventUnionMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnion contains all possible properties and values from
// [CallAIGatherEndedWebhookEvent],
// [CallAIGatherMessageHistoryUpdatedWebhookEvent],
// [CallAIGatherPartialResultsWebhookEvent], [ArtifactCompletedWebhookEvent],
// [ArtifactFailedWebhookEvent], [CallAnalyzedWebhookEvent],
// [CallAnsweredWebhookEvent], [CallBridgedWebhookEvent],
// [CallConversationCreatedWebhookEvent], [CallConversationEndedWebhookEvent],
// [CallConversationInsightsGeneratedWebhookEvent],
// [CallConversationMessagesAddedWebhookEvent],
// [CallConversationStartFailedWebhookEvent], [CallCostWebhookEvent],
// [CallDeepfakeDetectionErrorWebhookEvent],
// [CallDeepfakeDetectionResultWebhookEvent], [CallDtmfReceivedWebhookEvent],
// [CallEnqueuedWebhookEvent], [CallForkStartedWebhookEvent],
// [CallForkStoppedWebhookEvent], [CallGatherEndedWebhookEvent],
// [CallHangupWebhookEvent], [CallHoldWebhookEvent], [CallInitiatedWebhookEvent],
// [CallLeftQueueWebhookEvent], [CallMachineDetectionEndedWebhookEvent],
// [CallMachineGreetingEndedWebhookEvent],
// [CallMachinePremiumCallScreeningDetectedWebhookEvent],
// [CallMachinePremiumDetectionEndedWebhookEvent],
// [CallMachinePremiumDetectionStartedWebhookEvent],
// [CallMachinePremiumGreetingEndedWebhookEvent],
// [CallPaymentCompletedWebhookEvent], [CallPaymentProgressWebhookEvent],
// [CallPlaybackEndedWebhookEvent], [CallPlaybackStartedWebhookEvent],
// [CallRecordingErrorWebhookEvent], [CallRecordingSavedWebhookEvent],
// [CallRecordingTranscriptionSavedWebhookEvent], [CallReferCompletedWebhookEvent],
// [CallReferFailedWebhookEvent], [CallReferStartedWebhookEvent],
// [CallSiprecFailedWebhookEvent], [CallSiprecStartedWebhookEvent],
// [CallSiprecStoppedWebhookEvent], [CallSpeakEndedWebhookEvent],
// [CallSpeakStartedWebhookEvent], [CallStreamingFailedWebhookEvent],
// [CallStreamingStartedWebhookEvent], [CallStreamingStoppedWebhookEvent],
// [CallUnholdWebhookEvent], [CampaignStatusUpdate],
// [ConferenceCreatedWebhookEvent], [ConferenceEndedWebhookEvent],
// [ConferenceFloorChanged], [ConferenceParticipantJoinedWebhookEvent],
// [ConferenceParticipantLeftWebhookEvent],
// [ConferenceParticipantPlaybackEndedWebhookEvent],
// [ConferenceParticipantPlaybackStartedWebhookEvent],
// [ConferenceParticipantSpeakEndedWebhookEvent],
// [ConferenceParticipantSpeakStartedWebhookEvent],
// [ConferencePlaybackEndedWebhookEvent], [ConferencePlaybackStartedWebhookEvent],
// [ConferenceRecordingSavedWebhookEvent], [ConferenceSpeakEndedWebhookEvent],
// [ConferenceSpeakStartedWebhookEvent], [DeliveryUpdateWebhookEvent],
// [FaxDelivered], [FaxFailed], [FaxMediaProcessed], [FaxQueued],
// [FaxSendingStarted], [HostedNumberOrderEventWebhookEvent],
// [InboundMessageWebhookEvent], [NumberOrderStatusUpdate],
// [NumberReputationExternalVerificationStatusChangedWebhookEvent],
// [NumberReputationNumberFlaggedWebhookEvent],
// [NumberReputationNumberRemovedWebhookEvent], [RecordingDeletedWebhookEvent],
// [RecordingDeletionFailedWebhookEvent], [RecordingExportFailedWebhookEvent],
// [RecordingExportedWebhookEvent], [ReplacedLinkClickWebhookEvent],
// [SessionStatusChangedWebhookEvent], [TranscriptCompletedWebhookEvent],
// [TranscriptDeletedWebhookEvent], [TranscriptionWebhookEvent],
// [WhatsappAccountUpdate], [WhatsappMessageEcho], [WhatsappWabaAddedWebhookEvent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type UnwrapWebhookEventUnion struct {
	// This field is a union of [CallAIGatherEnded],
	// [CallAIGatherMessageHistoryUpdated], [CallAIGatherPartialResults],
	// [ArtifactCompletedWebhookEventData], [ArtifactFailedWebhookEventData],
	// [CallAnalyzedWebhookEventData], [CallAnswered], [CallBridged],
	// [CallConversationCreatedWebhookEventData], [CallConversationEnded],
	// [CallConversationInsightsGenerated],
	// [CallConversationMessagesAddedWebhookEventData],
	// [CallConversationStartFailedWebhookEventData], [CallCostWebhookEventData],
	// [CallDeepfakeDetectionErrorWebhookEventData],
	// [CallDeepfakeDetectionResultWebhookEventData], [CallDtmfReceived],
	// [CallEnqueued], [CallForkStarted], [CallForkStopped], [CallGatherEnded],
	// [CallHangup], [CallHoldWebhookEventData], [CallInitiated], [CallLeftQueue],
	// [CallMachineDetectionEnded], [CallMachineGreetingEnded],
	// [CallMachinePremiumCallScreeningDetectedWebhookEventData],
	// [CallMachinePremiumDetectionEnded],
	// [CallMachinePremiumDetectionStartedWebhookEventData],
	// [CallMachinePremiumGreetingEnded], [CallPaymentCompletedWebhookEventData],
	// [CallPaymentProgressWebhookEventData], [CallPlaybackEnded],
	// [CallPlaybackStarted], [CallRecordingError], [CallRecordingSaved],
	// [CallRecordingTranscriptionSaved], [CallReferCompleted], [CallReferFailed],
	// [CallReferStarted], [CallSiprecFailed], [CallSiprecStarted],
	// [CallSiprecStopped], [CallSpeakEnded], [CallSpeakStarted],
	// [CallStreamingFailed], [CallStreamingStarted], [CallStreamingStopped],
	// [CallUnholdWebhookEventData], [ConferenceCreated], [ConferenceEnded],
	// [ConferenceParticipantJoined], [ConferenceParticipantLeft],
	// [ConferenceParticipantPlaybackEnded], [ConferenceParticipantPlaybackStarted],
	// [ConferenceParticipantSpeakEnded], [ConferenceParticipantSpeakStarted],
	// [ConferencePlaybackEnded], [ConferencePlaybackStarted],
	// [ConferenceRecordingSaved], [ConferenceSpeakEnded], [ConferenceSpeakStarted],
	// [OutboundMessage], [FaxDeliveredData], [FaxFailedData], [FaxMediaProcessedData],
	// [FaxQueuedData], [FaxSendingStartedData],
	// [HostedNumberOrderEventWebhookEventData], [MessagingInboundMessage],
	// [NumberOrderStatusUpdateData],
	// [NumberReputationExternalVerificationStatusChangedWebhookEventData],
	// [NumberReputationNumberFlaggedWebhookEventData],
	// [NumberReputationNumberRemovedWebhookEventData],
	// [RecordingDeletedWebhookEventData], [RecordingDeletionFailedWebhookEventData],
	// [RecordingExportFailedWebhookEventData], [RecordingExportedWebhookEventData],
	// [ReplacedLinkClick], [SessionStatusChangedWebhookEventData],
	// [TranscriptCompletedWebhookEventData], [TranscriptDeletedWebhookEventData],
	// [Transcription], [WhatsappAccountUpdateData], [WhatsappMessageEchoData],
	// [WhatsappWabaAddedWebhookEventData]
	Data       UnwrapWebhookEventUnionData `json:"data"`
	ID         string                      `json:"id"`
	Event      string                      `json:"event"`
	OccurredAt time.Time                   `json:"occurred_at"`
	Version    string                      `json:"version"`
	// This field is from variant [CampaignStatusUpdate].
	BrandID string `json:"brandId"`
	// This field is from variant [CampaignStatusUpdate].
	CampaignID string `json:"campaignId"`
	// This field is from variant [CampaignStatusUpdate].
	CreateDate string `json:"createDate"`
	// This field is from variant [CampaignStatusUpdate].
	CspID string `json:"cspId"`
	// This field is from variant [CampaignStatusUpdate].
	Description string `json:"description"`
	// This field is from variant [CampaignStatusUpdate].
	IsTMobileRegistered bool `json:"isTMobileRegistered"`
	// This field is from variant [CampaignStatusUpdate].
	Status CampaignStatusUpdateStatus `json:"status"`
	// This field is from variant [CampaignStatusUpdate].
	Type CampaignStatusUpdateType `json:"type"`
	// This field is from variant [ConferenceFloorChanged].
	EventType ConferenceFloorChangedEventType `json:"event_type"`
	// This field is from variant [ConferenceFloorChanged].
	Payload ConferenceFloorChangedPayload `json:"payload"`
	// This field is from variant [ConferenceFloorChanged].
	RecordType ConferenceFloorChangedRecordType `json:"record_type"`
	// This field is a union of [DeliveryUpdateWebhookEventMeta], [FaxDeliveredMeta],
	// [FaxFailedMeta], [FaxMediaProcessedMeta], [FaxQueuedMeta],
	// [FaxSendingStartedMeta], [NumberOrderStatusUpdateMeta],
	// [NumberReputationExternalVerificationStatusChangedWebhookEventMeta],
	// [NumberReputationNumberFlaggedWebhookEventMeta],
	// [NumberReputationNumberRemovedWebhookEventMeta]
	Meta UnwrapWebhookEventUnionMeta `json:"meta"`
	JSON struct {
		Data                respjson.Field
		ID                  respjson.Field
		Event               respjson.Field
		OccurredAt          respjson.Field
		Version             respjson.Field
		BrandID             respjson.Field
		CampaignID          respjson.Field
		CreateDate          respjson.Field
		CspID               respjson.Field
		Description         respjson.Field
		IsTMobileRegistered respjson.Field
		Status              respjson.Field
		Type                respjson.Field
		EventType           respjson.Field
		Payload             respjson.Field
		RecordType          respjson.Field
		Meta                respjson.Field
		raw                 string
	} `json:"-"`
}

func (u UnwrapWebhookEventUnion) AsCallAIGatherEndedEvent() (v CallAIGatherEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallAIGatherMessageHistoryUpdatedEvent() (v CallAIGatherMessageHistoryUpdatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallAIGatherPartialResultsEvent() (v CallAIGatherPartialResultsWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsArtifactCompletedWebhookEvent() (v ArtifactCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsArtifactFailedWebhookEvent() (v ArtifactFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallAnalyzedEvent() (v CallAnalyzedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallAnsweredEvent() (v CallAnsweredWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallBridgedEvent() (v CallBridgedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallConversationCreatedEvent() (v CallConversationCreatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallConversationEndedEvent() (v CallConversationEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallConversationInsightsGeneratedEvent() (v CallConversationInsightsGeneratedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallConversationMessagesAddedEvent() (v CallConversationMessagesAddedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallConversationStartFailedEvent() (v CallConversationStartFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallCostEvent() (v CallCostWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallDeepfakeDetectionErrorEvent() (v CallDeepfakeDetectionErrorWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallDeepfakeDetectionResultEvent() (v CallDeepfakeDetectionResultWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallDtmfReceivedEvent() (v CallDtmfReceivedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallEnqueuedEvent() (v CallEnqueuedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallForkStartedEvent() (v CallForkStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallForkStoppedEvent() (v CallForkStoppedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallGatherEndedEvent() (v CallGatherEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallHangupEvent() (v CallHangupWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallHoldEvent() (v CallHoldWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallInitiatedEvent() (v CallInitiatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallLeftQueueEvent() (v CallLeftQueueWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallMachineDetectionEndedEvent() (v CallMachineDetectionEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallMachineGreetingEndedEvent() (v CallMachineGreetingEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallMachinePremiumCallScreeningDetectedEvent() (v CallMachinePremiumCallScreeningDetectedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallMachinePremiumDetectionEndedEvent() (v CallMachinePremiumDetectionEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallMachinePremiumDetectionStartedEvent() (v CallMachinePremiumDetectionStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallMachinePremiumGreetingEndedEvent() (v CallMachinePremiumGreetingEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallPaymentCompletedEvent() (v CallPaymentCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallPaymentProgressEvent() (v CallPaymentProgressWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallPlaybackEndedEvent() (v CallPlaybackEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallPlaybackStartedEvent() (v CallPlaybackStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallRecordingErrorEvent() (v CallRecordingErrorWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallRecordingSavedEvent() (v CallRecordingSavedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallRecordingTranscriptionSavedEvent() (v CallRecordingTranscriptionSavedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallReferCompletedEvent() (v CallReferCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallReferFailedEvent() (v CallReferFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallReferStartedEvent() (v CallReferStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSiprecFailedEvent() (v CallSiprecFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSiprecStartedEvent() (v CallSiprecStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSiprecStoppedEvent() (v CallSiprecStoppedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallSpeakEndedEvent() (v CallSpeakEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallSpeakStartedEvent() (v CallSpeakStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsStreamingFailedEvent() (v CallStreamingFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsStreamingStartedEvent() (v CallStreamingStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsStreamingStoppedEvent() (v CallStreamingStoppedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCallUnholdEvent() (v CallUnholdWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsCampaignStatusUpdateEvent() (v CampaignStatusUpdate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceCreatedEvent() (v ConferenceCreatedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceEndedEvent() (v ConferenceEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceFloorChanged() (v ConferenceFloorChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceParticipantJoinedEvent() (v ConferenceParticipantJoinedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceParticipantLeftEvent() (v ConferenceParticipantLeftWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceParticipantPlaybackEndedEvent() (v ConferenceParticipantPlaybackEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceParticipantPlaybackStartedEvent() (v ConferenceParticipantPlaybackStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceParticipantSpeakEndedEvent() (v ConferenceParticipantSpeakEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceParticipantSpeakStartedEvent() (v ConferenceParticipantSpeakStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferencePlaybackEndedEvent() (v ConferencePlaybackEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferencePlaybackStartedEvent() (v ConferencePlaybackStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceRecordingSavedEvent() (v ConferenceRecordingSavedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceSpeakEndedEvent() (v ConferenceSpeakEndedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsConferenceSpeakStartedEvent() (v ConferenceSpeakStartedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsDeliveryUpdateWebhookEvent() (v DeliveryUpdateWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFaxDelivered() (v FaxDelivered) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFaxFailed() (v FaxFailed) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFaxMediaProcessed() (v FaxMediaProcessed) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFaxQueued() (v FaxQueued) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFaxSendingStarted() (v FaxSendingStarted) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsHostedNumberOrderEventWebhookEvent() (v HostedNumberOrderEventWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsInboundMessageWebhookEvent() (v InboundMessageWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsNumberOrderEvent() (v NumberOrderStatusUpdate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsNumberReputationExternalVerificationStatusChangedWebhookEvent() (v NumberReputationExternalVerificationStatusChangedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsNumberReputationNumberFlaggedWebhookEvent() (v NumberReputationNumberFlaggedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsNumberReputationNumberRemovedWebhookEvent() (v NumberReputationNumberRemovedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsRecordingDeletedWebhookEvent() (v RecordingDeletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsRecordingDeletionFailedWebhookEvent() (v RecordingDeletionFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsRecordingExportFailedWebhookEvent() (v RecordingExportFailedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsRecordingExportedWebhookEvent() (v RecordingExportedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsReplacedLinkClickWebhookEvent() (v ReplacedLinkClickWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSessionStatusChangedWebhookEvent() (v SessionStatusChangedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsTranscriptCompletedWebhookEvent() (v TranscriptCompletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsTranscriptDeletedWebhookEvent() (v TranscriptDeletedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsTranscriptionEvent() (v TranscriptionWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsWhatsappAccountUpdate() (v WhatsappAccountUpdate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsWhatsappMessageEcho() (v WhatsappMessageEcho) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsWhatsappWabaAddedWebhookEvent() (v WhatsappWabaAddedWebhookEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u UnwrapWebhookEventUnion) RawJSON() string { return u.JSON.raw }

func (r *UnwrapWebhookEventUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionData is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionData provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionData struct {
	ID         string    `json:"id"`
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	// This field is a union of [CallAIGatherEndedPayload],
	// [CallAIGatherMessageHistoryUpdatedPayload], [CallAIGatherPartialResultsPayload],
	// [CallAnalyzedWebhookEventDataPayload], [CallAnsweredPayload],
	// [CallBridgedPayload], [CallConversationCreatedWebhookEventDataPayload],
	// [CallConversationEndedPayload], [CallConversationInsightsGeneratedPayload],
	// [CallConversationMessagesAddedWebhookEventDataPayload],
	// [CallConversationStartFailedWebhookEventDataPayload],
	// [CallCostWebhookEventDataPayload],
	// [CallDeepfakeDetectionErrorWebhookEventDataPayload],
	// [CallDeepfakeDetectionResultWebhookEventDataPayload], [CallDtmfReceivedPayload],
	// [CallEnqueuedPayload], [CallForkStartedPayload], [CallForkStoppedPayload],
	// [CallGatherEndedPayload], [CallHangupPayload],
	// [CallHoldWebhookEventDataPayload], [CallInitiatedPayload],
	// [CallLeftQueuePayload], [CallMachineDetectionEndedPayload],
	// [CallMachineGreetingEndedPayload],
	// [CallMachinePremiumCallScreeningDetectedWebhookEventDataPayload],
	// [CallMachinePremiumDetectionEndedPayload],
	// [CallMachinePremiumDetectionStartedWebhookEventDataPayload],
	// [CallMachinePremiumGreetingEndedPayload],
	// [CallPaymentCompletedWebhookEventDataPayload],
	// [CallPaymentProgressWebhookEventDataPayload], [CallPlaybackEndedPayload],
	// [CallPlaybackStartedPayload], [CallRecordingErrorPayload],
	// [CallRecordingSavedPayload], [CallRecordingTranscriptionSavedPayload],
	// [CallReferCompletedPayload], [CallReferFailedPayload],
	// [CallReferStartedPayload], [CallSiprecFailedPayload],
	// [CallSiprecStartedPayload], [CallSiprecStoppedPayload], [CallSpeakEndedPayload],
	// [CallSpeakStartedPayload], [CallStreamingFailedPayload],
	// [CallStreamingStartedPayload], [CallStreamingStoppedPayload],
	// [CallUnholdWebhookEventDataPayload], [ConferenceCreatedPayload],
	// [ConferenceEndedPayload], [ConferenceParticipantJoinedPayload],
	// [ConferenceParticipantLeftPayload], [ConferenceParticipantPlaybackEndedPayload],
	// [ConferenceParticipantPlaybackStartedPayload],
	// [ConferenceParticipantSpeakEndedPayload],
	// [ConferenceParticipantSpeakStartedPayload], [ConferencePlaybackEndedPayload],
	// [ConferencePlaybackStartedPayload], [ConferenceRecordingSavedPayload],
	// [ConferenceSpeakEndedPayload], [ConferenceSpeakStartedPayload],
	// [OutboundMessagePayload], [FaxDeliveredDataPayload], [FaxFailedDataPayload],
	// [FaxMediaProcessedDataPayload], [FaxQueuedDataPayload],
	// [FaxSendingStartedDataPayload], [HostedNumberOrderEventWebhookEventDataPayload],
	// [MessagingInboundMessagePayload], [NumberOrderStatusUpdateDataPayload],
	// [NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload],
	// [NumberReputationNumberFlaggedWebhookEventDataPayload],
	// [NumberReputationNumberRemovedWebhookEventDataPayload], [TranscriptionPayload],
	// [WhatsappAccountUpdateDataPayload], [WhatsappMessageEchoDataPayload],
	// [WhatsappWabaAddedWebhookEventDataPayload]
	Payload    UnwrapWebhookEventUnionDataPayload `json:"payload"`
	RecordType string                             `json:"record_type"`
	ArtifactID string                             `json:"artifact_id"`
	// This field is from variant [ArtifactCompletedWebhookEventData].
	Content ArtifactCompletedWebhookEventDataContent `json:"content"`
	// This field is from variant [ArtifactCompletedWebhookEventData].
	ModelProvenance ArtifactCompletedWebhookEventDataModelProvenance `json:"model_provenance"`
	// This field is from variant [ArtifactCompletedWebhookEventData].
	Prompt      string    `json:"prompt"`
	SessionID   string    `json:"session_id"`
	Type        string    `json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	DeleteAfter time.Time `json:"delete_after"`
	DeletedAt   time.Time `json:"deleted_at"`
	Reason      string    `json:"reason"`
	// This field is from variant [RecordingDeletionFailedWebhookEventData].
	FailureReason string `json:"failure_reason"`
	Bucket        string `json:"bucket"`
	Key           string `json:"key"`
	Region        string `json:"region"`
	// This field is from variant [RecordingExportedWebhookEventData].
	Bytes int64 `json:"bytes"`
	// This field is from variant [RecordingExportedWebhookEventData].
	Sha256 string `json:"sha256"`
	// This field is from variant [ReplacedLinkClick].
	MessageID string `json:"message_id"`
	// This field is from variant [ReplacedLinkClick].
	TimeClicked time.Time `json:"time_clicked"`
	// This field is from variant [ReplacedLinkClick].
	To string `json:"to"`
	// This field is from variant [ReplacedLinkClick].
	URL string `json:"url"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	Recording bool `json:"recording"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	Status string `json:"status"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	StatusDetail string `json:"status_detail"`
	// This field is from variant [SessionStatusChangedWebhookEventData].
	PreviousStatus string `json:"previous_status"`
	// This field is from variant [TranscriptCompletedWebhookEventData].
	EndedAt time.Time `json:"ended_at"`
	// This field is from variant [TranscriptCompletedWebhookEventData].
	LastSeq      int64 `json:"last_seq"`
	SegmentCount int64 `json:"segment_count"`
	JSON         struct {
		ID              respjson.Field
		EventType       respjson.Field
		OccurredAt      respjson.Field
		Payload         respjson.Field
		RecordType      respjson.Field
		ArtifactID      respjson.Field
		Content         respjson.Field
		ModelProvenance respjson.Field
		Prompt          respjson.Field
		SessionID       respjson.Field
		Type            respjson.Field
		CreatedAt       respjson.Field
		DeleteAfter     respjson.Field
		DeletedAt       respjson.Field
		Reason          respjson.Field
		FailureReason   respjson.Field
		Bucket          respjson.Field
		Key             respjson.Field
		Region          respjson.Field
		Bytes           respjson.Field
		Sha256          respjson.Field
		MessageID       respjson.Field
		TimeClicked     respjson.Field
		To              respjson.Field
		URL             respjson.Field
		Recording       respjson.Field
		Status          respjson.Field
		StatusDetail    respjson.Field
		PreviousStatus  respjson.Field
		EndedAt         respjson.Field
		LastSeq         respjson.Field
		SegmentCount    respjson.Field
		raw             string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayload is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayload provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayload struct {
	CallControlID string `json:"call_control_id"`
	CallLegID     string `json:"call_leg_id"`
	CallSessionID string `json:"call_session_id"`
	ClientState   string `json:"client_state"`
	ConnectionID  string `json:"connection_id"`
	// This field is a union of [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string],
	// [OutboundMessagePayloadFrom], [string], [string], [string], [string], [string],
	// [MessagingInboundMessagePayloadFrom], [WhatsappMessageEchoDataPayloadFrom]
	From UnwrapWebhookEventUnionDataPayloadFrom `json:"from"`
	// This field is a union of [[]CallAIGatherEndedPayloadMessageHistory],
	// [[]CallAIGatherMessageHistoryUpdatedPayloadMessageHistory],
	// [[]CallAIGatherPartialResultsPayloadMessageHistory]
	MessageHistory UnwrapWebhookEventUnionDataPayloadMessageHistory `json:"message_history"`
	// This field is a union of [map[string]any], [string], [string], [string],
	// [string], [string], [string], [string]
	Result UnwrapWebhookEventUnionDataPayloadResult `json:"result"`
	Status string                                   `json:"status"`
	// This field is a union of [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string], [string], [string],
	// [string], [string], [string], [string], [string], [string],
	// [[]OutboundMessagePayloadTo], [string], [string], [string], [string], [string],
	// [MessagingInboundMessagePayloadToUnion], [string]
	To UnwrapWebhookEventUnionDataPayloadTo `json:"to"`
	// This field is from variant [CallAIGatherPartialResultsPayload].
	PartialResults map[string]any `json:"partial_results"`
	AssistantID    string         `json:"assistant_id"`
	ConversationID string         `json:"conversation_id"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayload].
	ConversationInsights []CallAnalyzedWebhookEventDataPayloadConversationInsight `json:"conversation_insights"`
	// This field is a union of [CallAnalyzedWebhookEventDataPayloadCostUnion],
	// [OutboundMessagePayloadCost], [MessagingInboundMessagePayloadCost],
	// [WhatsappMessageEchoDataPayloadCost]
	Cost        UnwrapWebhookEventUnionDataPayloadCost `json:"cost"`
	DurationSec int64                                  `json:"duration_sec"`
	LlmModel    string                                 `json:"llm_model"`
	Reason      string                                 `json:"reason"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayload].
	Recordings       []CallAnalyzedWebhookEventDataPayloadRecording `json:"recordings"`
	SttModel         string                                         `json:"stt_model"`
	TtsModelID       string                                         `json:"tts_model_id"`
	TtsProvider      string                                         `json:"tts_provider"`
	TtsVoiceID       string                                         `json:"tts_voice_id"`
	CustomHeaders    []CustomSipHeader                              `json:"custom_headers"`
	SipHeaders       []InboundSipHeader                             `json:"sip_headers"`
	StartTime        time.Time                                      `json:"start_time"`
	State            string                                         `json:"state"`
	Tags             []string                                       `json:"tags"`
	CallingPartyType string                                         `json:"calling_party_type"`
	// This field is a union of [[]CallConversationEndedPayloadMessage],
	// [[]CallConversationMessagesAddedWebhookEventDataPayloadMessage]
	Messages UnwrapWebhookEventUnionDataPayloadMessages `json:"messages"`
	// This field is from variant [CallConversationInsightsGeneratedPayload].
	InsightGroupID string `json:"insight_group_id"`
	// This field is from variant [CallConversationInsightsGeneratedPayload].
	Results []CallConversationInsightsGeneratedPayloadResult `json:"results"`
	// This field is from variant [CallCostWebhookEventDataPayload].
	BilledDurationSecs int64  `json:"billed_duration_secs"`
	BillingGroupID     string `json:"billing_group_id"`
	// This field is from variant [CallCostWebhookEventDataPayload].
	CostParts  []CallCostWebhookEventDataPayloadCostPart `json:"cost_parts"`
	OccurredAt time.Time                                 `json:"occurred_at"`
	// This field is from variant [CallCostWebhookEventDataPayload].
	TotalCost string `json:"total_cost"`
	// This field is from variant [CallDeepfakeDetectionErrorWebhookEventDataPayload].
	ErrorMessage string `json:"error_message"`
	// This field is from variant [CallDeepfakeDetectionResultWebhookEventDataPayload].
	Consistency float64 `json:"consistency"`
	// This field is from variant [CallDeepfakeDetectionResultWebhookEventDataPayload].
	Score float64 `json:"score"`
	// This field is from variant [CallDtmfReceivedPayload].
	Digit string `json:"digit"`
	// This field is from variant [CallEnqueuedPayload].
	CurrentPosition int64  `json:"current_position"`
	Queue           string `json:"queue"`
	// This field is from variant [CallEnqueuedPayload].
	QueueAvgWaitTimeSecs int64  `json:"queue_avg_wait_time_secs"`
	StreamType           string `json:"stream_type"`
	// This field is from variant [CallGatherEndedPayload].
	Digits string `json:"digits"`
	// This field is from variant [CallHangupPayload].
	CallQualityStats CallHangupPayloadCallQualityStats `json:"call_quality_stats"`
	HangupCause      string                            `json:"hangup_cause"`
	// This field is from variant [CallHangupPayload].
	HangupSource string `json:"hangup_source"`
	// This field is from variant [CallHangupPayload].
	SipHangupCause string `json:"sip_hangup_cause"`
	// This field is from variant [CallInitiatedPayload].
	CallScreeningResult string `json:"call_screening_result"`
	// This field is from variant [CallInitiatedPayload].
	CallerIDName string `json:"caller_id_name"`
	// This field is from variant [CallInitiatedPayload].
	ConnectionCodecs string `json:"connection_codecs"`
	Direction        string `json:"direction"`
	// This field is from variant [CallInitiatedPayload].
	OfferedCodecs string `json:"offered_codecs"`
	// This field is from variant [CallInitiatedPayload].
	ShakenStirAttestation string `json:"shaken_stir_attestation"`
	// This field is from variant [CallInitiatedPayload].
	ShakenStirValidated bool `json:"shaken_stir_validated"`
	// This field is from variant [CallLeftQueuePayload].
	QueuePosition int64 `json:"queue_position"`
	// This field is from variant [CallLeftQueuePayload].
	WaitTimeSecs      int64  `json:"wait_time_secs"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountType   string `json:"bank_account_type"`
	BankRoutingNumber string `json:"bank_routing_number"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	ChargeID string `json:"charge_id"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	ConnectorError CallPaymentCompletedWebhookEventDataPayloadConnectorErrorUnion `json:"connector_error"`
	ExpirationDate string                                                         `json:"expiration_date"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	PayErrorCode          string `json:"pay_error_code"`
	PaymentCardNumber     string `json:"payment_card_number"`
	PaymentCardPostalCode string `json:"payment_card_postal_code"`
	PaymentCardType       string `json:"payment_card_type"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	PaymentConfirmationCode string `json:"payment_confirmation_code"`
	PaymentConnector        string `json:"payment_connector"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	PaymentError  string `json:"payment_error"`
	PaymentMethod string `json:"payment_method"`
	SecurityCode  string `json:"security_code"`
	// This field is from variant [CallPaymentCompletedWebhookEventDataPayload].
	TokenID string `json:"token_id"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	Attempt int64 `json:"attempt"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	ErrorType string `json:"error_type"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	PaymentStatus string `json:"payment_status"`
	// This field is from variant [CallPaymentProgressWebhookEventDataPayload].
	PaymentStep string `json:"payment_step"`
	MediaName   string `json:"media_name"`
	MediaURL    string `json:"media_url"`
	Overlay     bool   `json:"overlay"`
	// This field is from variant [CallPlaybackEndedPayload].
	StatusDetail string `json:"status_detail"`
	Channels     string `json:"channels"`
	// This field is a union of [CallRecordingSavedPayloadPublicRecordingURLs],
	// [ConferenceRecordingSavedPayloadPublicRecordingURLs]
	PublicRecordingURLs UnwrapWebhookEventUnionDataPayloadPublicRecordingURLs `json:"public_recording_urls"`
	RecordingEndedAt    time.Time                                             `json:"recording_ended_at"`
	RecordingStartedAt  time.Time                                             `json:"recording_started_at"`
	// This field is a union of [CallRecordingSavedPayloadRecordingURLs],
	// [ConferenceRecordingSavedPayloadRecordingURLs]
	RecordingURLs UnwrapWebhookEventUnionDataPayloadRecordingURLs `json:"recording_urls"`
	RecordingID   string                                          `json:"recording_id"`
	// This field is from variant [CallRecordingTranscriptionSavedPayload].
	RecordingTranscriptionID string `json:"recording_transcription_id"`
	// This field is from variant [CallRecordingTranscriptionSavedPayload].
	TranscriptionText string `json:"transcription_text"`
	SipNotifyResponse int64  `json:"sip_notify_response"`
	// This field is from variant [CallSiprecFailedPayload].
	FailureCause  string `json:"failure_cause"`
	FailureReason string `json:"failure_reason"`
	// This field is from variant [CallStreamingFailedPayload].
	StreamID string `json:"stream_id"`
	// This field is from variant [CallStreamingFailedPayload].
	StreamParams         CallStreamingFailedPayloadStreamParams `json:"stream_params"`
	StreamURL            string                                 `json:"stream_url"`
	ConferenceID         string                                 `json:"conference_id"`
	CreatorCallSessionID string                                 `json:"creator_call_session_id"`
	// This field is from variant [ConferenceRecordingSavedPayload].
	Format string `json:"format"`
	ID     string `json:"id"`
	// This field is a union of [OutboundMessagePayloadBody],
	// [MessagingInboundMessagePayloadBody], [WhatsappMessageEchoDataPayloadBody]
	Body UnwrapWebhookEventUnionDataPayloadBody `json:"body"`
	// This field is a union of [[]OutboundMessagePayloadCc],
	// [[]MessagingInboundMessagePayloadCc]
	Cc UnwrapWebhookEventUnionDataPayloadCc `json:"cc"`
	// This field is from variant [OutboundMessagePayload].
	ChildMessageID string    `json:"child_message_id"`
	CompletedAt    time.Time `json:"completed_at"`
	// This field is a union of [OutboundMessagePayloadCostBreakdown],
	// [MessagingInboundMessagePayloadCostBreakdown]
	CostBreakdown UnwrapWebhookEventUnionDataPayloadCostBreakdown `json:"cost_breakdown"`
	Encoding      string                                          `json:"encoding"`
	// This field is a union of [[]MessagingError0b38e7044b],
	// [[]MessagingError0b38e7044b], [[]MessagingError0b38e7044b], [[]string]
	Errors UnwrapWebhookEventUnionDataPayloadErrors `json:"errors"`
	// This field is a union of [[]OutboundMessagePayloadMedia],
	// [[]MessagingInboundMessagePayloadMedia]
	Media              UnwrapWebhookEventUnionDataPayloadMedia `json:"media"`
	MessagingProfileID string                                  `json:"messaging_profile_id"`
	NumChars           int64                                   `json:"num_chars"`
	OrganizationID     string                                  `json:"organization_id"`
	// This field is from variant [OutboundMessagePayload].
	ParentMessageID string    `json:"parent_message_id"`
	Parts           int64     `json:"parts"`
	ReceivedAt      time.Time `json:"received_at"`
	RecordType      string    `json:"record_type"`
	SentAt          time.Time `json:"sent_at"`
	// This field is from variant [OutboundMessagePayload].
	SmartEncodingApplied  bool   `json:"smart_encoding_applied"`
	Subject               string `json:"subject"`
	TcrCampaignBillable   bool   `json:"tcr_campaign_billable"`
	TcrCampaignID         string `json:"tcr_campaign_id"`
	TcrCampaignRegistered string `json:"tcr_campaign_registered"`
	// This field is from variant [OutboundMessagePayload].
	TemplateID string `json:"template_id"`
	// This field is from variant [OutboundMessagePayload].
	TemplateName string    `json:"template_name"`
	Text         string    `json:"text"`
	Type         string    `json:"type"`
	ValidUntil   time.Time `json:"valid_until"`
	// This field is from variant [OutboundMessagePayload].
	WaitSeconds        float64 `json:"wait_seconds"`
	WebhookFailoverURL string  `json:"webhook_failover_url"`
	WebhookURL         string  `json:"webhook_url"`
	// This field is from variant [FaxDeliveredDataPayload].
	CallDurationSecs int64  `json:"call_duration_secs"`
	FaxID            string `json:"fax_id"`
	OriginalMediaURL string `json:"original_media_url"`
	// This field is from variant [FaxDeliveredDataPayload].
	PageCount int64  `json:"page_count"`
	UserID    string `json:"user_id"`
	// This field is from variant [FaxFailedDataPayload].
	InternalFailureReason string `json:"internal_failure_reason"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	ApprovalDeadline int64 `json:"approval_deadline"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	Decision string `json:"decision"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	Numbers []HostedNumberOrderEventWebhookEventDataPayloadNumber `json:"numbers"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	OrderID string `json:"order_id"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	OrderStatus string `json:"order_status"`
	// This field is from variant [HostedNumberOrderEventWebhookEventDataPayload].
	ProfileID string `json:"profile_id"`
	// This field is from variant [MessagingInboundMessagePayload].
	AutoresponseType string `json:"autoresponse_type"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	CustomerReference string `json:"customer_reference"`
	// This field is a union of [[]NumberOrderStatusUpdateDataPayloadPhoneNumber],
	// [[]string]
	PhoneNumbers UnwrapWebhookEventUnionDataPayloadPhoneNumbers `json:"phone_numbers"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	PhoneNumbersCount int64 `json:"phone_numbers_count"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	RequirementsMet bool `json:"requirements_met"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	SubNumberOrdersIDs []string `json:"sub_number_orders_ids"`
	// This field is from variant [NumberOrderStatusUpdateDataPayload].
	UpdatedAt    time.Time `json:"updated_at"`
	EnterpriseID string    `json:"enterprise_id"`
	// This field is from variant
	// [NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload].
	ReviewedAt time.Time `json:"reviewed_at"`
	// This field is from variant
	// [NumberReputationExternalVerificationStatusChangedWebhookEventDataPayload].
	RejectionReason string `json:"rejection_reason"`
	// This field is from variant
	// [NumberReputationNumberFlaggedWebhookEventDataPayload].
	ConfirmBy time.Time `json:"confirm_by"`
	// This field is from variant
	// [NumberReputationNumberFlaggedWebhookEventDataPayload].
	FlagReason      string `json:"flag_reason"`
	OwnershipStatus string `json:"ownership_status"`
	PhoneNumber     string `json:"phone_number"`
	// This field is from variant
	// [NumberReputationNumberFlaggedWebhookEventDataPayload].
	Source ReputationNumberSource `json:"source"`
	// This field is from variant
	// [NumberReputationNumberRemovedWebhookEventDataPayload].
	RemovalReason string `json:"removal_reason"`
	// This field is from variant
	// [NumberReputationNumberRemovedWebhookEventDataPayload].
	RemovedAt time.Time `json:"removed_at"`
	// This field is from variant [TranscriptionPayload].
	TranscriptionData TranscriptionPayloadTranscriptionData `json:"transcription_data"`
	// This field is from variant [WhatsappAccountUpdateDataPayload].
	Event  string `json:"event"`
	WabaID string `json:"waba_id"`
	// This field is from variant [WhatsappMessageEchoDataPayload].
	Origin string `json:"origin"`
	// This field is from variant [WhatsappWabaAddedWebhookEventDataPayload].
	EventID string `json:"event_id"`
	// This field is from variant [WhatsappWabaAddedWebhookEventDataPayload].
	HostedSignupID string `json:"hosted_signup_id"`
	JSON           struct {
		CallControlID            respjson.Field
		CallLegID                respjson.Field
		CallSessionID            respjson.Field
		ClientState              respjson.Field
		ConnectionID             respjson.Field
		From                     respjson.Field
		MessageHistory           respjson.Field
		Result                   respjson.Field
		Status                   respjson.Field
		To                       respjson.Field
		PartialResults           respjson.Field
		AssistantID              respjson.Field
		ConversationID           respjson.Field
		ConversationInsights     respjson.Field
		Cost                     respjson.Field
		DurationSec              respjson.Field
		LlmModel                 respjson.Field
		Reason                   respjson.Field
		Recordings               respjson.Field
		SttModel                 respjson.Field
		TtsModelID               respjson.Field
		TtsProvider              respjson.Field
		TtsVoiceID               respjson.Field
		CustomHeaders            respjson.Field
		SipHeaders               respjson.Field
		StartTime                respjson.Field
		State                    respjson.Field
		Tags                     respjson.Field
		CallingPartyType         respjson.Field
		Messages                 respjson.Field
		InsightGroupID           respjson.Field
		Results                  respjson.Field
		BilledDurationSecs       respjson.Field
		BillingGroupID           respjson.Field
		CostParts                respjson.Field
		OccurredAt               respjson.Field
		TotalCost                respjson.Field
		ErrorMessage             respjson.Field
		Consistency              respjson.Field
		Score                    respjson.Field
		Digit                    respjson.Field
		CurrentPosition          respjson.Field
		Queue                    respjson.Field
		QueueAvgWaitTimeSecs     respjson.Field
		StreamType               respjson.Field
		Digits                   respjson.Field
		CallQualityStats         respjson.Field
		HangupCause              respjson.Field
		HangupSource             respjson.Field
		SipHangupCause           respjson.Field
		CallScreeningResult      respjson.Field
		CallerIDName             respjson.Field
		ConnectionCodecs         respjson.Field
		Direction                respjson.Field
		OfferedCodecs            respjson.Field
		ShakenStirAttestation    respjson.Field
		ShakenStirValidated      respjson.Field
		QueuePosition            respjson.Field
		WaitTimeSecs             respjson.Field
		BankAccountNumber        respjson.Field
		BankAccountType          respjson.Field
		BankRoutingNumber        respjson.Field
		ChargeID                 respjson.Field
		ConnectorError           respjson.Field
		ExpirationDate           respjson.Field
		PayErrorCode             respjson.Field
		PaymentCardNumber        respjson.Field
		PaymentCardPostalCode    respjson.Field
		PaymentCardType          respjson.Field
		PaymentConfirmationCode  respjson.Field
		PaymentConnector         respjson.Field
		PaymentError             respjson.Field
		PaymentMethod            respjson.Field
		SecurityCode             respjson.Field
		TokenID                  respjson.Field
		Attempt                  respjson.Field
		ErrorType                respjson.Field
		PaymentStatus            respjson.Field
		PaymentStep              respjson.Field
		MediaName                respjson.Field
		MediaURL                 respjson.Field
		Overlay                  respjson.Field
		StatusDetail             respjson.Field
		Channels                 respjson.Field
		PublicRecordingURLs      respjson.Field
		RecordingEndedAt         respjson.Field
		RecordingStartedAt       respjson.Field
		RecordingURLs            respjson.Field
		RecordingID              respjson.Field
		RecordingTranscriptionID respjson.Field
		TranscriptionText        respjson.Field
		SipNotifyResponse        respjson.Field
		FailureCause             respjson.Field
		FailureReason            respjson.Field
		StreamID                 respjson.Field
		StreamParams             respjson.Field
		StreamURL                respjson.Field
		ConferenceID             respjson.Field
		CreatorCallSessionID     respjson.Field
		Format                   respjson.Field
		ID                       respjson.Field
		Body                     respjson.Field
		Cc                       respjson.Field
		ChildMessageID           respjson.Field
		CompletedAt              respjson.Field
		CostBreakdown            respjson.Field
		Encoding                 respjson.Field
		Errors                   respjson.Field
		Media                    respjson.Field
		MessagingProfileID       respjson.Field
		NumChars                 respjson.Field
		OrganizationID           respjson.Field
		ParentMessageID          respjson.Field
		Parts                    respjson.Field
		ReceivedAt               respjson.Field
		RecordType               respjson.Field
		SentAt                   respjson.Field
		SmartEncodingApplied     respjson.Field
		Subject                  respjson.Field
		TcrCampaignBillable      respjson.Field
		TcrCampaignID            respjson.Field
		TcrCampaignRegistered    respjson.Field
		TemplateID               respjson.Field
		TemplateName             respjson.Field
		Text                     respjson.Field
		Type                     respjson.Field
		ValidUntil               respjson.Field
		WaitSeconds              respjson.Field
		WebhookFailoverURL       respjson.Field
		WebhookURL               respjson.Field
		CallDurationSecs         respjson.Field
		FaxID                    respjson.Field
		OriginalMediaURL         respjson.Field
		PageCount                respjson.Field
		UserID                   respjson.Field
		InternalFailureReason    respjson.Field
		ApprovalDeadline         respjson.Field
		Decision                 respjson.Field
		Numbers                  respjson.Field
		OrderID                  respjson.Field
		OrderStatus              respjson.Field
		ProfileID                respjson.Field
		AutoresponseType         respjson.Field
		CreatedAt                respjson.Field
		CustomerReference        respjson.Field
		PhoneNumbers             respjson.Field
		PhoneNumbersCount        respjson.Field
		RequirementsMet          respjson.Field
		SubNumberOrdersIDs       respjson.Field
		UpdatedAt                respjson.Field
		EnterpriseID             respjson.Field
		ReviewedAt               respjson.Field
		RejectionReason          respjson.Field
		ConfirmBy                respjson.Field
		FlagReason               respjson.Field
		OwnershipStatus          respjson.Field
		PhoneNumber              respjson.Field
		Source                   respjson.Field
		RemovalReason            respjson.Field
		RemovedAt                respjson.Field
		TranscriptionData        respjson.Field
		Event                    respjson.Field
		WabaID                   respjson.Field
		Origin                   respjson.Field
		EventID                  respjson.Field
		HostedSignupID           respjson.Field
		raw                      string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadFrom is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadFrom provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type UnwrapWebhookEventUnionDataPayloadFrom struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [OutboundMessagePayloadFrom].
	AgentID string `json:"agent_id"`
	// This field is from variant [OutboundMessagePayloadFrom].
	AgentName   string `json:"agent_name"`
	Carrier     string `json:"carrier"`
	LineType    string `json:"line_type"`
	PhoneNumber string `json:"phone_number"`
	// This field is from variant [MessagingInboundMessagePayloadFrom].
	Status string `json:"status"`
	JSON   struct {
		OfString    respjson.Field
		AgentID     respjson.Field
		AgentName   respjson.Field
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		raw         string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadMessageHistory is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadMessageHistory
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCallAIGatherEndedPayloadMessageHistoryArray
// OfCallAIGatherMessageHistoryUpdatedPayloadMessageHistoryArray
// OfCallAIGatherPartialResultsPayloadMessageHistoryArray]
type UnwrapWebhookEventUnionDataPayloadMessageHistory struct {
	// This field will be present if the value is a
	// [[]CallAIGatherEndedPayloadMessageHistory] instead of an object.
	OfCallAIGatherEndedPayloadMessageHistoryArray []CallAIGatherEndedPayloadMessageHistory `json:",inline"`
	// This field will be present if the value is a
	// [[]CallAIGatherMessageHistoryUpdatedPayloadMessageHistory] instead of an object.
	OfCallAIGatherMessageHistoryUpdatedPayloadMessageHistoryArray []CallAIGatherMessageHistoryUpdatedPayloadMessageHistory `json:",inline"`
	// This field will be present if the value is a
	// [[]CallAIGatherPartialResultsPayloadMessageHistory] instead of an object.
	OfCallAIGatherPartialResultsPayloadMessageHistoryArray []CallAIGatherPartialResultsPayloadMessageHistory `json:",inline"`
	JSON                                                   struct {
		OfCallAIGatherEndedPayloadMessageHistoryArray                 respjson.Field
		OfCallAIGatherMessageHistoryUpdatedPayloadMessageHistoryArray respjson.Field
		OfCallAIGatherPartialResultsPayloadMessageHistoryArray        respjson.Field
		raw                                                           string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadMessageHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadResult is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadResult provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCallAIGatherEndedPayloadResult
// OfCallPaymentCompletedWebhookEventDataPayloadResult]
type UnwrapWebhookEventUnionDataPayloadResult struct {
	// This field will be present if the value is a [any] instead of an object.
	OfCallAIGatherEndedPayloadResult any `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfCallPaymentCompletedWebhookEventDataPayloadResult string `json:",inline"`
	JSON                                                struct {
		OfCallAIGatherEndedPayloadResult                    respjson.Field
		OfCallPaymentCompletedWebhookEventDataPayloadResult respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadTo is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadTo provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfOutboundMessagePayloadToArray OfRecipientList]
type UnwrapWebhookEventUnionDataPayloadTo struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [[]OutboundMessagePayloadTo]
	// instead of an object.
	OfOutboundMessagePayloadToArray []OutboundMessagePayloadTo `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadToRecipientListItem] instead of an object.
	OfRecipientList []MessagingInboundMessagePayloadToRecipientListItem `json:",inline"`
	JSON            struct {
		OfString                        respjson.Field
		OfOutboundMessagePayloadToArray respjson.Field
		OfRecipientList                 respjson.Field
		raw                             string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadCost is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadCost provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type UnwrapWebhookEventUnionDataPayloadCost struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayloadCostUnion].
	Breakdown []CallAnalyzedWebhookEventDataPayloadCostCallCostBreakdownBreakdown `json:"breakdown"`
	Currency  string                                                              `json:"currency"`
	// This field is from variant [CallAnalyzedWebhookEventDataPayloadCostUnion].
	Total  string `json:"total"`
	Amount string `json:"amount"`
	JSON   struct {
		OfString  respjson.Field
		Breakdown respjson.Field
		Currency  respjson.Field
		Total     respjson.Field
		Amount    respjson.Field
		raw       string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadMessages is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadMessages provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCallConversationEndedPayloadMessages
// OfCallConversationMessagesAddedWebhookEventDataPayloadMessages]
type UnwrapWebhookEventUnionDataPayloadMessages struct {
	// This field will be present if the value is a
	// [[]CallConversationEndedPayloadMessage] instead of an object.
	OfCallConversationEndedPayloadMessages []CallConversationEndedPayloadMessage `json:",inline"`
	// This field will be present if the value is a
	// [[]CallConversationMessagesAddedWebhookEventDataPayloadMessage] instead of an
	// object.
	OfCallConversationMessagesAddedWebhookEventDataPayloadMessages []CallConversationMessagesAddedWebhookEventDataPayloadMessage `json:",inline"`
	JSON                                                           struct {
		OfCallConversationEndedPayloadMessages                         respjson.Field
		OfCallConversationMessagesAddedWebhookEventDataPayloadMessages respjson.Field
		raw                                                            string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadMessages) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadPublicRecordingURLs is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadPublicRecordingURLs
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayloadPublicRecordingURLs struct {
	MP3  string `json:"mp3"`
	Wav  string `json:"wav"`
	JSON struct {
		MP3 respjson.Field
		Wav respjson.Field
		raw string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadPublicRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadRecordingURLs is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadRecordingURLs
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayloadRecordingURLs struct {
	MP3  string `json:"mp3"`
	Wav  string `json:"wav"`
	JSON struct {
		MP3 respjson.Field
		Wav respjson.Field
		raw string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadRecordingURLs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadBody is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayloadBody struct {
	// This field is a union of [string], [MessagingInboundMessagePayloadBodyTextUnion]
	Text UnwrapWebhookEventUnionDataPayloadBodyText `json:"text"`
	ID   string                                     `json:"id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Edit       MessagingInboundMessagePayloadBodyEdit `json:"edit"`
	ForeignID  string                                 `json:"foreign_id"`
	From       string                                 `json:"from"`
	FromUserID string                                 `json:"from_user_id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Location MessagingInboundMessagePayloadBodyLocation `json:"location"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Revoke MessagingInboundMessagePayloadBodyRevoke `json:"revoke"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	SuggestionResponse MessagingInboundMessagePayloadBodySuggestionResponse `json:"suggestion_response"`
	Timestamp          string                                               `json:"timestamp"`
	Type               string                                               `json:"type"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	UserFile MessagingInboundMessagePayloadBodyUserFile `json:"user_file"`
	JSON     struct {
		Text               respjson.Field
		ID                 respjson.Field
		Edit               respjson.Field
		ForeignID          respjson.Field
		From               respjson.Field
		FromUserID         respjson.Field
		Location           respjson.Field
		Revoke             respjson.Field
		SuggestionResponse respjson.Field
		Timestamp          respjson.Field
		Type               respjson.Field
		UserFile           respjson.Field
		raw                string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadBodyText is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadBodyText provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type UnwrapWebhookEventUnionDataPayloadBodyText struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [MessagingInboundMessagePayloadBodyTextUnion].
	Body string `json:"body"`
	JSON struct {
		OfString respjson.Field
		Body     respjson.Field
		raw      string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadBodyText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadCc is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadCc provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadCcArray
// OfMessagingInboundMessagePayloadCcArray]
type UnwrapWebhookEventUnionDataPayloadCc struct {
	// This field will be present if the value is a [[]OutboundMessagePayloadCc]
	// instead of an object.
	OfOutboundMessagePayloadCcArray []OutboundMessagePayloadCc `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadCc] instead of an object.
	OfMessagingInboundMessagePayloadCcArray []MessagingInboundMessagePayloadCc `json:",inline"`
	JSON                                    struct {
		OfOutboundMessagePayloadCcArray         respjson.Field
		OfMessagingInboundMessagePayloadCcArray respjson.Field
		raw                                     string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadCc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadCostBreakdown is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadCostBreakdown
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayloadCostBreakdown struct {
	// This field is a union of [OutboundMessagePayloadCostBreakdownCarrierFee],
	// [MessagingInboundMessagePayloadCostBreakdownCarrierFee]
	CarrierFee UnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee `json:"carrier_fee"`
	// This field is a union of [OutboundMessagePayloadCostBreakdownRate],
	// [MessagingInboundMessagePayloadCostBreakdownRate]
	Rate UnwrapWebhookEventUnionDataPayloadCostBreakdownRate `json:"rate"`
	JSON struct {
		CarrierFee respjson.Field
		Rate       respjson.Field
		raw        string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee is an implicit
// subunion of [UnwrapWebhookEventUnion].
// UnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadCostBreakdownCarrierFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadCostBreakdownRate is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadCostBreakdownRate
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionDataPayloadCostBreakdownRate struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadCostBreakdownRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadErrors is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadErrors provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfMessagingError0b38e7044bArray OfStringArray]
type UnwrapWebhookEventUnionDataPayloadErrors struct {
	// This field will be present if the value is a [[]MessagingError0b38e7044b]
	// instead of an object.
	OfMessagingError0b38e7044bArray []MessagingError0b38e7044b `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfMessagingError0b38e7044bArray respjson.Field
		OfStringArray                   respjson.Field
		raw                             string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadErrors) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadMedia is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadMedia provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadMedia
// OfMessagingInboundMessagePayloadMedia]
type UnwrapWebhookEventUnionDataPayloadMedia struct {
	// This field will be present if the value is a [[]OutboundMessagePayloadMedia]
	// instead of an object.
	OfOutboundMessagePayloadMedia []OutboundMessagePayloadMedia `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadMedia] instead of an object.
	OfMessagingInboundMessagePayloadMedia []MessagingInboundMessagePayloadMedia `json:",inline"`
	JSON                                  struct {
		OfOutboundMessagePayloadMedia         respjson.Field
		OfMessagingInboundMessagePayloadMedia respjson.Field
		raw                                   string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataPayloadPhoneNumbers is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataPayloadPhoneNumbers
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfNumberOrderStatusUpdateDataPayloadPhoneNumbers OfStringArray]
type UnwrapWebhookEventUnionDataPayloadPhoneNumbers struct {
	// This field will be present if the value is a
	// [[]NumberOrderStatusUpdateDataPayloadPhoneNumber] instead of an object.
	OfNumberOrderStatusUpdateDataPayloadPhoneNumbers []NumberOrderStatusUpdateDataPayloadPhoneNumber `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfNumberOrderStatusUpdateDataPayloadPhoneNumbers respjson.Field
		OfStringArray                                    respjson.Field
		raw                                              string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataPayloadPhoneNumbers) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionMeta is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionMeta provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionMeta struct {
	Attempt     int64  `json:"attempt"`
	DeliveredTo string `json:"delivered_to"`
	JSON        struct {
		Attempt     respjson.Field
		DeliveredTo respjson.Field
		raw         string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
