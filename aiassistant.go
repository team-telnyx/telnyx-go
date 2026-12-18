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
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/team-telnyx/telnyx-go/v4/shared"
	"github.com/team-telnyx/telnyx-go/v4/shared/constant"
	"github.com/tidwall/gjson"
)

// Configure AI assistant specifications
//
// AIAssistantService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIAssistantService] method instead.
type AIAssistantService struct {
	Options []option.RequestOption
	// Configure AI assistant specifications
	Tests AIAssistantTestService
	// Configure AI assistant specifications
	CanaryDeploys AIAssistantCanaryDeployService
	// Configure AI assistant specifications
	ScheduledEvents AIAssistantScheduledEventService
	// Configure AI assistant specifications
	Tools AIAssistantToolService
	// Configure AI assistant specifications
	Versions AIAssistantVersionService
	// Configure AI assistant specifications
	Tags AIAssistantTagService
	// Configure AI assistant specifications
	Instructions AIAssistantInstructionService
	// Configure AI assistant specifications
	Deleted AIAssistantDeletedService
}

// NewAIAssistantService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAIAssistantService(opts ...option.RequestOption) (r AIAssistantService) {
	r = AIAssistantService{}
	r.Options = opts
	r.Tests = NewAIAssistantTestService(opts...)
	r.CanaryDeploys = NewAIAssistantCanaryDeployService(opts...)
	r.ScheduledEvents = NewAIAssistantScheduledEventService(opts...)
	r.Tools = NewAIAssistantToolService(opts...)
	r.Versions = NewAIAssistantVersionService(opts...)
	r.Tags = NewAIAssistantTagService(opts...)
	r.Instructions = NewAIAssistantInstructionService(opts...)
	r.Deleted = NewAIAssistantDeletedService(opts...)
	return
}

// Creates a new AI assistant from the provided configuration, including its model,
// instructions, and attached tools, and returns the created assistant.
func (r *AIAssistantService) New(ctx context.Context, params AIAssistantNewParams, opts ...option.RequestOption) (res *InferenceEmbedding, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "ai/assistants"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieve an AI Assistant configuration by `assistant_id`.
func (r *AIAssistantService) Get(ctx context.Context, assistantID string, query AIAssistantGetParams, opts ...option.RequestOption) (res *InferenceEmbedding, err error) {
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Updates the specified AI assistant's attributes and returns the updated
// assistant. The request can also control how the change is promoted across
// assistant versions. Every update saves a new version, and an assistant keeps at
// most 10 versions: once it has more, the oldest versions are permanently deleted,
// except the main version and any version referenced by a traffic distribution
// rule.
func (r *AIAssistantService) Update(ctx context.Context, assistantID string, body AIAssistantUpdateParams, opts ...option.RequestOption) (res *InferenceEmbedding, err error) {
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a list of all AI Assistants configured by the user.
func (r *AIAssistantService) List(ctx context.Context, opts ...option.RequestOption) (res *AssistantsList, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "ai/assistants"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Delete an AI Assistant by `assistant_id`.
//
// By default this performs a soft delete: the assistant moves to the Recently
// Deleted list and stays restorable for 30 days, after which it is permanently
// deleted automatically. The assistant's versions and TeXML application are
// preserved during the retention window.
//
// Pass `hard_delete=true` to skip the retention window and permanently delete the
// assistant immediately. A hard delete erases the assistant and all of its
// versions, and deletes its TeXML application unless phone numbers are still
// assigned to it. It does not delete conversations, recordings, shared tools the
// assistant referenced, or knowledge-base embeddings.
//
// Deletion fails with `400` if other assistants reference this one through a
// handoff tool or a conversation-flow edge — remove those references first.
func (r *AIAssistantService) Delete(ctx context.Context, assistantID string, body AIAssistantDeleteParams, opts ...option.RequestOption) (res *AIAssistantDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// This endpoint allows a client to send a chat message to a specific AI Assistant.
// The assistant processes the message and returns a relevant reply based on the
// current conversation context. Refer to the Conversation API to
// [create a conversation](https://developers.telnyx.com/api-reference/conversations/create-a-conversation),
// [filter existing conversations](https://developers.telnyx.com/api-reference/conversations/list-conversations),
// [fetch messages for a conversation](https://developers.telnyx.com/api-reference/conversations/get-conversation-messages),
// and
// [manually add messages to a conversation](https://developers.telnyx.com/api-reference/conversations/create-message).
func (r *AIAssistantService) Chat(ctx context.Context, assistantID string, body AIAssistantChatParams, opts ...option.RequestOption) (res *AIAssistantChatResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s/chat", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Clone an existing assistant, excluding telephony and messaging settings.
func (r *AIAssistantService) Clone(ctx context.Context, assistantID string, body AIAssistantCloneParams, opts ...option.RequestOption) (res *InferenceEmbedding, err error) {
	if !param.IsOmitted(body.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", body.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s/clone", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Get an assistant texml by `assistant_id`.
func (r *AIAssistantService) GetTexml(ctx context.Context, assistantID string, opts ...option.RequestOption) (res *string, err error) {
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s/texml", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Import assistants from external providers. Any assistant that has already been
// imported will be overwritten with its latest version from the importing
// provider.
func (r *AIAssistantService) Imports(ctx context.Context, params AIAssistantImportsParams, opts ...option.RequestOption) (res *AssistantsList, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "ai/assistants/import"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Restore a soft-deleted assistant from the Recently Deleted list.
//
// The assistant becomes fully active again with its versions and TeXML application
// as they were at deletion time. Restoring does not re-enable numbers or
// connections that were released separately after the deletion.
func (r *AIAssistantService) Restore(ctx context.Context, assistantID string, opts ...option.RequestOption) (res *InferenceEmbedding, err error) {
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s/restore", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Send an SMS message for an assistant. This endpoint:
//
//  1. Validates the assistant exists and has messaging profile configured
//  2. If should_create_conversation is true, creates a new conversation with
//     metadata
//  3. Sends the SMS message (If `text` is set, this will be sent. Otherwise, if
//     this is the first message in the conversation and the assistant has a
//     `greeting` configured, this will be sent. Otherwise the assistant will
//     generate the text to send.)
//  4. Updates conversation metadata if provided
//  5. Returns the conversation ID
func (r *AIAssistantService) SendSMS(ctx context.Context, assistantID string, params AIAssistantSendSMSParams, opts ...option.RequestOption) (res *AIAssistantSendSMSResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s/chat/sms", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Start a WhatsApp conversation with a customer from the business side. This
// endpoint:
//
//  1. Validates that `from` is a WhatsApp number on your account whose messaging
//     profile has this assistant configured
//  2. Creates a new `whatsapp_chat` conversation with the provided metadata
//  3. Asks the assistant to pick one of its approved WhatsApp templates and fill
//     its variables from `content`
//  4. Sends the template from `from` to `to`
//  5. Returns the conversation ID and the message ID
//
// When the customer replies, the reply is routed to the same conversation and the
// assistant answers within the 24-hour customer service window. The assistant
// needs a `whatsapp_template` tool with at least one approved template, data
// retention enabled and PII redaction disabled.
func (r *AIAssistantService) Whatsapp(ctx context.Context, assistantID string, params AIAssistantWhatsappParams, opts ...option.RequestOption) (res *AIAssistantWhatsappResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if assistantID == "" {
		err = errors.New("missing required assistant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/assistants/%s/chat/whatsapp", url.PathEscape(assistantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Assistant configuration including choice of LLM, custom instructions, and tools.
type AssistantParam struct {
	// The system instructions that the voice assistant uses during the gather command
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// The model to be used by the voice assistant.
	Model param.Opt[string] `json:"model,omitzero"`
	// This is necessary only if the model selected is from OpenAI. You would pass the
	// `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	// that refers to your OpenAI API Key. Warning: Free plans are unlikely to work
	// with this integration.
	OpenAIAPIKeyRef param.Opt[string] `json:"openai_api_key_ref,omitzero"`
	// The tools that the voice assistant can use.
	Tools []AssistantToolsUnionParam `json:"tools,omitzero"`
	paramObj
}

func (r AssistantParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AssistantToolsUnionParam struct {
	OfBookAppointment   *shared.BookAppointmentToolParam      `json:",omitzero,inline"`
	OfCheckAvailability *shared.CheckAvailabilityToolParam    `json:",omitzero,inline"`
	OfWebhook           *WebhookToolParam                     `json:",omitzero,inline"`
	OfHangup            *HangupToolParam                      `json:",omitzero,inline"`
	OfTransfer          *TransferToolParam                    `json:",omitzero,inline"`
	OfRetrieval         *shared.CallControlRetrievalToolParam `json:",omitzero,inline"`
	paramUnion
}

func (u AssistantToolsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfBookAppointment,
		u.OfCheckAvailability,
		u.OfWebhook,
		u.OfHangup,
		u.OfTransfer,
		u.OfRetrieval)
}
func (u *AssistantToolsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AssistantToolsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfBookAppointment) {
		return u.OfBookAppointment
	} else if !param.IsOmitted(u.OfCheckAvailability) {
		return u.OfCheckAvailability
	} else if !param.IsOmitted(u.OfWebhook) {
		return u.OfWebhook
	} else if !param.IsOmitted(u.OfHangup) {
		return u.OfHangup
	} else if !param.IsOmitted(u.OfTransfer) {
		return u.OfTransfer
	} else if !param.IsOmitted(u.OfRetrieval) {
		return u.OfRetrieval
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetBookAppointment() *shared.BookAppointmentToolParams {
	if vt := u.OfBookAppointment; vt != nil {
		return &vt.BookAppointment
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetCheckAvailability() *shared.CheckAvailabilityToolParams {
	if vt := u.OfCheckAvailability; vt != nil {
		return &vt.CheckAvailability
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetWebhook() *WebhookToolWebhookParam {
	if vt := u.OfWebhook; vt != nil {
		return &vt.Webhook
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetTimeoutMs() *int64 {
	if vt := u.OfWebhook; vt != nil && vt.TimeoutMs.Valid() {
		return &vt.TimeoutMs.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetHangup() *HangupToolParams {
	if vt := u.OfHangup; vt != nil {
		return &vt.Hangup
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetTransfer() *TransferToolTransferParam {
	if vt := u.OfTransfer; vt != nil {
		return &vt.Transfer
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetRetrieval() *shared.CallControlBucketIDsParam {
	if vt := u.OfRetrieval; vt != nil {
		return &vt.Retrieval
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolsUnionParam) GetType() *string {
	if vt := u.OfBookAppointment; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfCheckAvailability; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWebhook; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfHangup; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTransfer; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfRetrieval; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[AssistantToolsUnionParam](
		"type",
		apijson.Discriminator[shared.BookAppointmentToolParam]("book_appointment"),
		apijson.Discriminator[shared.CheckAvailabilityToolParam]("check_availability"),
		apijson.Discriminator[WebhookToolParam]("webhook"),
		apijson.Discriminator[HangupToolParam]("hangup"),
		apijson.Discriminator[TransferToolParam]("transfer"),
		apijson.Discriminator[shared.CallControlRetrievalToolParam]("retrieval"),
	)
}

// A remote agent, reachable over the A2A (Agent2Agent) protocol, that an assistant
// can delegate to. Tools are not configured here: at the start of every
// conversation the agent's card is fetched and one tool is derived per skill the
// card advertises.
type AssistantA2AAgent struct {
	// Identifies the agent and seeds the names of the tools derived from its card
	// (`a2a_<name>_<skill_id>`). Characters outside `[A-Za-z0-9_]` are replaced with
	// `_` before the tool name is built, so two agents whose names differ only in
	// punctuation collide and are rejected.
	Name string `json:"name" api:"required"`
	// The agent's base URL, or the URL of its agent card. At most 2,048 bytes once
	// UTF-8 encoded. `/.well-known/agent-card.json` is appended to the path unless it
	// already ends in `.json`. Must be an `http://` or `https://` URL for an
	// externally reachable host: internal destinations (`localhost`, private and
	// reserved IP ranges, `.local` domains) are rejected, and the hostname may not
	// contain a `{{...}}` placeholder. Placeholders in the path are allowed.
	URL string `json:"url" api:"required"`
	// When `true`, the assistant hands the turn straight back to the model and the
	// agent's answer is delivered into the conversation once it arrives, instead of
	// the caller waiting for it in silence.
	Async bool `json:"async"`
	// Headers sent when fetching this agent's card and on every call made to it. Use
	// them to authenticate to the agent.
	Headers []AssistantA2AAgentHeader `json:"headers"`
	// Filler messages spoken while a call to this agent is in progress.
	// `request_start` messages are spoken immediately when the call begins.
	// `request_response_delayed` messages are spoken after `timing_ms` has elapsed
	// only if the agent has not answered yet. Filler messages are not used when
	// `async` is `true`.
	Messages []AssistantA2AAgentMessagesUnion `json:"messages"`
	// How often, in milliseconds, to poll an agent task that has not finished yet.
	// Defaults to 500.
	PollIntervalMs int64 `json:"poll_interval_ms"`
	// Total budget, in milliseconds, for one call to this agent, including any time
	// spent polling a task that is still running. Omit to inherit the assistant's tool
	// timeout.
	TimeoutMs int64 `json:"timeout_ms"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		URL            respjson.Field
		Async          respjson.Field
		Headers        respjson.Field
		Messages       respjson.Field
		PollIntervalMs respjson.Field
		TimeoutMs      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantA2AAgent) RawJSON() string { return r.JSON.raw }
func (r *AssistantA2AAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AssistantA2AAgent to a AssistantA2AAgentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AssistantA2AAgentParam.Overrides()
func (r AssistantA2AAgent) ToParam() AssistantA2AAgentParam {
	return param.Override[AssistantA2AAgentParam](json.RawMessage(r.RawJSON()))
}

// A header sent when fetching an A2A agent's card and on every call made to that
// agent.
type AssistantA2AAgentHeader struct {
	// HTTP header name. May only contain alphanumeric characters, hyphens, and
	// underscores, or a `{{dynamic_variable}}` placeholder surrounded by those
	// characters.
	Name string `json:"name" api:"required"`
	// Header value, stored exactly as written. It may be a literal, a
	// `{{dynamic_variable}}`, or an
	// `{{#integration_secret}}identifier{{/integration_secret}}` section that resolves
	// to a stored integration secret when the conversation starts. Control characters
	// are not allowed. The encrypted `{{variable | encryption_secret_ref}}` form used
	// for per-caller credentials is not resolved here and is rejected when the
	// assistant is saved.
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
func (r AssistantA2AAgentHeader) RawJSON() string { return r.JSON.raw }
func (r *AssistantA2AAgentHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AssistantA2AAgentMessagesUnion contains all possible properties and values from
// [AssistantA2AAgentMessagesA2AAgentRequestStartMessage],
// [AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AssistantA2AAgentMessagesUnion struct {
	Content  string `json:"content"`
	Type     string `json:"type"`
	TimingMs int64  `json:"timing_ms"`
	JSON     struct {
		Content  respjson.Field
		Type     respjson.Field
		TimingMs respjson.Field
		raw      string
	} `json:"-"`
}

func (u AssistantA2AAgentMessagesUnion) AsA2AAgentRequestStartMessage() (v AssistantA2AAgentMessagesA2AAgentRequestStartMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantA2AAgentMessagesUnion) AsA2AAgentRequestResponseDelayedMessage() (v AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AssistantA2AAgentMessagesUnion) RawJSON() string { return u.JSON.raw }

func (r *AssistantA2AAgentMessagesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantA2AAgentMessagesA2AAgentRequestStartMessage struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// Speak the filler message immediately when the call to the agent begins.
	Type constant.RequestStart `json:"type" default:"request_start"`
	// An optional delay value. This value is ignored for `request_start` messages.
	TimingMs int64 `json:"timing_ms"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Type        respjson.Field
		TimingMs    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantA2AAgentMessagesA2AAgentRequestStartMessage) RawJSON() string { return r.JSON.raw }
func (r *AssistantA2AAgentMessagesA2AAgentRequestStartMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessage struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// How long to wait, in milliseconds, before speaking this message.
	TimingMs int64 `json:"timing_ms" api:"required"`
	// Speak the filler message only if the agent has not answered yet after
	// `timing_ms`.
	Type constant.RequestResponseDelayed `json:"type" default:"request_response_delayed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		TimingMs    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A remote agent, reachable over the A2A (Agent2Agent) protocol, that an assistant
// can delegate to. Tools are not configured here: at the start of every
// conversation the agent's card is fetched and one tool is derived per skill the
// card advertises.
//
// The properties Name, URL are required.
type AssistantA2AAgentParam struct {
	// Identifies the agent and seeds the names of the tools derived from its card
	// (`a2a_<name>_<skill_id>`). Characters outside `[A-Za-z0-9_]` are replaced with
	// `_` before the tool name is built, so two agents whose names differ only in
	// punctuation collide and are rejected.
	Name string `json:"name" api:"required"`
	// The agent's base URL, or the URL of its agent card. At most 2,048 bytes once
	// UTF-8 encoded. `/.well-known/agent-card.json` is appended to the path unless it
	// already ends in `.json`. Must be an `http://` or `https://` URL for an
	// externally reachable host: internal destinations (`localhost`, private and
	// reserved IP ranges, `.local` domains) are rejected, and the hostname may not
	// contain a `{{...}}` placeholder. Placeholders in the path are allowed.
	URL string `json:"url" api:"required"`
	// When `true`, the assistant hands the turn straight back to the model and the
	// agent's answer is delivered into the conversation once it arrives, instead of
	// the caller waiting for it in silence.
	Async param.Opt[bool] `json:"async,omitzero"`
	// How often, in milliseconds, to poll an agent task that has not finished yet.
	// Defaults to 500.
	PollIntervalMs param.Opt[int64] `json:"poll_interval_ms,omitzero"`
	// Total budget, in milliseconds, for one call to this agent, including any time
	// spent polling a task that is still running. Omit to inherit the assistant's tool
	// timeout.
	TimeoutMs param.Opt[int64] `json:"timeout_ms,omitzero"`
	// Headers sent when fetching this agent's card and on every call made to it. Use
	// them to authenticate to the agent.
	Headers []AssistantA2AAgentHeaderParam `json:"headers,omitzero"`
	// Filler messages spoken while a call to this agent is in progress.
	// `request_start` messages are spoken immediately when the call begins.
	// `request_response_delayed` messages are spoken after `timing_ms` has elapsed
	// only if the agent has not answered yet. Filler messages are not used when
	// `async` is `true`.
	Messages []AssistantA2AAgentMessagesUnionParam `json:"messages,omitzero"`
	paramObj
}

func (r AssistantA2AAgentParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantA2AAgentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantA2AAgentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A header sent when fetching an A2A agent's card and on every call made to that
// agent.
//
// The properties Name, Value are required.
type AssistantA2AAgentHeaderParam struct {
	// HTTP header name. May only contain alphanumeric characters, hyphens, and
	// underscores, or a `{{dynamic_variable}}` placeholder surrounded by those
	// characters.
	Name string `json:"name" api:"required"`
	// Header value, stored exactly as written. It may be a literal, a
	// `{{dynamic_variable}}`, or an
	// `{{#integration_secret}}identifier{{/integration_secret}}` section that resolves
	// to a stored integration secret when the conversation starts. Control characters
	// are not allowed. The encrypted `{{variable | encryption_secret_ref}}` form used
	// for per-caller credentials is not resolved here and is rejected when the
	// assistant is saved.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r AssistantA2AAgentHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantA2AAgentHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantA2AAgentHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AssistantA2AAgentMessagesUnionParam struct {
	OfA2AAgentRequestStartMessage           *AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam           `json:",omitzero,inline"`
	OfA2AAgentRequestResponseDelayedMessage *AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessageParam `json:",omitzero,inline"`
	paramUnion
}

func (u AssistantA2AAgentMessagesUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfA2AAgentRequestStartMessage, u.OfA2AAgentRequestResponseDelayedMessage)
}
func (u *AssistantA2AAgentMessagesUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AssistantA2AAgentMessagesUnionParam) asAny() any {
	if !param.IsOmitted(u.OfA2AAgentRequestStartMessage) {
		return u.OfA2AAgentRequestStartMessage
	} else if !param.IsOmitted(u.OfA2AAgentRequestResponseDelayedMessage) {
		return u.OfA2AAgentRequestResponseDelayedMessage
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantA2AAgentMessagesUnionParam) GetContent() *string {
	if vt := u.OfA2AAgentRequestStartMessage; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfA2AAgentRequestResponseDelayedMessage; vt != nil {
		return (*string)(&vt.Content)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantA2AAgentMessagesUnionParam) GetType() *string {
	if vt := u.OfA2AAgentRequestStartMessage; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfA2AAgentRequestResponseDelayedMessage; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantA2AAgentMessagesUnionParam) GetTimingMs() *int64 {
	if vt := u.OfA2AAgentRequestStartMessage; vt != nil && vt.TimingMs.Valid() {
		return &vt.TimingMs.Value
	} else if vt := u.OfA2AAgentRequestResponseDelayedMessage; vt != nil {
		return (*int64)(&vt.TimingMs)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[AssistantA2AAgentMessagesUnionParam](
		"",
		apijson.Variant[AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam](gjson.JSON),
		apijson.Variant[AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessageParam](gjson.JSON),
	)
}

// The properties Content, Type are required.
type AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// An optional delay value. This value is ignored for `request_start` messages.
	TimingMs param.Opt[int64] `json:"timing_ms,omitzero"`
	// Speak the filler message immediately when the call to the agent begins.
	//
	// This field can be elided, and will marshal its zero value as "request_start".
	Type constant.RequestStart `json:"type" default:"request_start"`
	paramObj
}

func (r AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Content, TimingMs, Type are required.
type AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessageParam struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// How long to wait, in milliseconds, before speaking this message.
	TimingMs int64 `json:"timing_ms" api:"required"`
	// Speak the filler message only if the agent has not answered yet after
	// `timing_ms`.
	//
	// This field can be elided, and will marshal its zero value as
	// "request_response_delayed".
	Type constant.RequestResponseDelayed `json:"type" default:"request_response_delayed"`
	paramObj
}

func (r AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantA2AAgentMessagesA2AAgentRequestResponseDelayedMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Reference to a connected integration attached to an assistant. Discover
// available integrations with `/ai/integrations` and connected integrations with
// `/ai/integrations/connections`.
type AssistantIntegration struct {
	// Catalog integration ID to attach. This is the `id` from the integrations catalog
	// at `/ai/integrations` (the same value also appears as `integration_id` on
	// entries returned by `/ai/integrations/connections`). It is **not** the
	// connection-level `id` from `/ai/integrations/connections`.
	IntegrationID string `json:"integration_id" api:"required"`
	// Optional per-assistant allowlist of integration tool names. When omitted or
	// empty, all tools allowed by the connected integration are available to the
	// assistant.
	AllowedList []string `json:"allowed_list"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IntegrationID respjson.Field
		AllowedList   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantIntegration) RawJSON() string { return r.JSON.raw }
func (r *AssistantIntegration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AssistantIntegration to a AssistantIntegrationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AssistantIntegrationParam.Overrides()
func (r AssistantIntegration) ToParam() AssistantIntegrationParam {
	return param.Override[AssistantIntegrationParam](json.RawMessage(r.RawJSON()))
}

// Reference to a connected integration attached to an assistant. Discover
// available integrations with `/ai/integrations` and connected integrations with
// `/ai/integrations/connections`.
//
// The property IntegrationID is required.
type AssistantIntegrationParam struct {
	// Catalog integration ID to attach. This is the `id` from the integrations catalog
	// at `/ai/integrations` (the same value also appears as `integration_id` on
	// entries returned by `/ai/integrations/connections`). It is **not** the
	// connection-level `id` from `/ai/integrations/connections`.
	IntegrationID string `json:"integration_id" api:"required"`
	// Optional per-assistant allowlist of integration tool names. When omitted or
	// empty, all tools allowed by the connected integration are available to the
	// assistant.
	AllowedList []string `json:"allowed_list,omitzero"`
	paramObj
}

func (r AssistantIntegrationParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantIntegrationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantIntegrationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Reference to an MCP server attached to an assistant. Create and manage MCP
// servers with the `/ai/mcp_servers` endpoints, then attach them to assistants by
// ID.
type AssistantMcpServer struct {
	// ID of the MCP server to attach. This must be the `id` of an MCP server returned
	// by the `/ai/mcp_servers` endpoints.
	ID string `json:"id" api:"required"`
	// Optional per-assistant allowlist of MCP tool names. When omitted, the assistant
	// uses the MCP server's configured `allowed_tools`.
	AllowedTools []string `json:"allowed_tools"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AllowedTools respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantMcpServer) RawJSON() string { return r.JSON.raw }
func (r *AssistantMcpServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AssistantMcpServer to a AssistantMcpServerParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AssistantMcpServerParam.Overrides()
func (r AssistantMcpServer) ToParam() AssistantMcpServerParam {
	return param.Override[AssistantMcpServerParam](json.RawMessage(r.RawJSON()))
}

// Reference to an MCP server attached to an assistant. Create and manage MCP
// servers with the `/ai/mcp_servers` endpoints, then attach them to assistants by
// ID.
//
// The property ID is required.
type AssistantMcpServerParam struct {
	// ID of the MCP server to attach. This must be the `id` of an MCP server returned
	// by the `/ai/mcp_servers` endpoints.
	ID string `json:"id" api:"required"`
	// Optional per-assistant allowlist of MCP tool names. When omitted, the assistant
	// uses the MCP server's configured `allowed_tools`.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	paramObj
}

func (r AssistantMcpServerParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantMcpServerParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantMcpServerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AssistantToolUnion contains all possible properties and values from
// [AssistantToolFunction], [InferenceEmbeddingWebhookToolParamsResp],
// [AssistantToolClientSideTool], [RetrievalTool], [AssistantToolHandoff],
// [AssistantToolHangup], [AssistantToolTransfer], [AssistantToolInvite],
// [AssistantToolRefer], [AssistantToolSendDtmf], [AssistantToolSendMessage],
// [AssistantToolSkipTurn], [AssistantToolVision], [AssistantToolPay],
// [AssistantToolUpdateDynamicVariables].
//
// Use the [AssistantToolUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AssistantToolUnion struct {
	// This field is from variant [AssistantToolFunction].
	Function FunctionDefinition `json:"function"`
	// Any of "function", "webhook", "client_side_tool", "retrieval", "handoff",
	// "hangup", "transfer", "invite", "refer", "send_dtmf", "send_message",
	// "skip_turn", "vision", "pay", "update_dynamic_variables".
	Type   string `json:"type"`
	Shared bool   `json:"shared"`
	// This field is from variant [InferenceEmbeddingWebhookToolParamsResp].
	Webhook InferenceEmbeddingWebhookToolParamsWebhookResp `json:"webhook"`
	// This field is from variant [InferenceEmbeddingWebhookToolParamsResp].
	TimeoutMs int64 `json:"timeout_ms"`
	// This field is from variant [AssistantToolClientSideTool].
	ClientSideTool AssistantToolClientSideToolClientSideTool `json:"client_side_tool"`
	// This field is from variant [RetrievalTool].
	Retrieval BucketIDs `json:"retrieval"`
	// This field is from variant [AssistantToolHandoff].
	Handoff AssistantToolHandoffHandoff `json:"handoff"`
	// This field is from variant [AssistantToolHangup].
	Hangup HangupToolParamsResp `json:"hangup"`
	// This field is from variant [AssistantToolTransfer].
	Transfer AssistantToolTransferTransfer `json:"transfer"`
	// This field is from variant [AssistantToolInvite].
	Invite AssistantToolInviteInvite `json:"invite"`
	// This field is from variant [AssistantToolRefer].
	Refer AssistantToolReferRefer `json:"refer"`
	// This field is from variant [AssistantToolSendDtmf].
	SendDtmf map[string]any `json:"send_dtmf"`
	// This field is from variant [AssistantToolSendMessage].
	SendMessage AssistantToolSendMessageSendMessage `json:"send_message"`
	// This field is from variant [AssistantToolSkipTurn].
	SkipTurn AssistantToolSkipTurnSkipTurn `json:"skip_turn"`
	// This field is from variant [AssistantToolVision].
	Vision VisionToolParamsResp `json:"vision"`
	// This field is from variant [AssistantToolPay].
	Pay PayToolParamsResp `json:"pay"`
	// This field is from variant [AssistantToolUpdateDynamicVariables].
	UpdateDynamicVariables UpdateDynamicVariablesToolParamsResp `json:"update_dynamic_variables"`
	JSON                   struct {
		Function               respjson.Field
		Type                   respjson.Field
		Shared                 respjson.Field
		Webhook                respjson.Field
		TimeoutMs              respjson.Field
		ClientSideTool         respjson.Field
		Retrieval              respjson.Field
		Handoff                respjson.Field
		Hangup                 respjson.Field
		Transfer               respjson.Field
		Invite                 respjson.Field
		Refer                  respjson.Field
		SendDtmf               respjson.Field
		SendMessage            respjson.Field
		SkipTurn               respjson.Field
		Vision                 respjson.Field
		Pay                    respjson.Field
		UpdateDynamicVariables respjson.Field
		raw                    string
	} `json:"-"`
}

// anyAssistantTool is implemented by each variant of [AssistantToolUnion] to add
// type safety for the return type of [AssistantToolUnion.AsAny]
type anyAssistantTool interface {
	implAssistantToolUnion()
}

func (AssistantToolFunction) implAssistantToolUnion()                   {}
func (InferenceEmbeddingWebhookToolParamsResp) implAssistantToolUnion() {}
func (AssistantToolClientSideTool) implAssistantToolUnion()             {}
func (RetrievalTool) implAssistantToolUnion()                           {}
func (AssistantToolHandoff) implAssistantToolUnion()                    {}
func (AssistantToolHangup) implAssistantToolUnion()                     {}
func (AssistantToolTransfer) implAssistantToolUnion()                   {}
func (AssistantToolInvite) implAssistantToolUnion()                     {}
func (AssistantToolRefer) implAssistantToolUnion()                      {}
func (AssistantToolSendDtmf) implAssistantToolUnion()                   {}
func (AssistantToolSendMessage) implAssistantToolUnion()                {}
func (AssistantToolSkipTurn) implAssistantToolUnion()                   {}
func (AssistantToolVision) implAssistantToolUnion()                     {}
func (AssistantToolPay) implAssistantToolUnion()                        {}
func (AssistantToolUpdateDynamicVariables) implAssistantToolUnion()     {}

// Use the following switch statement to find the correct variant
//
//	switch variant := AssistantToolUnion.AsAny().(type) {
//	case telnyx.AssistantToolFunction:
//	case telnyx.InferenceEmbeddingWebhookToolParamsResp:
//	case telnyx.AssistantToolClientSideTool:
//	case telnyx.RetrievalTool:
//	case telnyx.AssistantToolHandoff:
//	case telnyx.AssistantToolHangup:
//	case telnyx.AssistantToolTransfer:
//	case telnyx.AssistantToolInvite:
//	case telnyx.AssistantToolRefer:
//	case telnyx.AssistantToolSendDtmf:
//	case telnyx.AssistantToolSendMessage:
//	case telnyx.AssistantToolSkipTurn:
//	case telnyx.AssistantToolVision:
//	case telnyx.AssistantToolPay:
//	case telnyx.AssistantToolUpdateDynamicVariables:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u AssistantToolUnion) AsAny() anyAssistantTool {
	switch u.Type {
	case "function":
		return u.AsFunction()
	case "webhook":
		return u.AsWebhook()
	case "client_side_tool":
		return u.AsClientSideTool()
	case "retrieval":
		return u.AsRetrieval()
	case "handoff":
		return u.AsHandoff()
	case "hangup":
		return u.AsHangup()
	case "transfer":
		return u.AsTransfer()
	case "invite":
		return u.AsInvite()
	case "refer":
		return u.AsRefer()
	case "send_dtmf":
		return u.AsSendDtmf()
	case "send_message":
		return u.AsSendMessage()
	case "skip_turn":
		return u.AsSkipTurn()
	case "vision":
		return u.AsVision()
	case "pay":
		return u.AsPay()
	case "update_dynamic_variables":
		return u.AsUpdateDynamicVariables()
	}
	return nil
}

func (u AssistantToolUnion) AsFunction() (v AssistantToolFunction) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsWebhook() (v InferenceEmbeddingWebhookToolParamsResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsClientSideTool() (v AssistantToolClientSideTool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsRetrieval() (v RetrievalTool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsHandoff() (v AssistantToolHandoff) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsHangup() (v AssistantToolHangup) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsTransfer() (v AssistantToolTransfer) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsInvite() (v AssistantToolInvite) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsRefer() (v AssistantToolRefer) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsSendDtmf() (v AssistantToolSendDtmf) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsSendMessage() (v AssistantToolSendMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsSkipTurn() (v AssistantToolSkipTurn) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsVision() (v AssistantToolVision) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsPay() (v AssistantToolPay) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolUnion) AsUpdateDynamicVariables() (v AssistantToolUpdateDynamicVariables) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AssistantToolUnion) RawJSON() string { return u.JSON.raw }

func (r *AssistantToolUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AssistantToolUnion to a AssistantToolUnionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AssistantToolUnionParam.Overrides()
func (r AssistantToolUnion) ToParam() AssistantToolUnionParam {
	return param.Override[AssistantToolUnionParam](json.RawMessage(r.RawJSON()))
}

type AssistantToolFunction struct {
	Function FunctionDefinition `json:"function" api:"required"`
	Type     constant.Function  `json:"type" default:"function"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Function    respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolFunction) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolFunction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolClientSideTool struct {
	ClientSideTool AssistantToolClientSideToolClientSideTool `json:"client_side_tool" api:"required"`
	Type           constant.ClientSideTool                   `json:"type" default:"client_side_tool"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClientSideTool respjson.Field
		Type           respjson.Field
		Shared         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolClientSideTool) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolClientSideTool) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolClientSideToolClientSideTool struct {
	// The description of the tool.
	Description string `json:"description" api:"required"`
	// The name of the tool.
	Name string `json:"name" api:"required"`
	// The parameters the tool accepts, described as a JSON Schema object. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	Parameters AssistantToolClientSideToolClientSideToolParameters `json:"parameters" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Name        respjson.Field
		Parameters  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolClientSideToolClientSideTool) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolClientSideToolClientSideTool) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The parameters the tool accepts, described as a JSON Schema object. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type AssistantToolClientSideToolClientSideToolParameters struct {
	// The properties of the parameters.
	Properties map[string]any `json:"properties"`
	// The required properties of the parameters.
	Required []string `json:"required"`
	// Any of "object".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Properties  respjson.Field
		Required    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolClientSideToolClientSideToolParameters) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolClientSideToolClientSideToolParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The handoff tool allows the assistant to hand off control of the conversation to
// another AI assistant. By default, this will happen transparently to the end
// user.
type AssistantToolHandoff struct {
	Handoff AssistantToolHandoffHandoff `json:"handoff" api:"required"`
	Type    constant.Handoff            `json:"type" default:"handoff"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Handoff     respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolHandoff) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolHandoff) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolHandoffHandoff struct {
	// List of possible assistants that can receive a handoff.
	AIAssistants []AssistantToolHandoffHandoffAIAssistant `json:"ai_assistants" api:"required"`
	// With the unified voice mode all assistants share the same voice, making the
	// handoff transparent to the user. With the distinct voice mode all assistants
	// retain their voice configuration, providing the experience of a conference call
	// with a team of assistants.
	//
	// Any of "unified", "distinct".
	VoiceMode string `json:"voice_mode"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AIAssistants respjson.Field
		VoiceMode    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolHandoffHandoff) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolHandoffHandoff) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolHandoffHandoffAIAssistant struct {
	// The ID of the assistant to hand off to.
	ID string `json:"id" api:"required"`
	// Helpful name for giving context on when to handoff to the assistant.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolHandoffHandoffAIAssistant) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolHandoffHandoffAIAssistant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolHangup struct {
	Hangup HangupToolParamsResp `json:"hangup" api:"required"`
	Type   constant.Hangup      `json:"type" default:"hangup"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hangup      respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolHangup) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolHangup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolTransfer struct {
	Transfer AssistantToolTransferTransfer `json:"transfer" api:"required"`
	Type     constant.Transfer             `json:"type" default:"transfer"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Transfer    respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransfer) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransfer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolTransferTransfer struct {
	// Number or SIP URI placing the call.
	From string `json:"from" api:"required"`
	// The different possible targets of the transfer. The assistant will be able to
	// choose one of the targets to transfer the call to. This can also be a dynamic
	// variable string like `{{ targets }}` where `targets` is returned by the dynamic
	// variables webhook and resolves to an array of target objects at runtime.
	Targets AssistantToolTransferTransferTargetsUnion `json:"targets" api:"required"`
	// Plays a short beep once the transfer completes and the calls are bridged, so the
	// transfer destination knows the caller is now on the line. The warm transfer
	// message plays before the bridge; this marks the moment the caller actually
	// joins. Works with and without `warm_transfer_acceptance`.
	BridgeBeep AssistantToolTransferTransferBridgeBeep `json:"bridge_beep"`
	// Custom headers to be added to the SIP INVITE for the transfer command.
	CustomHeaders []AssistantToolTransferTransferCustomHeader `json:"custom_headers"`
	// A description of the transfer tool. By default, Telnyx generates this
	// automatically based on the configured targets. Typically only set when importing
	// an assistant from another provider that allowed a custom description; in that
	// case the provided value is preserved. Most users should leave this empty and let
	// Telnyx manage it.
	Description string `json:"description"`
	// How long, in seconds, the dialled destination may keep ringing before the
	// transfer leg is hung up. Mirrors the Call Control dial command's `timeout_secs`
	// (minimum 5, maximum 600); when omitted, the transfer default of 30 seconds
	// applies. The warm-transfer acceptance `timeout_secs` is the separate post-answer
	// consult timer.
	DialTimeoutSecs int64 `json:"dial_timeout_secs"`
	// The number the inbound call was received on, forwarded so an unverified
	// non-Telnyx `from` can be used as the caller id -- typically to transfer out as
	// the original caller by pairing `from: "{{telnyx_end_user_target}}"` with
	// `diversion: "{{telnyx_agent_target}}"`. The caller id is only accepted while
	// that number is still on an active inbound call to this `diversion` number, and
	// the `diversion` number must be one you own or have verified.
	Diversion string `json:"diversion"`
	// SIP edge region the transfer leg egresses from (the Call Control dial command's
	// `sip_region`). When omitted, the default `US` region is used; the platform
	// validates the value.
	//
	// Any of "US", "Europe", "Canada", "Australia", "Middle East".
	SipRegion SipRegion `json:"sip_region"`
	// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
	// transferred call. Allows the assistant to detect when a voicemail system answers
	// the transferred call and take appropriate action.
	VoicemailDetection AssistantToolTransferTransferVoicemailDetection `json:"voicemail_detection"`
	// Optional delay in milliseconds before playing the warm message audio when the
	// transferred call is answered. When set, the audio_url is not included in the
	// dial command; instead, playback starts after the specified delay. When not set,
	// existing behavior (audio_url in dial) is preserved.
	WarmMessageDelayMs int64 `json:"warm_message_delay_ms" api:"nullable"`
	// Requires the transfer destination to accept the call before the caller is
	// bridged. When enabled, the assistant speaks privately with the destination after
	// they answer — delivering the warm transfer message and asking whether they take
	// the call — while the caller keeps hearing ringback. The assistant then finalizes
	// the transfer with the built-in `complete_transfer` tool: an accept bridges the
	// calls, a decline hangs up the destination and returns the assistant to the
	// caller with the reason the destination gave. Requires either
	// `warm_transfer_instructions` or a `message` on every target, otherwise the
	// assistant fails to save. Only available for calls started with
	// `ai_assistant_start`; single-caller conversations only (a conference or
	// additional invited participants fall back to a regular warm transfer).
	WarmTransferAcceptance AssistantToolTransferTransferWarmTransferAcceptance `json:"warm_transfer_acceptance"`
	// Natural language instructions for your agent for how to provide context for the
	// transfer recipient.
	WarmTransferInstructions string `json:"warm_transfer_instructions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From                     respjson.Field
		Targets                  respjson.Field
		BridgeBeep               respjson.Field
		CustomHeaders            respjson.Field
		Description              respjson.Field
		DialTimeoutSecs          respjson.Field
		Diversion                respjson.Field
		SipRegion                respjson.Field
		VoicemailDetection       respjson.Field
		WarmMessageDelayMs       respjson.Field
		WarmTransferAcceptance   respjson.Field
		WarmTransferInstructions respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransfer) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransferTransfer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AssistantToolTransferTransferTargetsUnion contains all possible properties and
// values from [[]AssistantToolTransferTransferTargetsTargetsListItem], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTargetsList OfString]
type AssistantToolTransferTransferTargetsUnion struct {
	// This field will be present if the value is a
	// [[]AssistantToolTransferTransferTargetsTargetsListItem] instead of an object.
	OfTargetsList []AssistantToolTransferTransferTargetsTargetsListItem `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfTargetsList respjson.Field
		OfString      respjson.Field
		raw           string
	} `json:"-"`
}

func (u AssistantToolTransferTransferTargetsUnion) AsTargetsList() (v []AssistantToolTransferTransferTargetsTargetsListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolTransferTransferTargetsUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AssistantToolTransferTransferTargetsUnion) RawJSON() string { return u.JSON.raw }

func (r *AssistantToolTransferTransferTargetsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolTransferTransferTargetsTargetsListItem struct {
	// The destination number or SIP URI of the call.
	To string `json:"to" api:"required"`
	// DTMF digits to send automatically after the transfer destination answers. Useful
	// for reaching an extension behind an IVR (e.g. `"200"` to dial extension 200 once
	// the called party picks up). Allowed characters: `0-9`, `A-D`, `w` (0.5s pause),
	// `W` (1s pause), `*`, `#`. Maximum 64 characters. When omitted, no automatic DTMF
	// is sent.
	Extension string `json:"extension"`
	// Media encryption for the transfer leg: `SRTP` (SDES-SRTP) or `DTLS` (DTLS-SRTP).
	// Applies when `to` is a SIP URI; ignored for phone numbers.
	//
	// Any of "disabled", "SRTP", "DTLS".
	MediaEncryption string `json:"media_encryption"`
	// The warm transfer message to deliver to this specific target. When set, it takes
	// precedence over the message the assistant composes from
	// `warm_transfer_instructions`.
	Message string `json:"message"`
	// The name of the target.
	Name string `json:"name"`
	// SIP Authentication password used for SIP challenges. Applies when `to` is a SIP
	// URI.
	SipAuthPassword string `json:"sip_auth_password"`
	// SIP Authentication username used for SIP challenges. Applies when `to` is a SIP
	// URI.
	SipAuthUsername string `json:"sip_auth_username"`
	// SIP signaling transport for the transfer leg. Use `TLS` for endpoints that only
	// accept TLS (typically on port 5061), such as Cisco Webex. Applies when `to` is a
	// SIP URI; ignored for phone numbers.
	//
	// Any of "UDP", "TCP", "TLS".
	SipTransportProtocol string `json:"sip_transport_protocol"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		To                   respjson.Field
		Extension            respjson.Field
		MediaEncryption      respjson.Field
		Message              respjson.Field
		Name                 respjson.Field
		SipAuthPassword      respjson.Field
		SipAuthUsername      respjson.Field
		SipTransportProtocol respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferTargetsTargetsListItem) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransferTransferTargetsTargetsListItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Plays a short beep once the transfer completes and the calls are bridged, so the
// transfer destination knows the caller is now on the line. The warm transfer
// message plays before the bridge; this marks the moment the caller actually
// joins. Works with and without `warm_transfer_acceptance`.
type AssistantToolTransferTransferBridgeBeep struct {
	// Whether to play the beep when the calls are bridged.
	Enabled bool `json:"enabled"`
	// Who hears the beep. `self` plays it to the transfer destination only; `both`
	// plays it to the destination and the original caller.
	//
	// Any of "self", "both".
	TargetLegs string `json:"target_legs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		TargetLegs  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferBridgeBeep) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransferTransferBridgeBeep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolTransferTransferCustomHeader struct {
	Name string `json:"name"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferCustomHeader) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransferTransferCustomHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
// transferred call. Allows the assistant to detect when a voicemail system answers
// the transferred call and take appropriate action.
type AssistantToolTransferTransferVoicemailDetection struct {
	// Advanced AMD detection configuration parameters. All values are optional -
	// Telnyx will use defaults if not specified.
	DetectionConfig AssistantToolTransferTransferVoicemailDetectionDetectionConfig `json:"detection_config"`
	// The AMD detection mode to use. 'premium' enables premium answering machine
	// detection. 'disabled' turns off AMD detection.
	//
	// Any of "disabled", "premium".
	DetectionMode string `json:"detection_mode"`
	// Action to take when voicemail is detected on the transferred call.
	OnVoicemailDetected AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetected `json:"on_voicemail_detected"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DetectionConfig     respjson.Field
		DetectionMode       respjson.Field
		OnVoicemailDetected respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferVoicemailDetection) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransferTransferVoicemailDetection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Advanced AMD detection configuration parameters. All values are optional -
// Telnyx will use defaults if not specified.
type AssistantToolTransferTransferVoicemailDetectionDetectionConfig struct {
	// Duration of silence after greeting detection before finalizing the result.
	AfterGreetingSilenceMillis int64 `json:"after_greeting_silence_millis"`
	// Maximum silence duration between words during greeting.
	BetweenWordsSilenceMillis int64 `json:"between_words_silence_millis"`
	// Expected duration of greeting speech.
	GreetingDurationMillis int64 `json:"greeting_duration_millis"`
	// Duration of silence after the greeting to wait before considering the greeting
	// complete.
	GreetingSilenceDurationMillis int64 `json:"greeting_silence_duration_millis"`
	// Maximum time to spend analyzing the greeting.
	GreetingTotalAnalysisTimeMillis int64 `json:"greeting_total_analysis_time_millis"`
	// Maximum silence duration at the start of the call before speech.
	InitialSilenceMillis int64 `json:"initial_silence_millis"`
	// Maximum number of words expected in a human greeting.
	MaximumNumberOfWords int64 `json:"maximum_number_of_words"`
	// Maximum duration of a single word.
	MaximumWordLengthMillis int64 `json:"maximum_word_length_millis"`
	// Minimum duration for audio to be considered a word.
	MinWordLengthMillis int64 `json:"min_word_length_millis"`
	// Audio level threshold for silence detection.
	SilenceThreshold int64 `json:"silence_threshold"`
	// Total time allowed for AMD analysis.
	TotalAnalysisTimeMillis int64 `json:"total_analysis_time_millis"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AfterGreetingSilenceMillis      respjson.Field
		BetweenWordsSilenceMillis       respjson.Field
		GreetingDurationMillis          respjson.Field
		GreetingSilenceDurationMillis   respjson.Field
		GreetingTotalAnalysisTimeMillis respjson.Field
		InitialSilenceMillis            respjson.Field
		MaximumNumberOfWords            respjson.Field
		MaximumWordLengthMillis         respjson.Field
		MinWordLengthMillis             respjson.Field
		SilenceThreshold                respjson.Field
		TotalAnalysisTimeMillis         respjson.Field
		ExtraFields                     map[string]respjson.Field
		raw                             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferVoicemailDetectionDetectionConfig) RawJSON() string {
	return r.JSON.raw
}
func (r *AssistantToolTransferTransferVoicemailDetectionDetectionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Action to take when voicemail is detected on the transferred call.
type AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetected struct {
	// The action to take when voicemail is detected. 'stop_transfer' hangs up
	// immediately. 'leave_message_and_stop_transfer' leaves a message then hangs up.
	//
	// Any of "stop_transfer", "leave_message_and_stop_transfer".
	Action string `json:"action"`
	// Configuration for the voicemail message to leave. Only applicable when action is
	// 'leave_message_and_stop_transfer'.
	VoicemailMessage AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessage `json:"voicemail_message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action           respjson.Field
		VoicemailMessage respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetected) RawJSON() string {
	return r.JSON.raw
}
func (r *AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetected) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for the voicemail message to leave. Only applicable when action is
// 'leave_message_and_stop_transfer'.
type AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessage struct {
	// The specific message to leave as voicemail (converted to speech). Only
	// applicable when type is 'message'.
	Message string `json:"message"`
	// The type of voicemail message. Use 'message' to leave a specific TTS message, or
	// 'warm_transfer_instructions' to play the warm transfer audio.
	//
	// Any of "message", "warm_transfer_instructions".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Requires the transfer destination to accept the call before the caller is
// bridged. When enabled, the assistant speaks privately with the destination after
// they answer — delivering the warm transfer message and asking whether they take
// the call — while the caller keeps hearing ringback. The assistant then finalizes
// the transfer with the built-in `complete_transfer` tool: an accept bridges the
// calls, a decline hangs up the destination and returns the assistant to the
// caller with the reason the destination gave. Requires either
// `warm_transfer_instructions` or a `message` on every target, otherwise the
// assistant fails to save. Only available for calls started with
// `ai_assistant_start`; single-caller conversations only (a conference or
// additional invited participants fall back to a regular warm transfer).
type AssistantToolTransferTransferWarmTransferAcceptance struct {
	// Whether the destination must accept the transfer before the calls are bridged.
	Enabled bool `json:"enabled"`
	// Controls whether the private exchange between the assistant and the transfer
	// destination is kept out of the conversation. With `private` (default) the
	// exchange never reaches the conversation history, AI conversations, webhooks or
	// insights, and the transfer tool result is rewritten with the outcome only. With
	// `shared` the exchange stays in the conversation like any other messages.
	//
	// Any of "private", "shared".
	EndUserTargetContextMode string `json:"end_user_target_context_mode"`
	// Fail closed when the acceptance consult cannot run. Off by default: if the
	// consult cannot be set up for any reason — including where acceptance is
	// unavailable at all (`gather_using_ai`, Conversation Relay or web calls, a
	// conference, or additional invited participants) — the transfer degrades to a
	// plain warm transfer (the warm transfer message is played to the destination as
	// audio and the calls are bridged anyway). Set to true to treat those paths as a
	// decline instead: the destination is disconnected without being asked, the
	// assistant returns to the caller, and no bridge happens without an acceptance.
	// Only consult-setup failures are affected; the destination must still explicitly
	// accept on every consult that does run.
	RequireAcceptance bool `json:"require_acceptance"`
	// How long, in seconds, the destination has to accept the transfer, counted from
	// when the private consult starts (right after the destination answers, or after
	// `warm_message_delay_ms`). The caller keeps hearing ringback the whole time. If
	// no acceptance arrives in time, the destination is hung up and the assistant
	// returns to the caller (the transfer fails as a timeout). Raise it for
	// destinations that answer before a human is on the line, such as a call-center
	// queue/ACD or an IVR playing hold audio; keep it as short as practical, since the
	// caller waits on ringback until it expires.
	TimeoutSecs int64 `json:"timeout_secs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled                  respjson.Field
		EndUserTargetContextMode respjson.Field
		RequireAcceptance        respjson.Field
		TimeoutSecs              respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolTransferTransferWarmTransferAcceptance) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolTransferTransferWarmTransferAcceptance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolInvite struct {
	Invite AssistantToolInviteInvite `json:"invite" api:"required"`
	Type   constant.Invite           `json:"type" default:"invite"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Invite      respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolInvite) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolInviteInvite struct {
	// Number or SIP URI placing the call.
	From string `json:"from" api:"required"`
	// Custom headers to be added to the SIP INVITE for the invite command.
	CustomHeaders []AssistantToolInviteInviteCustomHeader `json:"custom_headers"`
	// The different possible targets of the invite. The assistant will be able to
	// choose one of the targets to invite to the call. This can also be a dynamic
	// variable string like `{{ targets }}` where `targets` is returned by the dynamic
	// variables webhook and resolves to an array of target objects at runtime. If
	// omitted or null, the invite tool can still be configured and targets may be
	// supplied dynamically at runtime.
	Targets AssistantToolInviteInviteTargetsUnion `json:"targets" api:"nullable"`
	// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
	// invited call.
	VoicemailDetection AssistantToolInviteInviteVoicemailDetection `json:"voicemail_detection"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From               respjson.Field
		CustomHeaders      respjson.Field
		Targets            respjson.Field
		VoicemailDetection respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolInviteInvite) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolInviteInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolInviteInviteCustomHeader struct {
	Name string `json:"name"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolInviteInviteCustomHeader) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolInviteInviteCustomHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AssistantToolInviteInviteTargetsUnion contains all possible properties and
// values from [[]AssistantToolInviteInviteTargetsTargetsListItem], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfTargetsList OfString]
type AssistantToolInviteInviteTargetsUnion struct {
	// This field will be present if the value is a
	// [[]AssistantToolInviteInviteTargetsTargetsListItem] instead of an object.
	OfTargetsList []AssistantToolInviteInviteTargetsTargetsListItem `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfTargetsList respjson.Field
		OfString      respjson.Field
		raw           string
	} `json:"-"`
}

func (u AssistantToolInviteInviteTargetsUnion) AsTargetsList() (v []AssistantToolInviteInviteTargetsTargetsListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AssistantToolInviteInviteTargetsUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AssistantToolInviteInviteTargetsUnion) RawJSON() string { return u.JSON.raw }

func (r *AssistantToolInviteInviteTargetsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolInviteInviteTargetsTargetsListItem struct {
	// The destination number or SIP URI of the call.
	To string `json:"to" api:"required"`
	// The name of the target.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		To          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolInviteInviteTargetsTargetsListItem) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolInviteInviteTargetsTargetsListItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
// invited call.
type AssistantToolInviteInviteVoicemailDetection struct {
	// The AMD detection mode to use. 'premium' enables premium answering machine
	// detection. 'disabled' turns off AMD detection.
	//
	// Any of "disabled", "premium".
	DetectionMode string `json:"detection_mode"`
	// Action to take when voicemail is detected on the invited call.
	OnVoicemailDetected AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetected `json:"on_voicemail_detected"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DetectionMode       respjson.Field
		OnVoicemailDetected respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolInviteInviteVoicemailDetection) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolInviteInviteVoicemailDetection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Action to take when voicemail is detected on the invited call.
type AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetected struct {
	// The action to take when voicemail is detected.
	//
	// Any of "stop_invite".
	Action string `json:"action"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetected) RawJSON() string {
	return r.JSON.raw
}
func (r *AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetected) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolRefer struct {
	Refer AssistantToolReferRefer `json:"refer" api:"required"`
	Type  constant.Refer          `json:"type" default:"refer"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Refer       respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolRefer) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolRefer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolReferRefer struct {
	// The different possible targets of the SIP refer. The assistant will be able to
	// choose one of the targets to refer the call to.
	Targets []AssistantToolReferReferTarget `json:"targets" api:"required"`
	// Custom headers to be added to the SIP REFER.
	CustomHeaders []AssistantToolReferReferCustomHeader `json:"custom_headers"`
	// SIP headers to be added to the SIP REFER. Currently only User-to-User and
	// Diversion headers are supported.
	SipHeaders []AssistantToolReferReferSipHeader `json:"sip_headers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Targets       respjson.Field
		CustomHeaders respjson.Field
		SipHeaders    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolReferRefer) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolReferRefer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolReferReferTarget struct {
	// The name of the target.
	Name string `json:"name" api:"required"`
	// The SIP URI to which the call will be referred.
	SipAddress string `json:"sip_address" api:"required"`
	// SIP Authentication password used for SIP challenges.
	SipAuthPassword string `json:"sip_auth_password"`
	// SIP Authentication username used for SIP challenges.
	SipAuthUsername string `json:"sip_auth_username"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name            respjson.Field
		SipAddress      respjson.Field
		SipAuthPassword respjson.Field
		SipAuthUsername respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolReferReferTarget) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolReferReferTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolReferReferCustomHeader struct {
	Name string `json:"name"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolReferReferCustomHeader) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolReferReferCustomHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolReferReferSipHeader struct {
	// Any of "User-to-User", "Diversion".
	Name string `json:"name"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolReferReferSipHeader) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolReferReferSipHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolSendDtmf struct {
	SendDtmf map[string]any    `json:"send_dtmf" api:"required"`
	Type     constant.SendDtmf `json:"type" default:"send_dtmf"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SendDtmf    respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolSendDtmf) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolSendDtmf) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The send_message tool allows the assistant to send SMS or MMS messages to the
// end user. The 'to' and 'from' addresses are automatically determined from the
// conversation context, and the message text is generated by the assistant unless
// a message_template is provided for runtime variable substitution.
type AssistantToolSendMessage struct {
	SendMessage AssistantToolSendMessageSendMessage `json:"send_message" api:"required"`
	Type        constant.SendMessage                `json:"type" default:"send_message"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SendMessage respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolSendMessage) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolSendMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolSendMessageSendMessage struct {
	// Optional message template with dynamic variable support using mustache syntax
	// (e.g., {{variable_name}}). When set, the assistant will use this template for
	// the SMS body instead of generating one. Dynamic variables like
	// {{telnyx_end_user_target}}, {{telnyx_agent_target}}, and custom webhook-provided
	// variables will be resolved at runtime.
	MessageTemplate string         `json:"message_template" api:"nullable"`
	ExtraFields     map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MessageTemplate respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolSendMessageSendMessage) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolSendMessageSendMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolSkipTurn struct {
	SkipTurn AssistantToolSkipTurnSkipTurn `json:"skip_turn" api:"required"`
	Type     constant.SkipTurn             `json:"type" default:"skip_turn"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SkipTurn    respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolSkipTurn) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolSkipTurn) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolSkipTurnSkipTurn struct {
	// The description of the function that will be passed to the assistant.
	Description string `json:"description"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolSkipTurnSkipTurn) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolSkipTurnSkipTurn) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lets the assistant look at recent image frames the client sent into the
// conversation (for example webcam or screen-share frames). Frames are sent with
// `conversation.item.create` and `item.buffer: true`; they never trigger a
// response on their own. The assistant decides when to look and which frames it
// needs. Requires a model that supports image input.
type AssistantToolVision struct {
	Type constant.Vision `json:"type" default:"vision"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool                 `json:"shared"`
	Vision VisionToolParamsResp `json:"vision"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Shared      respjson.Field
		Vision      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolVision) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolVision) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The pay tool allows the assistant to collect card payments from the caller via
// DTMF during the conversation. Recording is automatically paused while the pay
// tool is active and resumes when the payment flow completes. The connector_name
// must reference a pay connector configured in the Telnyx API.
type AssistantToolPay struct {
	Pay  PayToolParamsResp `json:"pay" api:"required"`
	Type constant.Pay      `json:"type" default:"pay"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pay         respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolPay) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolPay) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The update_dynamic_variables tool lets the assistant write values into the
// conversation's dynamic-variables context during the call. Updated variables are
// available to later `{{variable}}` interpolation (prompts, speak nodes, message
// templates) and to flow edge conditions. Declare each variable the assistant is
// allowed to set under `updatable_variables`.
type AssistantToolUpdateDynamicVariables struct {
	Type constant.UpdateDynamicVariables `json:"type" default:"update_dynamic_variables"`
	// Configuration for an update_dynamic_variables tool.
	UpdateDynamicVariables UpdateDynamicVariablesToolParamsResp `json:"update_dynamic_variables" api:"required"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type                   respjson.Field
		UpdateDynamicVariables respjson.Field
		Shared                 respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantToolUpdateDynamicVariables) RawJSON() string { return r.JSON.raw }
func (r *AssistantToolUpdateDynamicVariables) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func AssistantToolParamOfFunction(function FunctionDefinitionParam) AssistantToolUnionParam {
	var variant AssistantToolFunctionParam
	variant.Function = function
	return AssistantToolUnionParam{OfFunction: &variant}
}

func AssistantToolParamOfWebhook(webhook InferenceEmbeddingWebhookToolParamsWebhook) AssistantToolUnionParam {
	var variant InferenceEmbeddingWebhookToolParams
	variant.Webhook = webhook
	return AssistantToolUnionParam{OfWebhook: &variant}
}

func AssistantToolParamOfClientSideTool(clientSideTool AssistantToolClientSideToolClientSideToolParam) AssistantToolUnionParam {
	var variant AssistantToolClientSideToolParam
	variant.ClientSideTool = clientSideTool
	return AssistantToolUnionParam{OfClientSideTool: &variant}
}

func AssistantToolParamOfRetrieval(retrieval BucketIDsParam) AssistantToolUnionParam {
	var variant RetrievalToolParam
	variant.Retrieval = retrieval
	return AssistantToolUnionParam{OfRetrieval: &variant}
}

func AssistantToolParamOfHandoff(handoff AssistantToolHandoffHandoffParam) AssistantToolUnionParam {
	var variant AssistantToolHandoffParam
	variant.Handoff = handoff
	return AssistantToolUnionParam{OfHandoff: &variant}
}

func AssistantToolParamOfHangup(hangup HangupToolParams) AssistantToolUnionParam {
	var variant AssistantToolHangupParam
	variant.Hangup = hangup
	return AssistantToolUnionParam{OfHangup: &variant}
}

func AssistantToolParamOfTransfer(transfer AssistantToolTransferTransferParam) AssistantToolUnionParam {
	var variant AssistantToolTransferParam
	variant.Transfer = transfer
	return AssistantToolUnionParam{OfTransfer: &variant}
}

func AssistantToolParamOfInvite(invite AssistantToolInviteInviteParam) AssistantToolUnionParam {
	var variant AssistantToolInviteParam
	variant.Invite = invite
	return AssistantToolUnionParam{OfInvite: &variant}
}

func AssistantToolParamOfRefer(refer AssistantToolReferReferParam) AssistantToolUnionParam {
	var variant AssistantToolReferParam
	variant.Refer = refer
	return AssistantToolUnionParam{OfRefer: &variant}
}

func AssistantToolParamOfSendDtmf(sendDtmf map[string]any) AssistantToolUnionParam {
	var variant AssistantToolSendDtmfParam
	variant.SendDtmf = sendDtmf
	return AssistantToolUnionParam{OfSendDtmf: &variant}
}

func AssistantToolParamOfSendMessage(sendMessage AssistantToolSendMessageSendMessageParam) AssistantToolUnionParam {
	var variant AssistantToolSendMessageParam
	variant.SendMessage = sendMessage
	return AssistantToolUnionParam{OfSendMessage: &variant}
}

func AssistantToolParamOfSkipTurn(skipTurn AssistantToolSkipTurnSkipTurnParam) AssistantToolUnionParam {
	var variant AssistantToolSkipTurnParam
	variant.SkipTurn = skipTurn
	return AssistantToolUnionParam{OfSkipTurn: &variant}
}

func AssistantToolParamOfPay(pay PayToolParams) AssistantToolUnionParam {
	var variant AssistantToolPayParam
	variant.Pay = pay
	return AssistantToolUnionParam{OfPay: &variant}
}

func AssistantToolParamOfUpdateDynamicVariables(updateDynamicVariables UpdateDynamicVariablesToolParams) AssistantToolUnionParam {
	var variant AssistantToolUpdateDynamicVariablesParam
	variant.UpdateDynamicVariables = updateDynamicVariables
	return AssistantToolUnionParam{OfUpdateDynamicVariables: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AssistantToolUnionParam struct {
	OfFunction               *AssistantToolFunctionParam               `json:",omitzero,inline"`
	OfWebhook                *InferenceEmbeddingWebhookToolParams      `json:",omitzero,inline"`
	OfClientSideTool         *AssistantToolClientSideToolParam         `json:",omitzero,inline"`
	OfRetrieval              *RetrievalToolParam                       `json:",omitzero,inline"`
	OfHandoff                *AssistantToolHandoffParam                `json:",omitzero,inline"`
	OfHangup                 *AssistantToolHangupParam                 `json:",omitzero,inline"`
	OfTransfer               *AssistantToolTransferParam               `json:",omitzero,inline"`
	OfInvite                 *AssistantToolInviteParam                 `json:",omitzero,inline"`
	OfRefer                  *AssistantToolReferParam                  `json:",omitzero,inline"`
	OfSendDtmf               *AssistantToolSendDtmfParam               `json:",omitzero,inline"`
	OfSendMessage            *AssistantToolSendMessageParam            `json:",omitzero,inline"`
	OfSkipTurn               *AssistantToolSkipTurnParam               `json:",omitzero,inline"`
	OfVision                 *AssistantToolVisionParam                 `json:",omitzero,inline"`
	OfPay                    *AssistantToolPayParam                    `json:",omitzero,inline"`
	OfUpdateDynamicVariables *AssistantToolUpdateDynamicVariablesParam `json:",omitzero,inline"`
	paramUnion
}

func (u AssistantToolUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFunction,
		u.OfWebhook,
		u.OfClientSideTool,
		u.OfRetrieval,
		u.OfHandoff,
		u.OfHangup,
		u.OfTransfer,
		u.OfInvite,
		u.OfRefer,
		u.OfSendDtmf,
		u.OfSendMessage,
		u.OfSkipTurn,
		u.OfVision,
		u.OfPay,
		u.OfUpdateDynamicVariables)
}
func (u *AssistantToolUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AssistantToolUnionParam) asAny() any {
	if !param.IsOmitted(u.OfFunction) {
		return u.OfFunction
	} else if !param.IsOmitted(u.OfWebhook) {
		return u.OfWebhook
	} else if !param.IsOmitted(u.OfClientSideTool) {
		return u.OfClientSideTool
	} else if !param.IsOmitted(u.OfRetrieval) {
		return u.OfRetrieval
	} else if !param.IsOmitted(u.OfHandoff) {
		return u.OfHandoff
	} else if !param.IsOmitted(u.OfHangup) {
		return u.OfHangup
	} else if !param.IsOmitted(u.OfTransfer) {
		return u.OfTransfer
	} else if !param.IsOmitted(u.OfInvite) {
		return u.OfInvite
	} else if !param.IsOmitted(u.OfRefer) {
		return u.OfRefer
	} else if !param.IsOmitted(u.OfSendDtmf) {
		return u.OfSendDtmf
	} else if !param.IsOmitted(u.OfSendMessage) {
		return u.OfSendMessage
	} else if !param.IsOmitted(u.OfSkipTurn) {
		return u.OfSkipTurn
	} else if !param.IsOmitted(u.OfVision) {
		return u.OfVision
	} else if !param.IsOmitted(u.OfPay) {
		return u.OfPay
	} else if !param.IsOmitted(u.OfUpdateDynamicVariables) {
		return u.OfUpdateDynamicVariables
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetFunction() *FunctionDefinitionParam {
	if vt := u.OfFunction; vt != nil {
		return &vt.Function
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetWebhook() *InferenceEmbeddingWebhookToolParamsWebhook {
	if vt := u.OfWebhook; vt != nil {
		return &vt.Webhook
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetTimeoutMs() *int64 {
	if vt := u.OfWebhook; vt != nil && vt.TimeoutMs.Valid() {
		return &vt.TimeoutMs.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetClientSideTool() *AssistantToolClientSideToolClientSideToolParam {
	if vt := u.OfClientSideTool; vt != nil {
		return &vt.ClientSideTool
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetRetrieval() *BucketIDsParam {
	if vt := u.OfRetrieval; vt != nil {
		return &vt.Retrieval
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetHandoff() *AssistantToolHandoffHandoffParam {
	if vt := u.OfHandoff; vt != nil {
		return &vt.Handoff
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetHangup() *HangupToolParams {
	if vt := u.OfHangup; vt != nil {
		return &vt.Hangup
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetTransfer() *AssistantToolTransferTransferParam {
	if vt := u.OfTransfer; vt != nil {
		return &vt.Transfer
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetInvite() *AssistantToolInviteInviteParam {
	if vt := u.OfInvite; vt != nil {
		return &vt.Invite
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetRefer() *AssistantToolReferReferParam {
	if vt := u.OfRefer; vt != nil {
		return &vt.Refer
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetSendDtmf() map[string]any {
	if vt := u.OfSendDtmf; vt != nil {
		return vt.SendDtmf
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetSendMessage() *AssistantToolSendMessageSendMessageParam {
	if vt := u.OfSendMessage; vt != nil {
		return &vt.SendMessage
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetSkipTurn() *AssistantToolSkipTurnSkipTurnParam {
	if vt := u.OfSkipTurn; vt != nil {
		return &vt.SkipTurn
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetVision() *VisionToolParams {
	if vt := u.OfVision; vt != nil {
		return &vt.Vision
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetPay() *PayToolParams {
	if vt := u.OfPay; vt != nil {
		return &vt.Pay
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetUpdateDynamicVariables() *UpdateDynamicVariablesToolParams {
	if vt := u.OfUpdateDynamicVariables; vt != nil {
		return &vt.UpdateDynamicVariables
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AssistantToolUnionParam) GetType() *string {
	if vt := u.OfFunction; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWebhook; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfClientSideTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfRetrieval; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfHandoff; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfHangup; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTransfer; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfInvite; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfRefer; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSendDtmf; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSendMessage; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSkipTurn; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfVision; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfPay; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfUpdateDynamicVariables; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[AssistantToolUnionParam](
		"type",
		apijson.Discriminator[AssistantToolFunctionParam]("function"),
		apijson.Discriminator[InferenceEmbeddingWebhookToolParams]("webhook"),
		apijson.Discriminator[AssistantToolClientSideToolParam]("client_side_tool"),
		apijson.Discriminator[RetrievalToolParam]("retrieval"),
		apijson.Discriminator[AssistantToolHandoffParam]("handoff"),
		apijson.Discriminator[AssistantToolHangupParam]("hangup"),
		apijson.Discriminator[AssistantToolTransferParam]("transfer"),
		apijson.Discriminator[AssistantToolInviteParam]("invite"),
		apijson.Discriminator[AssistantToolReferParam]("refer"),
		apijson.Discriminator[AssistantToolSendDtmfParam]("send_dtmf"),
		apijson.Discriminator[AssistantToolSendMessageParam]("send_message"),
		apijson.Discriminator[AssistantToolSkipTurnParam]("skip_turn"),
		apijson.Discriminator[AssistantToolVisionParam]("vision"),
		apijson.Discriminator[AssistantToolPayParam]("pay"),
		apijson.Discriminator[AssistantToolUpdateDynamicVariablesParam]("update_dynamic_variables"),
	)
}

// The properties Function, Type are required.
type AssistantToolFunctionParam struct {
	Function FunctionDefinitionParam `json:"function,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "function".
	Type constant.Function `json:"type" default:"function"`
	paramObj
}

func (r AssistantToolFunctionParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolFunctionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolFunctionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ClientSideTool, Type are required.
type AssistantToolClientSideToolParam struct {
	ClientSideTool AssistantToolClientSideToolClientSideToolParam `json:"client_side_tool,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "client_side_tool".
	Type constant.ClientSideTool `json:"type" default:"client_side_tool"`
	paramObj
}

func (r AssistantToolClientSideToolParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolClientSideToolParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolClientSideToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Description, Name, Parameters are required.
type AssistantToolClientSideToolClientSideToolParam struct {
	// The description of the tool.
	Description string `json:"description" api:"required"`
	// The name of the tool.
	Name string `json:"name" api:"required"`
	// The parameters the tool accepts, described as a JSON Schema object. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	Parameters AssistantToolClientSideToolClientSideToolParametersParam `json:"parameters,omitzero" api:"required"`
	paramObj
}

func (r AssistantToolClientSideToolClientSideToolParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolClientSideToolClientSideToolParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolClientSideToolClientSideToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The parameters the tool accepts, described as a JSON Schema object. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type AssistantToolClientSideToolClientSideToolParametersParam struct {
	// The properties of the parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r AssistantToolClientSideToolClientSideToolParametersParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolClientSideToolClientSideToolParametersParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolClientSideToolClientSideToolParametersParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolClientSideToolClientSideToolParametersParam](
		"type", "object",
	)
}

// The handoff tool allows the assistant to hand off control of the conversation to
// another AI assistant. By default, this will happen transparently to the end
// user.
//
// The properties Handoff, Type are required.
type AssistantToolHandoffParam struct {
	Handoff AssistantToolHandoffHandoffParam `json:"handoff,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "handoff".
	Type constant.Handoff `json:"type" default:"handoff"`
	paramObj
}

func (r AssistantToolHandoffParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolHandoffParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolHandoffParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property AIAssistants is required.
type AssistantToolHandoffHandoffParam struct {
	// List of possible assistants that can receive a handoff.
	AIAssistants []AssistantToolHandoffHandoffAIAssistantParam `json:"ai_assistants,omitzero" api:"required"`
	// With the unified voice mode all assistants share the same voice, making the
	// handoff transparent to the user. With the distinct voice mode all assistants
	// retain their voice configuration, providing the experience of a conference call
	// with a team of assistants.
	//
	// Any of "unified", "distinct".
	VoiceMode string `json:"voice_mode,omitzero"`
	paramObj
}

func (r AssistantToolHandoffHandoffParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolHandoffHandoffParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolHandoffHandoffParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolHandoffHandoffParam](
		"voice_mode", "unified", "distinct",
	)
}

// The properties ID, Name are required.
type AssistantToolHandoffHandoffAIAssistantParam struct {
	// The ID of the assistant to hand off to.
	ID string `json:"id" api:"required"`
	// Helpful name for giving context on when to handoff to the assistant.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r AssistantToolHandoffHandoffAIAssistantParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolHandoffHandoffAIAssistantParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolHandoffHandoffAIAssistantParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Hangup, Type are required.
type AssistantToolHangupParam struct {
	Hangup HangupToolParams `json:"hangup,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "hangup".
	Type constant.Hangup `json:"type" default:"hangup"`
	paramObj
}

func (r AssistantToolHangupParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolHangupParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolHangupParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Transfer, Type are required.
type AssistantToolTransferParam struct {
	Transfer AssistantToolTransferTransferParam `json:"transfer,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "transfer".
	Type constant.Transfer `json:"type" default:"transfer"`
	paramObj
}

func (r AssistantToolTransferParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties From, Targets are required.
type AssistantToolTransferTransferParam struct {
	// Number or SIP URI placing the call.
	From string `json:"from" api:"required"`
	// The different possible targets of the transfer. The assistant will be able to
	// choose one of the targets to transfer the call to. This can also be a dynamic
	// variable string like `{{ targets }}` where `targets` is returned by the dynamic
	// variables webhook and resolves to an array of target objects at runtime.
	Targets AssistantToolTransferTransferTargetsUnionParam `json:"targets,omitzero" api:"required"`
	// Optional delay in milliseconds before playing the warm message audio when the
	// transferred call is answered. When set, the audio_url is not included in the
	// dial command; instead, playback starts after the specified delay. When not set,
	// existing behavior (audio_url in dial) is preserved.
	WarmMessageDelayMs param.Opt[int64] `json:"warm_message_delay_ms,omitzero"`
	// A description of the transfer tool. By default, Telnyx generates this
	// automatically based on the configured targets. Typically only set when importing
	// an assistant from another provider that allowed a custom description; in that
	// case the provided value is preserved. Most users should leave this empty and let
	// Telnyx manage it.
	Description param.Opt[string] `json:"description,omitzero"`
	// How long, in seconds, the dialled destination may keep ringing before the
	// transfer leg is hung up. Mirrors the Call Control dial command's `timeout_secs`
	// (minimum 5, maximum 600); when omitted, the transfer default of 30 seconds
	// applies. The warm-transfer acceptance `timeout_secs` is the separate post-answer
	// consult timer.
	DialTimeoutSecs param.Opt[int64] `json:"dial_timeout_secs,omitzero"`
	// The number the inbound call was received on, forwarded so an unverified
	// non-Telnyx `from` can be used as the caller id -- typically to transfer out as
	// the original caller by pairing `from: "{{telnyx_end_user_target}}"` with
	// `diversion: "{{telnyx_agent_target}}"`. The caller id is only accepted while
	// that number is still on an active inbound call to this `diversion` number, and
	// the `diversion` number must be one you own or have verified.
	Diversion param.Opt[string] `json:"diversion,omitzero"`
	// Natural language instructions for your agent for how to provide context for the
	// transfer recipient.
	WarmTransferInstructions param.Opt[string] `json:"warm_transfer_instructions,omitzero"`
	// Plays a short beep once the transfer completes and the calls are bridged, so the
	// transfer destination knows the caller is now on the line. The warm transfer
	// message plays before the bridge; this marks the moment the caller actually
	// joins. Works with and without `warm_transfer_acceptance`.
	BridgeBeep AssistantToolTransferTransferBridgeBeepParam `json:"bridge_beep,omitzero"`
	// Custom headers to be added to the SIP INVITE for the transfer command.
	CustomHeaders []AssistantToolTransferTransferCustomHeaderParam `json:"custom_headers,omitzero"`
	// SIP edge region the transfer leg egresses from (the Call Control dial command's
	// `sip_region`). When omitted, the default `US` region is used; the platform
	// validates the value.
	//
	// Any of "US", "Europe", "Canada", "Australia", "Middle East".
	SipRegion SipRegion `json:"sip_region,omitzero"`
	// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
	// transferred call. Allows the assistant to detect when a voicemail system answers
	// the transferred call and take appropriate action.
	VoicemailDetection AssistantToolTransferTransferVoicemailDetectionParam `json:"voicemail_detection,omitzero"`
	// Requires the transfer destination to accept the call before the caller is
	// bridged. When enabled, the assistant speaks privately with the destination after
	// they answer — delivering the warm transfer message and asking whether they take
	// the call — while the caller keeps hearing ringback. The assistant then finalizes
	// the transfer with the built-in `complete_transfer` tool: an accept bridges the
	// calls, a decline hangs up the destination and returns the assistant to the
	// caller with the reason the destination gave. Requires either
	// `warm_transfer_instructions` or a `message` on every target, otherwise the
	// assistant fails to save. Only available for calls started with
	// `ai_assistant_start`; single-caller conversations only (a conference or
	// additional invited participants fall back to a regular warm transfer).
	WarmTransferAcceptance AssistantToolTransferTransferWarmTransferAcceptanceParam `json:"warm_transfer_acceptance,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AssistantToolTransferTransferTargetsUnionParam struct {
	OfTargetsList []AssistantToolTransferTransferTargetsTargetsListItemParam `json:",omitzero,inline"`
	OfString      param.Opt[string]                                          `json:",omitzero,inline"`
	paramUnion
}

func (u AssistantToolTransferTransferTargetsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTargetsList, u.OfString)
}
func (u *AssistantToolTransferTransferTargetsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AssistantToolTransferTransferTargetsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTargetsList) {
		return &u.OfTargetsList
	} else if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	}
	return nil
}

// The property To is required.
type AssistantToolTransferTransferTargetsTargetsListItemParam struct {
	// The destination number or SIP URI of the call.
	To string `json:"to" api:"required"`
	// DTMF digits to send automatically after the transfer destination answers. Useful
	// for reaching an extension behind an IVR (e.g. `"200"` to dial extension 200 once
	// the called party picks up). Allowed characters: `0-9`, `A-D`, `w` (0.5s pause),
	// `W` (1s pause), `*`, `#`. Maximum 64 characters. When omitted, no automatic DTMF
	// is sent.
	Extension param.Opt[string] `json:"extension,omitzero"`
	// The warm transfer message to deliver to this specific target. When set, it takes
	// precedence over the message the assistant composes from
	// `warm_transfer_instructions`.
	Message param.Opt[string] `json:"message,omitzero"`
	// The name of the target.
	Name param.Opt[string] `json:"name,omitzero"`
	// SIP Authentication password used for SIP challenges. Applies when `to` is a SIP
	// URI.
	SipAuthPassword param.Opt[string] `json:"sip_auth_password,omitzero"`
	// SIP Authentication username used for SIP challenges. Applies when `to` is a SIP
	// URI.
	SipAuthUsername param.Opt[string] `json:"sip_auth_username,omitzero"`
	// Media encryption for the transfer leg: `SRTP` (SDES-SRTP) or `DTLS` (DTLS-SRTP).
	// Applies when `to` is a SIP URI; ignored for phone numbers.
	//
	// Any of "disabled", "SRTP", "DTLS".
	MediaEncryption string `json:"media_encryption,omitzero"`
	// SIP signaling transport for the transfer leg. Use `TLS` for endpoints that only
	// accept TLS (typically on port 5061), such as Cisco Webex. Applies when `to` is a
	// SIP URI; ignored for phone numbers.
	//
	// Any of "UDP", "TCP", "TLS".
	SipTransportProtocol string `json:"sip_transport_protocol,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferTargetsTargetsListItemParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferTargetsTargetsListItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferTargetsTargetsListItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolTransferTransferTargetsTargetsListItemParam](
		"media_encryption", "disabled", "SRTP", "DTLS",
	)
	apijson.RegisterFieldValidator[AssistantToolTransferTransferTargetsTargetsListItemParam](
		"sip_transport_protocol", "UDP", "TCP", "TLS",
	)
}

// Plays a short beep once the transfer completes and the calls are bridged, so the
// transfer destination knows the caller is now on the line. The warm transfer
// message plays before the bridge; this marks the moment the caller actually
// joins. Works with and without `warm_transfer_acceptance`.
type AssistantToolTransferTransferBridgeBeepParam struct {
	// Whether to play the beep when the calls are bridged.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// Who hears the beep. `self` plays it to the transfer destination only; `both`
	// plays it to the destination and the original caller.
	//
	// Any of "self", "both".
	TargetLegs string `json:"target_legs,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferBridgeBeepParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferBridgeBeepParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferBridgeBeepParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolTransferTransferBridgeBeepParam](
		"target_legs", "self", "both",
	)
}

type AssistantToolTransferTransferCustomHeaderParam struct {
	Name param.Opt[string] `json:"name,omitzero"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferCustomHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferCustomHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferCustomHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
// transferred call. Allows the assistant to detect when a voicemail system answers
// the transferred call and take appropriate action.
type AssistantToolTransferTransferVoicemailDetectionParam struct {
	// Advanced AMD detection configuration parameters. All values are optional -
	// Telnyx will use defaults if not specified.
	DetectionConfig AssistantToolTransferTransferVoicemailDetectionDetectionConfigParam `json:"detection_config,omitzero"`
	// The AMD detection mode to use. 'premium' enables premium answering machine
	// detection. 'disabled' turns off AMD detection.
	//
	// Any of "disabled", "premium".
	DetectionMode string `json:"detection_mode,omitzero"`
	// Action to take when voicemail is detected on the transferred call.
	OnVoicemailDetected AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedParam `json:"on_voicemail_detected,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferVoicemailDetectionParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferVoicemailDetectionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferVoicemailDetectionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolTransferTransferVoicemailDetectionParam](
		"detection_mode", "disabled", "premium",
	)
}

// Advanced AMD detection configuration parameters. All values are optional -
// Telnyx will use defaults if not specified.
type AssistantToolTransferTransferVoicemailDetectionDetectionConfigParam struct {
	// Duration of silence after greeting detection before finalizing the result.
	AfterGreetingSilenceMillis param.Opt[int64] `json:"after_greeting_silence_millis,omitzero"`
	// Maximum silence duration between words during greeting.
	BetweenWordsSilenceMillis param.Opt[int64] `json:"between_words_silence_millis,omitzero"`
	// Expected duration of greeting speech.
	GreetingDurationMillis param.Opt[int64] `json:"greeting_duration_millis,omitzero"`
	// Duration of silence after the greeting to wait before considering the greeting
	// complete.
	GreetingSilenceDurationMillis param.Opt[int64] `json:"greeting_silence_duration_millis,omitzero"`
	// Maximum time to spend analyzing the greeting.
	GreetingTotalAnalysisTimeMillis param.Opt[int64] `json:"greeting_total_analysis_time_millis,omitzero"`
	// Maximum silence duration at the start of the call before speech.
	InitialSilenceMillis param.Opt[int64] `json:"initial_silence_millis,omitzero"`
	// Maximum number of words expected in a human greeting.
	MaximumNumberOfWords param.Opt[int64] `json:"maximum_number_of_words,omitzero"`
	// Maximum duration of a single word.
	MaximumWordLengthMillis param.Opt[int64] `json:"maximum_word_length_millis,omitzero"`
	// Minimum duration for audio to be considered a word.
	MinWordLengthMillis param.Opt[int64] `json:"min_word_length_millis,omitzero"`
	// Audio level threshold for silence detection.
	SilenceThreshold param.Opt[int64] `json:"silence_threshold,omitzero"`
	// Total time allowed for AMD analysis.
	TotalAnalysisTimeMillis param.Opt[int64] `json:"total_analysis_time_millis,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferVoicemailDetectionDetectionConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferVoicemailDetectionDetectionConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferVoicemailDetectionDetectionConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Action to take when voicemail is detected on the transferred call.
type AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedParam struct {
	// The action to take when voicemail is detected. 'stop_transfer' hangs up
	// immediately. 'leave_message_and_stop_transfer' leaves a message then hangs up.
	//
	// Any of "stop_transfer", "leave_message_and_stop_transfer".
	Action string `json:"action,omitzero"`
	// Configuration for the voicemail message to leave. Only applicable when action is
	// 'leave_message_and_stop_transfer'.
	VoicemailMessage AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam `json:"voicemail_message,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedParam](
		"action", "stop_transfer", "leave_message_and_stop_transfer",
	)
}

// Configuration for the voicemail message to leave. Only applicable when action is
// 'leave_message_and_stop_transfer'.
type AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam struct {
	// The specific message to leave as voicemail (converted to speech). Only
	// applicable when type is 'message'.
	Message param.Opt[string] `json:"message,omitzero"`
	// The type of voicemail message. Use 'message' to leave a specific TTS message, or
	// 'warm_transfer_instructions' to play the warm transfer audio.
	//
	// Any of "message", "warm_transfer_instructions".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolTransferTransferVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam](
		"type", "message", "warm_transfer_instructions",
	)
}

// Requires the transfer destination to accept the call before the caller is
// bridged. When enabled, the assistant speaks privately with the destination after
// they answer — delivering the warm transfer message and asking whether they take
// the call — while the caller keeps hearing ringback. The assistant then finalizes
// the transfer with the built-in `complete_transfer` tool: an accept bridges the
// calls, a decline hangs up the destination and returns the assistant to the
// caller with the reason the destination gave. Requires either
// `warm_transfer_instructions` or a `message` on every target, otherwise the
// assistant fails to save. Only available for calls started with
// `ai_assistant_start`; single-caller conversations only (a conference or
// additional invited participants fall back to a regular warm transfer).
type AssistantToolTransferTransferWarmTransferAcceptanceParam struct {
	// Whether the destination must accept the transfer before the calls are bridged.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// Fail closed when the acceptance consult cannot run. Off by default: if the
	// consult cannot be set up for any reason — including where acceptance is
	// unavailable at all (`gather_using_ai`, Conversation Relay or web calls, a
	// conference, or additional invited participants) — the transfer degrades to a
	// plain warm transfer (the warm transfer message is played to the destination as
	// audio and the calls are bridged anyway). Set to true to treat those paths as a
	// decline instead: the destination is disconnected without being asked, the
	// assistant returns to the caller, and no bridge happens without an acceptance.
	// Only consult-setup failures are affected; the destination must still explicitly
	// accept on every consult that does run.
	RequireAcceptance param.Opt[bool] `json:"require_acceptance,omitzero"`
	// How long, in seconds, the destination has to accept the transfer, counted from
	// when the private consult starts (right after the destination answers, or after
	// `warm_message_delay_ms`). The caller keeps hearing ringback the whole time. If
	// no acceptance arrives in time, the destination is hung up and the assistant
	// returns to the caller (the transfer fails as a timeout). Raise it for
	// destinations that answer before a human is on the line, such as a call-center
	// queue/ACD or an IVR playing hold audio; keep it as short as practical, since the
	// caller waits on ringback until it expires.
	TimeoutSecs param.Opt[int64] `json:"timeout_secs,omitzero"`
	// Controls whether the private exchange between the assistant and the transfer
	// destination is kept out of the conversation. With `private` (default) the
	// exchange never reaches the conversation history, AI conversations, webhooks or
	// insights, and the transfer tool result is rewritten with the outcome only. With
	// `shared` the exchange stays in the conversation like any other messages.
	//
	// Any of "private", "shared".
	EndUserTargetContextMode string `json:"end_user_target_context_mode,omitzero"`
	paramObj
}

func (r AssistantToolTransferTransferWarmTransferAcceptanceParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolTransferTransferWarmTransferAcceptanceParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolTransferTransferWarmTransferAcceptanceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolTransferTransferWarmTransferAcceptanceParam](
		"end_user_target_context_mode", "private", "shared",
	)
}

// The properties Invite, Type are required.
type AssistantToolInviteParam struct {
	Invite AssistantToolInviteInviteParam `json:"invite,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "invite".
	Type constant.Invite `json:"type" default:"invite"`
	paramObj
}

func (r AssistantToolInviteParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolInviteParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolInviteParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property From is required.
type AssistantToolInviteInviteParam struct {
	// Number or SIP URI placing the call.
	From string `json:"from" api:"required"`
	// The different possible targets of the invite. The assistant will be able to
	// choose one of the targets to invite to the call. This can also be a dynamic
	// variable string like `{{ targets }}` where `targets` is returned by the dynamic
	// variables webhook and resolves to an array of target objects at runtime. If
	// omitted or null, the invite tool can still be configured and targets may be
	// supplied dynamically at runtime.
	Targets AssistantToolInviteInviteTargetsUnionParam `json:"targets,omitzero"`
	// Custom headers to be added to the SIP INVITE for the invite command.
	CustomHeaders []AssistantToolInviteInviteCustomHeaderParam `json:"custom_headers,omitzero"`
	// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
	// invited call.
	VoicemailDetection AssistantToolInviteInviteVoicemailDetectionParam `json:"voicemail_detection,omitzero"`
	paramObj
}

func (r AssistantToolInviteInviteParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolInviteInviteParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolInviteInviteParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolInviteInviteCustomHeaderParam struct {
	Name param.Opt[string] `json:"name,omitzero"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r AssistantToolInviteInviteCustomHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolInviteInviteCustomHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolInviteInviteCustomHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AssistantToolInviteInviteTargetsUnionParam struct {
	OfTargetsList []AssistantToolInviteInviteTargetsTargetsListItemParam `json:",omitzero,inline"`
	OfString      param.Opt[string]                                      `json:",omitzero,inline"`
	paramUnion
}

func (u AssistantToolInviteInviteTargetsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTargetsList, u.OfString)
}
func (u *AssistantToolInviteInviteTargetsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AssistantToolInviteInviteTargetsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTargetsList) {
		return &u.OfTargetsList
	} else if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	}
	return nil
}

// The property To is required.
type AssistantToolInviteInviteTargetsTargetsListItemParam struct {
	// The destination number or SIP URI of the call.
	To string `json:"to" api:"required"`
	// The name of the target.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r AssistantToolInviteInviteTargetsTargetsListItemParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolInviteInviteTargetsTargetsListItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolInviteInviteTargetsTargetsListItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for voicemail detection (AMD - Answering Machine Detection) on the
// invited call.
type AssistantToolInviteInviteVoicemailDetectionParam struct {
	// The AMD detection mode to use. 'premium' enables premium answering machine
	// detection. 'disabled' turns off AMD detection.
	//
	// Any of "disabled", "premium".
	DetectionMode string `json:"detection_mode,omitzero"`
	// Action to take when voicemail is detected on the invited call.
	OnVoicemailDetected AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetectedParam `json:"on_voicemail_detected,omitzero"`
	paramObj
}

func (r AssistantToolInviteInviteVoicemailDetectionParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolInviteInviteVoicemailDetectionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolInviteInviteVoicemailDetectionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolInviteInviteVoicemailDetectionParam](
		"detection_mode", "disabled", "premium",
	)
}

// Action to take when voicemail is detected on the invited call.
type AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetectedParam struct {
	// The action to take when voicemail is detected.
	//
	// Any of "stop_invite".
	Action string `json:"action,omitzero"`
	paramObj
}

func (r AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetectedParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetectedParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetectedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolInviteInviteVoicemailDetectionOnVoicemailDetectedParam](
		"action", "stop_invite",
	)
}

// The properties Refer, Type are required.
type AssistantToolReferParam struct {
	Refer AssistantToolReferReferParam `json:"refer,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "refer".
	Type constant.Refer `json:"type" default:"refer"`
	paramObj
}

func (r AssistantToolReferParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolReferParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolReferParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Targets is required.
type AssistantToolReferReferParam struct {
	// The different possible targets of the SIP refer. The assistant will be able to
	// choose one of the targets to refer the call to.
	Targets []AssistantToolReferReferTargetParam `json:"targets,omitzero" api:"required"`
	// Custom headers to be added to the SIP REFER.
	CustomHeaders []AssistantToolReferReferCustomHeaderParam `json:"custom_headers,omitzero"`
	// SIP headers to be added to the SIP REFER. Currently only User-to-User and
	// Diversion headers are supported.
	SipHeaders []AssistantToolReferReferSipHeaderParam `json:"sip_headers,omitzero"`
	paramObj
}

func (r AssistantToolReferReferParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolReferReferParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolReferReferParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, SipAddress are required.
type AssistantToolReferReferTargetParam struct {
	// The name of the target.
	Name string `json:"name" api:"required"`
	// The SIP URI to which the call will be referred.
	SipAddress string `json:"sip_address" api:"required"`
	// SIP Authentication password used for SIP challenges.
	SipAuthPassword param.Opt[string] `json:"sip_auth_password,omitzero"`
	// SIP Authentication username used for SIP challenges.
	SipAuthUsername param.Opt[string] `json:"sip_auth_username,omitzero"`
	paramObj
}

func (r AssistantToolReferReferTargetParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolReferReferTargetParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolReferReferTargetParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolReferReferCustomHeaderParam struct {
	Name param.Opt[string] `json:"name,omitzero"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r AssistantToolReferReferCustomHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolReferReferCustomHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolReferReferCustomHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolReferReferSipHeaderParam struct {
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `{{#integration_secret}}test-secret{{/integration_secret}}` to pass the value of
	// the integration secret.
	Value param.Opt[string] `json:"value,omitzero"`
	// Any of "User-to-User", "Diversion".
	Name string `json:"name,omitzero"`
	paramObj
}

func (r AssistantToolReferReferSipHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolReferReferSipHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolReferReferSipHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantToolReferReferSipHeaderParam](
		"name", "User-to-User", "Diversion",
	)
}

// The properties SendDtmf, Type are required.
type AssistantToolSendDtmfParam struct {
	SendDtmf map[string]any `json:"send_dtmf,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "send_dtmf".
	Type constant.SendDtmf `json:"type" default:"send_dtmf"`
	paramObj
}

func (r AssistantToolSendDtmfParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolSendDtmfParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolSendDtmfParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The send_message tool allows the assistant to send SMS or MMS messages to the
// end user. The 'to' and 'from' addresses are automatically determined from the
// conversation context, and the message text is generated by the assistant unless
// a message_template is provided for runtime variable substitution.
//
// The properties SendMessage, Type are required.
type AssistantToolSendMessageParam struct {
	SendMessage AssistantToolSendMessageSendMessageParam `json:"send_message,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "send_message".
	Type constant.SendMessage `json:"type" default:"send_message"`
	paramObj
}

func (r AssistantToolSendMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolSendMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolSendMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolSendMessageSendMessageParam struct {
	// Optional message template with dynamic variable support using mustache syntax
	// (e.g., {{variable_name}}). When set, the assistant will use this template for
	// the SMS body instead of generating one. Dynamic variables like
	// {{telnyx_end_user_target}}, {{telnyx_agent_target}}, and custom webhook-provided
	// variables will be resolved at runtime.
	MessageTemplate param.Opt[string] `json:"message_template,omitzero"`
	ExtraFields     map[string]any    `json:"-"`
	paramObj
}

func (r AssistantToolSendMessageSendMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolSendMessageSendMessageParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *AssistantToolSendMessageSendMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties SkipTurn, Type are required.
type AssistantToolSkipTurnParam struct {
	SkipTurn AssistantToolSkipTurnSkipTurnParam `json:"skip_turn,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "skip_turn".
	Type constant.SkipTurn `json:"type" default:"skip_turn"`
	paramObj
}

func (r AssistantToolSkipTurnParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolSkipTurnParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolSkipTurnParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantToolSkipTurnSkipTurnParam struct {
	// The description of the function that will be passed to the assistant.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r AssistantToolSkipTurnSkipTurnParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolSkipTurnSkipTurnParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolSkipTurnSkipTurnParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lets the assistant look at recent image frames the client sent into the
// conversation (for example webcam or screen-share frames). Frames are sent with
// `conversation.item.create` and `item.buffer: true`; they never trigger a
// response on their own. The assistant decides when to look and which frames it
// needs. Requires a model that supports image input.
//
// The property Type is required.
type AssistantToolVisionParam struct {
	Vision VisionToolParams `json:"vision,omitzero"`
	// This field can be elided, and will marshal its zero value as "vision".
	Type constant.Vision `json:"type" default:"vision"`
	paramObj
}

func (r AssistantToolVisionParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolVisionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolVisionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The pay tool allows the assistant to collect card payments from the caller via
// DTMF during the conversation. Recording is automatically paused while the pay
// tool is active and resumes when the payment flow completes. The connector_name
// must reference a pay connector configured in the Telnyx API.
//
// The properties Pay, Type are required.
type AssistantToolPayParam struct {
	Pay PayToolParams `json:"pay,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "pay".
	Type constant.Pay `json:"type" default:"pay"`
	paramObj
}

func (r AssistantToolPayParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolPayParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolPayParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The update_dynamic_variables tool lets the assistant write values into the
// conversation's dynamic-variables context during the call. Updated variables are
// available to later `{{variable}}` interpolation (prompts, speak nodes, message
// templates) and to flow edge conditions. Declare each variable the assistant is
// allowed to set under `updatable_variables`.
//
// The properties Type, UpdateDynamicVariables are required.
type AssistantToolUpdateDynamicVariablesParam struct {
	// Configuration for an update_dynamic_variables tool.
	UpdateDynamicVariables UpdateDynamicVariablesToolParams `json:"update_dynamic_variables,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "update_dynamic_variables".
	Type constant.UpdateDynamicVariables `json:"type" default:"update_dynamic_variables"`
	paramObj
}

func (r AssistantToolUpdateDynamicVariablesParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantToolUpdateDynamicVariablesParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantToolUpdateDynamicVariablesParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssistantsList struct {
	Data []InferenceEmbedding `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssistantsList) RawJSON() string { return r.JSON.raw }
func (r *AssistantsList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudioVisualizerConfig struct {
	// The color theme for the audio visualizer.
	//
	// Any of "verdant", "twilight", "bloom", "mystic", "flare", "glacier".
	Color AudioVisualizerConfigColor `json:"color"`
	// The preset style for the audio visualizer.
	Preset string `json:"preset"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Color       respjson.Field
		Preset      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudioVisualizerConfig) RawJSON() string { return r.JSON.raw }
func (r *AudioVisualizerConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AudioVisualizerConfig to a AudioVisualizerConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AudioVisualizerConfigParam.Overrides()
func (r AudioVisualizerConfig) ToParam() AudioVisualizerConfigParam {
	return param.Override[AudioVisualizerConfigParam](json.RawMessage(r.RawJSON()))
}

// The color theme for the audio visualizer.
type AudioVisualizerConfigColor string

const (
	AudioVisualizerConfigColorVerdant  AudioVisualizerConfigColor = "verdant"
	AudioVisualizerConfigColorTwilight AudioVisualizerConfigColor = "twilight"
	AudioVisualizerConfigColorBloom    AudioVisualizerConfigColor = "bloom"
	AudioVisualizerConfigColorMystic   AudioVisualizerConfigColor = "mystic"
	AudioVisualizerConfigColorFlare    AudioVisualizerConfigColor = "flare"
	AudioVisualizerConfigColorGlacier  AudioVisualizerConfigColor = "glacier"
)

type AudioVisualizerConfigParam struct {
	// The preset style for the audio visualizer.
	Preset param.Opt[string] `json:"preset,omitzero"`
	// The color theme for the audio visualizer.
	//
	// Any of "verdant", "twilight", "bloom", "mystic", "flare", "glacier".
	Color AudioVisualizerConfigColor `json:"color,omitzero"`
	paramObj
}

func (r AudioVisualizerConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow AudioVisualizerConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudioVisualizerConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Authentication method used when connecting to the external LLM endpoint.
type AuthenticationMethod string

const (
	AuthenticationMethodToken       AuthenticationMethod = "token"
	AuthenticationMethodCertificate AuthenticationMethod = "certificate"
)

// Configuration for the Telnyx open-source avatar provider. Use a stock avatar or
// an organization-owned custom avatar returned by the Avatars API. Discover the
// available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock;
// follow meta.total_pages to load every page. Set exactly one non-null background
// selector: `background_id` for a preset, or `background_color` for a solid color.
// Omit the unused selector or set it to null. Both set, neither set, or an invalid
// color returns HTTP 400. Saved configurations return only the selected background
// field. The selected background is composited behind the avatar across the full
// video frame before video encoding; it applies when a new avatar session starts.
// Updating the saved configuration does not change an active session.
//
// The properties AvatarID, Model, Provider are required.
type AvatarSettingsRequestParam struct {
	// The Telnyx stock avatar or organization-owned custom avatar to render.
	AvatarID AvatarIDParam `json:"avatar_id" api:"required"`
	// Required avatar model identifier, separate from `avatar_id`. The supported value
	// is `foxtrot-1`. Omission, null, and unsupported model identifiers are rejected.
	//
	// Any of "foxtrot-1".
	Model AvatarSettingsRequestModel `json:"model,omitzero" api:"required"`
	// Solid background color to render behind the avatar, as an opaque sRGB value in
	// `#RRGGBB` format such as `#1F1F1F`. Set either `background_color` or
	// `background_id`, never both: use this field for a solid color, or
	// `background_id` for a preset scene. Required when `background_id` is omitted or
	// null. Omit this field or set it to null when `background_id` is set. Accepts
	// uppercase or lowercase hexadecimal digits and returns the saved value in
	// uppercase. Shorthand hex, alpha channels, color names, CSS functions,
	// whitespace, and empty strings are not accepted.
	BackgroundColor param.Opt[string] `json:"background_color,omitzero"`
	// Preset background scene to render behind the avatar. Set either `background_id`
	// or `background_color`, never both: use this field for a preset scene, or
	// `background_color` for a solid color. Required when `background_color` is
	// omitted or null. Omit this field or set it to null when `background_color` is
	// set.
	//
	// Any of "office", "studio", "reception", "illustrated_workspace".
	BackgroundID AvatarSettingsRequestBackgroundID `json:"background_id,omitzero"`
	// Selects the Telnyx open-source avatar provider.
	//
	// This field can be elided, and will marshal its zero value as "telnyx".
	Provider constant.Telnyx `json:"provider" default:"telnyx"`
	paramObj
}

func (r AvatarSettingsRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow AvatarSettingsRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AvatarSettingsRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Required avatar model identifier, separate from `avatar_id`. The supported value
// is `foxtrot-1`. Omission, null, and unsupported model identifiers are rejected.
type AvatarSettingsRequestModel string

const (
	AvatarSettingsRequestModelFoxtrot1 AvatarSettingsRequestModel = "foxtrot-1"
)

// Preset background scene to render behind the avatar. Set either `background_id`
// or `background_color`, never both: use this field for a preset scene, or
// `background_color` for a solid color. Required when `background_color` is
// omitted or null. Omit this field or set it to null when `background_color` is
// set.
type AvatarSettingsRequestBackgroundID string

const (
	AvatarSettingsRequestBackgroundIDOffice               AvatarSettingsRequestBackgroundID = "office"
	AvatarSettingsRequestBackgroundIDStudio               AvatarSettingsRequestBackgroundID = "studio"
	AvatarSettingsRequestBackgroundIDReception            AvatarSettingsRequestBackgroundID = "reception"
	AvatarSettingsRequestBackgroundIDIllustratedWorkspace AvatarSettingsRequestBackgroundID = "illustrated_workspace"
)

// Conversation flow as returned by the API.
type ConversationFlow struct {
	// All nodes in the flow.
	Nodes []ConversationFlowNodesUnion `json:"nodes" api:"required"`
	// ID of the node where the conversation begins.
	StartNodeID string `json:"start_node_id" api:"required"`
	// Directed transitions between nodes.
	Edges []FlowEdge `json:"edges"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Nodes       respjson.Field
		StartNodeID respjson.Field
		Edges       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ConversationFlow) RawJSON() string { return r.JSON.raw }
func (r *ConversationFlow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ConversationFlowNodesUnion contains all possible properties and values from
// [FlowNode], [ToolNode], [SpeakNode].
//
// Use the [ConversationFlowNodesUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ConversationFlowNodesUnion struct {
	ID string `json:"id"`
	// This field is from variant [FlowNode].
	Instructions string `json:"instructions"`
	// This field is from variant [FlowNode].
	ExternalLlm ExternalLlm `json:"external_llm"`
	// This field is from variant [FlowNode].
	InstructionsMode FlowNodeInstructionsMode `json:"instructions_mode"`
	// This field is from variant [FlowNode].
	LlmAPIKeyRef string `json:"llm_api_key_ref"`
	// This field is from variant [FlowNode].
	Model string `json:"model"`
	Name  string `json:"name"`
	// This field is from variant [FlowNode].
	Position NodePosition `json:"position"`
	// This field is from variant [FlowNode].
	SharedToolIDs []string `json:"shared_tool_ids"`
	// This field is from variant [FlowNode].
	Tools [][]AssistantToolUnion `json:"tools"`
	// This field is from variant [FlowNode].
	ToolsMode FlowNodeToolsMode `json:"tools_mode"`
	// This field is from variant [FlowNode].
	Transcription TranscriptionSettings `json:"transcription"`
	// Any of "prompt", "tool", "speak".
	Type string `json:"type"`
	// This field is from variant [FlowNode].
	VoiceSettings FlowNodeVoiceSettings `json:"voice_settings"`
	// This field is from variant [ToolNode].
	SharedToolID string `json:"shared_tool_id"`
	Message      string `json:"message"`
	// This field is from variant [ToolNode].
	Tool []AssistantToolUnion `json:"tool"`
	JSON struct {
		ID               respjson.Field
		Instructions     respjson.Field
		ExternalLlm      respjson.Field
		InstructionsMode respjson.Field
		LlmAPIKeyRef     respjson.Field
		Model            respjson.Field
		Name             respjson.Field
		Position         respjson.Field
		SharedToolIDs    respjson.Field
		Tools            respjson.Field
		ToolsMode        respjson.Field
		Transcription    respjson.Field
		Type             respjson.Field
		VoiceSettings    respjson.Field
		SharedToolID     respjson.Field
		Message          respjson.Field
		Tool             respjson.Field
		raw              string
	} `json:"-"`
}

// anyConversationFlowNode is implemented by each variant of
// [ConversationFlowNodesUnion] to add type safety for the return type of
// [ConversationFlowNodesUnion.AsAny]
type anyConversationFlowNode interface {
	implConversationFlowNodesUnion()
}

func (FlowNode) implConversationFlowNodesUnion()  {}
func (ToolNode) implConversationFlowNodesUnion()  {}
func (SpeakNode) implConversationFlowNodesUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := ConversationFlowNodesUnion.AsAny().(type) {
//	case telnyx.FlowNode:
//	case telnyx.ToolNode:
//	case telnyx.SpeakNode:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ConversationFlowNodesUnion) AsAny() anyConversationFlowNode {
	switch u.Type {
	case "prompt":
		return u.AsPrompt()
	case "tool":
		return u.AsTool()
	case "speak":
		return u.AsSpeak()
	}
	return nil
}

func (u ConversationFlowNodesUnion) AsPrompt() (v FlowNode) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ConversationFlowNodesUnion) AsTool() (v ToolNode) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ConversationFlowNodesUnion) AsSpeak() (v SpeakNode) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ConversationFlowNodesUnion) RawJSON() string { return u.JSON.raw }

func (r *ConversationFlowNodesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conversation flow as supplied by API clients (create / update).
//
// A directed graph of `FlowNodeReq` connected by `FlowEdge`s. Validation enforces
// unique node/edge IDs, that `start_node_id` references a real node, and that
// every edge's endpoints reference real nodes.
//
// The properties Nodes, StartNodeID are required.
type ConversationFlowReqParam struct {
	// All nodes in the flow. Must contain `start_node_id`. Each node is a prompt node
	// (`type: prompt`), a tool node (`type: tool`), or a speak node (`type: speak`).
	Nodes []ConversationFlowReqNodesUnionParam `json:"nodes,omitzero" api:"required"`
	// ID of the node where the conversation begins.
	StartNodeID string `json:"start_node_id" api:"required"`
	// Directed transitions between nodes. May be empty for a single-node flow.
	Edges []FlowEdgeParam `json:"edges,omitzero"`
	paramObj
}

func (r ConversationFlowReqParam) MarshalJSON() (data []byte, err error) {
	type shadow ConversationFlowReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ConversationFlowReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ConversationFlowReqNodesUnionParam struct {
	OfPrompt *FlowNodeReqParam  `json:",omitzero,inline"`
	OfTool   *ToolNodeReqParam  `json:",omitzero,inline"`
	OfSpeak  *SpeakNodeReqParam `json:",omitzero,inline"`
	paramUnion
}

func (u ConversationFlowReqNodesUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfPrompt, u.OfTool, u.OfSpeak)
}
func (u *ConversationFlowReqNodesUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *ConversationFlowReqNodesUnionParam) asAny() any {
	if !param.IsOmitted(u.OfPrompt) {
		return u.OfPrompt
	} else if !param.IsOmitted(u.OfTool) {
		return u.OfTool
	} else if !param.IsOmitted(u.OfSpeak) {
		return u.OfSpeak
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetInstructions() *string {
	if vt := u.OfPrompt; vt != nil {
		return &vt.Instructions
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetExternalLlm() *ExternalLlmReqParam {
	if vt := u.OfPrompt; vt != nil {
		return &vt.ExternalLlm
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetInstructionsMode() *string {
	if vt := u.OfPrompt; vt != nil {
		return (*string)(&vt.InstructionsMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetLlmAPIKeyRef() *string {
	if vt := u.OfPrompt; vt != nil && vt.LlmAPIKeyRef.Valid() {
		return &vt.LlmAPIKeyRef.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetModel() *string {
	if vt := u.OfPrompt; vt != nil && vt.Model.Valid() {
		return &vt.Model.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetSharedToolIDs() []string {
	if vt := u.OfPrompt; vt != nil {
		return vt.SharedToolIDs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetToolsMode() *string {
	if vt := u.OfPrompt; vt != nil {
		return (*string)(&vt.ToolsMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetTranscription() *TranscriptionSettingsParam {
	if vt := u.OfPrompt; vt != nil {
		return &vt.Transcription
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetVoiceSettings() *FlowNodeReqVoiceSettingsParam {
	if vt := u.OfPrompt; vt != nil {
		return &vt.VoiceSettings
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetSharedToolID() *string {
	if vt := u.OfTool; vt != nil {
		return &vt.SharedToolID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetID() *string {
	if vt := u.OfPrompt; vt != nil {
		return (*string)(&vt.ID)
	} else if vt := u.OfTool; vt != nil {
		return (*string)(&vt.ID)
	} else if vt := u.OfSpeak; vt != nil {
		return (*string)(&vt.ID)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetName() *string {
	if vt := u.OfPrompt; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfTool; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfSpeak; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetType() *string {
	if vt := u.OfPrompt; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSpeak; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationFlowReqNodesUnionParam) GetMessage() *string {
	if vt := u.OfTool; vt != nil && vt.Message.Valid() {
		return &vt.Message.Value
	} else if vt := u.OfSpeak; vt != nil {
		return (*string)(&vt.Message)
	}
	return nil
}

// Returns a pointer to the underlying variant's Position property, if present.
func (u ConversationFlowReqNodesUnionParam) GetPosition() *NodePositionParam {
	if vt := u.OfPrompt; vt != nil {
		return &vt.Position
	} else if vt := u.OfTool; vt != nil {
		return &vt.Position
	} else if vt := u.OfSpeak; vt != nil {
		return &vt.Position
	}
	return nil
}

func init() {
	apijson.RegisterUnion[ConversationFlowReqNodesUnionParam](
		"type",
		apijson.Discriminator[FlowNodeReqParam]("prompt"),
		apijson.Discriminator[ToolNodeReqParam]("tool"),
		apijson.Discriminator[SpeakNodeReqParam]("speak"),
	)
}

// Splits the conversation between a frontend model that talks to the caller and a
// backend model that does the work. On the GPT-Live route the frontend model
// cannot call tools at all — when it needs something done it raises a delegation
// and waits. On the chat completion route the frontend keeps a single `delegate`
// tool that returns immediately, so the conversation carries on while the backend
// works. Either way the backend's answer is spoken as commentary or kept as silent
// context, depending on `speak_results`.
type DelegationSettings struct {
	// Whether the assistant delegates work to a backend model. Defaults to `true`: a
	// GPT-Live assistant with delegation disabled can hold a conversation but can
	// never look anything up or run a tool.
	Enabled bool `json:"enabled"`
	// Run the backend on your own OpenAI-compatible endpoint instead of a
	// Telnyx-hosted model. As above, a raw `api_key` here is rejected — reference an
	// integration secret with `external_llm.llm_api_key_ref` instead.
	ExternalLlm ExternalLlm `json:"external_llm"`
	// Extra instructions for the backend model, in addition to the assistant's own.
	// Use this for the business rules the backend needs and the talking model does
	// not.
	Instructions string `json:"instructions"`
	// Integration secret identifier for the backend model's API key. Required for
	// models from providers other than Telnyx, OpenAI and Anthropic. A raw `api_key`
	// is rejected rather than ignored, so that no plaintext credential is stored on
	// the assistant.
	LlmAPIKeyRef string `json:"llm_api_key_ref"`
	// Who answers a delegation. `telnyx` runs the backend model on Telnyx with the
	// assistant's own tools, MCP servers and observability. `client` relays the
	// delegation to a server you host over the WebSocket configured in
	// `websocket_settings`: Telnyx sends a `session.delegation.created` frame and
	// waits for your `session.delegation.completed` answer. That answer is text only,
	// since the socket offers no tool vocabulary. If no socket is connected the
	// delegation is refused and the assistant tells the caller it cannot look things
	// up right now. Defaults to `telnyx`.
	//
	// Any of "telnyx", "client".
	Mode DelegationSettingsMode `json:"mode"`
	// The backend model that answers delegations. Must be a model available for AI
	// Assistants. When enabling `telnyx` delegation, explicitly set this field or
	// `external_llm.model`; a configuration without either backend model is rejected.
	// Only applies when `mode` is `telnyx`.
	Model string `json:"model"`
	// Whether the backend's answer is spoken to the caller. When `true` the result is
	// appended as commentary and paraphrased aloud; when `false` it is kept as silent
	// context that informs later answers without being read out. Defaults to `true`.
	SpeakResults bool `json:"speak_results"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled      respjson.Field
		ExternalLlm  respjson.Field
		Instructions respjson.Field
		LlmAPIKeyRef respjson.Field
		Mode         respjson.Field
		Model        respjson.Field
		SpeakResults respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DelegationSettings) RawJSON() string { return r.JSON.raw }
func (r *DelegationSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this DelegationSettings to a DelegationSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// DelegationSettingsParam.Overrides()
func (r DelegationSettings) ToParam() DelegationSettingsParam {
	return param.Override[DelegationSettingsParam](json.RawMessage(r.RawJSON()))
}

// Who answers a delegation. `telnyx` runs the backend model on Telnyx with the
// assistant's own tools, MCP servers and observability. `client` relays the
// delegation to a server you host over the WebSocket configured in
// `websocket_settings`: Telnyx sends a `session.delegation.created` frame and
// waits for your `session.delegation.completed` answer. That answer is text only,
// since the socket offers no tool vocabulary. If no socket is connected the
// delegation is refused and the assistant tells the caller it cannot look things
// up right now. Defaults to `telnyx`.
type DelegationSettingsMode string

const (
	DelegationSettingsModeTelnyx DelegationSettingsMode = "telnyx"
	DelegationSettingsModeClient DelegationSettingsMode = "client"
)

// Splits the conversation between a frontend model that talks to the caller and a
// backend model that does the work. On the GPT-Live route the frontend model
// cannot call tools at all — when it needs something done it raises a delegation
// and waits. On the chat completion route the frontend keeps a single `delegate`
// tool that returns immediately, so the conversation carries on while the backend
// works. Either way the backend's answer is spoken as commentary or kept as silent
// context, depending on `speak_results`.
type DelegationSettingsParam struct {
	// Whether the assistant delegates work to a backend model. Defaults to `true`: a
	// GPT-Live assistant with delegation disabled can hold a conversation but can
	// never look anything up or run a tool.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// Extra instructions for the backend model, in addition to the assistant's own.
	// Use this for the business rules the backend needs and the talking model does
	// not.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// Integration secret identifier for the backend model's API key. Required for
	// models from providers other than Telnyx, OpenAI and Anthropic. A raw `api_key`
	// is rejected rather than ignored, so that no plaintext credential is stored on
	// the assistant.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// The backend model that answers delegations. Must be a model available for AI
	// Assistants. When enabling `telnyx` delegation, explicitly set this field or
	// `external_llm.model`; a configuration without either backend model is rejected.
	// Only applies when `mode` is `telnyx`.
	Model param.Opt[string] `json:"model,omitzero"`
	// Whether the backend's answer is spoken to the caller. When `true` the result is
	// appended as commentary and paraphrased aloud; when `false` it is kept as silent
	// context that informs later answers without being read out. Defaults to `true`.
	SpeakResults param.Opt[bool] `json:"speak_results,omitzero"`
	// Run the backend on your own OpenAI-compatible endpoint instead of a
	// Telnyx-hosted model. As above, a raw `api_key` here is rejected — reference an
	// integration secret with `external_llm.llm_api_key_ref` instead.
	ExternalLlm ExternalLlmParam `json:"external_llm,omitzero"`
	// Who answers a delegation. `telnyx` runs the backend model on Telnyx with the
	// assistant's own tools, MCP servers and observability. `client` relays the
	// delegation to a server you host over the WebSocket configured in
	// `websocket_settings`: Telnyx sends a `session.delegation.created` frame and
	// waits for your `session.delegation.completed` answer. That answer is text only,
	// since the socket offers no tool vocabulary. If no socket is connected the
	// delegation is refused and the assistant tells the caller it cannot look things
	// up right now. Defaults to `telnyx`.
	//
	// Any of "telnyx", "client".
	Mode DelegationSettingsMode `json:"mode,omitzero"`
	paramObj
}

func (r DelegationSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow DelegationSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DelegationSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If `telephony` is enabled, the assistant will be able to make and receive calls.
// If `messaging` is enabled, the assistant will be able to send and receive
// messages.
type EnabledFeatures string

const (
	EnabledFeaturesTelephony EnabledFeatures = "telephony"
	EnabledFeaturesMessaging EnabledFeatures = "messaging"
)

type ExternalLlm struct {
	// Base URL for the external LLM endpoint.
	BaseURL string `json:"base_url" api:"required"`
	// Model identifier to use with the external LLM endpoint.
	Model string `json:"model" api:"required"`
	// Authentication method used when connecting to the external LLM endpoint.
	//
	// Any of "token", "certificate".
	AuthenticationMethod AuthenticationMethod `json:"authentication_method"`
	// Integration secret identifier for the client certificate used with certificate
	// authentication.
	CertificateRef string `json:"certificate_ref"`
	// Custom HTTP headers Telnyx sets on every request to the external LLM endpoint,
	// in addition to the authentication header. Keys are header names. A value may
	// contain {{dynamic_variable}} placeholders and
	// {{#integration_secret}}identifier{{/integration_secret}} sections, filled in for
	// each conversation; a header whose variables do not resolve is left out of that
	// request, and every referenced integration secret must exist when the assistant
	// is saved. At most 32 headers. Reserved names are rejected: accept-encoding,
	// authorization, connection, content-encoding, content-length, content-type,
	// cookie, expect, host, keep-alive, proxy-authenticate, proxy-authorization,
	// proxy-connection, set-cookie, te, trailer, transfer-encoding, upgrade,
	// x-host-rewrite, x-request-id, x-trace-id, and any x-telnyx-_ or x-stainless-_
	// header; '\_' counts as '-' when names are compared. Names must be valid HTTP
	// header names (RFC 7230 token, at most 128 characters) and must not repeat
	// (case-insensitive). Values must be printable ASCII, at most 4096 characters,
	// with no leading or trailing whitespace. Values are stored as configured, so a
	// retrieved assistant returns the template, never a resolved secret.
	ExtraHeaders map[string]string `json:"extra_headers" api:"nullable"`
	// When `true`, Telnyx forwards the assistant's dynamic variables to the external
	// LLM endpoint as a top-level `extra_metadata` object on the chat completion
	// request body. Defaults to `false`. Example payload sent to the external
	// endpoint:
	// `{"extra_metadata": {"customer_name": "Jane", "account_id": "acct_789", "telnyx_agent_target": "+13125550100", "telnyx_end_user_target": "+13125550123"}}`.
	// Distinct from OpenAI's native `metadata` field, which has its own size and type
	// limits.
	ForwardMetadata bool `json:"forward_metadata"`
	// Integration secret identifier for the external LLM API key.
	LlmAPIKeyRef string `json:"llm_api_key_ref"`
	// URL used to retrieve an access token when certificate authentication is enabled.
	TokenRetrievalURL string `json:"token_retrieval_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BaseURL              respjson.Field
		Model                respjson.Field
		AuthenticationMethod respjson.Field
		CertificateRef       respjson.Field
		ExtraHeaders         respjson.Field
		ForwardMetadata      respjson.Field
		LlmAPIKeyRef         respjson.Field
		TokenRetrievalURL    respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExternalLlm) RawJSON() string { return r.JSON.raw }
func (r *ExternalLlm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ExternalLlm to a ExternalLlmParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ExternalLlmParam.Overrides()
func (r ExternalLlm) ToParam() ExternalLlmParam {
	return param.Override[ExternalLlmParam](json.RawMessage(r.RawJSON()))
}

// The properties BaseURL, Model are required.
type ExternalLlmParam struct {
	// Base URL for the external LLM endpoint.
	BaseURL string `json:"base_url" api:"required"`
	// Model identifier to use with the external LLM endpoint.
	Model string `json:"model" api:"required"`
	// Integration secret identifier for the client certificate used with certificate
	// authentication.
	CertificateRef param.Opt[string] `json:"certificate_ref,omitzero"`
	// When `true`, Telnyx forwards the assistant's dynamic variables to the external
	// LLM endpoint as a top-level `extra_metadata` object on the chat completion
	// request body. Defaults to `false`. Example payload sent to the external
	// endpoint:
	// `{"extra_metadata": {"customer_name": "Jane", "account_id": "acct_789", "telnyx_agent_target": "+13125550100", "telnyx_end_user_target": "+13125550123"}}`.
	// Distinct from OpenAI's native `metadata` field, which has its own size and type
	// limits.
	ForwardMetadata param.Opt[bool] `json:"forward_metadata,omitzero"`
	// Integration secret identifier for the external LLM API key.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// URL used to retrieve an access token when certificate authentication is enabled.
	TokenRetrievalURL param.Opt[string] `json:"token_retrieval_url,omitzero"`
	// Custom HTTP headers Telnyx sets on every request to the external LLM endpoint,
	// in addition to the authentication header. Keys are header names. A value may
	// contain {{dynamic_variable}} placeholders and
	// {{#integration_secret}}identifier{{/integration_secret}} sections, filled in for
	// each conversation; a header whose variables do not resolve is left out of that
	// request, and every referenced integration secret must exist when the assistant
	// is saved. At most 32 headers. Reserved names are rejected: accept-encoding,
	// authorization, connection, content-encoding, content-length, content-type,
	// cookie, expect, host, keep-alive, proxy-authenticate, proxy-authorization,
	// proxy-connection, set-cookie, te, trailer, transfer-encoding, upgrade,
	// x-host-rewrite, x-request-id, x-trace-id, and any x-telnyx-_ or x-stainless-_
	// header; '\_' counts as '-' when names are compared. Names must be valid HTTP
	// header names (RFC 7230 token, at most 128 characters) and must not repeat
	// (case-insensitive). Values must be printable ASCII, at most 4096 characters,
	// with no leading or trailing whitespace. Values are stored as configured, so a
	// retrieved assistant returns the template, never a resolved secret.
	ExtraHeaders map[string]string `json:"extra_headers,omitzero"`
	// Authentication method used when connecting to the external LLM endpoint.
	//
	// Any of "token", "certificate".
	AuthenticationMethod AuthenticationMethod `json:"authentication_method,omitzero"`
	paramObj
}

func (r ExternalLlmParam) MarshalJSON() (data []byte, err error) {
	type shadow ExternalLlmParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ExternalLlmParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties BaseURL, Model are required.
type ExternalLlmReqParam struct {
	// Base URL for the external LLM endpoint.
	BaseURL string `json:"base_url" api:"required"`
	// Model identifier to use with the external LLM endpoint.
	Model string `json:"model" api:"required"`
	// Integration secret identifier for the client certificate used with certificate
	// authentication.
	CertificateRef param.Opt[string] `json:"certificate_ref,omitzero"`
	// When `true`, Telnyx forwards the assistant's dynamic variables to the external
	// LLM endpoint as a top-level `extra_metadata` object on the chat completion
	// request body. Defaults to `false`. Example payload sent to the external
	// endpoint:
	// `{"extra_metadata": {"customer_name": "Jane", "account_id": "acct_789", "telnyx_agent_target": "+13125550100", "telnyx_end_user_target": "+13125550123"}}`.
	// Distinct from OpenAI's native `metadata` field, which has its own size and type
	// limits.
	ForwardMetadata param.Opt[bool] `json:"forward_metadata,omitzero"`
	// Integration secret identifier for the external LLM API key.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// URL used to retrieve an access token when certificate authentication is enabled.
	TokenRetrievalURL param.Opt[string] `json:"token_retrieval_url,omitzero"`
	// Custom HTTP headers Telnyx sets on every request to the external LLM endpoint,
	// in addition to the authentication header. Keys are header names. A value may
	// contain {{dynamic_variable}} placeholders and
	// {{#integration_secret}}identifier{{/integration_secret}} sections, filled in for
	// each conversation; a header whose variables do not resolve is left out of that
	// request, and every referenced integration secret must exist when the assistant
	// is saved. At most 32 headers. Reserved names are rejected: accept-encoding,
	// authorization, connection, content-encoding, content-length, content-type,
	// cookie, expect, host, keep-alive, proxy-authenticate, proxy-authorization,
	// proxy-connection, set-cookie, te, trailer, transfer-encoding, upgrade,
	// x-host-rewrite, x-request-id, x-trace-id, and any x-telnyx-_ or x-stainless-_
	// header; '\_' counts as '-' when names are compared. Names must be valid HTTP
	// header names (RFC 7230 token, at most 128 characters) and must not repeat
	// (case-insensitive). Values must be printable ASCII, at most 4096 characters,
	// with no leading or trailing whitespace. Values are stored as configured, so a
	// retrieved assistant returns the template, never a resolved secret.
	ExtraHeaders map[string]string `json:"extra_headers,omitzero"`
	// Authentication method used when connecting to the external LLM endpoint.
	//
	// Any of "token", "certificate".
	AuthenticationMethod AuthenticationMethod `json:"authentication_method,omitzero"`
	paramObj
}

func (r ExternalLlmReqParam) MarshalJSON() (data []byte, err error) {
	type shadow ExternalLlmReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ExternalLlmReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FallbackConfig struct {
	ExternalLlm ExternalLlm `json:"external_llm"`
	// Integration secret identifier for the fallback model API key.
	LlmAPIKeyRef string `json:"llm_api_key_ref"`
	// Fallback Telnyx-hosted model to use when the primary LLM provider is
	// unavailable.
	Model string `json:"model"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExternalLlm  respjson.Field
		LlmAPIKeyRef respjson.Field
		Model        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FallbackConfig) RawJSON() string { return r.JSON.raw }
func (r *FallbackConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FallbackConfigReqParam struct {
	// Integration secret identifier for the fallback model API key.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// Fallback Telnyx-hosted model to use when the primary LLM provider is
	// unavailable.
	Model       param.Opt[string]   `json:"model,omitzero"`
	ExternalLlm ExternalLlmReqParam `json:"external_llm,omitzero"`
	paramObj
}

func (r FallbackConfigReqParam) MarshalJSON() (data []byte, err error) {
	type shadow FallbackConfigReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FallbackConfigReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directed transition from one node to a target, gated by a condition.
//
// The target is either another node in the same flow (`NodeTarget`) or a different
// assistant (`AssistantTarget`). Multiple edges may share a `start_node_id`. On
// calls, `expression` conditions are evaluated before the model turn and take
// precedence over `llm` conditions regardless of declaration order, while `llm`
// conditions are offered to the assistant's model as transition tools and fire
// when the model selects one. On chat channels, an `expression` condition that is
// true when the turn begins routes before the reply is generated; all conditioned
// edges that remain are considered together in declaration order after the reply,
// and the first true one wins.
type FlowEdge struct {
	// Caller-supplied unique identifier for this edge within the flow.
	ID string `json:"id" api:"required"`
	// Condition that gates the transition. Discriminated by `type`: `llm`,
	// `expression`.
	Condition FlowEdgeConditionUnion `json:"condition" api:"required"`
	// ID of the node this edge transitions away from.
	StartNodeID string `json:"start_node_id" api:"required"`
	// Destination of the transition. Discriminated by `type`: `node` (jump to another
	// node in this flow) or `assistant` (hand off to a different assistant).
	Target FlowEdgeTargetUnion `json:"target" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Condition   respjson.Field
		StartNodeID respjson.Field
		Target      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowEdge) RawJSON() string { return r.JSON.raw }
func (r *FlowEdge) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this FlowEdge to a FlowEdgeParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// FlowEdgeParam.Overrides()
func (r FlowEdge) ToParam() FlowEdgeParam {
	return param.Override[FlowEdgeParam](json.RawMessage(r.RawJSON()))
}

// FlowEdgeConditionUnion contains all possible properties and values from
// [FlowEdgeConditionLlm], [FlowEdgeConditionExpression],
// [FlowEdgeConditionDefaultCondition].
//
// Use the [FlowEdgeConditionUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FlowEdgeConditionUnion struct {
	// This field is from variant [FlowEdgeConditionLlm].
	Prompt string `json:"prompt"`
	// Any of "llm", "expression", "default".
	Type string `json:"type"`
	// This field is from variant [FlowEdgeConditionExpression].
	Expression any `json:"expression"`
	JSON       struct {
		Prompt     respjson.Field
		Type       respjson.Field
		Expression respjson.Field
		raw        string
	} `json:"-"`
}

// anyFlowEdgeCondition is implemented by each variant of [FlowEdgeConditionUnion]
// to add type safety for the return type of [FlowEdgeConditionUnion.AsAny]
type anyFlowEdgeCondition interface {
	implFlowEdgeConditionUnion()
}

func (FlowEdgeConditionLlm) implFlowEdgeConditionUnion()              {}
func (FlowEdgeConditionExpression) implFlowEdgeConditionUnion()       {}
func (FlowEdgeConditionDefaultCondition) implFlowEdgeConditionUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FlowEdgeConditionUnion.AsAny().(type) {
//	case telnyx.FlowEdgeConditionLlm:
//	case telnyx.FlowEdgeConditionExpression:
//	case telnyx.FlowEdgeConditionDefaultCondition:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FlowEdgeConditionUnion) AsAny() anyFlowEdgeCondition {
	switch u.Type {
	case "llm":
		return u.AsLlm()
	case "expression":
		return u.AsExpression()
	case "default":
		return u.AsDefaultCondition()
	}
	return nil
}

func (u FlowEdgeConditionUnion) AsLlm() (v FlowEdgeConditionLlm) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlowEdgeConditionUnion) AsExpression() (v FlowEdgeConditionExpression) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlowEdgeConditionUnion) AsDefaultCondition() (v FlowEdgeConditionDefaultCondition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlowEdgeConditionUnion) RawJSON() string { return u.JSON.raw }

func (r *FlowEdgeConditionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Edge condition routed by the assistant's LLM from a natural-language prompt.
//
// How the edge is decided depends on the channel. On calls, each outgoing `llm`
// condition is offered to the assistant's model as a transition tool alongside the
// assistant's tools, and the edge fires when the model selects it; the platform
// does not evaluate the prompt itself, and instructions that forbid or discourage
// tool calls can stop these edges from firing. On chat channels, the edge prompts
// are evaluated in a separate model call after the reply, which does not use the
// assistant's instructions. Use this for fuzzy intents that aren't expressible as
// a deterministic expression (e.g. 'user wants to escalate to a human').
type FlowEdgeConditionLlm struct {
	// Natural-language criterion the model routes on. On calls this is offered to the
	// model as the transition tool's description; on chat channels it is judged as a
	// statement in the post-reply evaluation call.
	Prompt string       `json:"prompt" api:"required"`
	Type   constant.Llm `json:"type" default:"llm"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Prompt      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowEdgeConditionLlm) RawJSON() string { return r.JSON.raw }
func (r *FlowEdgeConditionLlm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Edge condition evaluated as a deterministic expression AST.
//
// The expression is computed against runtime dynamic variables and must evaluate
// to a boolean. Prefer this over `LLMCondition` when the rule is a clean function
// of known variables — it's cheaper and predictable.
type FlowEdgeConditionExpression struct {
	// Root of the expression AST; evaluates to a boolean. Typed as free-form JSON to
	// avoid an uncompilable by-value self-reference; see the Expression schema for the
	// variant structure.
	Expression any                 `json:"expression" api:"required"`
	Type       constant.Expression `json:"type" default:"expression"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Expression  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowEdgeConditionExpression) RawJSON() string { return r.JSON.raw }
func (r *FlowEdgeConditionExpression) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Fallback edge condition: fires only when no other edge's condition is true.
//
// Evaluated after every conditioned (`llm` / `expression`) edge regardless of
// declaration order, so it routes the flow whenever none of the node's other
// outgoing edges match. Valid **only** on edges leaving a `tool` or `speak` node,
// where the deterministic step auto-advances and must always have somewhere to go.
// A tool/speak node with any outgoing edge is required to carry exactly one
// `default` edge so it never dead-ends; a tool/speak node with no outgoing edges
// is a valid terminal step. Carries no parameters.
type FlowEdgeConditionDefaultCondition struct {
	Type constant.Default `json:"type" default:"default"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowEdgeConditionDefaultCondition) RawJSON() string { return r.JSON.raw }
func (r *FlowEdgeConditionDefaultCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlowEdgeTargetUnion contains all possible properties and values from
// [FlowEdgeTargetNode], [FlowEdgeTargetAssistant].
//
// Use the [FlowEdgeTargetUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FlowEdgeTargetUnion struct {
	// This field is from variant [FlowEdgeTargetNode].
	NodeID string `json:"node_id"`
	// Any of "node", "assistant".
	Type string `json:"type"`
	// This field is from variant [FlowEdgeTargetAssistant].
	AssistantID string `json:"assistant_id"`
	// This field is from variant [FlowEdgeTargetAssistant].
	Position NodePosition `json:"position"`
	// This field is from variant [FlowEdgeTargetAssistant].
	VoiceMode string `json:"voice_mode"`
	JSON      struct {
		NodeID      respjson.Field
		Type        respjson.Field
		AssistantID respjson.Field
		Position    respjson.Field
		VoiceMode   respjson.Field
		raw         string
	} `json:"-"`
}

// anyFlowEdgeTarget is implemented by each variant of [FlowEdgeTargetUnion] to add
// type safety for the return type of [FlowEdgeTargetUnion.AsAny]
type anyFlowEdgeTarget interface {
	implFlowEdgeTargetUnion()
}

func (FlowEdgeTargetNode) implFlowEdgeTargetUnion()      {}
func (FlowEdgeTargetAssistant) implFlowEdgeTargetUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FlowEdgeTargetUnion.AsAny().(type) {
//	case telnyx.FlowEdgeTargetNode:
//	case telnyx.FlowEdgeTargetAssistant:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FlowEdgeTargetUnion) AsAny() anyFlowEdgeTarget {
	switch u.Type {
	case "node":
		return u.AsNode()
	case "assistant":
		return u.AsAssistant()
	}
	return nil
}

func (u FlowEdgeTargetUnion) AsNode() (v FlowEdgeTargetNode) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlowEdgeTargetUnion) AsAssistant() (v FlowEdgeTargetAssistant) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlowEdgeTargetUnion) RawJSON() string { return u.JSON.raw }

func (r *FlowEdgeTargetUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Edge target referencing another node within the same flow.
//
// The runtime transitions the active node to `node_id` and continues processing
// within the current assistant's flow.
type FlowEdgeTargetNode struct {
	// ID of the node this edge transitions into.
	NodeID string        `json:"node_id" api:"required"`
	Type   constant.Node `json:"type" default:"node"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NodeID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowEdgeTargetNode) RawJSON() string { return r.JSON.raw }
func (r *FlowEdgeTargetNode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Edge target referencing a different assistant.
//
// When the edge fires, the conversation hands off to `assistant_id`: the active
// assistant on the conversation row is rewritten and the new assistant's flow
// starts at its own `start_node_id`. The current turn's LLM response is delivered
// to the user as-is; subsequent turns route to the new assistant.
type FlowEdgeTargetAssistant struct {
	// ID of the assistant the conversation transitions to.
	AssistantID string             `json:"assistant_id" api:"required"`
	Type        constant.Assistant `json:"type" default:"assistant"`
	// Optional canvas coordinates for rendering the target assistant as a node in
	// authoring UIs. Pure presentation — the runtime ignores it; round-trips so
	// frontends can persist graph layout across reloads. When multiple edges target
	// the same assistant, each edge's `position` is independent (frontends typically
	// use the first non-null one).
	Position NodePosition `json:"position"`
	// Voice behavior when handing off to the target assistant, mirroring the handoff
	// tool's `voice_mode`. `unified` (default) keeps the current voice across the
	// handoff; `distinct` lets the target assistant speak with its own configured
	// voice. Only applies to assistant targets — node targets override voice via the
	// node's own `voice_settings`.
	//
	// Any of "unified", "distinct".
	VoiceMode string `json:"voice_mode"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssistantID respjson.Field
		Type        respjson.Field
		Position    respjson.Field
		VoiceMode   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowEdgeTargetAssistant) RawJSON() string { return r.JSON.raw }
func (r *FlowEdgeTargetAssistant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directed transition from one node to a target, gated by a condition.
//
// The target is either another node in the same flow (`NodeTarget`) or a different
// assistant (`AssistantTarget`). Multiple edges may share a `start_node_id`. On
// calls, `expression` conditions are evaluated before the model turn and take
// precedence over `llm` conditions regardless of declaration order, while `llm`
// conditions are offered to the assistant's model as transition tools and fire
// when the model selects one. On chat channels, an `expression` condition that is
// true when the turn begins routes before the reply is generated; all conditioned
// edges that remain are considered together in declaration order after the reply,
// and the first true one wins.
//
// The properties ID, Condition, StartNodeID, Target are required.
type FlowEdgeParam struct {
	// Caller-supplied unique identifier for this edge within the flow.
	ID string `json:"id" api:"required"`
	// Condition that gates the transition. Discriminated by `type`: `llm`,
	// `expression`.
	Condition FlowEdgeConditionUnionParam `json:"condition,omitzero" api:"required"`
	// ID of the node this edge transitions away from.
	StartNodeID string `json:"start_node_id" api:"required"`
	// Destination of the transition. Discriminated by `type`: `node` (jump to another
	// node in this flow) or `assistant` (hand off to a different assistant).
	Target FlowEdgeTargetUnionParam `json:"target,omitzero" api:"required"`
	paramObj
}

func (r FlowEdgeParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowEdgeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowEdgeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FlowEdgeConditionUnionParam struct {
	OfLlm              *FlowEdgeConditionLlmParam              `json:",omitzero,inline"`
	OfExpression       *FlowEdgeConditionExpressionParam       `json:",omitzero,inline"`
	OfDefaultCondition *FlowEdgeConditionDefaultConditionParam `json:",omitzero,inline"`
	paramUnion
}

func (u FlowEdgeConditionUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfLlm, u.OfExpression, u.OfDefaultCondition)
}
func (u *FlowEdgeConditionUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *FlowEdgeConditionUnionParam) asAny() any {
	if !param.IsOmitted(u.OfLlm) {
		return u.OfLlm
	} else if !param.IsOmitted(u.OfExpression) {
		return u.OfExpression
	} else if !param.IsOmitted(u.OfDefaultCondition) {
		return u.OfDefaultCondition
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeConditionUnionParam) GetPrompt() *string {
	if vt := u.OfLlm; vt != nil {
		return &vt.Prompt
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeConditionUnionParam) GetExpression() *any {
	if vt := u.OfExpression; vt != nil {
		return &vt.Expression
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeConditionUnionParam) GetType() *string {
	if vt := u.OfLlm; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfExpression; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfDefaultCondition; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[FlowEdgeConditionUnionParam](
		"type",
		apijson.Discriminator[FlowEdgeConditionLlmParam]("llm"),
		apijson.Discriminator[FlowEdgeConditionExpressionParam]("expression"),
		apijson.Discriminator[FlowEdgeConditionDefaultConditionParam]("default"),
	)
}

// Edge condition routed by the assistant's LLM from a natural-language prompt.
//
// How the edge is decided depends on the channel. On calls, each outgoing `llm`
// condition is offered to the assistant's model as a transition tool alongside the
// assistant's tools, and the edge fires when the model selects it; the platform
// does not evaluate the prompt itself, and instructions that forbid or discourage
// tool calls can stop these edges from firing. On chat channels, the edge prompts
// are evaluated in a separate model call after the reply, which does not use the
// assistant's instructions. Use this for fuzzy intents that aren't expressible as
// a deterministic expression (e.g. 'user wants to escalate to a human').
//
// The properties Prompt, Type are required.
type FlowEdgeConditionLlmParam struct {
	// Natural-language criterion the model routes on. On calls this is offered to the
	// model as the transition tool's description; on chat channels it is judged as a
	// statement in the post-reply evaluation call.
	Prompt string `json:"prompt" api:"required"`
	// This field can be elided, and will marshal its zero value as "llm".
	Type constant.Llm `json:"type" default:"llm"`
	paramObj
}

func (r FlowEdgeConditionLlmParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowEdgeConditionLlmParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowEdgeConditionLlmParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Edge condition evaluated as a deterministic expression AST.
//
// The expression is computed against runtime dynamic variables and must evaluate
// to a boolean. Prefer this over `LLMCondition` when the rule is a clean function
// of known variables — it's cheaper and predictable.
//
// The properties Expression, Type are required.
type FlowEdgeConditionExpressionParam struct {
	// Root of the expression AST; evaluates to a boolean. Typed as free-form JSON to
	// avoid an uncompilable by-value self-reference; see the Expression schema for the
	// variant structure.
	Expression any `json:"expression,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "expression".
	Type constant.Expression `json:"type" default:"expression"`
	paramObj
}

func (r FlowEdgeConditionExpressionParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowEdgeConditionExpressionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowEdgeConditionExpressionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func NewFlowEdgeConditionDefaultConditionParam() FlowEdgeConditionDefaultConditionParam {
	return FlowEdgeConditionDefaultConditionParam{
		Type: "default",
	}
}

// Fallback edge condition: fires only when no other edge's condition is true.
//
// Evaluated after every conditioned (`llm` / `expression`) edge regardless of
// declaration order, so it routes the flow whenever none of the node's other
// outgoing edges match. Valid **only** on edges leaving a `tool` or `speak` node,
// where the deterministic step auto-advances and must always have somewhere to go.
// A tool/speak node with any outgoing edge is required to carry exactly one
// `default` edge so it never dead-ends; a tool/speak node with no outgoing edges
// is a valid terminal step. Carries no parameters.
//
// This struct has a constant value, construct it with
// [NewFlowEdgeConditionDefaultConditionParam].
type FlowEdgeConditionDefaultConditionParam struct {
	Type constant.Default `json:"type" default:"default"`
	paramObj
}

func (r FlowEdgeConditionDefaultConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowEdgeConditionDefaultConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowEdgeConditionDefaultConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FlowEdgeTargetUnionParam struct {
	OfNode      *FlowEdgeTargetNodeParam      `json:",omitzero,inline"`
	OfAssistant *FlowEdgeTargetAssistantParam `json:",omitzero,inline"`
	paramUnion
}

func (u FlowEdgeTargetUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfNode, u.OfAssistant)
}
func (u *FlowEdgeTargetUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *FlowEdgeTargetUnionParam) asAny() any {
	if !param.IsOmitted(u.OfNode) {
		return u.OfNode
	} else if !param.IsOmitted(u.OfAssistant) {
		return u.OfAssistant
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeTargetUnionParam) GetNodeID() *string {
	if vt := u.OfNode; vt != nil {
		return &vt.NodeID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeTargetUnionParam) GetAssistantID() *string {
	if vt := u.OfAssistant; vt != nil {
		return &vt.AssistantID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeTargetUnionParam) GetPosition() *NodePositionParam {
	if vt := u.OfAssistant; vt != nil {
		return &vt.Position
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeTargetUnionParam) GetVoiceMode() *string {
	if vt := u.OfAssistant; vt != nil {
		return &vt.VoiceMode
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u FlowEdgeTargetUnionParam) GetType() *string {
	if vt := u.OfNode; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAssistant; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[FlowEdgeTargetUnionParam](
		"type",
		apijson.Discriminator[FlowEdgeTargetNodeParam]("node"),
		apijson.Discriminator[FlowEdgeTargetAssistantParam]("assistant"),
	)
}

// Edge target referencing another node within the same flow.
//
// The runtime transitions the active node to `node_id` and continues processing
// within the current assistant's flow.
//
// The properties NodeID, Type are required.
type FlowEdgeTargetNodeParam struct {
	// ID of the node this edge transitions into.
	NodeID string `json:"node_id" api:"required"`
	// This field can be elided, and will marshal its zero value as "node".
	Type constant.Node `json:"type" default:"node"`
	paramObj
}

func (r FlowEdgeTargetNodeParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowEdgeTargetNodeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowEdgeTargetNodeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Edge target referencing a different assistant.
//
// When the edge fires, the conversation hands off to `assistant_id`: the active
// assistant on the conversation row is rewritten and the new assistant's flow
// starts at its own `start_node_id`. The current turn's LLM response is delivered
// to the user as-is; subsequent turns route to the new assistant.
//
// The properties AssistantID, Type are required.
type FlowEdgeTargetAssistantParam struct {
	// ID of the assistant the conversation transitions to.
	AssistantID string `json:"assistant_id" api:"required"`
	// Optional canvas coordinates for rendering the target assistant as a node in
	// authoring UIs. Pure presentation — the runtime ignores it; round-trips so
	// frontends can persist graph layout across reloads. When multiple edges target
	// the same assistant, each edge's `position` is independent (frontends typically
	// use the first non-null one).
	Position NodePositionParam `json:"position,omitzero"`
	// Voice behavior when handing off to the target assistant, mirroring the handoff
	// tool's `voice_mode`. `unified` (default) keeps the current voice across the
	// handoff; `distinct` lets the target assistant speak with its own configured
	// voice. Only applies to assistant targets — node targets override voice via the
	// node's own `voice_settings`.
	//
	// Any of "unified", "distinct".
	VoiceMode string `json:"voice_mode,omitzero"`
	// This field can be elided, and will marshal its zero value as "assistant".
	Type constant.Assistant `json:"type" default:"assistant"`
	paramObj
}

func (r FlowEdgeTargetAssistantParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowEdgeTargetAssistantParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowEdgeTargetAssistantParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FlowEdgeTargetAssistantParam](
		"voice_mode", "unified", "distinct",
	)
}

// One step in a conversation flow, as returned by the API.
type FlowNode struct {
	// Caller-supplied unique identifier for this node within the flow.
	ID string `json:"id" api:"required"`
	// Prompt that drives the LLM while this node is active. Required.
	Instructions string `json:"instructions" api:"required"`
	// Override for `Assistant.external_llm` while this node is active. Use this to
	// route a node's turns to a different external LLM (different `model`, `base_url`,
	// credentials). Part of the LLM bundle — see `model` for cascade semantics.
	// Mutually exclusive with `model` on the node (a single LLM identity per node).
	ExternalLlm ExternalLlm `json:"external_llm"`
	// How `instructions` combine with the assistant-level instructions. `replace`
	// (default): the node's instructions are used alone. `append`: the node's
	// instructions are concatenated after the assistant's instructions.
	//
	// Any of "replace", "append".
	InstructionsMode FlowNodeInstructionsMode `json:"instructions_mode"`
	// Override for `Assistant.llm_api_key_ref` while this node is active. Part of the
	// LLM bundle — see `model` for cascade semantics.
	LlmAPIKeyRef string `json:"llm_api_key_ref"`
	// Override for `Assistant.model` while this node is active. Part of the LLM bundle
	// (`model` + `llm_api_key_ref` + `external_llm`): when any of the three is set on
	// the node, all three are taken from the node and the assistant-level LLM identity
	// is not consulted. When none of the three is set, the assistant's bundle cascades
	// unchanged.
	Model string `json:"model"`
	// Optional human-readable label, displayed in authoring UIs.
	Name string `json:"name"`
	// Optional canvas coordinates used by authoring UIs to lay out the graph. Ignored
	// by the runtime; round-trips so frontends can persist graph layout across
	// reloads.
	Position NodePosition `json:"position"`
	// IDs of shared (org-level) tools available at this node. Knowledge bases are
	// attached the same way — via a shared retrieval tool. Tools not listed here are
	// not callable while this node is active.
	SharedToolIDs []string `json:"shared_tool_ids"`
	// Full tool definitions for this node, resolved from `shared_tool_ids`
	// server-side. Populated on responses so clients can render the flow without a
	// follow-up fetch per shared tool. Ignored on input — set `shared_tool_ids` to
	// configure a node's tools.
	Tools [][]AssistantToolUnion `json:"tools"`
	// How `shared_tool_ids` combine with the assistant-level tool set. `replace`
	// (default): only the node's tools are callable. `append`: the node's tools are
	// added to the assistant's tools. Ignored when `shared_tool_ids` is null.
	//
	// Any of "replace", "append".
	ToolsMode FlowNodeToolsMode `json:"tools_mode"`
	// Per-node transcription override (response form).
	Transcription TranscriptionSettings `json:"transcription"`
	// Node kind discriminator. `prompt` is an LLM-driven step.
	//
	// Any of "prompt".
	Type FlowNodeType `json:"type"`
	// Per-node voice override (response form).
	VoiceSettings FlowNodeVoiceSettings `json:"voice_settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Instructions     respjson.Field
		ExternalLlm      respjson.Field
		InstructionsMode respjson.Field
		LlmAPIKeyRef     respjson.Field
		Model            respjson.Field
		Name             respjson.Field
		Position         respjson.Field
		SharedToolIDs    respjson.Field
		Tools            respjson.Field
		ToolsMode        respjson.Field
		Transcription    respjson.Field
		Type             respjson.Field
		VoiceSettings    respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlowNode) RawJSON() string { return r.JSON.raw }
func (r *FlowNode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How `instructions` combine with the assistant-level instructions. `replace`
// (default): the node's instructions are used alone. `append`: the node's
// instructions are concatenated after the assistant's instructions.
type FlowNodeInstructionsMode string

const (
	FlowNodeInstructionsModeReplace FlowNodeInstructionsMode = "replace"
	FlowNodeInstructionsModeAppend  FlowNodeInstructionsMode = "append"
)

// How `shared_tool_ids` combine with the assistant-level tool set. `replace`
// (default): only the node's tools are callable. `append`: the node's tools are
// added to the assistant's tools. Ignored when `shared_tool_ids` is null.
type FlowNodeToolsMode string

const (
	FlowNodeToolsModeReplace FlowNodeToolsMode = "replace"
	FlowNodeToolsModeAppend  FlowNodeToolsMode = "append"
)

// Node kind discriminator. `prompt` is an LLM-driven step.
type FlowNodeType string

const (
	FlowNodeTypePrompt FlowNodeType = "prompt"
)

// Per-node voice override (response form).
type FlowNodeVoiceSettings struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	InferenceEmbeddingVoiceSettings
}

// Returns the unmodified JSON received from the API
func (r FlowNodeVoiceSettings) RawJSON() string { return r.JSON.raw }
func (r *FlowNodeVoiceSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One step in a conversation flow, as supplied by API clients.
//
// Each node carries the prompt, tool scope, and optional overrides for
// model/voice/transcription. Unset overrides cascade from the assistant.
//
// The properties ID, Instructions are required.
type FlowNodeReqParam struct {
	// Caller-supplied unique identifier for this node within the flow.
	ID string `json:"id" api:"required"`
	// Prompt that drives the LLM while this node is active. Required.
	Instructions string `json:"instructions" api:"required"`
	// Override for `Assistant.llm_api_key_ref` while this node is active. Part of the
	// LLM bundle — see `model` for cascade semantics.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// Override for `Assistant.model` while this node is active. Part of the LLM bundle
	// (`model` + `llm_api_key_ref` + `external_llm`): when any of the three is set on
	// the node, all three are taken from the node and the assistant-level LLM identity
	// is not consulted. When none of the three is set, the assistant's bundle cascades
	// unchanged.
	Model param.Opt[string] `json:"model,omitzero"`
	// Optional human-readable label, displayed in authoring UIs.
	Name param.Opt[string] `json:"name,omitzero"`
	// Override for `Assistant.external_llm` while this node is active. Use this to
	// route a node's turns to a different external LLM (different `model`, `base_url`,
	// credentials). Part of the LLM bundle — see `model` for cascade semantics.
	// Mutually exclusive with `model` on the node (a single LLM identity per node).
	ExternalLlm ExternalLlmReqParam `json:"external_llm,omitzero"`
	// How `instructions` combine with the assistant-level instructions. `replace`
	// (default): the node's instructions are used alone. `append`: the node's
	// instructions are concatenated after the assistant's instructions.
	//
	// Any of "replace", "append".
	InstructionsMode FlowNodeReqInstructionsMode `json:"instructions_mode,omitzero"`
	// Optional canvas coordinates used by authoring UIs to lay out the graph. Ignored
	// by the runtime; round-trips so frontends can persist graph layout across
	// reloads.
	Position NodePositionParam `json:"position,omitzero"`
	// IDs of shared (org-level) tools available at this node. Knowledge bases are
	// attached the same way — via a shared retrieval tool. Tools not listed here are
	// not callable while this node is active.
	SharedToolIDs []string `json:"shared_tool_ids,omitzero"`
	// How `shared_tool_ids` combine with the assistant-level tool set. `replace`
	// (default): only the node's tools are callable. `append`: the node's tools are
	// added to the assistant's tools. Ignored when `shared_tool_ids` is null.
	//
	// Any of "replace", "append".
	ToolsMode FlowNodeReqToolsMode `json:"tools_mode,omitzero"`
	// Per-node transcription override (model/language/region). Unset fields cascade
	// from the assistant-level transcription. A node that sets `model`,
	// `fallback_models`, or `challenger` doesn't inherit the assistant's
	// `fallback_models` or `challenger`; it uses only the ones it sets. Otherwise it
	// inherits them, and they must fit the model and language the node runs; a change
	// they no longer fit is rejected. A node that selects a different community STT
	// engine than the assistant's needs its own `api_key_ref`: a key belongs to its
	// engine, so another engine does not inherit it. A node that keeps the assistant's
	// engine inherits the key.
	Transcription TranscriptionSettingsParam `json:"transcription,omitzero"`
	// Node kind discriminator. `prompt` (default) is an LLM-driven step; `tool` is a
	// standalone tool execution and `speak` a scripted message (see `ToolNodeReq` /
	// `SpeakNodeReq`).
	//
	// Any of "prompt".
	Type FlowNodeReqType `json:"type,omitzero"`
	// Per-node voice override. Only fields set here override the assistant-level voice
	// settings; unset fields cascade. `language_voices` is not accepted here:
	// per-language voice switching applies to the whole conversation and can only be
	// set on the assistant's `voice_settings`.
	VoiceSettings FlowNodeReqVoiceSettingsParam `json:"voice_settings,omitzero"`
	paramObj
}

func (r FlowNodeReqParam) MarshalJSON() (data []byte, err error) {
	type shadow FlowNodeReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlowNodeReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How `instructions` combine with the assistant-level instructions. `replace`
// (default): the node's instructions are used alone. `append`: the node's
// instructions are concatenated after the assistant's instructions.
type FlowNodeReqInstructionsMode string

const (
	FlowNodeReqInstructionsModeReplace FlowNodeReqInstructionsMode = "replace"
	FlowNodeReqInstructionsModeAppend  FlowNodeReqInstructionsMode = "append"
)

// How `shared_tool_ids` combine with the assistant-level tool set. `replace`
// (default): only the node's tools are callable. `append`: the node's tools are
// added to the assistant's tools. Ignored when `shared_tool_ids` is null.
type FlowNodeReqToolsMode string

const (
	FlowNodeReqToolsModeReplace FlowNodeReqToolsMode = "replace"
	FlowNodeReqToolsModeAppend  FlowNodeReqToolsMode = "append"
)

// Node kind discriminator. `prompt` (default) is an LLM-driven step; `tool` is a
// standalone tool execution and `speak` a scripted message (see `ToolNodeReq` /
// `SpeakNodeReq`).
type FlowNodeReqType string

const (
	FlowNodeReqTypePrompt FlowNodeReqType = "prompt"
)

// Per-node voice override. Only fields set here override the assistant-level voice
// settings; unset fields cascade. `language_voices` is not accepted here:
// per-language voice switching applies to the whole conversation and can only be
// set on the assistant's `voice_settings`.
type FlowNodeReqVoiceSettingsParam struct {
	InferenceEmbeddingVoiceSettingsParam
}

func (r FlowNodeReqVoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*FlowNodeReqVoiceSettingsParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties Hangup, Type are required.
type HangupToolParam struct {
	Hangup HangupToolParams `json:"hangup,omitzero" api:"required"`
	// Any of "hangup".
	Type HangupToolType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r HangupToolParam) MarshalJSON() (data []byte, err error) {
	type shadow HangupToolParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HangupToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HangupToolType string

const (
	HangupToolTypeHangup HangupToolType = "hangup"
)

type HangupToolParamsResp struct {
	// The description of the function that will be passed to the assistant.
	Description string `json:"description"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HangupToolParamsResp) RawJSON() string { return r.JSON.raw }
func (r *HangupToolParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this HangupToolParamsResp to a HangupToolParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// HangupToolParams.Overrides()
func (r HangupToolParamsResp) ToParam() HangupToolParams {
	return param.Override[HangupToolParams](json.RawMessage(r.RawJSON()))
}

type HangupToolParams struct {
	// The description of the function that will be passed to the assistant.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r HangupToolParams) MarshalJSON() (data []byte, err error) {
	type shadow HangupToolParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HangupToolParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ImportMetadata struct {
	// ID of the assistant in the provider's system.
	ImportID string `json:"import_id"`
	// Provider the assistant was imported from.
	//
	// Any of "elevenlabs", "vapi", "retell".
	ImportProvider ImportMetadataImportProvider `json:"import_provider"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ImportID       respjson.Field
		ImportProvider respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ImportMetadata) RawJSON() string { return r.JSON.raw }
func (r *ImportMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Provider the assistant was imported from.
type ImportMetadataImportProvider string

const (
	ImportMetadataImportProviderElevenlabs ImportMetadataImportProvider = "elevenlabs"
	ImportMetadataImportProviderVapi       ImportMetadataImportProvider = "vapi"
	ImportMetadataImportProviderRetell     ImportMetadataImportProvider = "retell"
)

type InferenceEmbedding struct {
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// System instructions for the assistant. These may be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	Instructions string `json:"instructions" api:"required"`
	// ID of the model to use when `external_llm` is not set. You can use the
	// [Get models API](https://developers.telnyx.com/api-reference/openai-chat/get-available-models-openai-compatible)
	// to see available models. If `external_llm` is provided, the assistant uses
	// `external_llm` instead of this field. If neither `model` nor `external_llm` is
	// provided, Telnyx applies the default model.
	Model string `json:"model" api:"required"`
	Name  string `json:"name" api:"required"`
	// A2A agents this assistant can delegate to. Tools are not stored here: at the
	// start of every conversation each agent's card is fetched and one tool is derived
	// per skill the card advertises, named `a2a_<name>_<skill_id>`. The following
	// limits are not enforced when the assistant is saved, and anything past them is
	// dropped when the conversation starts: 64 agents per assistant, 64 skills per
	// card, 128 derived tools per assistant, and a 6 second budget for all card
	// fetches combined. An agent whose card cannot be fetched costs the assistant that
	// capability for the conversation; it does not fail the call.
	A2aAgents []AssistantA2AAgent `json:"a2a_agents"`
	// Configuration for the Telnyx open-source avatar provider. Use a stock avatar or
	// an organization-owned custom avatar returned by the Avatars API. Discover the
	// available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock;
	// follow meta.total_pages to load every page. Set exactly one non-null background
	// selector: `background_id` for a preset, or `background_color` for a solid color.
	// Omit the unused selector or set it to null. Both set, neither set, or an invalid
	// color returns HTTP 400. Saved configurations return only the selected background
	// field. The selected background is composited behind the avatar across the full
	// video frame before video encoding; it applies when a new avatar session starts.
	// Updating the saved configuration does not change an active session.
	AvatarSettings TelnyxAvatarSettings `json:"avatar_settings" api:"nullable"`
	// Conversation flow as returned by the API.
	ConversationFlow ConversationFlow `json:"conversation_flow"`
	// Splits the conversation between a frontend model that talks to the caller and a
	// backend model that does the work. On the GPT-Live route the frontend model
	// cannot call tools at all — when it needs something done it raises a delegation
	// and waits. On the chat completion route the frontend keeps a single `delegate`
	// tool that returns immediately, so the conversation carries on while the backend
	// works. Either way the backend's answer is spoken as commentary or kept as silent
	// context, depending on `speak_results`.
	DelegationSettings DelegationSettings `json:"delegation_settings"`
	Description        string             `json:"description"`
	// Map of dynamic variables and their values
	DynamicVariables map[string]any `json:"dynamic_variables"`
	// Timeout in milliseconds for the dynamic variables webhook. Must be between 1 and
	// 10000 ms. If the webhook does not respond within this timeout, the call proceeds
	// with default values. See the
	// [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).
	DynamicVariablesWebhookTimeoutMs int64 `json:"dynamic_variables_webhook_timeout_ms"`
	// If `dynamic_variables_webhook_url` is set, Telnyx sends a POST request to this
	// URL at the start of the conversation to resolve dynamic variables. **Gotcha:**
	// the webhook response must wrap variables under a top-level `dynamic_variables`
	// object, e.g. `{"dynamic_variables": {"customer_name": "Jane"}}`. Returning a
	// flat object will be ignored and variables will fall back to their defaults. See
	// the
	// [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// for the full request/response format and timeout behavior.
	DynamicVariablesWebhookURL string            `json:"dynamic_variables_webhook_url"`
	EnabledFeatures            []EnabledFeatures `json:"enabled_features"`
	ExternalLlm                ExternalLlm       `json:"external_llm"`
	FallbackConfig             FallbackConfig    `json:"fallback_config"`
	// Text that the assistant will use to start the conversation. This may be
	// templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).
	// Use an empty string to have the assistant wait for the user to speak first. Use
	// the special value `<assistant-speaks-first-with-model-generated-message>` to
	// have the assistant generate the greeting based on the system instructions.
	Greeting        string          `json:"greeting"`
	ImportMetadata  ImportMetadata  `json:"import_metadata"`
	InsightSettings InsightSettings `json:"insight_settings"`
	// Connected integrations attached to the assistant. The catalog of available
	// integrations is at `/ai/integrations`; the user's connected integrations are at
	// `/ai/integrations/connections`. Each item references a catalog integration by
	// `integration_id`.
	Integrations []AssistantIntegration `json:"integrations"`
	// Settings for interruptions and how the assistant decides the user has finished
	// speaking. These timings are most relevant when using non turn-taking
	// transcription models. For turn-taking models like `deepgram/flux`, end-of-turn
	// behavior is controlled by the transcription end-of-turn settings under
	// `transcription.settings` (`eot_threshold`, `eot_timeout_ms`,
	// `eager_eot_threshold`).
	InterruptionSettings InferenceEmbeddingInterruptionSettings `json:"interruption_settings"`
	// This is only needed when using third-party inference providers selected by
	// `model`. The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that refers to your LLM provider's API key. For bring-your-own endpoint
	// authentication, use `external_llm.llm_api_key_ref` instead. Warning: Free plans
	// are unlikely to work with this integration.
	LlmAPIKeyRef string `json:"llm_api_key_ref"`
	// MCP servers attached to the assistant. Create MCP servers with
	// `/ai/mcp_servers`, then reference them by `id` here.
	McpServers            []AssistantMcpServer `json:"mcp_servers"`
	MessagingSettings     MessagingSettings    `json:"messaging_settings"`
	ObservabilitySettings Observability        `json:"observability_settings"`
	// Configuration for post-conversation processing. When enabled, the assistant
	// receives one additional LLM turn after the conversation ends, allowing it to
	// execute final tool calls such as sending a summary or updating a record via
	// webhook or function tools. Integration and MCP server tools are not available
	// post-conversation; call-control tools (e.g. hangup, transfer) are also
	// unavailable.
	PostConversationSettings PostConversationSettings `json:"post_conversation_settings"`
	PrivacySettings          PrivacySettings          `json:"privacy_settings"`
	// IDs of missions related to this assistant.
	RelatedMissionIDs []string `json:"related_mission_ids"`
	// Tags associated with the assistant. Tags can also be managed with the assistant
	// tag endpoints.
	Tags              []string          `json:"tags"`
	TelephonySettings TelephonySettings `json:"telephony_settings"`
	// The assistant's tools. Responses merge the assistant's shared Tools Library
	// tools into this array alongside inline tools, each flagged `shared: true`;
	// inline tools carry `shared: false`. On update, a sent `tools` array fully
	// replaces the inline tools only — shared tools stay attached unless `tool_ids`
	// changes. Each tool type except `function`, `webhook`, and `client_side_tool`
	// allows at most one instance per assistant across both sources.
	Tools         []AssistantToolUnion  `json:"tools"`
	Transcription TranscriptionSettings `json:"transcription"`
	// Timestamp when this assistant version was created.
	VersionCreatedAt time.Time `json:"version_created_at" format:"date-time"`
	// Identifier for the assistant version returned by version-aware assistant
	// endpoints.
	VersionID string `json:"version_id"`
	// Human-readable name for the assistant version.
	VersionName   string                          `json:"version_name"`
	VoiceSettings InferenceEmbeddingVoiceSettings `json:"voice_settings"`
	// Streams conversation and telephony events to a WebSocket server you host, and
	// accepts messages injected back into the conversation. Telnyx opens the
	// connection as a client, once per conversation. Delivery is best effort
	// throughout: while the connection is down events are dropped rather than queued,
	// and no socket failure is ever allowed to affect the call.
	WebsocketSettings WebsocketSettings `json:"websocket_settings"`
	// Configuration settings for the assistant's web widget.
	WidgetSettings WidgetSettings `json:"widget_settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                               respjson.Field
		CreatedAt                        respjson.Field
		Instructions                     respjson.Field
		Model                            respjson.Field
		Name                             respjson.Field
		A2aAgents                        respjson.Field
		AvatarSettings                   respjson.Field
		ConversationFlow                 respjson.Field
		DelegationSettings               respjson.Field
		Description                      respjson.Field
		DynamicVariables                 respjson.Field
		DynamicVariablesWebhookTimeoutMs respjson.Field
		DynamicVariablesWebhookURL       respjson.Field
		EnabledFeatures                  respjson.Field
		ExternalLlm                      respjson.Field
		FallbackConfig                   respjson.Field
		Greeting                         respjson.Field
		ImportMetadata                   respjson.Field
		InsightSettings                  respjson.Field
		Integrations                     respjson.Field
		InterruptionSettings             respjson.Field
		LlmAPIKeyRef                     respjson.Field
		McpServers                       respjson.Field
		MessagingSettings                respjson.Field
		ObservabilitySettings            respjson.Field
		PostConversationSettings         respjson.Field
		PrivacySettings                  respjson.Field
		RelatedMissionIDs                respjson.Field
		Tags                             respjson.Field
		TelephonySettings                respjson.Field
		Tools                            respjson.Field
		Transcription                    respjson.Field
		VersionCreatedAt                 respjson.Field
		VersionID                        respjson.Field
		VersionName                      respjson.Field
		VoiceSettings                    respjson.Field
		WebsocketSettings                respjson.Field
		WidgetSettings                   respjson.Field
		ExtraFields                      map[string]respjson.Field
		raw                              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbedding) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbedding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for interruptions and how the assistant decides the user has finished
// speaking. These timings are most relevant when using non turn-taking
// transcription models. For turn-taking models like `deepgram/flux`, end-of-turn
// behavior is controlled by the transcription end-of-turn settings under
// `transcription.settings` (`eot_threshold`, `eot_timeout_ms`,
// `eager_eot_threshold`).
type InferenceEmbeddingInterruptionSettings struct {
	// When true, disables user interruptions while the assistant greeting is playing.
	DisableGreetingInterruption bool `json:"disable_greeting_interruption"`
	// Whether users can interrupt the assistant while it is speaking.
	Enable bool `json:"enable"`
	// Interrupt-prediction sensitivity, from 0.0 to 1.0. Set to null or 0.0 to disable
	// interrupt prediction.
	InterruptPredictionThreshold float64 `json:"interrupt_prediction_threshold" api:"nullable"`
	// Controls when the assistant starts speaking after the user stops. These
	// thresholds primarily apply to non turn-taking transcription models. For
	// turn-taking models like `deepgram/flux`, end-of-turn detection is driven by the
	// transcription end-of-turn settings under `transcription.settings` instead.
	//
	// Sending any `start_speaking_plan` object — an empty `{}` included (the stored
	// config fills in field defaults) — engages per-turn transcript matching: on each
	// turn the transcript tail is evaluated against the configured
	// `transcription_endpointing_plan` tiers, and the wait is set to the matching
	// tier's seconds. When the transcript ends without terminal punctuation or a
	// number and `transcription_endpointing_plan` is set, its
	// `on_no_punctuation_seconds` tier applies. Only when no tier matches
	// (`transcription_endpointing_plan` unset or null) does the wait stay on
	// `wait_seconds`. Setting `start_speaking_plan` to `null` (or omitting it) turns
	// per-turn matching off entirely, and the assistant starts speaking as soon as
	// silence is detected.
	StartSpeakingPlan StartSpeakingPlan `json:"start_speaking_plan" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DisableGreetingInterruption  respjson.Field
		Enable                       respjson.Field
		InterruptPredictionThreshold respjson.Field
		StartSpeakingPlan            respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingInterruptionSettings) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingInterruptionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InferenceEmbeddingInterruptionSettings to a
// InferenceEmbeddingInterruptionSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InferenceEmbeddingInterruptionSettingsParam.Overrides()
func (r InferenceEmbeddingInterruptionSettings) ToParam() InferenceEmbeddingInterruptionSettingsParam {
	return param.Override[InferenceEmbeddingInterruptionSettingsParam](json.RawMessage(r.RawJSON()))
}

// Settings for interruptions and how the assistant decides the user has finished
// speaking. These timings are most relevant when using non turn-taking
// transcription models. For turn-taking models like `deepgram/flux`, end-of-turn
// behavior is controlled by the transcription end-of-turn settings under
// `transcription.settings` (`eot_threshold`, `eot_timeout_ms`,
// `eager_eot_threshold`).
type InferenceEmbeddingInterruptionSettingsParam struct {
	// Interrupt-prediction sensitivity, from 0.0 to 1.0. Set to null or 0.0 to disable
	// interrupt prediction.
	InterruptPredictionThreshold param.Opt[float64] `json:"interrupt_prediction_threshold,omitzero"`
	// When true, disables user interruptions while the assistant greeting is playing.
	DisableGreetingInterruption param.Opt[bool] `json:"disable_greeting_interruption,omitzero"`
	// Whether users can interrupt the assistant while it is speaking.
	Enable param.Opt[bool] `json:"enable,omitzero"`
	// Controls when the assistant starts speaking after the user stops. These
	// thresholds primarily apply to non turn-taking transcription models. For
	// turn-taking models like `deepgram/flux`, end-of-turn detection is driven by the
	// transcription end-of-turn settings under `transcription.settings` instead.
	//
	// Sending any `start_speaking_plan` object — an empty `{}` included (the stored
	// config fills in field defaults) — engages per-turn transcript matching: on each
	// turn the transcript tail is evaluated against the configured
	// `transcription_endpointing_plan` tiers, and the wait is set to the matching
	// tier's seconds. When the transcript ends without terminal punctuation or a
	// number and `transcription_endpointing_plan` is set, its
	// `on_no_punctuation_seconds` tier applies. Only when no tier matches
	// (`transcription_endpointing_plan` unset or null) does the wait stay on
	// `wait_seconds`. Setting `start_speaking_plan` to `null` (or omitting it) turns
	// per-turn matching off entirely, and the assistant starts speaking as soon as
	// silence is detected.
	StartSpeakingPlan StartSpeakingPlanParam `json:"start_speaking_plan,omitzero"`
	paramObj
}

func (r InferenceEmbeddingInterruptionSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingInterruptionSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingInterruptionSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingVoiceSettings struct {
	// The voice to be used by the voice assistant. Check the full list of
	// [available voices](https://developers.telnyx.com/docs/voice/tts/available-voices)
	// via our voices API. To use ElevenLabs, you must reference your ElevenLabs API
	// key as an integration secret under the `api_key_ref` field. See
	// [integration secrets documentation](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// for details. For Telnyx voices, use `Telnyx.<model_id>.<voice_id>` (e.g.
	// Telnyx.KokoroTTS.af_heart). For Soniox voices, use `Soniox.tts-rt-v2.<voice_id>`
	// (e.g. Soniox.tts-rt-v2.Emma); every Soniox voice speaks all supported languages.
	// For ElevenLabs voices, use `ElevenLabs.<model_id>.<voice_id>` (e.g.
	// `ElevenLabs.eleven_flash_v2_5.cgSgspJ2msm6clMCkdW9`), with the `ElevenLabs`
	// prefix written exactly as shown. The voice must exist in the ElevenLabs account
	// behind `api_key_ref`, and `<model_id>` must be a model that voice supports: list
	// the exact identifiers with the
	// [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices)
	// by passing `provider=elevenlabs` and your ElevenLabs API key. Voices that list
	// no models, such as instant clones and designed voices, also accept
	// `ElevenLabs.<voice_id>`, which uses ElevenLabs' default model. With `eleven_v3`
	// and `eleven_v4` models only `temperature` is applied; `similarity_boost`,
	// `style`, `use_speaker_boost` and `voice_speed` have no effect. The voice portion
	// of the identifier supports
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx.Ultra.{{voice_id}}`). The variable is
	// resolved at call time from your dynamic variables webhook, allowing you to
	// select the voice dynamically per call.
	Voice string `json:"voice" api:"required"`
	// The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that refers to your ElevenLabs API key. Warning: Free plans are unlikely to work
	// with this integration.
	APIKeyRef string `json:"api_key_ref"`
	// Optional background audio to play on the call. Use a predefined media bed, or
	// supply a looped MP3 URL. If a media URL is chosen in the portal, customers can
	// preview it before saving.
	BackgroundAudio InferenceEmbeddingVoiceSettingsBackgroundAudioUnion `json:"background_audio"`
	// Enables emotionally expressive speech using SSML emotion tags. When enabled, the
	// assistant uses audio tags like angry, excited, content, and sad to add emotional
	// nuance. Only supported for Telnyx Ultra voices.
	ExpressiveMode bool `json:"expressive_mode"`
	// Two-letter ISO 639-1 code of the language the voice synthesizes, for example
	// `es`. Applies to Soniox and AssemblyAI voices, which speak every language of
	// their model (AssemblyAI voices speak `en`, `es`, `de`, `fr`, `it`, `pt`). When
	// unset, the voice synthesizes English.
	Language string `json:"language" api:"nullable"`
	// Language hint for speech synthesis. Default is null (no hint). Set to `auto` for
	// automatic language detection. Used by Telnyx Ultra (`Telnyx.Ultra.*`), Telnyx
	// Qwen3TTS (`Telnyx.Qwen3TTS.*`) and MiniMax (`Minimax.*`) voices. The accepted
	// values depend on the voice, and a value the voice does not support is rejected
	// with a `400`. Telnyx Ultra accepts every listed value except `Afrikaans`,
	// `Catalan`, `Chinese,Yue`, `Filipino`, `Nynorsk`, `Persian` and `Slovenian`;
	// `Georgian`, `Kannada`, `Malayalam` and `Tagalog` are accepted only for Telnyx
	// Ultra. Telnyx Qwen3TTS accepts `auto`, `Chinese`, `English`, `French`, `German`,
	// `Italian`, `Japanese`, `Korean`, `Portuguese`, `Russian` and `Spanish`. MiniMax
	// accepts the plain language names except `Bengali`, `Georgian`, `Gujarati`,
	// `Kannada`, `Malayalam`, `Marathi`, `Māori`, `Punjabi`, `Tagalog` and `Telugu`.
	// For any other voice, the API accepts every plain language name except the four
	// that are Telnyx Ultra only; whether the hint has an effect depends on the voice
	// provider. The regional locales in this list are accepted only by Telnyx Ultra
	// voices; other voices reject them with a `400`. Supports dynamic variable
	// templates like `{{caller_language}}`, resolved from the assistant's dynamic
	// variables at fetch time.
	//
	// Only Telnyx Ultra voices additionally accept regional locales in
	// `<base>-<REGION>` form (`es-MX`, `en-GB`, `pt-BR`, …) — the regional locales
	// Cartesia's Sonic 3 synthesis supports, used to select an accent where the voice
	// offers one. A regional value is matched case-insensitively and with underscores
	// normalized (`ES-mx` and `es_mx` both save as `es-MX`); a value that is not a
	// supported locale is rejected with a `400`. This list mirrors the accepted
	// regional locales; the plain names above stay accepted.
	LanguageBoost InferenceEmbeddingVoiceSettingsLanguageBoost `json:"language_boost"`
	// Per-language voice settings for AI Assistants: when the caller's language is
	// detected, the assistant switches to the matching entry for the rest of the call.
	// Each entry is a voice settings object plus the two-letter ISO 639-1 `language`
	// it applies to; fields the entry leaves unset are inherited from these voice
	// settings, and a detected language with no entry keeps these voice settings. Set
	// `language_voices` only on the assistant's `voice_settings`, not on a
	// conversation-flow node. Voice switching runs only while the transcription
	// language is `auto`, `auto_beta`, or `multi`, and only detections at or above the
	// runtime confidence gate (default 0.7) switch the voice. Entries cannot use
	// OpenAI Live, PersonaPlex, NemotronLabs VoiceChat, or Grok voices, and the same
	// restriction applies to the assistant's own voice: setting `language_voices` is
	// rejected when the assistant's voice is one of these. An entry's `language` must
	// be a language its voice speaks, and for Soniox and AssemblyAI voices it is also
	// the synthesis language. At most 10 entries.
	LanguageVoices []InferenceEmbeddingVoiceSettingsLanguageVoice `json:"language_voices" api:"nullable"`
	// Determines how closely the AI should adhere to the original voice when
	// attempting to replicate it. Only applicable when using ElevenLabs.
	SimilarityBoost float64 `json:"similarity_boost"`
	// Determines the style exaggeration of the voice. Amplifies speaker style but
	// consumes additional resources when set above 0. Only applicable when using
	// ElevenLabs.
	Style float64 `json:"style"`
	// Determines how stable the voice is and the randomness between each generation.
	// Lower values create a broader emotional range; higher values produce more
	// consistent, monotonous output. Only applicable when using ElevenLabs, where it
	// sets the voice's stability. When unset, the stability saved on the voice in your
	// ElevenLabs account applies.
	Temperature float64 `json:"temperature"`
	// Optional sound played to the caller while the assistant runs a tool (for example
	// a webhook or MCP tool). It replaces the background audio until the tool
	// responds, then the background audio resumes. Defaults to null, which plays no
	// sound; send `null` on update to clear it. Not played in conference calls.
	ToolCallAudio InferenceEmbeddingVoiceSettingsToolCallAudioUnion `json:"tool_call_audio" api:"nullable"`
	// Amplifies similarity to the original speaker voice. Increases computational load
	// and latency slightly. Only applicable when using ElevenLabs.
	UseSpeakerBoost bool `json:"use_speaker_boost"`
	// The speed of the voice in the range [0.6, 1.5]. 1.0 is the default speed. Larger
	// numbers make the voice faster, smaller numbers make it slower. Applies to Telnyx
	// `Ultra` voices; values outside this range are rejected by the synthesis engine.
	// Soniox voices support a speed range of 0.7 to 1.3. For ElevenLabs voices this
	// sets the ElevenLabs speed, limited to 0.7 to 1.2: values outside that range are
	// clamped to the nearest bound.
	VoiceSpeed float64 `json:"voice_speed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Voice           respjson.Field
		APIKeyRef       respjson.Field
		BackgroundAudio respjson.Field
		ExpressiveMode  respjson.Field
		Language        respjson.Field
		LanguageBoost   respjson.Field
		LanguageVoices  respjson.Field
		SimilarityBoost respjson.Field
		Style           respjson.Field
		Temperature     respjson.Field
		ToolCallAudio   respjson.Field
		UseSpeakerBoost respjson.Field
		VoiceSpeed      respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettings) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingVoiceSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InferenceEmbeddingVoiceSettings to a
// InferenceEmbeddingVoiceSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InferenceEmbeddingVoiceSettingsParam.Overrides()
func (r InferenceEmbeddingVoiceSettings) ToParam() InferenceEmbeddingVoiceSettingsParam {
	return param.Override[InferenceEmbeddingVoiceSettingsParam](json.RawMessage(r.RawJSON()))
}

// InferenceEmbeddingVoiceSettingsBackgroundAudioUnion contains all possible
// properties and values from
// [InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMedia],
// [InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURL],
// [InferenceEmbeddingVoiceSettingsBackgroundAudioMediaName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type InferenceEmbeddingVoiceSettingsBackgroundAudioUnion struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	// This field is from variant
	// [InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMedia].
	Volume float64 `json:"volume"`
	JSON   struct {
		Type   respjson.Field
		Value  respjson.Field
		Volume respjson.Field
		raw    string
	} `json:"-"`
}

func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnion) AsPredefinedMedia() (v InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMedia) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnion) AsMediaURL() (v InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURL) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnion) AsMediaName() (v InferenceEmbeddingVoiceSettingsBackgroundAudioMediaName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnion) RawJSON() string { return u.JSON.raw }

func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMedia struct {
	// Select from predefined media options.
	//
	// Any of "predefined_media".
	Type string `json:"type" api:"required"`
	// The predefined media to use. `silence` disables background audio.
	//
	// Any of "silence", "office".
	Value string `json:"value" api:"required"`
	// Volume level for the predefined background audio. Supports values from 0.1 to
	// 1.0 in 0.1 increments.
	Volume float64 `json:"volume"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		Volume      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMedia) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURL struct {
	// Provide a direct URL to an MP3 file. The audio will loop during the call.
	//
	// Any of "media_url".
	Type string `json:"type" api:"required"`
	// HTTPS URL to an MP3 file.
	Value string `json:"value" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURL) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingVoiceSettingsBackgroundAudioMediaName struct {
	// Reference a previously uploaded media by its name from Telnyx Media Storage.
	//
	// Any of "media_name".
	Type string `json:"type" api:"required"`
	// The `name` of a media asset created via
	// [Media Storage API](https://developers.telnyx.com/api/media-storage/create-media-storage).
	// The audio will loop during the call.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettingsBackgroundAudioMediaName) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioMediaName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Language hint for speech synthesis. Default is null (no hint). Set to `auto` for
// automatic language detection. Used by Telnyx Ultra (`Telnyx.Ultra.*`), Telnyx
// Qwen3TTS (`Telnyx.Qwen3TTS.*`) and MiniMax (`Minimax.*`) voices. The accepted
// values depend on the voice, and a value the voice does not support is rejected
// with a `400`. Telnyx Ultra accepts every listed value except `Afrikaans`,
// `Catalan`, `Chinese,Yue`, `Filipino`, `Nynorsk`, `Persian` and `Slovenian`;
// `Georgian`, `Kannada`, `Malayalam` and `Tagalog` are accepted only for Telnyx
// Ultra. Telnyx Qwen3TTS accepts `auto`, `Chinese`, `English`, `French`, `German`,
// `Italian`, `Japanese`, `Korean`, `Portuguese`, `Russian` and `Spanish`. MiniMax
// accepts the plain language names except `Bengali`, `Georgian`, `Gujarati`,
// `Kannada`, `Malayalam`, `Marathi`, `Māori`, `Punjabi`, `Tagalog` and `Telugu`.
// For any other voice, the API accepts every plain language name except the four
// that are Telnyx Ultra only; whether the hint has an effect depends on the voice
// provider. The regional locales in this list are accepted only by Telnyx Ultra
// voices; other voices reject them with a `400`. Supports dynamic variable
// templates like `{{caller_language}}`, resolved from the assistant's dynamic
// variables at fetch time.
//
// Only Telnyx Ultra voices additionally accept regional locales in
// `<base>-<REGION>` form (`es-MX`, `en-GB`, `pt-BR`, …) — the regional locales
// Cartesia's Sonic 3 synthesis supports, used to select an accent where the voice
// offers one. A regional value is matched case-insensitively and with underscores
// normalized (`ES-mx` and `es_mx` both save as `es-MX`); a value that is not a
// supported locale is rejected with a `400`. This list mirrors the accepted
// regional locales; the plain names above stay accepted.
type InferenceEmbeddingVoiceSettingsLanguageBoost string

const (
	InferenceEmbeddingVoiceSettingsLanguageBoostAuto       InferenceEmbeddingVoiceSettingsLanguageBoost = "auto"
	InferenceEmbeddingVoiceSettingsLanguageBoostChinese    InferenceEmbeddingVoiceSettingsLanguageBoost = "Chinese"
	InferenceEmbeddingVoiceSettingsLanguageBoostChineseYue InferenceEmbeddingVoiceSettingsLanguageBoost = "Chinese,Yue"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnglish    InferenceEmbeddingVoiceSettingsLanguageBoost = "English"
	InferenceEmbeddingVoiceSettingsLanguageBoostArabic     InferenceEmbeddingVoiceSettingsLanguageBoost = "Arabic"
	InferenceEmbeddingVoiceSettingsLanguageBoostRussian    InferenceEmbeddingVoiceSettingsLanguageBoost = "Russian"
	InferenceEmbeddingVoiceSettingsLanguageBoostSpanish    InferenceEmbeddingVoiceSettingsLanguageBoost = "Spanish"
	InferenceEmbeddingVoiceSettingsLanguageBoostFrench     InferenceEmbeddingVoiceSettingsLanguageBoost = "French"
	InferenceEmbeddingVoiceSettingsLanguageBoostPortuguese InferenceEmbeddingVoiceSettingsLanguageBoost = "Portuguese"
	InferenceEmbeddingVoiceSettingsLanguageBoostGerman     InferenceEmbeddingVoiceSettingsLanguageBoost = "German"
	InferenceEmbeddingVoiceSettingsLanguageBoostTurkish    InferenceEmbeddingVoiceSettingsLanguageBoost = "Turkish"
	InferenceEmbeddingVoiceSettingsLanguageBoostDutch      InferenceEmbeddingVoiceSettingsLanguageBoost = "Dutch"
	InferenceEmbeddingVoiceSettingsLanguageBoostUkrainian  InferenceEmbeddingVoiceSettingsLanguageBoost = "Ukrainian"
	InferenceEmbeddingVoiceSettingsLanguageBoostVietnamese InferenceEmbeddingVoiceSettingsLanguageBoost = "Vietnamese"
	InferenceEmbeddingVoiceSettingsLanguageBoostIndonesian InferenceEmbeddingVoiceSettingsLanguageBoost = "Indonesian"
	InferenceEmbeddingVoiceSettingsLanguageBoostJapanese   InferenceEmbeddingVoiceSettingsLanguageBoost = "Japanese"
	InferenceEmbeddingVoiceSettingsLanguageBoostItalian    InferenceEmbeddingVoiceSettingsLanguageBoost = "Italian"
	InferenceEmbeddingVoiceSettingsLanguageBoostKorean     InferenceEmbeddingVoiceSettingsLanguageBoost = "Korean"
	InferenceEmbeddingVoiceSettingsLanguageBoostThai       InferenceEmbeddingVoiceSettingsLanguageBoost = "Thai"
	InferenceEmbeddingVoiceSettingsLanguageBoostPolish     InferenceEmbeddingVoiceSettingsLanguageBoost = "Polish"
	InferenceEmbeddingVoiceSettingsLanguageBoostRomanian   InferenceEmbeddingVoiceSettingsLanguageBoost = "Romanian"
	InferenceEmbeddingVoiceSettingsLanguageBoostGreek      InferenceEmbeddingVoiceSettingsLanguageBoost = "Greek"
	InferenceEmbeddingVoiceSettingsLanguageBoostCzech      InferenceEmbeddingVoiceSettingsLanguageBoost = "Czech"
	InferenceEmbeddingVoiceSettingsLanguageBoostFinnish    InferenceEmbeddingVoiceSettingsLanguageBoost = "Finnish"
	InferenceEmbeddingVoiceSettingsLanguageBoostHindi      InferenceEmbeddingVoiceSettingsLanguageBoost = "Hindi"
	InferenceEmbeddingVoiceSettingsLanguageBoostBulgarian  InferenceEmbeddingVoiceSettingsLanguageBoost = "Bulgarian"
	InferenceEmbeddingVoiceSettingsLanguageBoostDanish     InferenceEmbeddingVoiceSettingsLanguageBoost = "Danish"
	InferenceEmbeddingVoiceSettingsLanguageBoostHebrew     InferenceEmbeddingVoiceSettingsLanguageBoost = "Hebrew"
	InferenceEmbeddingVoiceSettingsLanguageBoostMalay      InferenceEmbeddingVoiceSettingsLanguageBoost = "Malay"
	InferenceEmbeddingVoiceSettingsLanguageBoostPersian    InferenceEmbeddingVoiceSettingsLanguageBoost = "Persian"
	InferenceEmbeddingVoiceSettingsLanguageBoostSlovak     InferenceEmbeddingVoiceSettingsLanguageBoost = "Slovak"
	InferenceEmbeddingVoiceSettingsLanguageBoostSwedish    InferenceEmbeddingVoiceSettingsLanguageBoost = "Swedish"
	InferenceEmbeddingVoiceSettingsLanguageBoostCroatian   InferenceEmbeddingVoiceSettingsLanguageBoost = "Croatian"
	InferenceEmbeddingVoiceSettingsLanguageBoostFilipino   InferenceEmbeddingVoiceSettingsLanguageBoost = "Filipino"
	InferenceEmbeddingVoiceSettingsLanguageBoostHungarian  InferenceEmbeddingVoiceSettingsLanguageBoost = "Hungarian"
	InferenceEmbeddingVoiceSettingsLanguageBoostNorwegian  InferenceEmbeddingVoiceSettingsLanguageBoost = "Norwegian"
	InferenceEmbeddingVoiceSettingsLanguageBoostSlovenian  InferenceEmbeddingVoiceSettingsLanguageBoost = "Slovenian"
	InferenceEmbeddingVoiceSettingsLanguageBoostCatalan    InferenceEmbeddingVoiceSettingsLanguageBoost = "Catalan"
	InferenceEmbeddingVoiceSettingsLanguageBoostNynorsk    InferenceEmbeddingVoiceSettingsLanguageBoost = "Nynorsk"
	InferenceEmbeddingVoiceSettingsLanguageBoostTamil      InferenceEmbeddingVoiceSettingsLanguageBoost = "Tamil"
	InferenceEmbeddingVoiceSettingsLanguageBoostAfrikaans  InferenceEmbeddingVoiceSettingsLanguageBoost = "Afrikaans"
	InferenceEmbeddingVoiceSettingsLanguageBoostBengali    InferenceEmbeddingVoiceSettingsLanguageBoost = "Bengali"
	InferenceEmbeddingVoiceSettingsLanguageBoostGeorgian   InferenceEmbeddingVoiceSettingsLanguageBoost = "Georgian"
	InferenceEmbeddingVoiceSettingsLanguageBoostGujarati   InferenceEmbeddingVoiceSettingsLanguageBoost = "Gujarati"
	InferenceEmbeddingVoiceSettingsLanguageBoostKannada    InferenceEmbeddingVoiceSettingsLanguageBoost = "Kannada"
	InferenceEmbeddingVoiceSettingsLanguageBoostMalayalam  InferenceEmbeddingVoiceSettingsLanguageBoost = "Malayalam"
	InferenceEmbeddingVoiceSettingsLanguageBoostMarathi    InferenceEmbeddingVoiceSettingsLanguageBoost = "Marathi"
	InferenceEmbeddingVoiceSettingsLanguageBoostMOri       InferenceEmbeddingVoiceSettingsLanguageBoost = "Māori"
	InferenceEmbeddingVoiceSettingsLanguageBoostPunjabi    InferenceEmbeddingVoiceSettingsLanguageBoost = "Punjabi"
	InferenceEmbeddingVoiceSettingsLanguageBoostTagalog    InferenceEmbeddingVoiceSettingsLanguageBoost = "Tagalog"
	InferenceEmbeddingVoiceSettingsLanguageBoostTelugu     InferenceEmbeddingVoiceSettingsLanguageBoost = "Telugu"
	InferenceEmbeddingVoiceSettingsLanguageBoostBgBg       InferenceEmbeddingVoiceSettingsLanguageBoost = "bg-BG"
	InferenceEmbeddingVoiceSettingsLanguageBoostBnIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "bn-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostCsCz       InferenceEmbeddingVoiceSettingsLanguageBoost = "cs-CZ"
	InferenceEmbeddingVoiceSettingsLanguageBoostDaDk       InferenceEmbeddingVoiceSettingsLanguageBoost = "da-DK"
	InferenceEmbeddingVoiceSettingsLanguageBoostDeDe       InferenceEmbeddingVoiceSettingsLanguageBoost = "de-DE"
	InferenceEmbeddingVoiceSettingsLanguageBoostElGr       InferenceEmbeddingVoiceSettingsLanguageBoost = "el-GR"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnAu       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-AU"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnCa       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-CA"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnGB       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-GB"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnIe       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-IE"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnNz       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-NZ"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnSg       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-SG"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnUs       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-US"
	InferenceEmbeddingVoiceSettingsLanguageBoostEnZa       InferenceEmbeddingVoiceSettingsLanguageBoost = "en-ZA"
	InferenceEmbeddingVoiceSettingsLanguageBoostEsEs       InferenceEmbeddingVoiceSettingsLanguageBoost = "es-ES"
	InferenceEmbeddingVoiceSettingsLanguageBoostEsMx       InferenceEmbeddingVoiceSettingsLanguageBoost = "es-MX"
	InferenceEmbeddingVoiceSettingsLanguageBoostEsUs       InferenceEmbeddingVoiceSettingsLanguageBoost = "es-US"
	InferenceEmbeddingVoiceSettingsLanguageBoostFiFi       InferenceEmbeddingVoiceSettingsLanguageBoost = "fi-FI"
	InferenceEmbeddingVoiceSettingsLanguageBoostFrCa       InferenceEmbeddingVoiceSettingsLanguageBoost = "fr-CA"
	InferenceEmbeddingVoiceSettingsLanguageBoostFrFr       InferenceEmbeddingVoiceSettingsLanguageBoost = "fr-FR"
	InferenceEmbeddingVoiceSettingsLanguageBoostGuIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "gu-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostHeIl       InferenceEmbeddingVoiceSettingsLanguageBoost = "he-IL"
	InferenceEmbeddingVoiceSettingsLanguageBoostHiIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "hi-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostHrHr       InferenceEmbeddingVoiceSettingsLanguageBoost = "hr-HR"
	InferenceEmbeddingVoiceSettingsLanguageBoostHuHu       InferenceEmbeddingVoiceSettingsLanguageBoost = "hu-HU"
	InferenceEmbeddingVoiceSettingsLanguageBoostIDID       InferenceEmbeddingVoiceSettingsLanguageBoost = "id-ID"
	InferenceEmbeddingVoiceSettingsLanguageBoostItIt       InferenceEmbeddingVoiceSettingsLanguageBoost = "it-IT"
	InferenceEmbeddingVoiceSettingsLanguageBoostJaJp       InferenceEmbeddingVoiceSettingsLanguageBoost = "ja-JP"
	InferenceEmbeddingVoiceSettingsLanguageBoostKaGe       InferenceEmbeddingVoiceSettingsLanguageBoost = "ka-GE"
	InferenceEmbeddingVoiceSettingsLanguageBoostKnIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "kn-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostKoKr       InferenceEmbeddingVoiceSettingsLanguageBoost = "ko-KR"
	InferenceEmbeddingVoiceSettingsLanguageBoostMlIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "ml-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostMrIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "mr-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostMsMy       InferenceEmbeddingVoiceSettingsLanguageBoost = "ms-MY"
	InferenceEmbeddingVoiceSettingsLanguageBoostNlBe       InferenceEmbeddingVoiceSettingsLanguageBoost = "nl-BE"
	InferenceEmbeddingVoiceSettingsLanguageBoostNlNl       InferenceEmbeddingVoiceSettingsLanguageBoost = "nl-NL"
	InferenceEmbeddingVoiceSettingsLanguageBoostNoNo       InferenceEmbeddingVoiceSettingsLanguageBoost = "no-NO"
	InferenceEmbeddingVoiceSettingsLanguageBoostOrIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "or-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostPaIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "pa-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostPlPl       InferenceEmbeddingVoiceSettingsLanguageBoost = "pl-PL"
	InferenceEmbeddingVoiceSettingsLanguageBoostPtBr       InferenceEmbeddingVoiceSettingsLanguageBoost = "pt-BR"
	InferenceEmbeddingVoiceSettingsLanguageBoostPtPt       InferenceEmbeddingVoiceSettingsLanguageBoost = "pt-PT"
	InferenceEmbeddingVoiceSettingsLanguageBoostRoRo       InferenceEmbeddingVoiceSettingsLanguageBoost = "ro-RO"
	InferenceEmbeddingVoiceSettingsLanguageBoostRuRu       InferenceEmbeddingVoiceSettingsLanguageBoost = "ru-RU"
	InferenceEmbeddingVoiceSettingsLanguageBoostSkSk       InferenceEmbeddingVoiceSettingsLanguageBoost = "sk-SK"
	InferenceEmbeddingVoiceSettingsLanguageBoostSvSe       InferenceEmbeddingVoiceSettingsLanguageBoost = "sv-SE"
	InferenceEmbeddingVoiceSettingsLanguageBoostTaIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "ta-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostTeIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "te-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostThTh       InferenceEmbeddingVoiceSettingsLanguageBoost = "th-TH"
	InferenceEmbeddingVoiceSettingsLanguageBoostTlPh       InferenceEmbeddingVoiceSettingsLanguageBoost = "tl-PH"
	InferenceEmbeddingVoiceSettingsLanguageBoostTrTr       InferenceEmbeddingVoiceSettingsLanguageBoost = "tr-TR"
	InferenceEmbeddingVoiceSettingsLanguageBoostUkUa       InferenceEmbeddingVoiceSettingsLanguageBoost = "uk-UA"
	InferenceEmbeddingVoiceSettingsLanguageBoostUrIn       InferenceEmbeddingVoiceSettingsLanguageBoost = "ur-IN"
	InferenceEmbeddingVoiceSettingsLanguageBoostViVn       InferenceEmbeddingVoiceSettingsLanguageBoost = "vi-VN"
	InferenceEmbeddingVoiceSettingsLanguageBoostZhCn       InferenceEmbeddingVoiceSettingsLanguageBoost = "zh-CN"
)

// Voice settings the assistant switches to when the caller's language is detected.
// Fields left unset are inherited from the parent voice_settings.
type InferenceEmbeddingVoiceSettingsLanguageVoice struct {
	// Two-letter ISO 639-1 code of the detected language this entry applies to (e.g.
	// `es`). Also the synthesis language for Soniox and AssemblyAI voices.
	Language string `json:"language" api:"required"`
	// Voice to speak with, in the same format as voice_settings.voice. Cannot use
	// OpenAI Live, PersonaPlex, NemotronLabs VoiceChat, or Grok voices.
	Voice string `json:"voice" api:"required"`
	// The `identifier` for an integration secret that refers to this entry's voice
	// provider API key, when the entry uses a different provider key than the parent
	// voice settings. Blank or null inherits the parent key.
	APIKeyRef string `json:"api_key_ref" api:"nullable"`
	// Expressive Mode for the entry's voice, as in voice_settings.expressive_mode.
	// Only supported for Telnyx Ultra and xAI voices.
	ExpressiveMode bool `json:"expressive_mode" api:"nullable"`
	// Language boost for the entry's voice. The accepted values depend on the entry's
	// voice (the common set below is the superset; the API rejects a value the entry's
	// voice does not accept). Set to `auto` for automatic language detection. Dynamic
	// variable templates are only supported on the assistant-level
	// `voice_settings.language_boost`, not on an entry.
	//
	// The plain language names here are the common superset; the regional locales in
	// this list are accepted only when the entry's voice is a Telnyx Ultra voice
	// (`Telnyx.Ultra.*`), which also accepts them in `<base>-<REGION>` form (`es-MX`,
	// `en-GB`, …), canonicalized the same way as the parent
	// `voice_settings.language_boost`.
	//
	// Any of "auto", "Afrikaans", "Arabic", "Bengali", "Bulgarian", "Catalan",
	// "Chinese", "Chinese,Yue", "Croatian", "Czech", "Danish", "Dutch", "English",
	// "Filipino", "Finnish", "French", "Georgian", "German", "Greek", "Gujarati",
	// "Hebrew", "Hindi", "Hungarian", "Indonesian", "Italian", "Japanese", "Kannada",
	// "Korean", "Malay", "Malayalam", "Marathi", "Māori", "Norwegian", "Nynorsk",
	// "Persian", "Polish", "Portuguese", "Punjabi", "Romanian", "Russian", "Slovak",
	// "Slovenian", "Spanish", "Swedish", "Tagalog", "Tamil", "Telugu", "Thai",
	// "Turkish", "Ukrainian", "Vietnamese", "bg-BG", "bn-IN", "cs-CZ", "da-DK",
	// "de-DE", "el-GR", "en-AU", "en-CA", "en-GB", "en-IE", "en-IN", "en-NZ", "en-SG",
	// "en-US", "en-ZA", "es-ES", "es-MX", "es-US", "fi-FI", "fr-CA", "fr-FR", "gu-IN",
	// "he-IL", "hi-IN", "hr-HR", "hu-HU", "id-ID", "it-IT", "ja-JP", "ka-GE", "kn-IN",
	// "ko-KR", "ml-IN", "mr-IN", "ms-MY", "nl-BE", "nl-NL", "no-NO", "or-IN", "pa-IN",
	// "pl-PL", "pt-BR", "pt-PT", "ro-RO", "ru-RU", "sk-SK", "sv-SE", "ta-IN", "te-IN",
	// "th-TH", "tl-PH", "tr-TR", "uk-UA", "ur-IN", "vi-VN", "zh-CN".
	LanguageBoost string `json:"language_boost" api:"nullable"`
	// ElevenLabs data residency stack that this entry's `api_key_ref` belongs to:
	// `global` or a two-letter region code (e.g. `eu`). Requires the entry's own
	// `api_key_ref`.
	Region string `json:"region"`
	// Repetition penalty for the entry's voice; values must be at least 1.0 and at
	// most 2.0.
	RepetitionPenalty float64 `json:"repetition_penalty" api:"nullable"`
	// Similarity boost for the entry's voice, as in voice_settings.similarity_boost.
	SimilarityBoost float64 `json:"similarity_boost" api:"nullable"`
	// Style exaggeration for the entry's voice, as in voice_settings.style.
	Style float64 `json:"style" api:"nullable"`
	// Stability of the entry's voice, as in voice_settings.temperature.
	Temperature float64 `json:"temperature" api:"nullable"`
	// Top-p sampling for the entry's voice; values must be greater than 0 and at most
	// 1.0.
	TopP float64 `json:"top_p" api:"nullable"`
	// Speaker boost for the entry's voice, as in voice_settings.use_speaker_boost.
	UseSpeakerBoost bool `json:"use_speaker_boost" api:"nullable"`
	// The speed of the voice; unset entries inherit the parent voice_speed. Values
	// must be greater than 0 and at most 2.0.
	VoiceSpeed float64 `json:"voice_speed" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Language          respjson.Field
		Voice             respjson.Field
		APIKeyRef         respjson.Field
		ExpressiveMode    respjson.Field
		LanguageBoost     respjson.Field
		Region            respjson.Field
		RepetitionPenalty respjson.Field
		SimilarityBoost   respjson.Field
		Style             respjson.Field
		Temperature       respjson.Field
		TopP              respjson.Field
		UseSpeakerBoost   respjson.Field
		VoiceSpeed        respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettingsLanguageVoice) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingVoiceSettingsLanguageVoice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// InferenceEmbeddingVoiceSettingsToolCallAudioUnion contains all possible
// properties and values from
// [InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMedia],
// [InferenceEmbeddingVoiceSettingsToolCallAudioMediaURL].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type InferenceEmbeddingVoiceSettingsToolCallAudioUnion struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	// This field is from variant
	// [InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMedia].
	Volume float64 `json:"volume"`
	JSON   struct {
		Type   respjson.Field
		Value  respjson.Field
		Volume respjson.Field
		raw    string
	} `json:"-"`
}

func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnion) AsPredefinedMedia() (v InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMedia) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnion) AsMediaURL() (v InferenceEmbeddingVoiceSettingsToolCallAudioMediaURL) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnion) RawJSON() string { return u.JSON.raw }

func (r *InferenceEmbeddingVoiceSettingsToolCallAudioUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMedia struct {
	// Select from predefined media options.
	//
	// Any of "predefined_media".
	Type string `json:"type" api:"required"`
	// The predefined media to use. `typing` plays a keyboard typing sound.
	//
	// Any of "typing".
	Value string `json:"value" api:"required"`
	// Volume level for the predefined media. Supports values from 0.0 to 1.0 in 0.1
	// increments. `0.0` plays no sound.
	Volume float64 `json:"volume"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		Volume      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMedia) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingVoiceSettingsToolCallAudioMediaURL struct {
	// Provide a direct URL to an MP3 file. The audio loops while the tool runs.
	//
	// Any of "media_url".
	Type string `json:"type" api:"required"`
	// HTTPS URL to an MP3 file.
	Value string `json:"value" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingVoiceSettingsToolCallAudioMediaURL) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingVoiceSettingsToolCallAudioMediaURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Voice is required.
type InferenceEmbeddingVoiceSettingsParam struct {
	// The voice to be used by the voice assistant. Check the full list of
	// [available voices](https://developers.telnyx.com/docs/voice/tts/available-voices)
	// via our voices API. To use ElevenLabs, you must reference your ElevenLabs API
	// key as an integration secret under the `api_key_ref` field. See
	// [integration secrets documentation](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// for details. For Telnyx voices, use `Telnyx.<model_id>.<voice_id>` (e.g.
	// Telnyx.KokoroTTS.af_heart). For Soniox voices, use `Soniox.tts-rt-v2.<voice_id>`
	// (e.g. Soniox.tts-rt-v2.Emma); every Soniox voice speaks all supported languages.
	// For ElevenLabs voices, use `ElevenLabs.<model_id>.<voice_id>` (e.g.
	// `ElevenLabs.eleven_flash_v2_5.cgSgspJ2msm6clMCkdW9`), with the `ElevenLabs`
	// prefix written exactly as shown. The voice must exist in the ElevenLabs account
	// behind `api_key_ref`, and `<model_id>` must be a model that voice supports: list
	// the exact identifiers with the
	// [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices)
	// by passing `provider=elevenlabs` and your ElevenLabs API key. Voices that list
	// no models, such as instant clones and designed voices, also accept
	// `ElevenLabs.<voice_id>`, which uses ElevenLabs' default model. With `eleven_v3`
	// and `eleven_v4` models only `temperature` is applied; `similarity_boost`,
	// `style`, `use_speaker_boost` and `voice_speed` have no effect. The voice portion
	// of the identifier supports
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx.Ultra.{{voice_id}}`). The variable is
	// resolved at call time from your dynamic variables webhook, allowing you to
	// select the voice dynamically per call.
	Voice string `json:"voice" api:"required"`
	// Two-letter ISO 639-1 code of the language the voice synthesizes, for example
	// `es`. Applies to Soniox and AssemblyAI voices, which speak every language of
	// their model (AssemblyAI voices speak `en`, `es`, `de`, `fr`, `it`, `pt`). When
	// unset, the voice synthesizes English.
	Language param.Opt[string] `json:"language,omitzero"`
	// The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that refers to your ElevenLabs API key. Warning: Free plans are unlikely to work
	// with this integration.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	// Enables emotionally expressive speech using SSML emotion tags. When enabled, the
	// assistant uses audio tags like angry, excited, content, and sad to add emotional
	// nuance. Only supported for Telnyx Ultra voices.
	ExpressiveMode param.Opt[bool] `json:"expressive_mode,omitzero"`
	// Determines how closely the AI should adhere to the original voice when
	// attempting to replicate it. Only applicable when using ElevenLabs.
	SimilarityBoost param.Opt[float64] `json:"similarity_boost,omitzero"`
	// Determines the style exaggeration of the voice. Amplifies speaker style but
	// consumes additional resources when set above 0. Only applicable when using
	// ElevenLabs.
	Style param.Opt[float64] `json:"style,omitzero"`
	// Determines how stable the voice is and the randomness between each generation.
	// Lower values create a broader emotional range; higher values produce more
	// consistent, monotonous output. Only applicable when using ElevenLabs, where it
	// sets the voice's stability. When unset, the stability saved on the voice in your
	// ElevenLabs account applies.
	Temperature param.Opt[float64] `json:"temperature,omitzero"`
	// Amplifies similarity to the original speaker voice. Increases computational load
	// and latency slightly. Only applicable when using ElevenLabs.
	UseSpeakerBoost param.Opt[bool] `json:"use_speaker_boost,omitzero"`
	// The speed of the voice in the range [0.6, 1.5]. 1.0 is the default speed. Larger
	// numbers make the voice faster, smaller numbers make it slower. Applies to Telnyx
	// `Ultra` voices; values outside this range are rejected by the synthesis engine.
	// Soniox voices support a speed range of 0.7 to 1.3. For ElevenLabs voices this
	// sets the ElevenLabs speed, limited to 0.7 to 1.2: values outside that range are
	// clamped to the nearest bound.
	VoiceSpeed param.Opt[float64] `json:"voice_speed,omitzero"`
	// Per-language voice settings for AI Assistants: when the caller's language is
	// detected, the assistant switches to the matching entry for the rest of the call.
	// Each entry is a voice settings object plus the two-letter ISO 639-1 `language`
	// it applies to; fields the entry leaves unset are inherited from these voice
	// settings, and a detected language with no entry keeps these voice settings. Set
	// `language_voices` only on the assistant's `voice_settings`, not on a
	// conversation-flow node. Voice switching runs only while the transcription
	// language is `auto`, `auto_beta`, or `multi`, and only detections at or above the
	// runtime confidence gate (default 0.7) switch the voice. Entries cannot use
	// OpenAI Live, PersonaPlex, NemotronLabs VoiceChat, or Grok voices, and the same
	// restriction applies to the assistant's own voice: setting `language_voices` is
	// rejected when the assistant's voice is one of these. An entry's `language` must
	// be a language its voice speaks, and for Soniox and AssemblyAI voices it is also
	// the synthesis language. At most 10 entries.
	LanguageVoices []InferenceEmbeddingVoiceSettingsLanguageVoiceParam `json:"language_voices,omitzero"`
	// Optional sound played to the caller while the assistant runs a tool (for example
	// a webhook or MCP tool). It replaces the background audio until the tool
	// responds, then the background audio resumes. Defaults to null, which plays no
	// sound; send `null` on update to clear it. Not played in conference calls.
	ToolCallAudio InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam `json:"tool_call_audio,omitzero"`
	// Optional background audio to play on the call. Use a predefined media bed, or
	// supply a looped MP3 URL. If a media URL is chosen in the portal, customers can
	// preview it before saving.
	BackgroundAudio InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	// Language hint for speech synthesis. Default is null (no hint). Set to `auto` for
	// automatic language detection. Used by Telnyx Ultra (`Telnyx.Ultra.*`), Telnyx
	// Qwen3TTS (`Telnyx.Qwen3TTS.*`) and MiniMax (`Minimax.*`) voices. The accepted
	// values depend on the voice, and a value the voice does not support is rejected
	// with a `400`. Telnyx Ultra accepts every listed value except `Afrikaans`,
	// `Catalan`, `Chinese,Yue`, `Filipino`, `Nynorsk`, `Persian` and `Slovenian`;
	// `Georgian`, `Kannada`, `Malayalam` and `Tagalog` are accepted only for Telnyx
	// Ultra. Telnyx Qwen3TTS accepts `auto`, `Chinese`, `English`, `French`, `German`,
	// `Italian`, `Japanese`, `Korean`, `Portuguese`, `Russian` and `Spanish`. MiniMax
	// accepts the plain language names except `Bengali`, `Georgian`, `Gujarati`,
	// `Kannada`, `Malayalam`, `Marathi`, `Māori`, `Punjabi`, `Tagalog` and `Telugu`.
	// For any other voice, the API accepts every plain language name except the four
	// that are Telnyx Ultra only; whether the hint has an effect depends on the voice
	// provider. The regional locales in this list are accepted only by Telnyx Ultra
	// voices; other voices reject them with a `400`. Supports dynamic variable
	// templates like `{{caller_language}}`, resolved from the assistant's dynamic
	// variables at fetch time.
	//
	// Only Telnyx Ultra voices additionally accept regional locales in
	// `<base>-<REGION>` form (`es-MX`, `en-GB`, `pt-BR`, …) — the regional locales
	// Cartesia's Sonic 3 synthesis supports, used to select an accent where the voice
	// offers one. A regional value is matched case-insensitively and with underscores
	// normalized (`ES-mx` and `es_mx` both save as `es-MX`); a value that is not a
	// supported locale is rejected with a `400`. This list mirrors the accepted
	// regional locales; the plain names above stay accepted.
	LanguageBoost InferenceEmbeddingVoiceSettingsLanguageBoost `json:"language_boost,omitzero"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam struct {
	OfPredefinedMedia *InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam `json:",omitzero,inline"`
	OfMediaURL        *InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam        `json:",omitzero,inline"`
	OfMediaName       *InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam       `json:",omitzero,inline"`
	paramUnion
}

func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfPredefinedMedia, u.OfMediaURL, u.OfMediaName)
}
func (u *InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam) asAny() any {
	if !param.IsOmitted(u.OfPredefinedMedia) {
		return u.OfPredefinedMedia
	} else if !param.IsOmitted(u.OfMediaURL) {
		return u.OfMediaURL
	} else if !param.IsOmitted(u.OfMediaName) {
		return u.OfMediaName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam) GetVolume() *float64 {
	if vt := u.OfPredefinedMedia; vt != nil && vt.Volume.Valid() {
		return &vt.Volume.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam) GetType() *string {
	if vt := u.OfPredefinedMedia; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMediaURL; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMediaName; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam) GetValue() *string {
	if vt := u.OfPredefinedMedia; vt != nil {
		return (*string)(&vt.Value)
	} else if vt := u.OfMediaURL; vt != nil {
		return (*string)(&vt.Value)
	} else if vt := u.OfMediaName; vt != nil {
		return (*string)(&vt.Value)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam](
		"",
		apijson.Variant[InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam](gjson.JSON),
		apijson.Variant[InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam](gjson.JSON),
		apijson.Variant[InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam](gjson.JSON),
	)
}

// The properties Type, Value are required.
type InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam struct {
	// Select from predefined media options.
	//
	// Any of "predefined_media".
	Type string `json:"type,omitzero" api:"required"`
	// The predefined media to use. `silence` disables background audio.
	//
	// Any of "silence", "office".
	Value string `json:"value,omitzero" api:"required"`
	// Volume level for the predefined background audio. Supports values from 0.1 to
	// 1.0 in 0.1 increments.
	Volume param.Opt[float64] `json:"volume,omitzero"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam](
		"type", "predefined_media",
	)
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam](
		"value", "silence", "office",
	)
}

// The properties Type, Value are required.
type InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam struct {
	// Provide a direct URL to an MP3 file. The audio will loop during the call.
	//
	// Any of "media_url".
	Type string `json:"type,omitzero" api:"required"`
	// HTTPS URL to an MP3 file.
	Value string `json:"value" api:"required" format:"uri"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsBackgroundAudioMediaURLParam](
		"type", "media_url",
	)
}

// The properties Type, Value are required.
type InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam struct {
	// Reference a previously uploaded media by its name from Telnyx Media Storage.
	//
	// Any of "media_name".
	Type string `json:"type,omitzero" api:"required"`
	// The `name` of a media asset created via
	// [Media Storage API](https://developers.telnyx.com/api/media-storage/create-media-storage).
	// The audio will loop during the call.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsBackgroundAudioMediaNameParam](
		"type", "media_name",
	)
}

// Voice settings the assistant switches to when the caller's language is detected.
// Fields left unset are inherited from the parent voice_settings.
//
// The properties Language, Voice are required.
type InferenceEmbeddingVoiceSettingsLanguageVoiceParam struct {
	// Two-letter ISO 639-1 code of the detected language this entry applies to (e.g.
	// `es`). Also the synthesis language for Soniox and AssemblyAI voices.
	Language string `json:"language" api:"required"`
	// Voice to speak with, in the same format as voice_settings.voice. Cannot use
	// OpenAI Live, PersonaPlex, NemotronLabs VoiceChat, or Grok voices.
	Voice string `json:"voice" api:"required"`
	// The `identifier` for an integration secret that refers to this entry's voice
	// provider API key, when the entry uses a different provider key than the parent
	// voice settings. Blank or null inherits the parent key.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	// Expressive Mode for the entry's voice, as in voice_settings.expressive_mode.
	// Only supported for Telnyx Ultra and xAI voices.
	ExpressiveMode param.Opt[bool] `json:"expressive_mode,omitzero"`
	// Repetition penalty for the entry's voice; values must be at least 1.0 and at
	// most 2.0.
	RepetitionPenalty param.Opt[float64] `json:"repetition_penalty,omitzero"`
	// Similarity boost for the entry's voice, as in voice_settings.similarity_boost.
	SimilarityBoost param.Opt[float64] `json:"similarity_boost,omitzero"`
	// Style exaggeration for the entry's voice, as in voice_settings.style.
	Style param.Opt[float64] `json:"style,omitzero"`
	// Stability of the entry's voice, as in voice_settings.temperature.
	Temperature param.Opt[float64] `json:"temperature,omitzero"`
	// Top-p sampling for the entry's voice; values must be greater than 0 and at most
	// 1.0.
	TopP param.Opt[float64] `json:"top_p,omitzero"`
	// Speaker boost for the entry's voice, as in voice_settings.use_speaker_boost.
	UseSpeakerBoost param.Opt[bool] `json:"use_speaker_boost,omitzero"`
	// The speed of the voice; unset entries inherit the parent voice_speed. Values
	// must be greater than 0 and at most 2.0.
	VoiceSpeed param.Opt[float64] `json:"voice_speed,omitzero"`
	// Language boost for the entry's voice. The accepted values depend on the entry's
	// voice (the common set below is the superset; the API rejects a value the entry's
	// voice does not accept). Set to `auto` for automatic language detection. Dynamic
	// variable templates are only supported on the assistant-level
	// `voice_settings.language_boost`, not on an entry.
	//
	// The plain language names here are the common superset; the regional locales in
	// this list are accepted only when the entry's voice is a Telnyx Ultra voice
	// (`Telnyx.Ultra.*`), which also accepts them in `<base>-<REGION>` form (`es-MX`,
	// `en-GB`, …), canonicalized the same way as the parent
	// `voice_settings.language_boost`.
	//
	// Any of "auto", "Afrikaans", "Arabic", "Bengali", "Bulgarian", "Catalan",
	// "Chinese", "Chinese,Yue", "Croatian", "Czech", "Danish", "Dutch", "English",
	// "Filipino", "Finnish", "French", "Georgian", "German", "Greek", "Gujarati",
	// "Hebrew", "Hindi", "Hungarian", "Indonesian", "Italian", "Japanese", "Kannada",
	// "Korean", "Malay", "Malayalam", "Marathi", "Māori", "Norwegian", "Nynorsk",
	// "Persian", "Polish", "Portuguese", "Punjabi", "Romanian", "Russian", "Slovak",
	// "Slovenian", "Spanish", "Swedish", "Tagalog", "Tamil", "Telugu", "Thai",
	// "Turkish", "Ukrainian", "Vietnamese", "bg-BG", "bn-IN", "cs-CZ", "da-DK",
	// "de-DE", "el-GR", "en-AU", "en-CA", "en-GB", "en-IE", "en-IN", "en-NZ", "en-SG",
	// "en-US", "en-ZA", "es-ES", "es-MX", "es-US", "fi-FI", "fr-CA", "fr-FR", "gu-IN",
	// "he-IL", "hi-IN", "hr-HR", "hu-HU", "id-ID", "it-IT", "ja-JP", "ka-GE", "kn-IN",
	// "ko-KR", "ml-IN", "mr-IN", "ms-MY", "nl-BE", "nl-NL", "no-NO", "or-IN", "pa-IN",
	// "pl-PL", "pt-BR", "pt-PT", "ro-RO", "ru-RU", "sk-SK", "sv-SE", "ta-IN", "te-IN",
	// "th-TH", "tl-PH", "tr-TR", "uk-UA", "ur-IN", "vi-VN", "zh-CN".
	LanguageBoost string `json:"language_boost,omitzero"`
	// ElevenLabs data residency stack that this entry's `api_key_ref` belongs to:
	// `global` or a two-letter region code (e.g. `eu`). Requires the entry's own
	// `api_key_ref`.
	Region string `json:"region,omitzero"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsLanguageVoiceParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsLanguageVoiceParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsLanguageVoiceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsLanguageVoiceParam](
		"language_boost", "auto", "Afrikaans", "Arabic", "Bengali", "Bulgarian", "Catalan", "Chinese", "Chinese,Yue", "Croatian", "Czech", "Danish", "Dutch", "English", "Filipino", "Finnish", "French", "Georgian", "German", "Greek", "Gujarati", "Hebrew", "Hindi", "Hungarian", "Indonesian", "Italian", "Japanese", "Kannada", "Korean", "Malay", "Malayalam", "Marathi", "Māori", "Norwegian", "Nynorsk", "Persian", "Polish", "Portuguese", "Punjabi", "Romanian", "Russian", "Slovak", "Slovenian", "Spanish", "Swedish", "Tagalog", "Tamil", "Telugu", "Thai", "Turkish", "Ukrainian", "Vietnamese", "bg-BG", "bn-IN", "cs-CZ", "da-DK", "de-DE", "el-GR", "en-AU", "en-CA", "en-GB", "en-IE", "en-IN", "en-NZ", "en-SG", "en-US", "en-ZA", "es-ES", "es-MX", "es-US", "fi-FI", "fr-CA", "fr-FR", "gu-IN", "he-IL", "hi-IN", "hr-HR", "hu-HU", "id-ID", "it-IT", "ja-JP", "ka-GE", "kn-IN", "ko-KR", "ml-IN", "mr-IN", "ms-MY", "nl-BE", "nl-NL", "no-NO", "or-IN", "pa-IN", "pl-PL", "pt-BR", "pt-PT", "ro-RO", "ru-RU", "sk-SK", "sv-SE", "ta-IN", "te-IN", "th-TH", "tl-PH", "tr-TR", "uk-UA", "ur-IN", "vi-VN", "zh-CN",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam struct {
	OfPredefinedMedia *InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam `json:",omitzero,inline"`
	OfMediaURL        *InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam        `json:",omitzero,inline"`
	paramUnion
}

func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfPredefinedMedia, u.OfMediaURL)
}
func (u *InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam) asAny() any {
	if !param.IsOmitted(u.OfPredefinedMedia) {
		return u.OfPredefinedMedia
	} else if !param.IsOmitted(u.OfMediaURL) {
		return u.OfMediaURL
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam) GetVolume() *float64 {
	if vt := u.OfPredefinedMedia; vt != nil && vt.Volume.Valid() {
		return &vt.Volume.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam) GetType() *string {
	if vt := u.OfPredefinedMedia; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMediaURL; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam) GetValue() *string {
	if vt := u.OfPredefinedMedia; vt != nil {
		return (*string)(&vt.Value)
	} else if vt := u.OfMediaURL; vt != nil {
		return (*string)(&vt.Value)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam](
		"",
		apijson.Variant[InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam](gjson.JSON),
		apijson.Variant[InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam](gjson.JSON),
	)
}

// The properties Type, Value are required.
type InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam struct {
	// Select from predefined media options.
	//
	// Any of "predefined_media".
	Type string `json:"type,omitzero" api:"required"`
	// The predefined media to use. `typing` plays a keyboard typing sound.
	//
	// Any of "typing".
	Value string `json:"value,omitzero" api:"required"`
	// Volume level for the predefined media. Supports values from 0.0 to 1.0 in 0.1
	// increments. `0.0` plays no sound.
	Volume param.Opt[float64] `json:"volume,omitzero"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam](
		"type", "predefined_media",
	)
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam](
		"value", "typing",
	)
}

// The properties Type, Value are required.
type InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam struct {
	// Provide a direct URL to an MP3 file. The audio loops while the tool runs.
	//
	// Any of "media_url".
	Type string `json:"type,omitzero" api:"required"`
	// HTTPS URL to an MP3 file.
	Value string `json:"value" api:"required" format:"uri"`
	paramObj
}

func (r InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingVoiceSettingsToolCallAudioMediaURLParam](
		"type", "media_url",
	)
}

type InferenceEmbeddingWebhookToolParamsResp struct {
	// Any of "webhook".
	Type    InferenceEmbeddingWebhookToolParamsType        `json:"type" api:"required"`
	Webhook InferenceEmbeddingWebhookToolParamsWebhookResp `json:"webhook" api:"required"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// The maximum number of milliseconds to wait for the webhook to respond before the
	// tool call is aborted. Set this at the tool level, as a sibling of `type` — a
	// `timeout_ms` nested inside the `webhook` object is stored but not applied, and
	// the tool runs at this default instead. Applies when `webhook.async` is false.
	TimeoutMs int64 `json:"timeout_ms"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Webhook     respjson.Field
		Shared      respjson.Field
		TimeoutMs   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsResp) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingWebhookToolParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InferenceEmbeddingWebhookToolParamsResp to a
// InferenceEmbeddingWebhookToolParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InferenceEmbeddingWebhookToolParams.Overrides()
func (r InferenceEmbeddingWebhookToolParamsResp) ToParam() InferenceEmbeddingWebhookToolParams {
	return param.Override[InferenceEmbeddingWebhookToolParams](json.RawMessage(r.RawJSON()))
}

type InferenceEmbeddingWebhookToolParamsType string

const (
	InferenceEmbeddingWebhookToolParamsTypeWebhook InferenceEmbeddingWebhookToolParamsType = "webhook"
)

type InferenceEmbeddingWebhookToolParamsWebhookResp struct {
	// The description of the tool.
	Description string `json:"description" api:"required"`
	// The name of the tool.
	Name string `json:"name" api:"required"`
	// The URL of the external tool to be called. This URL is going to be used by the
	// assistant. The URL can be templated like: `https://example.com/api/v1/{id}`,
	// where `{id}` is a placeholder for a value that will be provided by the assistant
	// if `path_parameters` are provided with the `id` attribute.
	URL string `json:"url" api:"required"`
	// If async, the assistant will move forward without waiting for your server to
	// respond.
	Async bool `json:"async"`
	// Maximum time in milliseconds that the conversation worker waits for an async
	// webhook response before returning "Submitted" to the LLM. If unset, the platform
	// default (currently 300ms) is used.
	AsyncTimeoutMs int64 `json:"async_timeout_ms"`
	// The body parameters the webhook tool accepts, described as a JSON Schema object.
	// These parameters will be passed to the webhook as the body of the request. See
	// the [JSON Schema reference](https://json-schema.org/understanding-json-schema)
	// for documentation about the format
	BodyParameters InferenceEmbeddingWebhookToolParamsWebhookBodyParametersResp `json:"body_parameters"`
	// The headers to be sent to the external tool.
	Headers []InferenceEmbeddingWebhookToolParamsWebhookHeaderResp `json:"headers"`
	// Filler messages spoken while a synchronous webhook request is in progress.
	// `request_start` messages are spoken immediately when the request begins.
	// `request_response_delayed` messages are spoken after `timing_ms` has elapsed
	// only if the webhook response is still pending. Filler messages are not used for
	// asynchronous webhooks.
	Messages []InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp `json:"messages"`
	// The HTTP method to be used when calling the external tool.
	//
	// Any of "GET", "POST", "PUT", "DELETE", "PATCH".
	Method string `json:"method"`
	// The path parameters the webhook tool accepts, described as a JSON Schema object.
	// These parameters will be passed to the webhook as the path of the request if the
	// URL contains a placeholder for a value. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	PathParameters InferenceEmbeddingWebhookToolParamsWebhookPathParametersResp `json:"path_parameters"`
	// Body fields supplied by the assistant configuration rather than by the model.
	// They are never advertised in the tool definition, so the LLM can neither see nor
	// set them, and they take precedence over a `body_parameters` value of the same
	// name. Values support mustache templating, so they can hold dynamic variables
	// (`{{customer_id}}`) and integration secrets
	// (`{{#integration_secret}}my-secret{{/integration_secret}}`). Not sent on `GET`
	// requests, which carry no body.
	PresetBodyFields map[string]any `json:"preset_body_fields"`
	// Query string parameters supplied by the assistant configuration rather than by
	// the model. They are never advertised in the tool definition, so the LLM can
	// neither see nor set them, and they take precedence over a `query_parameters`
	// value of the same name. Values support mustache templating, so they can hold
	// dynamic variables (`{{telnyx_end_user_target}}`) and integration secrets
	// (`{{#integration_secret}}my-secret{{/integration_secret}}`). Unlike values
	// templated directly into the `url`, these are percent-encoded, so a value such as
	// `+15551234567` survives the round trip.
	PresetQueryParams map[string]any `json:"preset_query_params"`
	// The query parameters the webhook tool accepts, described as a JSON Schema
	// object. These parameters will be passed to the webhook as the query of the
	// request. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	QueryParameters InferenceEmbeddingWebhookToolParamsWebhookQueryParametersResp `json:"query_parameters"`
	// A list of mappings that extract values from the webhook response and store them
	// as dynamic variables. Each mapping specifies a dynamic variable name and a
	// dot-notation path to the value in the response body.
	StoreFieldsAsVariables []InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariableResp `json:"store_fields_as_variables"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description            respjson.Field
		Name                   respjson.Field
		URL                    respjson.Field
		Async                  respjson.Field
		AsyncTimeoutMs         respjson.Field
		BodyParameters         respjson.Field
		Headers                respjson.Field
		Messages               respjson.Field
		Method                 respjson.Field
		PathParameters         respjson.Field
		PresetBodyFields       respjson.Field
		PresetQueryParams      respjson.Field
		QueryParameters        respjson.Field
		StoreFieldsAsVariables respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookResp) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingWebhookToolParamsWebhookResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The body parameters the webhook tool accepts, described as a JSON Schema object.
// These parameters will be passed to the webhook as the body of the request. See
// the [JSON Schema reference](https://json-schema.org/understanding-json-schema)
// for documentation about the format
type InferenceEmbeddingWebhookToolParamsWebhookBodyParametersResp struct {
	// The properties of the body parameters.
	Properties map[string]any `json:"properties"`
	// The required properties of the body parameters.
	Required []string `json:"required"`
	// Any of "object".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Properties  respjson.Field
		Required    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookBodyParametersResp) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookBodyParametersResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingWebhookToolParamsWebhookHeaderResp struct {
	Name string `json:"name"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `Bearer {{#integration_secret}}test-secret{{/integration_secret}}` to pass the
	// value of the integration secret as the bearer token.
	// [Telnyx signature headers](https://developers.telnyx.com/docs/voice/programmable-voice/voice-api-webhooks)
	// will be automatically added to the request.
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookHeaderResp) RawJSON() string { return r.JSON.raw }
func (r *InferenceEmbeddingWebhookToolParamsWebhookHeaderResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp contains all
// possible properties and values from
// [InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessageResp],
// [InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessageResp].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp struct {
	Content  string `json:"content"`
	Type     string `json:"type"`
	TimingMs int64  `json:"timing_ms"`
	JSON     struct {
		Content  respjson.Field
		Type     respjson.Field
		TimingMs respjson.Field
		raw      string
	} `json:"-"`
}

func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp) AsWebhookToolRequestStartMessage() (v InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessageResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp) AsWebhookToolRequestResponseDelayedMessage() (v InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessageResp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp) RawJSON() string {
	return u.JSON.raw
}

func (r *InferenceEmbeddingWebhookToolParamsWebhookMessagesUnionResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessageResp struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// Speak the filler message immediately when the webhook request begins.
	Type constant.RequestStart `json:"type" default:"request_start"`
	// An optional delay value. This value is ignored for `request_start` messages.
	TimingMs int64 `json:"timing_ms"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		Type        respjson.Field
		TimingMs    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessageResp) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessageResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessageResp struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// The delay in milliseconds from the start of the webhook request.
	TimingMs int64 `json:"timing_ms" api:"required"`
	// Speak the filler message after the configured delay if the webhook response is
	// still pending.
	Type constant.RequestResponseDelayed `json:"type" default:"request_response_delayed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		TimingMs    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessageResp) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessageResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The path parameters the webhook tool accepts, described as a JSON Schema object.
// These parameters will be passed to the webhook as the path of the request if the
// URL contains a placeholder for a value. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type InferenceEmbeddingWebhookToolParamsWebhookPathParametersResp struct {
	// The properties of the path parameters.
	Properties map[string]any `json:"properties"`
	// The required properties of the path parameters.
	Required []string `json:"required"`
	// Any of "object".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Properties  respjson.Field
		Required    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookPathParametersResp) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookPathParametersResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The query parameters the webhook tool accepts, described as a JSON Schema
// object. These parameters will be passed to the webhook as the query of the
// request. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type InferenceEmbeddingWebhookToolParamsWebhookQueryParametersResp struct {
	// The properties of the query parameters.
	Properties map[string]any `json:"properties"`
	// The required properties of the query parameters.
	Required []string `json:"required"`
	// Any of "object".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Properties  respjson.Field
		Required    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookQueryParametersResp) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookQueryParametersResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariableResp struct {
	// The name of the dynamic variable to store the extracted value in.
	Name string `json:"name" api:"required"`
	// A dot-notation path to the value in the webhook response body (e.g.
	// 'customer.name' or 'id').
	ValuePath string `json:"value_path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ValuePath   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariableResp) RawJSON() string {
	return r.JSON.raw
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariableResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Type, Webhook are required.
type InferenceEmbeddingWebhookToolParams struct {
	// Any of "webhook".
	Type    InferenceEmbeddingWebhookToolParamsType    `json:"type,omitzero" api:"required"`
	Webhook InferenceEmbeddingWebhookToolParamsWebhook `json:"webhook,omitzero" api:"required"`
	// The maximum number of milliseconds to wait for the webhook to respond before the
	// tool call is aborted. Set this at the tool level, as a sibling of `type` — a
	// `timeout_ms` nested inside the `webhook` object is stored but not applied, and
	// the tool runs at this default instead. Applies when `webhook.async` is false.
	TimeoutMs param.Opt[int64] `json:"timeout_ms,omitzero"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParams) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Description, Name, URL are required.
type InferenceEmbeddingWebhookToolParamsWebhook struct {
	// The description of the tool.
	Description string `json:"description" api:"required"`
	// The name of the tool.
	Name string `json:"name" api:"required"`
	// The URL of the external tool to be called. This URL is going to be used by the
	// assistant. The URL can be templated like: `https://example.com/api/v1/{id}`,
	// where `{id}` is a placeholder for a value that will be provided by the assistant
	// if `path_parameters` are provided with the `id` attribute.
	URL string `json:"url" api:"required"`
	// If async, the assistant will move forward without waiting for your server to
	// respond.
	Async param.Opt[bool] `json:"async,omitzero"`
	// Maximum time in milliseconds that the conversation worker waits for an async
	// webhook response before returning "Submitted" to the LLM. If unset, the platform
	// default (currently 300ms) is used.
	AsyncTimeoutMs param.Opt[int64] `json:"async_timeout_ms,omitzero"`
	// The body parameters the webhook tool accepts, described as a JSON Schema object.
	// These parameters will be passed to the webhook as the body of the request. See
	// the [JSON Schema reference](https://json-schema.org/understanding-json-schema)
	// for documentation about the format
	BodyParameters InferenceEmbeddingWebhookToolParamsWebhookBodyParameters `json:"body_parameters,omitzero"`
	// The headers to be sent to the external tool.
	Headers []InferenceEmbeddingWebhookToolParamsWebhookHeader `json:"headers,omitzero"`
	// Filler messages spoken while a synchronous webhook request is in progress.
	// `request_start` messages are spoken immediately when the request begins.
	// `request_response_delayed` messages are spoken after `timing_ms` has elapsed
	// only if the webhook response is still pending. Filler messages are not used for
	// asynchronous webhooks.
	Messages []InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion `json:"messages,omitzero"`
	// The HTTP method to be used when calling the external tool.
	//
	// Any of "GET", "POST", "PUT", "DELETE", "PATCH".
	Method string `json:"method,omitzero"`
	// The path parameters the webhook tool accepts, described as a JSON Schema object.
	// These parameters will be passed to the webhook as the path of the request if the
	// URL contains a placeholder for a value. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	PathParameters InferenceEmbeddingWebhookToolParamsWebhookPathParameters `json:"path_parameters,omitzero"`
	// Body fields supplied by the assistant configuration rather than by the model.
	// They are never advertised in the tool definition, so the LLM can neither see nor
	// set them, and they take precedence over a `body_parameters` value of the same
	// name. Values support mustache templating, so they can hold dynamic variables
	// (`{{customer_id}}`) and integration secrets
	// (`{{#integration_secret}}my-secret{{/integration_secret}}`). Not sent on `GET`
	// requests, which carry no body.
	PresetBodyFields map[string]any `json:"preset_body_fields,omitzero"`
	// Query string parameters supplied by the assistant configuration rather than by
	// the model. They are never advertised in the tool definition, so the LLM can
	// neither see nor set them, and they take precedence over a `query_parameters`
	// value of the same name. Values support mustache templating, so they can hold
	// dynamic variables (`{{telnyx_end_user_target}}`) and integration secrets
	// (`{{#integration_secret}}my-secret{{/integration_secret}}`). Unlike values
	// templated directly into the `url`, these are percent-encoded, so a value such as
	// `+15551234567` survives the round trip.
	PresetQueryParams map[string]any `json:"preset_query_params,omitzero"`
	// The query parameters the webhook tool accepts, described as a JSON Schema
	// object. These parameters will be passed to the webhook as the query of the
	// request. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	QueryParameters InferenceEmbeddingWebhookToolParamsWebhookQueryParameters `json:"query_parameters,omitzero"`
	// A list of mappings that extract values from the webhook response and store them
	// as dynamic variables. Each mapping specifies a dynamic variable name and a
	// dot-notation path to the value in the response body.
	StoreFieldsAsVariables []InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariable `json:"store_fields_as_variables,omitzero"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhook) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhook
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingWebhookToolParamsWebhook](
		"method", "GET", "POST", "PUT", "DELETE", "PATCH",
	)
}

// The body parameters the webhook tool accepts, described as a JSON Schema object.
// These parameters will be passed to the webhook as the body of the request. See
// the [JSON Schema reference](https://json-schema.org/understanding-json-schema)
// for documentation about the format
type InferenceEmbeddingWebhookToolParamsWebhookBodyParameters struct {
	// The properties of the body parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the body parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookBodyParameters) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookBodyParameters
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookBodyParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingWebhookToolParamsWebhookBodyParameters](
		"type", "object",
	)
}

type InferenceEmbeddingWebhookToolParamsWebhookHeader struct {
	Name param.Opt[string] `json:"name,omitzero"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `Bearer {{#integration_secret}}test-secret{{/integration_secret}}` to pass the
	// value of the integration secret as the bearer token.
	// [Telnyx signature headers](https://developers.telnyx.com/docs/voice/programmable-voice/voice-api-webhooks)
	// will be automatically added to the request.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookHeader) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookHeader
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion struct {
	OfWebhookToolRequestStartMessage           *InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessage           `json:",omitzero,inline"`
	OfWebhookToolRequestResponseDelayedMessage *InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessage `json:",omitzero,inline"`
	paramUnion
}

func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfWebhookToolRequestStartMessage, u.OfWebhookToolRequestResponseDelayedMessage)
}
func (u *InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion) asAny() any {
	if !param.IsOmitted(u.OfWebhookToolRequestStartMessage) {
		return u.OfWebhookToolRequestStartMessage
	} else if !param.IsOmitted(u.OfWebhookToolRequestResponseDelayedMessage) {
		return u.OfWebhookToolRequestResponseDelayedMessage
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion) GetContent() *string {
	if vt := u.OfWebhookToolRequestStartMessage; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfWebhookToolRequestResponseDelayedMessage; vt != nil {
		return (*string)(&vt.Content)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion) GetType() *string {
	if vt := u.OfWebhookToolRequestStartMessage; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWebhookToolRequestResponseDelayedMessage; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion) GetTimingMs() *int64 {
	if vt := u.OfWebhookToolRequestStartMessage; vt != nil && vt.TimingMs.Valid() {
		return &vt.TimingMs.Value
	} else if vt := u.OfWebhookToolRequestResponseDelayedMessage; vt != nil {
		return (*int64)(&vt.TimingMs)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[InferenceEmbeddingWebhookToolParamsWebhookMessagesUnion](
		"",
		apijson.Variant[InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessage](gjson.JSON),
		apijson.Variant[InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessage](gjson.JSON),
	)
}

// The properties Content, Type are required.
type InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessage struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// An optional delay value. This value is ignored for `request_start` messages.
	TimingMs param.Opt[int64] `json:"timing_ms,omitzero"`
	// Speak the filler message immediately when the webhook request begins.
	//
	// This field can be elided, and will marshal its zero value as "request_start".
	Type constant.RequestStart `json:"type" default:"request_start"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessage) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestStartMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Content, TimingMs, Type are required.
type InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessage struct {
	// The text the assistant speaks.
	Content string `json:"content" api:"required"`
	// The delay in milliseconds from the start of the webhook request.
	TimingMs int64 `json:"timing_ms" api:"required"`
	// Speak the filler message after the configured delay if the webhook response is
	// still pending.
	//
	// This field can be elided, and will marshal its zero value as
	// "request_response_delayed".
	Type constant.RequestResponseDelayed `json:"type" default:"request_response_delayed"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessage) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookMessagesWebhookToolRequestResponseDelayedMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The path parameters the webhook tool accepts, described as a JSON Schema object.
// These parameters will be passed to the webhook as the path of the request if the
// URL contains a placeholder for a value. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type InferenceEmbeddingWebhookToolParamsWebhookPathParameters struct {
	// The properties of the path parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the path parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookPathParameters) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookPathParameters
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookPathParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingWebhookToolParamsWebhookPathParameters](
		"type", "object",
	)
}

// The query parameters the webhook tool accepts, described as a JSON Schema
// object. These parameters will be passed to the webhook as the query of the
// request. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type InferenceEmbeddingWebhookToolParamsWebhookQueryParameters struct {
	// The properties of the query parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the query parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookQueryParameters) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookQueryParameters
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookQueryParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[InferenceEmbeddingWebhookToolParamsWebhookQueryParameters](
		"type", "object",
	)
}

// The properties Name, ValuePath are required.
type InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariable struct {
	// The name of the dynamic variable to store the extracted value in.
	Name string `json:"name" api:"required"`
	// A dot-notation path to the value in the webhook response body (e.g.
	// 'customer.name' or 'id').
	ValuePath string `json:"value_path" api:"required"`
	paramObj
}

func (r InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariable) MarshalJSON() (data []byte, err error) {
	type shadow InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariable
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InferenceEmbeddingWebhookToolParamsWebhookStoreFieldsAsVariable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InsightSettings struct {
	// Reference to an Insight Group. Insights in this group will be run automatically
	// for all the assistant's conversations.
	InsightGroupID string `json:"insight_group_id"`
	// The model that generates the assistant's insights when a conversation ends. It
	// runs every insight in the group, Telnyx-managed insights included. Must be
	// `zai-org/GLM-5.3-Flash` or `meta-llama/Llama-3.3-70B-Instruct`; any other model
	// returns `422`. When omitted on create, it defaults to `zai-org/GLM-5.3-Flash`;
	// when omitted on update, the current model is kept. `null` uses Telnyx's default
	// insight models, which assistants created before this setting have. Insights of
	// messaging conversations, and insights regenerated later, always use Telnyx's
	// default insight models.
	Model string `json:"model" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InsightGroupID respjson.Field
		Model          respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InsightSettings) RawJSON() string { return r.JSON.raw }
func (r *InsightSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InsightSettings to a InsightSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InsightSettingsParam.Overrides()
func (r InsightSettings) ToParam() InsightSettingsParam {
	return param.Override[InsightSettingsParam](json.RawMessage(r.RawJSON()))
}

type InsightSettingsParam struct {
	// The model that generates the assistant's insights when a conversation ends. It
	// runs every insight in the group, Telnyx-managed insights included. Must be
	// `zai-org/GLM-5.3-Flash` or `meta-llama/Llama-3.3-70B-Instruct`; any other model
	// returns `422`. When omitted on create, it defaults to `zai-org/GLM-5.3-Flash`;
	// when omitted on update, the current model is kept. `null` uses Telnyx's default
	// insight models, which assistants created before this setting have. Insights of
	// messaging conversations, and insights regenerated later, always use Telnyx's
	// default insight models.
	Model param.Opt[string] `json:"model,omitzero"`
	// Reference to an Insight Group. Insights in this group will be run automatically
	// for all the assistant's conversations.
	InsightGroupID param.Opt[string] `json:"insight_group_id,omitzero"`
	paramObj
}

func (r InsightSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow InsightSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InsightSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingSettings struct {
	// If more than this many minutes have passed since the last message, the assistant
	// will start a new conversation instead of continuing the existing one.
	ConversationInactivityMinutes int64 `json:"conversation_inactivity_minutes"`
	// Default Messaging Profile used for messaging exchanges with your assistant. This
	// will be created automatically on assistant creation.
	DefaultMessagingProfileID string `json:"default_messaging_profile_id"`
	// The URL where webhooks related to delivery statused for assistant messages will
	// be sent.
	DeliveryStatusWebhookURL string `json:"delivery_status_webhook_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationInactivityMinutes respjson.Field
		DefaultMessagingProfileID     respjson.Field
		DeliveryStatusWebhookURL      respjson.Field
		ExtraFields                   map[string]respjson.Field
		raw                           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingSettings) RawJSON() string { return r.JSON.raw }
func (r *MessagingSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this MessagingSettings to a MessagingSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// MessagingSettingsParam.Overrides()
func (r MessagingSettings) ToParam() MessagingSettingsParam {
	return param.Override[MessagingSettingsParam](json.RawMessage(r.RawJSON()))
}

type MessagingSettingsParam struct {
	// If more than this many minutes have passed since the last message, the assistant
	// will start a new conversation instead of continuing the existing one.
	ConversationInactivityMinutes param.Opt[int64] `json:"conversation_inactivity_minutes,omitzero"`
	// Default Messaging Profile used for messaging exchanges with your assistant. This
	// will be created automatically on assistant creation.
	DefaultMessagingProfileID param.Opt[string] `json:"default_messaging_profile_id,omitzero"`
	// The URL where webhooks related to delivery statused for assistant messages will
	// be sent.
	DeliveryStatusWebhookURL param.Opt[string] `json:"delivery_status_webhook_url,omitzero"`
	paramObj
}

func (r MessagingSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow MessagingSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessagingSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// 2D coordinates for a node, used by authoring UIs to lay out the graph.
//
// Purely a presentation aid. The runtime ignores `position`; it round-trips
// through the API so frontends can persist the graph layout customers arrange in
// the editor.
type NodePosition struct {
	// Horizontal coordinate in the authoring canvas.
	X float64 `json:"x" api:"required"`
	// Vertical coordinate in the authoring canvas.
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NodePosition) RawJSON() string { return r.JSON.raw }
func (r *NodePosition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NodePosition to a NodePositionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NodePositionParam.Overrides()
func (r NodePosition) ToParam() NodePositionParam {
	return param.Override[NodePositionParam](json.RawMessage(r.RawJSON()))
}

// 2D coordinates for a node, used by authoring UIs to lay out the graph.
//
// Purely a presentation aid. The runtime ignores `position`; it round-trips
// through the API so frontends can persist the graph layout customers arrange in
// the editor.
//
// The properties X, Y are required.
type NodePositionParam struct {
	// Horizontal coordinate in the authoring canvas.
	X float64 `json:"x" api:"required"`
	// Vertical coordinate in the authoring canvas.
	Y float64 `json:"y" api:"required"`
	paramObj
}

func (r NodePositionParam) MarshalJSON() (data []byte, err error) {
	type shadow NodePositionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NodePositionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Observability struct {
	Host        string `json:"host"`
	PromptLabel string `json:"prompt_label"`
	PromptName  string `json:"prompt_name"`
	// Whether to auto-publish the assistant's instructions as a Langfuse prompt.
	//
	// When ENABLED + prompt_name set, every assistant create/update pushes
	// `instructions` to Langfuse via create_prompt and stores the returned version in
	// prompt_version.
	//
	// Any of "enabled", "disabled".
	PromptSync    PromptSyncStatus `json:"prompt_sync"`
	PromptVersion int64            `json:"prompt_version"`
	PublicKeyRef  string           `json:"public_key_ref"`
	SecretKeyRef  string           `json:"secret_key_ref"`
	// Any of "enabled", "disabled".
	Status ObservabilityStatus `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Host          respjson.Field
		PromptLabel   respjson.Field
		PromptName    respjson.Field
		PromptSync    respjson.Field
		PromptVersion respjson.Field
		PublicKeyRef  respjson.Field
		SecretKeyRef  respjson.Field
		Status        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Observability) RawJSON() string { return r.JSON.raw }
func (r *Observability) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ObservabilityReqParam struct {
	Host          param.Opt[string] `json:"host,omitzero"`
	PromptLabel   param.Opt[string] `json:"prompt_label,omitzero"`
	PromptName    param.Opt[string] `json:"prompt_name,omitzero"`
	PromptVersion param.Opt[int64]  `json:"prompt_version,omitzero"`
	PublicKeyRef  param.Opt[string] `json:"public_key_ref,omitzero"`
	SecretKeyRef  param.Opt[string] `json:"secret_key_ref,omitzero"`
	// Whether to auto-publish the assistant's instructions as a Langfuse prompt.
	//
	// When ENABLED + prompt_name set, every assistant create/update pushes
	// `instructions` to Langfuse via create_prompt and stores the returned version in
	// prompt_version.
	//
	// Any of "enabled", "disabled".
	PromptSync PromptSyncStatus `json:"prompt_sync,omitzero"`
	// Any of "enabled", "disabled".
	Status ObservabilityStatus `json:"status,omitzero"`
	paramObj
}

func (r ObservabilityReqParam) MarshalJSON() (data []byte, err error) {
	type shadow ObservabilityReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ObservabilityReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ObservabilityStatus string

const (
	ObservabilityStatusEnabled  ObservabilityStatus = "enabled"
	ObservabilityStatusDisabled ObservabilityStatus = "disabled"
)

// Configuration for post-conversation processing. When enabled, the assistant
// receives one additional LLM turn after the conversation ends, allowing it to
// execute final tool calls such as sending a summary or updating a record via
// webhook or function tools. Integration and MCP server tools are not available
// post-conversation; call-control tools (e.g. hangup, transfer) are also
// unavailable.
type PostConversationSettings struct {
	// Whether post-conversation processing is enabled. When true, the assistant will
	// be invoked after the conversation ends to perform any final tool calls. Defaults
	// to false.
	Enabled bool `json:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PostConversationSettings) RawJSON() string { return r.JSON.raw }
func (r *PostConversationSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for post-conversation processing. When enabled, the assistant
// receives one additional LLM turn after the conversation ends, allowing it to
// execute final tool calls such as sending a summary or updating a record via
// webhook or function tools. Integration and MCP server tools are not available
// post-conversation; call-control tools (e.g. hangup, transfer) are also
// unavailable.
type PostConversationSettingsReqParam struct {
	// Whether post-conversation processing is enabled. When true, the assistant will
	// be invoked after the conversation ends to perform any final tool calls. Defaults
	// to false.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r PostConversationSettingsReqParam) MarshalJSON() (data []byte, err error) {
	type shadow PostConversationSettingsReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PostConversationSettingsReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PrivacySettings struct {
	// If true, conversation history and insights will be stored. If false, they will
	// not be stored. This in‑tool toggle governs solely the retention of conversation
	// history and insights via the AI assistant. It has no effect on any separate
	// recording, transcription, or storage configuration that you have set at the
	// account, number, or application level. All such external settings remain in
	// force regardless of your selection here.
	DataRetention bool `json:"data_retention"`
	// Requires this assistant's conversations to be processed inside your
	// organization's data-locality region, rather than only stored there, on every
	// channel: for web chat, every model call of a turn; for voice, the call's model
	// calls and the Telnyx-hosted speech services it uses; for SMS and WhatsApp, the
	// model calls of each turn (how messages travel through carriers is not covered).
	// Covered processing that cannot be handled in region fails rather than being
	// served elsewhere. Enabling it requires a data-locality region with in-region
	// inference (USA, EU, AUS, UAE; see
	// [Inference regions](https://developers.telnyx.com/docs/inference/models/regions)),
	// models for the assistant, its fallback, and any conversation-flow node that
	// overrides the model that are either Telnyx-hosted or a customer-provided
	// `external_llm` endpoint (third-party model providers are refused), and, when
	// `insight_settings.model` is set, an insight model available in that region; the
	// request is rejected otherwise. A voice call fails when it starts if its STT
	// model or TTS voice is not self-hosted by Telnyx, if the assistant uses a
	// speech-to-speech model, or if the call's media is anchored outside the region.
	// URLs Telnyx is configured to call — an `external_llm` endpoint, webhook tools,
	// Voice API callbacks, or a recording storage destination — are followed as-is:
	// Telnyx cannot verify where a customer-supplied URL processes requests, and
	// keeping those steps in your region is your responsibility. Once enabled, send
	// web chat requests and WebSocket or WebRTC conversations to your region's API
	// hostname: one entering the platform in another region is refused rather than
	// forwarded, because forwarding it would already have moved the content across the
	// border. See
	// [Data residency](https://developers.telnyx.com/docs/inference/data-residency#in-region-processing-for-ai-assistants).
	// Defaults to false.
	InTransitDataLocality bool `json:"in_transit_data_locality"`
	// Controls redaction of personally identifiable information (PII) from the
	// conversation history that is stored for this assistant. `disabled` (default)
	// stores content as-is. `redact` replaces detected PII with `<PII:type/>`
	// placeholders (e.g. `<PII:name/>`, `<PII:phone/>`) as the stored copies are
	// written: message content (user, assistant, and tool-result messages) and
	// tool-call arguments are redacted when written to conversation history, so the
	// stored transcript, its read-back via the history API, and any insights generated
	// from the stored messages contain the placeholders instead of the PII; response
	// bodies returned by webhook tools are redacted too, as stored in the webhook logs
	// — a per-conversation record separate from the transcript. In the Mission Control
	// Portal this field appears as a "PII Redaction" on/off toggle, where Enabled
	// corresponds to `redact`. Redaction runs when the stored copy is written, after
	// the LLM has generated its reply: the live conversation is not redacted, the
	// assistant's tools keep receiving the full (unredacted) values during the call,
	// and the LLM still sees full content in its context window. Call recordings
	// (including any recording layout configured under telephony settings) and the
	// payloads of messages/webhooks delivered during the call are never redacted by
	// this setting. To redact call recordings, use
	// `telephony_settings.recording_settings.redaction`. The set of detected PII types
	// (names, street addresses, phone numbers, email addresses, government identifiers
	// like SSN and driver's license numbers, credit card and bank account numbers, IP
	// addresses, dates of birth, and other identifiers unique to a person) is fixed by
	// Telnyx and cannot be configured or extended per assistant. Redaction applies to
	// voice conversations only. Web chat and SMS/WhatsApp turns build the model's
	// context from the stored history, so they are not redacted: web chat turns (the
	// chat widget's `text-only` mode and the Assistant Chat endpoint) are stored as-is
	// even when this is `redact`, and the insights generated from them keep the
	// original values; assistants with `redact` cannot be used for SMS/WhatsApp
	// messaging (that combination is rejected with a 400 error). Redaction runs only
	// when a message is stored, so enabling it does not redact conversations stored
	// earlier.
	//
	// Any of "disabled", "redact".
	PiiRedaction PrivacySettingsPiiRedaction `json:"pii_redaction"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DataRetention         respjson.Field
		InTransitDataLocality respjson.Field
		PiiRedaction          respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PrivacySettings) RawJSON() string { return r.JSON.raw }
func (r *PrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PrivacySettings to a PrivacySettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PrivacySettingsParam.Overrides()
func (r PrivacySettings) ToParam() PrivacySettingsParam {
	return param.Override[PrivacySettingsParam](json.RawMessage(r.RawJSON()))
}

// Controls redaction of personally identifiable information (PII) from the
// conversation history that is stored for this assistant. `disabled` (default)
// stores content as-is. `redact` replaces detected PII with `<PII:type/>`
// placeholders (e.g. `<PII:name/>`, `<PII:phone/>`) as the stored copies are
// written: message content (user, assistant, and tool-result messages) and
// tool-call arguments are redacted when written to conversation history, so the
// stored transcript, its read-back via the history API, and any insights generated
// from the stored messages contain the placeholders instead of the PII; response
// bodies returned by webhook tools are redacted too, as stored in the webhook logs
// — a per-conversation record separate from the transcript. In the Mission Control
// Portal this field appears as a "PII Redaction" on/off toggle, where Enabled
// corresponds to `redact`. Redaction runs when the stored copy is written, after
// the LLM has generated its reply: the live conversation is not redacted, the
// assistant's tools keep receiving the full (unredacted) values during the call,
// and the LLM still sees full content in its context window. Call recordings
// (including any recording layout configured under telephony settings) and the
// payloads of messages/webhooks delivered during the call are never redacted by
// this setting. To redact call recordings, use
// `telephony_settings.recording_settings.redaction`. The set of detected PII types
// (names, street addresses, phone numbers, email addresses, government identifiers
// like SSN and driver's license numbers, credit card and bank account numbers, IP
// addresses, dates of birth, and other identifiers unique to a person) is fixed by
// Telnyx and cannot be configured or extended per assistant. Redaction applies to
// voice conversations only. Web chat and SMS/WhatsApp turns build the model's
// context from the stored history, so they are not redacted: web chat turns (the
// chat widget's `text-only` mode and the Assistant Chat endpoint) are stored as-is
// even when this is `redact`, and the insights generated from them keep the
// original values; assistants with `redact` cannot be used for SMS/WhatsApp
// messaging (that combination is rejected with a 400 error). Redaction runs only
// when a message is stored, so enabling it does not redact conversations stored
// earlier.
type PrivacySettingsPiiRedaction string

const (
	PrivacySettingsPiiRedactionDisabled PrivacySettingsPiiRedaction = "disabled"
	PrivacySettingsPiiRedactionRedact   PrivacySettingsPiiRedaction = "redact"
)

type PrivacySettingsParam struct {
	// If true, conversation history and insights will be stored. If false, they will
	// not be stored. This in‑tool toggle governs solely the retention of conversation
	// history and insights via the AI assistant. It has no effect on any separate
	// recording, transcription, or storage configuration that you have set at the
	// account, number, or application level. All such external settings remain in
	// force regardless of your selection here.
	DataRetention param.Opt[bool] `json:"data_retention,omitzero"`
	// Requires this assistant's conversations to be processed inside your
	// organization's data-locality region, rather than only stored there, on every
	// channel: for web chat, every model call of a turn; for voice, the call's model
	// calls and the Telnyx-hosted speech services it uses; for SMS and WhatsApp, the
	// model calls of each turn (how messages travel through carriers is not covered).
	// Covered processing that cannot be handled in region fails rather than being
	// served elsewhere. Enabling it requires a data-locality region with in-region
	// inference (USA, EU, AUS, UAE; see
	// [Inference regions](https://developers.telnyx.com/docs/inference/models/regions)),
	// models for the assistant, its fallback, and any conversation-flow node that
	// overrides the model that are either Telnyx-hosted or a customer-provided
	// `external_llm` endpoint (third-party model providers are refused), and, when
	// `insight_settings.model` is set, an insight model available in that region; the
	// request is rejected otherwise. A voice call fails when it starts if its STT
	// model or TTS voice is not self-hosted by Telnyx, if the assistant uses a
	// speech-to-speech model, or if the call's media is anchored outside the region.
	// URLs Telnyx is configured to call — an `external_llm` endpoint, webhook tools,
	// Voice API callbacks, or a recording storage destination — are followed as-is:
	// Telnyx cannot verify where a customer-supplied URL processes requests, and
	// keeping those steps in your region is your responsibility. Once enabled, send
	// web chat requests and WebSocket or WebRTC conversations to your region's API
	// hostname: one entering the platform in another region is refused rather than
	// forwarded, because forwarding it would already have moved the content across the
	// border. See
	// [Data residency](https://developers.telnyx.com/docs/inference/data-residency#in-region-processing-for-ai-assistants).
	// Defaults to false.
	InTransitDataLocality param.Opt[bool] `json:"in_transit_data_locality,omitzero"`
	// Controls redaction of personally identifiable information (PII) from the
	// conversation history that is stored for this assistant. `disabled` (default)
	// stores content as-is. `redact` replaces detected PII with `<PII:type/>`
	// placeholders (e.g. `<PII:name/>`, `<PII:phone/>`) as the stored copies are
	// written: message content (user, assistant, and tool-result messages) and
	// tool-call arguments are redacted when written to conversation history, so the
	// stored transcript, its read-back via the history API, and any insights generated
	// from the stored messages contain the placeholders instead of the PII; response
	// bodies returned by webhook tools are redacted too, as stored in the webhook logs
	// — a per-conversation record separate from the transcript. In the Mission Control
	// Portal this field appears as a "PII Redaction" on/off toggle, where Enabled
	// corresponds to `redact`. Redaction runs when the stored copy is written, after
	// the LLM has generated its reply: the live conversation is not redacted, the
	// assistant's tools keep receiving the full (unredacted) values during the call,
	// and the LLM still sees full content in its context window. Call recordings
	// (including any recording layout configured under telephony settings) and the
	// payloads of messages/webhooks delivered during the call are never redacted by
	// this setting. To redact call recordings, use
	// `telephony_settings.recording_settings.redaction`. The set of detected PII types
	// (names, street addresses, phone numbers, email addresses, government identifiers
	// like SSN and driver's license numbers, credit card and bank account numbers, IP
	// addresses, dates of birth, and other identifiers unique to a person) is fixed by
	// Telnyx and cannot be configured or extended per assistant. Redaction applies to
	// voice conversations only. Web chat and SMS/WhatsApp turns build the model's
	// context from the stored history, so they are not redacted: web chat turns (the
	// chat widget's `text-only` mode and the Assistant Chat endpoint) are stored as-is
	// even when this is `redact`, and the insights generated from them keep the
	// original values; assistants with `redact` cannot be used for SMS/WhatsApp
	// messaging (that combination is rejected with a 400 error). Redaction runs only
	// when a message is stored, so enabling it does not redact conversations stored
	// earlier.
	//
	// Any of "disabled", "redact".
	PiiRedaction PrivacySettingsPiiRedaction `json:"pii_redaction,omitzero"`
	paramObj
}

func (r PrivacySettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow PrivacySettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PrivacySettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether to auto-publish the assistant's instructions as a Langfuse prompt.
//
// When ENABLED + prompt_name set, every assistant create/update pushes
// `instructions` to Langfuse via create_prompt and stores the returned version in
// prompt_version.
type PromptSyncStatus string

const (
	PromptSyncStatusEnabled  PromptSyncStatus = "enabled"
	PromptSyncStatusDisabled PromptSyncStatus = "disabled"
)

type RetrievalTool struct {
	Retrieval BucketIDs `json:"retrieval" api:"required"`
	// Any of "retrieval".
	Type RetrievalToolType `json:"type" api:"required"`
	// Whether this tool comes from the shared Tools Library. Responses merge shared
	// tools into `tools` with `shared: true`; inline tools carry `shared: false`.
	// Read-only: set by the server, not accepted in requests. When updating an
	// assistant, omit `shared: true` tools from the request `tools` array and manage
	// them through `tool_ids` instead — re-sending their definitions creates an inline
	// duplicate (rejected with error code 10015 when the type allows only one instance
	// per assistant).
	Shared bool `json:"shared"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Retrieval   respjson.Field
		Type        respjson.Field
		Shared      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RetrievalTool) RawJSON() string { return r.JSON.raw }
func (r *RetrievalTool) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RetrievalTool to a RetrievalToolParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RetrievalToolParam.Overrides()
func (r RetrievalTool) ToParam() RetrievalToolParam {
	return param.Override[RetrievalToolParam](json.RawMessage(r.RawJSON()))
}

type RetrievalToolType string

const (
	RetrievalToolTypeRetrieval RetrievalToolType = "retrieval"
)

// The properties Retrieval, Type are required.
type RetrievalToolParam struct {
	Retrieval BucketIDsParam `json:"retrieval,omitzero" api:"required"`
	// Any of "retrieval".
	Type RetrievalToolType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RetrievalToolParam) MarshalJSON() (data []byte, err error) {
	type shadow RetrievalToolParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RetrievalToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A standalone scripted-message step in a flow, as returned by the API.
type SpeakNode struct {
	// Caller-supplied unique identifier for this node within the flow.
	ID string `json:"id" api:"required"`
	// Message delivered to the user verbatim when the flow reaches this node. No LLM
	// turn — the text is spoken/sent exactly as written. `{{variable}}` placeholders
	// are interpolated from the conversation's dynamic variables; an unresolved
	// placeholder renders as an empty string. After delivering, the flow routes via
	// the node's outgoing `llm` / `expression` edges (commonly a single unconditional
	// edge).
	Message string `json:"message" api:"required"`
	// Optional human-readable label, displayed in authoring UIs.
	Name string `json:"name"`
	// Optional canvas coordinates used by authoring UIs to lay out the graph. Ignored
	// by the runtime; round-trips so frontends can persist graph layout across
	// reloads.
	Position NodePosition `json:"position"`
	// Node kind discriminator. Always `speak` for a speak node.
	//
	// Any of "speak".
	Type SpeakNodeType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Message     respjson.Field
		Name        respjson.Field
		Position    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpeakNode) RawJSON() string { return r.JSON.raw }
func (r *SpeakNode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Node kind discriminator. Always `speak` for a speak node.
type SpeakNodeType string

const (
	SpeakNodeTypeSpeak SpeakNodeType = "speak"
)

// A standalone scripted-message step in a flow, as supplied by clients.
//
// Unlike a prompt node, a speak node has no instructions or model — it isn't an
// LLM turn. Reaching it delivers `message` to the user verbatim (with
// `{{variable}}` interpolation), then routes via outgoing `llm` / `expression`
// edges.
//
// The properties ID, Message are required.
type SpeakNodeReqParam struct {
	// Caller-supplied unique identifier for this node within the flow.
	ID string `json:"id" api:"required"`
	// Message delivered to the user verbatim when the flow reaches this node. No LLM
	// turn — the text is spoken/sent exactly as written. `{{variable}}` placeholders
	// are interpolated from the conversation's dynamic variables; an unresolved
	// placeholder renders as an empty string. After delivering, the flow routes via
	// the node's outgoing `llm` / `expression` edges (commonly a single unconditional
	// edge).
	Message string `json:"message" api:"required"`
	// Optional human-readable label, displayed in authoring UIs.
	Name param.Opt[string] `json:"name,omitzero"`
	// Optional canvas coordinates used by authoring UIs to lay out the graph. Ignored
	// by the runtime; round-trips so frontends can persist graph layout across
	// reloads.
	Position NodePositionParam `json:"position,omitzero"`
	// Node kind discriminator. Always `speak` for a speak node.
	//
	// Any of "speak".
	Type SpeakNodeReqType `json:"type,omitzero"`
	paramObj
}

func (r SpeakNodeReqParam) MarshalJSON() (data []byte, err error) {
	type shadow SpeakNodeReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpeakNodeReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Node kind discriminator. Always `speak` for a speak node.
type SpeakNodeReqType string

const (
	SpeakNodeReqTypeSpeak SpeakNodeReqType = "speak"
)

// Controls when the assistant starts speaking after the user stops. These
// thresholds primarily apply to non turn-taking transcription models. For
// turn-taking models like `deepgram/flux`, end-of-turn detection is driven by the
// transcription end-of-turn settings under `transcription.settings` instead.
//
// Sending any `start_speaking_plan` object — an empty `{}` included (the stored
// config fills in field defaults) — engages per-turn transcript matching: on each
// turn the transcript tail is evaluated against the configured
// `transcription_endpointing_plan` tiers, and the wait is set to the matching
// tier's seconds. When the transcript ends without terminal punctuation or a
// number and `transcription_endpointing_plan` is set, its
// `on_no_punctuation_seconds` tier applies. Only when no tier matches
// (`transcription_endpointing_plan` unset or null) does the wait stay on
// `wait_seconds`. Setting `start_speaking_plan` to `null` (or omitting it) turns
// per-turn matching off entirely, and the assistant starts speaking as soon as
// silence is detected.
type StartSpeakingPlan struct {
	// Endpointing thresholds used to decide when the user has finished speaking.
	// Applies to non turn-taking transcription models. For `deepgram/flux`, use
	// `transcription.settings.eot_threshold` / `eot_timeout_ms` /
	// `eager_eot_threshold`. Evaluated per turn, on each caller transcript, only while
	// `start_speaking_plan` is present: the tier whose suffix matches the transcript
	// tail is applied (a transcript with no terminal punctuation or number falls
	// through to `on_no_punctuation_seconds`); with no tiers configured (or a null
	// nested plan), the per-turn wait stays on `start_speaking_plan.wait_seconds`.
	TranscriptionEndpointingPlan TranscriptionEndpointingPlan `json:"transcription_endpointing_plan" api:"nullable"`
	// Wait used when per-turn endpointing does not select a tier. While the plan is
	// present this applies on every turn without a matching tier (including when
	// `transcription_endpointing_plan` is unset); a matching tier replaces it for that
	// turn, and a tier may be shorter or longer than this value.
	WaitSeconds float64 `json:"wait_seconds"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TranscriptionEndpointingPlan respjson.Field
		WaitSeconds                  respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r StartSpeakingPlan) RawJSON() string { return r.JSON.raw }
func (r *StartSpeakingPlan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this StartSpeakingPlan to a StartSpeakingPlanParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// StartSpeakingPlanParam.Overrides()
func (r StartSpeakingPlan) ToParam() StartSpeakingPlanParam {
	return param.Override[StartSpeakingPlanParam](json.RawMessage(r.RawJSON()))
}

// Controls when the assistant starts speaking after the user stops. These
// thresholds primarily apply to non turn-taking transcription models. For
// turn-taking models like `deepgram/flux`, end-of-turn detection is driven by the
// transcription end-of-turn settings under `transcription.settings` instead.
//
// Sending any `start_speaking_plan` object — an empty `{}` included (the stored
// config fills in field defaults) — engages per-turn transcript matching: on each
// turn the transcript tail is evaluated against the configured
// `transcription_endpointing_plan` tiers, and the wait is set to the matching
// tier's seconds. When the transcript ends without terminal punctuation or a
// number and `transcription_endpointing_plan` is set, its
// `on_no_punctuation_seconds` tier applies. Only when no tier matches
// (`transcription_endpointing_plan` unset or null) does the wait stay on
// `wait_seconds`. Setting `start_speaking_plan` to `null` (or omitting it) turns
// per-turn matching off entirely, and the assistant starts speaking as soon as
// silence is detected.
type StartSpeakingPlanParam struct {
	// Wait used when per-turn endpointing does not select a tier. While the plan is
	// present this applies on every turn without a matching tier (including when
	// `transcription_endpointing_plan` is unset); a matching tier replaces it for that
	// turn, and a tier may be shorter or longer than this value.
	WaitSeconds param.Opt[float64] `json:"wait_seconds,omitzero"`
	// Endpointing thresholds used to decide when the user has finished speaking.
	// Applies to non turn-taking transcription models. For `deepgram/flux`, use
	// `transcription.settings.eot_threshold` / `eot_timeout_ms` /
	// `eager_eot_threshold`. Evaluated per turn, on each caller transcript, only while
	// `start_speaking_plan` is present: the tier whose suffix matches the transcript
	// tail is applied (a transcript with no terminal punctuation or number falls
	// through to `on_no_punctuation_seconds`); with no tiers configured (or a null
	// nested plan), the per-turn wait stays on `start_speaking_plan.wait_seconds`.
	TranscriptionEndpointingPlan TranscriptionEndpointingPlanParam `json:"transcription_endpointing_plan,omitzero"`
	paramObj
}

func (r StartSpeakingPlanParam) MarshalJSON() (data []byte, err error) {
	type shadow StartSpeakingPlanParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StartSpeakingPlanParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TelephonySettings struct {
	// When enabled, the `messages` array of the `call.conversation.ended` webhook
	// contains the full conversation history in order: user and assistant turns,
	// assistant tool calls (`tool_calls`), tool results (`role: tool` with
	// `tool_call_id`), and informational `system` and `developer` entries. The
	// assistant's instructions are never included. When disabled, `messages` contains
	// only user and assistant text turns.
	ConversationEndedFullHistory bool `json:"conversation_ended_full_history"`
	// Default Texml App used for voice calls with your assistant. This will be created
	// automatically on assistant creation.
	DefaultTexmlAppID string `json:"default_texml_app_id"`
	// Disable inbound DTMF for the entire call. Must be set to true if a 'pay' tool is
	// configured anywhere on the assistant — on the main tool array or on any workflow
	// node — enforced at write time.
	DisableDtmf bool `json:"disable_dtmf"`
	// Destination number or SIP URI to transfer the caller to when the AI conversation
	// ends abnormally, for example because of an assistant-side error, so the caller
	// is not left in dead air. This only fires for abnormal ends: it does not fire
	// when the conversation ends on purpose (the caller hung up, the assistant
	// completed normally, the caller hung up after a relay handoff, or voicemail was
	// detected), and it does not fire when the assistant already transferred or
	// bridged the call.
	FallbackDestination string `json:"fallback_destination"`
	// Milliseconds to wait after an inbound call is answered before the assistant
	// starts and speaks its greeting. Increase it if the beginning of the greeting is
	// cut off on some connections (for example, WebRTC calls). When unset (`null`),
	// the platform default of 250 ms is used. Set to `0` to start without a delay.
	// Maximum 2000.
	GreetingDelayMs int64 `json:"greeting_delay_ms" api:"nullable"`
	// The noise suppression engine to use. 'aicoustics' is STT-optimized and
	// recommended for AI assistants (configure through noise_suppression_config). Use
	// 'disabled' to turn off noise suppression.
	//
	// Any of "aicoustics", "krisp", "deepfilternet", "disabled".
	NoiseSuppression TelephonySettingsNoiseSuppression `json:"noise_suppression"`
	// Configuration for noise suppression. Applicable fields depend on the engine:
	// 'attenuation_limit' and 'mode' only when noise_suppression is 'deepfilternet';
	// 'family', 'size' and 'enhancement_level' only when noise_suppression is
	// 'aicoustics'.
	NoiseSuppressionConfig TelephonySettingsNoiseSuppressionConfig `json:"noise_suppression_config"`
	// Configuration for call recording format and channel settings.
	RecordingSettings TelephonySettingsRecordingSettings `json:"recording_settings"`
	// Whether the assistant sends a
	// [`call.conversation.messages_added`](/api-reference/callbacks/call-conversation-messages-added)
	// webhook carrying only the messages added since the previous one, once per
	// conversation turn. A lighter alternative to `send_message_history_updates`,
	// which sends the full history each time. On TeXML the event is delivered as a
	// callback with `CallStatus=conversation_messages_added` to the
	// `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's
	// `StatusCallback` and every `StatusCallbacks` URL. Only sent when the assistant's
	// data retention is enabled: the messages are reported as they are stored.
	SendConversationMessageEvents bool `json:"send_conversation_message_events"`
	// Whether the assistant sends a `call.ai_gather.message_history_updated` webhook
	// with the full message history every time the conversation history changes. Leave
	// unset to inherit the `send_message_history_updates` value from the
	// `ai_assistant_start` or `gather_using_ai` command that started the conversation.
	// Setting it here is authoritative: `true` turns the webhooks on even when the
	// start command did not request them, and `false` turns them off even when it did.
	// Messages exchanged during a private warm transfer acceptance phase are never
	// included. On TeXML the update is delivered as a callback with
	// `CallStatus=message_history_updated` and the history in `MessageHistory`, to the
	// `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's
	// `StatusCallback` and every `StatusCallbacks` URL.
	SendMessageHistoryUpdates bool `json:"send_message_history_updates"`
	// When enabled, allows users to interact with your AI assistant directly from your
	// website without requiring authentication. This is required for FE widgets that
	// work with assistants that have telephony enabled.
	SupportsUnauthenticatedWebCalls bool `json:"supports_unauthenticated_web_calls"`
	// Maximum duration in seconds for the AI assistant to participate on the call.
	// When this limit is reached the assistant will be stopped. Stopping the assistant
	// does not itself hang up the call, and what happens next depends on how the
	// assistant is running. On Call Control (ai_assistant_start) the call leg stays
	// connected and continues to be billed until it is hung up (for example with the
	// Hangup call command) or until the call ends for another reason. On TeXML, the
	// assistant's `<Connect><AIAssistant>` instruction ends; in the default TeXML
	// setup for assistants no instructions follow it, so the call is hung up. Your
	// application receives a call.conversation.ended webhook when the assistant stops.
	// This limit does not apply to portions of a call without an active assistant (for
	// instance, a call transferred to a human representative).
	TimeLimitSecs int64 `json:"time_limit_secs"`
	// Duration in seconds of end user silence before the assistant checks in on the
	// user. When this limit is reached the assistant will prompt the user to respond.
	// This is distinct from user_idle_timeout_secs which stops the assistant entirely.
	UserIdleReplySecs int64 `json:"user_idle_reply_secs"`
	// Maximum duration in seconds of end user silence on the call. When this limit is
	// reached the assistant will be stopped. Stopping the assistant does not itself
	// hang up the call, and what happens next depends on how the assistant is running.
	// On Call Control (ai_assistant_start) the call leg stays connected and continues
	// to be billed until it is hung up (for example with the Hangup call command) or
	// until the call ends for another reason. On TeXML, the assistant's
	// `<Connect><AIAssistant>` instruction ends; in the default TeXML setup for
	// assistants no instructions follow it, so the call is hung up. Your application
	// receives a call.conversation.ended webhook when the assistant stops. This limit
	// does not apply to portions of a call without an active assistant (for instance,
	// a call transferred to a human representative).
	UserIdleTimeoutSecs int64 `json:"user_idle_timeout_secs"`
	// Configuration for voicemail detection (AMD - Answering Machine Detection) on
	// outgoing calls. These settings only apply if AMD is enabled on the Dial command.
	// See
	// [TeXML Dial documentation](https://developers.telnyx.com/api-reference/texml-rest-commands/initiate-an-outbound-call)
	// for enabling AMD. Recommended settings: MachineDetection=Enable, AsyncAmd=true,
	// DetectionMode=Premium.
	VoicemailDetection TelephonySettingsVoicemailDetection `json:"voicemail_detection"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationEndedFullHistory    respjson.Field
		DefaultTexmlAppID               respjson.Field
		DisableDtmf                     respjson.Field
		FallbackDestination             respjson.Field
		GreetingDelayMs                 respjson.Field
		NoiseSuppression                respjson.Field
		NoiseSuppressionConfig          respjson.Field
		RecordingSettings               respjson.Field
		SendConversationMessageEvents   respjson.Field
		SendMessageHistoryUpdates       respjson.Field
		SupportsUnauthenticatedWebCalls respjson.Field
		TimeLimitSecs                   respjson.Field
		UserIdleReplySecs               respjson.Field
		UserIdleTimeoutSecs             respjson.Field
		VoicemailDetection              respjson.Field
		ExtraFields                     map[string]respjson.Field
		raw                             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelephonySettings) RawJSON() string { return r.JSON.raw }
func (r *TelephonySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TelephonySettings to a TelephonySettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TelephonySettingsParam.Overrides()
func (r TelephonySettings) ToParam() TelephonySettingsParam {
	return param.Override[TelephonySettingsParam](json.RawMessage(r.RawJSON()))
}

// The noise suppression engine to use. 'aicoustics' is STT-optimized and
// recommended for AI assistants (configure through noise_suppression_config). Use
// 'disabled' to turn off noise suppression.
type TelephonySettingsNoiseSuppression string

const (
	TelephonySettingsNoiseSuppressionAicoustics    TelephonySettingsNoiseSuppression = "aicoustics"
	TelephonySettingsNoiseSuppressionKrisp         TelephonySettingsNoiseSuppression = "krisp"
	TelephonySettingsNoiseSuppressionDeepfilternet TelephonySettingsNoiseSuppression = "deepfilternet"
	TelephonySettingsNoiseSuppressionDisabled      TelephonySettingsNoiseSuppression = "disabled"
)

// Configuration for noise suppression. Applicable fields depend on the engine:
// 'attenuation_limit' and 'mode' only when noise_suppression is 'deepfilternet';
// 'family', 'size' and 'enhancement_level' only when noise_suppression is
// 'aicoustics'.
type TelephonySettingsNoiseSuppressionConfig struct {
	// Attenuation limit for noise suppression. Range: 0-100. Only applicable when
	// noise_suppression is 'deepfilternet'.
	AttenuationLimit int64 `json:"attenuation_limit"`
	// AiCoustics enhancement intensity. Range: 0-1. Only applicable when
	// noise_suppression is 'aicoustics'.
	EnhancementLevel float64 `json:"enhancement_level"`
	// AiCoustics model family optimized for Voice AI and STT. Only applicable when
	// noise_suppression is 'aicoustics'.
	//
	// Any of "quail".
	Family string `json:"family"`
	// Mode for noise suppression configuration. Only applicable when noise_suppression
	// is 'deepfilternet'.
	//
	// Any of "advanced".
	Mode string `json:"mode"`
	// AiCoustics model size. 'vf' tracks the latest model release; 'vf_2_0_l' is
	// pinned to version 2.0 for consistent, predictable behavior. Only applicable when
	// noise_suppression is 'aicoustics'.
	//
	// Any of "vf", "vf_2_0_l".
	Size string `json:"size"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AttenuationLimit respjson.Field
		EnhancementLevel respjson.Field
		Family           respjson.Field
		Mode             respjson.Field
		Size             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelephonySettingsNoiseSuppressionConfig) RawJSON() string { return r.JSON.raw }
func (r *TelephonySettingsNoiseSuppressionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for call recording format and channel settings.
type TelephonySettingsRecordingSettings struct {
	// The number of channels for the recording. 'single' for mono, 'dual' for stereo.
	//
	// Any of "single", "dual".
	Channels string `json:"channels"`
	// Whether call recording is enabled. When set to false, calls will not be recorded
	// regardless of other recording configuration.
	Enabled bool `json:"enabled"`
	// The format of the recording file.
	//
	// Any of "wav", "mp3".
	Format string `json:"format"`
	// Silences spoken details of the given kinds in the call recording: `pci` (card
	// number, expiry date, security code), `pii` (personal details such as names,
	// phone numbers, addresses and other identifying numbers) and `phi` (health
	// details such as medications, doses and conditions). An empty list (the default)
	// records without redaction. Redaction works on English speech only.
	//
	// Any of "pci", "pii", "phi".
	Redaction []string `json:"redaction"`
	// When enabled, the call recording will stop when the conversation ends (for
	// example, when the assistant hangs up or the call is transferred). When disabled,
	// recording continues until the call itself ends.
	StopOnConversationEnd bool `json:"stop_on_conversation_end"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels              respjson.Field
		Enabled               respjson.Field
		Format                respjson.Field
		Redaction             respjson.Field
		StopOnConversationEnd respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelephonySettingsRecordingSettings) RawJSON() string { return r.JSON.raw }
func (r *TelephonySettingsRecordingSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for voicemail detection (AMD - Answering Machine Detection) on
// outgoing calls. These settings only apply if AMD is enabled on the Dial command.
// See
// [TeXML Dial documentation](https://developers.telnyx.com/api-reference/texml-rest-commands/initiate-an-outbound-call)
// for enabling AMD. Recommended settings: MachineDetection=Enable, AsyncAmd=true,
// DetectionMode=Premium.
type TelephonySettingsVoicemailDetection struct {
	// Action to take when voicemail is detected.
	OnVoicemailDetected TelephonySettingsVoicemailDetectionOnVoicemailDetected `json:"on_voicemail_detected"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OnVoicemailDetected respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelephonySettingsVoicemailDetection) RawJSON() string { return r.JSON.raw }
func (r *TelephonySettingsVoicemailDetection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Action to take when voicemail is detected.
type TelephonySettingsVoicemailDetectionOnVoicemailDetected struct {
	// The action to take when voicemail is detected.
	//
	// Any of "stop_assistant", "leave_message_and_stop_assistant",
	// "continue_assistant".
	Action string `json:"action"`
	// Configuration for the voicemail message to leave. Only applicable when action is
	// 'leave_message_and_stop_assistant'.
	VoicemailMessage TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessage `json:"voicemail_message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action           respjson.Field
		VoicemailMessage respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelephonySettingsVoicemailDetectionOnVoicemailDetected) RawJSON() string { return r.JSON.raw }
func (r *TelephonySettingsVoicemailDetectionOnVoicemailDetected) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for the voicemail message to leave. Only applicable when action is
// 'leave_message_and_stop_assistant'.
type TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessage struct {
	// The specific message to leave as voicemail. Only applicable when type is
	// 'message'.
	Message string `json:"message"`
	// The prompt to use for generating the voicemail message. Only applicable when
	// type is 'prompt'.
	Prompt string `json:"prompt"`
	// The type of voicemail message. Use 'prompt' to have the assistant generate a
	// message based on a prompt, or 'message' to leave a specific message.
	//
	// Any of "prompt", "message".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Prompt      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TelephonySettingsParam struct {
	// Milliseconds to wait after an inbound call is answered before the assistant
	// starts and speaks its greeting. Increase it if the beginning of the greeting is
	// cut off on some connections (for example, WebRTC calls). When unset (`null`),
	// the platform default of 250 ms is used. Set to `0` to start without a delay.
	// Maximum 2000.
	GreetingDelayMs param.Opt[int64] `json:"greeting_delay_ms,omitzero"`
	// When enabled, the `messages` array of the `call.conversation.ended` webhook
	// contains the full conversation history in order: user and assistant turns,
	// assistant tool calls (`tool_calls`), tool results (`role: tool` with
	// `tool_call_id`), and informational `system` and `developer` entries. The
	// assistant's instructions are never included. When disabled, `messages` contains
	// only user and assistant text turns.
	ConversationEndedFullHistory param.Opt[bool] `json:"conversation_ended_full_history,omitzero"`
	// Default Texml App used for voice calls with your assistant. This will be created
	// automatically on assistant creation.
	DefaultTexmlAppID param.Opt[string] `json:"default_texml_app_id,omitzero"`
	// Disable inbound DTMF for the entire call. Must be set to true if a 'pay' tool is
	// configured anywhere on the assistant — on the main tool array or on any workflow
	// node — enforced at write time.
	DisableDtmf param.Opt[bool] `json:"disable_dtmf,omitzero"`
	// Destination number or SIP URI to transfer the caller to when the AI conversation
	// ends abnormally, for example because of an assistant-side error, so the caller
	// is not left in dead air. This only fires for abnormal ends: it does not fire
	// when the conversation ends on purpose (the caller hung up, the assistant
	// completed normally, the caller hung up after a relay handoff, or voicemail was
	// detected), and it does not fire when the assistant already transferred or
	// bridged the call.
	FallbackDestination param.Opt[string] `json:"fallback_destination,omitzero"`
	// Whether the assistant sends a
	// [`call.conversation.messages_added`](/api-reference/callbacks/call-conversation-messages-added)
	// webhook carrying only the messages added since the previous one, once per
	// conversation turn. A lighter alternative to `send_message_history_updates`,
	// which sends the full history each time. On TeXML the event is delivered as a
	// callback with `CallStatus=conversation_messages_added` to the
	// `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's
	// `StatusCallback` and every `StatusCallbacks` URL. Only sent when the assistant's
	// data retention is enabled: the messages are reported as they are stored.
	SendConversationMessageEvents param.Opt[bool] `json:"send_conversation_message_events,omitzero"`
	// Whether the assistant sends a `call.ai_gather.message_history_updated` webhook
	// with the full message history every time the conversation history changes. Leave
	// unset to inherit the `send_message_history_updates` value from the
	// `ai_assistant_start` or `gather_using_ai` command that started the conversation.
	// Setting it here is authoritative: `true` turns the webhooks on even when the
	// start command did not request them, and `false` turns them off even when it did.
	// Messages exchanged during a private warm transfer acceptance phase are never
	// included. On TeXML the update is delivered as a callback with
	// `CallStatus=message_history_updated` and the history in `MessageHistory`, to the
	// `conversationMessagesCallback` URL of `<AIAssistant>`, otherwise to the call's
	// `StatusCallback` and every `StatusCallbacks` URL.
	SendMessageHistoryUpdates param.Opt[bool] `json:"send_message_history_updates,omitzero"`
	// When enabled, allows users to interact with your AI assistant directly from your
	// website without requiring authentication. This is required for FE widgets that
	// work with assistants that have telephony enabled.
	SupportsUnauthenticatedWebCalls param.Opt[bool] `json:"supports_unauthenticated_web_calls,omitzero"`
	// Maximum duration in seconds for the AI assistant to participate on the call.
	// When this limit is reached the assistant will be stopped. Stopping the assistant
	// does not itself hang up the call, and what happens next depends on how the
	// assistant is running. On Call Control (ai_assistant_start) the call leg stays
	// connected and continues to be billed until it is hung up (for example with the
	// Hangup call command) or until the call ends for another reason. On TeXML, the
	// assistant's `<Connect><AIAssistant>` instruction ends; in the default TeXML
	// setup for assistants no instructions follow it, so the call is hung up. Your
	// application receives a call.conversation.ended webhook when the assistant stops.
	// This limit does not apply to portions of a call without an active assistant (for
	// instance, a call transferred to a human representative).
	TimeLimitSecs param.Opt[int64] `json:"time_limit_secs,omitzero"`
	// Duration in seconds of end user silence before the assistant checks in on the
	// user. When this limit is reached the assistant will prompt the user to respond.
	// This is distinct from user_idle_timeout_secs which stops the assistant entirely.
	UserIdleReplySecs param.Opt[int64] `json:"user_idle_reply_secs,omitzero"`
	// Maximum duration in seconds of end user silence on the call. When this limit is
	// reached the assistant will be stopped. Stopping the assistant does not itself
	// hang up the call, and what happens next depends on how the assistant is running.
	// On Call Control (ai_assistant_start) the call leg stays connected and continues
	// to be billed until it is hung up (for example with the Hangup call command) or
	// until the call ends for another reason. On TeXML, the assistant's
	// `<Connect><AIAssistant>` instruction ends; in the default TeXML setup for
	// assistants no instructions follow it, so the call is hung up. Your application
	// receives a call.conversation.ended webhook when the assistant stops. This limit
	// does not apply to portions of a call without an active assistant (for instance,
	// a call transferred to a human representative).
	UserIdleTimeoutSecs param.Opt[int64] `json:"user_idle_timeout_secs,omitzero"`
	// The noise suppression engine to use. 'aicoustics' is STT-optimized and
	// recommended for AI assistants (configure through noise_suppression_config). Use
	// 'disabled' to turn off noise suppression.
	//
	// Any of "aicoustics", "krisp", "deepfilternet", "disabled".
	NoiseSuppression TelephonySettingsNoiseSuppression `json:"noise_suppression,omitzero"`
	// Configuration for noise suppression. Applicable fields depend on the engine:
	// 'attenuation_limit' and 'mode' only when noise_suppression is 'deepfilternet';
	// 'family', 'size' and 'enhancement_level' only when noise_suppression is
	// 'aicoustics'.
	NoiseSuppressionConfig TelephonySettingsNoiseSuppressionConfigParam `json:"noise_suppression_config,omitzero"`
	// Configuration for call recording format and channel settings.
	RecordingSettings TelephonySettingsRecordingSettingsParam `json:"recording_settings,omitzero"`
	// Configuration for voicemail detection (AMD - Answering Machine Detection) on
	// outgoing calls. These settings only apply if AMD is enabled on the Dial command.
	// See
	// [TeXML Dial documentation](https://developers.telnyx.com/api-reference/texml-rest-commands/initiate-an-outbound-call)
	// for enabling AMD. Recommended settings: MachineDetection=Enable, AsyncAmd=true,
	// DetectionMode=Premium.
	VoicemailDetection TelephonySettingsVoicemailDetectionParam `json:"voicemail_detection,omitzero"`
	paramObj
}

func (r TelephonySettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow TelephonySettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelephonySettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for noise suppression. Applicable fields depend on the engine:
// 'attenuation_limit' and 'mode' only when noise_suppression is 'deepfilternet';
// 'family', 'size' and 'enhancement_level' only when noise_suppression is
// 'aicoustics'.
type TelephonySettingsNoiseSuppressionConfigParam struct {
	// Attenuation limit for noise suppression. Range: 0-100. Only applicable when
	// noise_suppression is 'deepfilternet'.
	AttenuationLimit param.Opt[int64] `json:"attenuation_limit,omitzero"`
	// AiCoustics enhancement intensity. Range: 0-1. Only applicable when
	// noise_suppression is 'aicoustics'.
	EnhancementLevel param.Opt[float64] `json:"enhancement_level,omitzero"`
	// AiCoustics model family optimized for Voice AI and STT. Only applicable when
	// noise_suppression is 'aicoustics'.
	//
	// Any of "quail".
	Family string `json:"family,omitzero"`
	// Mode for noise suppression configuration. Only applicable when noise_suppression
	// is 'deepfilternet'.
	//
	// Any of "advanced".
	Mode string `json:"mode,omitzero"`
	// AiCoustics model size. 'vf' tracks the latest model release; 'vf_2_0_l' is
	// pinned to version 2.0 for consistent, predictable behavior. Only applicable when
	// noise_suppression is 'aicoustics'.
	//
	// Any of "vf", "vf_2_0_l".
	Size string `json:"size,omitzero"`
	paramObj
}

func (r TelephonySettingsNoiseSuppressionConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TelephonySettingsNoiseSuppressionConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelephonySettingsNoiseSuppressionConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TelephonySettingsNoiseSuppressionConfigParam](
		"family", "quail",
	)
	apijson.RegisterFieldValidator[TelephonySettingsNoiseSuppressionConfigParam](
		"mode", "advanced",
	)
	apijson.RegisterFieldValidator[TelephonySettingsNoiseSuppressionConfigParam](
		"size", "vf", "vf_2_0_l",
	)
}

// Configuration for call recording format and channel settings.
type TelephonySettingsRecordingSettingsParam struct {
	// Whether call recording is enabled. When set to false, calls will not be recorded
	// regardless of other recording configuration.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// When enabled, the call recording will stop when the conversation ends (for
	// example, when the assistant hangs up or the call is transferred). When disabled,
	// recording continues until the call itself ends.
	StopOnConversationEnd param.Opt[bool] `json:"stop_on_conversation_end,omitzero"`
	// The number of channels for the recording. 'single' for mono, 'dual' for stereo.
	//
	// Any of "single", "dual".
	Channels string `json:"channels,omitzero"`
	// The format of the recording file.
	//
	// Any of "wav", "mp3".
	Format string `json:"format,omitzero"`
	// Silences spoken details of the given kinds in the call recording: `pci` (card
	// number, expiry date, security code), `pii` (personal details such as names,
	// phone numbers, addresses and other identifying numbers) and `phi` (health
	// details such as medications, doses and conditions). An empty list (the default)
	// records without redaction. Redaction works on English speech only.
	//
	// Any of "pci", "pii", "phi".
	Redaction []string `json:"redaction,omitzero"`
	paramObj
}

func (r TelephonySettingsRecordingSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow TelephonySettingsRecordingSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelephonySettingsRecordingSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TelephonySettingsRecordingSettingsParam](
		"channels", "single", "dual",
	)
	apijson.RegisterFieldValidator[TelephonySettingsRecordingSettingsParam](
		"format", "wav", "mp3",
	)
}

// Configuration for voicemail detection (AMD - Answering Machine Detection) on
// outgoing calls. These settings only apply if AMD is enabled on the Dial command.
// See
// [TeXML Dial documentation](https://developers.telnyx.com/api-reference/texml-rest-commands/initiate-an-outbound-call)
// for enabling AMD. Recommended settings: MachineDetection=Enable, AsyncAmd=true,
// DetectionMode=Premium.
type TelephonySettingsVoicemailDetectionParam struct {
	// Action to take when voicemail is detected.
	OnVoicemailDetected TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam `json:"on_voicemail_detected,omitzero"`
	paramObj
}

func (r TelephonySettingsVoicemailDetectionParam) MarshalJSON() (data []byte, err error) {
	type shadow TelephonySettingsVoicemailDetectionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelephonySettingsVoicemailDetectionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Action to take when voicemail is detected.
type TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam struct {
	// The action to take when voicemail is detected.
	//
	// Any of "stop_assistant", "leave_message_and_stop_assistant",
	// "continue_assistant".
	Action string `json:"action,omitzero"`
	// Configuration for the voicemail message to leave. Only applicable when action is
	// 'leave_message_and_stop_assistant'.
	VoicemailMessage TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam `json:"voicemail_message,omitzero"`
	paramObj
}

func (r TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam) MarshalJSON() (data []byte, err error) {
	type shadow TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam](
		"action", "stop_assistant", "leave_message_and_stop_assistant", "continue_assistant",
	)
}

// Configuration for the voicemail message to leave. Only applicable when action is
// 'leave_message_and_stop_assistant'.
type TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam struct {
	// The specific message to leave as voicemail. Only applicable when type is
	// 'message'.
	Message param.Opt[string] `json:"message,omitzero"`
	// The prompt to use for generating the voicemail message. Only applicable when
	// type is 'prompt'.
	Prompt param.Opt[string] `json:"prompt,omitzero"`
	// The type of voicemail message. Use 'prompt' to have the assistant generate a
	// message based on a prompt, or 'message' to leave a specific message.
	//
	// Any of "prompt", "message".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam](
		"type", "prompt", "message",
	)
}

// Configuration for the Telnyx open-source avatar provider. Use a stock avatar or
// an organization-owned custom avatar returned by the Avatars API. Discover the
// available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock;
// follow meta.total_pages to load every page. Set exactly one non-null background
// selector: `background_id` for a preset, or `background_color` for a solid color.
// Omit the unused selector or set it to null. Both set, neither set, or an invalid
// color returns HTTP 400. Saved configurations return only the selected background
// field. The selected background is composited behind the avatar across the full
// video frame before video encoding; it applies when a new avatar session starts.
// Updating the saved configuration does not change an active session.
type TelnyxAvatarSettings struct {
	// The Telnyx stock avatar or organization-owned custom avatar to render.
	AvatarID AvatarID `json:"avatar_id" api:"required"`
	// Required avatar model identifier, separate from `avatar_id`. The supported value
	// is `foxtrot-1`. Omission, null, and unsupported model identifiers are rejected.
	//
	// Any of "foxtrot-1".
	Model TelnyxAvatarSettingsModel `json:"model" api:"required"`
	// Selects the Telnyx open-source avatar provider.
	Provider constant.Telnyx `json:"provider" default:"telnyx"`
	// Solid background color to render behind the avatar, as an opaque sRGB value in
	// `#RRGGBB` format such as `#1F1F1F`. Set either `background_color` or
	// `background_id`, never both: use this field for a solid color, or
	// `background_id` for a preset scene. Required when `background_id` is omitted or
	// null. Omit this field or set it to null when `background_id` is set. Accepts
	// uppercase or lowercase hexadecimal digits and returns the saved value in
	// uppercase. Shorthand hex, alpha channels, color names, CSS functions,
	// whitespace, and empty strings are not accepted.
	BackgroundColor string `json:"background_color" api:"nullable"`
	// Preset background scene to render behind the avatar. Set either `background_id`
	// or `background_color`, never both: use this field for a preset scene, or
	// `background_color` for a solid color. Required when `background_color` is
	// omitted or null. Omit this field or set it to null when `background_color` is
	// set.
	//
	// Any of "office", "studio", "reception", "illustrated_workspace".
	BackgroundID TelnyxAvatarSettingsBackgroundID `json:"background_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AvatarID        respjson.Field
		Model           respjson.Field
		Provider        respjson.Field
		BackgroundColor respjson.Field
		BackgroundID    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelnyxAvatarSettings) RawJSON() string { return r.JSON.raw }
func (r *TelnyxAvatarSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Required avatar model identifier, separate from `avatar_id`. The supported value
// is `foxtrot-1`. Omission, null, and unsupported model identifiers are rejected.
type TelnyxAvatarSettingsModel string

const (
	TelnyxAvatarSettingsModelFoxtrot1 TelnyxAvatarSettingsModel = "foxtrot-1"
)

// Preset background scene to render behind the avatar. Set either `background_id`
// or `background_color`, never both: use this field for a preset scene, or
// `background_color` for a solid color. Required when `background_color` is
// omitted or null. Omit this field or set it to null when `background_color` is
// set.
type TelnyxAvatarSettingsBackgroundID string

const (
	TelnyxAvatarSettingsBackgroundIDOffice               TelnyxAvatarSettingsBackgroundID = "office"
	TelnyxAvatarSettingsBackgroundIDStudio               TelnyxAvatarSettingsBackgroundID = "studio"
	TelnyxAvatarSettingsBackgroundIDReception            TelnyxAvatarSettingsBackgroundID = "reception"
	TelnyxAvatarSettingsBackgroundIDIllustratedWorkspace TelnyxAvatarSettingsBackgroundID = "illustrated_workspace"
)

// A standalone tool step in a conversation flow, as returned by the API.
type ToolNode struct {
	// Caller-supplied unique identifier for this node within the flow.
	ID string `json:"id" api:"required"`
	// ID of the single shared (org-level) tool this node executes. When the flow
	// reaches this node the tool runs as a deliberate step (no LLM turn); its outgoing
	// `llm` / `expression` edges route the flow on the tool's outcome. Arguments are
	// filled from the conversation's dynamic variables by name — a dynamic variable
	// whose name matches one of the tool's parameters supplies that argument.
	// Cross-validated against the org's shared tools on write.
	SharedToolID string `json:"shared_tool_id" api:"required"`
	// Optional message delivered to the user verbatim immediately before the tool
	// executes — an announcement such as 'One moment while I look that up.' No LLM
	// turn and no customer turn: the message is spoken/sent, then the tool runs, in
	// the same deterministic step. `{{variable}}` placeholders are interpolated from
	// the conversation's dynamic variables (unresolved → empty string); the tool's own
	// result is not yet available when the message is rendered. Omit for a silent tool
	// step.
	Message string `json:"message"`
	// Optional human-readable label, displayed in authoring UIs.
	Name string `json:"name"`
	// Optional canvas coordinates used by authoring UIs to lay out the graph. Ignored
	// by the runtime; round-trips so frontends can persist graph layout across
	// reloads.
	Position NodePosition `json:"position"`
	// Full tool definition resolved from `shared_tool_id` server-side. Populated on
	// responses so clients can render the node without a follow-up fetch. Ignored on
	// input — set `shared_tool_id`.
	Tool []AssistantToolUnion `json:"tool"`
	// Node kind discriminator. Always `tool` for a tool node.
	//
	// Any of "tool".
	Type ToolNodeType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		SharedToolID respjson.Field
		Message      respjson.Field
		Name         respjson.Field
		Position     respjson.Field
		Tool         respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ToolNode) RawJSON() string { return r.JSON.raw }
func (r *ToolNode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Node kind discriminator. Always `tool` for a tool node.
type ToolNodeType string

const (
	ToolNodeTypeTool ToolNodeType = "tool"
)

// A standalone tool step in a conversation flow, as supplied by clients.
//
// Unlike a prompt node, a tool node has no instructions or model — it isn't an LLM
// turn. Reaching it deterministically runs one shared tool (arguments filled from
// matching dynamic variables by name), then routes via outgoing `llm` /
// `expression` edges, with exactly one `default` fallback edge required when the
// node has any outgoing edges (the tool's outcome is readable as
// `telnyx_last_tool_status_code` in `expression` conditions).
//
// The properties ID, SharedToolID are required.
type ToolNodeReqParam struct {
	// Caller-supplied unique identifier for this node within the flow.
	ID string `json:"id" api:"required"`
	// ID of the single shared (org-level) tool this node executes. When the flow
	// reaches this node the tool runs as a deliberate step (no LLM turn); its outgoing
	// `llm` / `expression` edges route the flow on the tool's outcome. Arguments are
	// filled from the conversation's dynamic variables by name — a dynamic variable
	// whose name matches one of the tool's parameters supplies that argument.
	// Cross-validated against the org's shared tools on write.
	SharedToolID string `json:"shared_tool_id" api:"required"`
	// Optional message delivered to the user verbatim immediately before the tool
	// executes — an announcement such as 'One moment while I look that up.' No LLM
	// turn and no customer turn: the message is spoken/sent, then the tool runs, in
	// the same deterministic step. `{{variable}}` placeholders are interpolated from
	// the conversation's dynamic variables (unresolved → empty string); the tool's own
	// result is not yet available when the message is rendered. Omit for a silent tool
	// step.
	Message param.Opt[string] `json:"message,omitzero"`
	// Optional human-readable label, displayed in authoring UIs.
	Name param.Opt[string] `json:"name,omitzero"`
	// Optional canvas coordinates used by authoring UIs to lay out the graph. Ignored
	// by the runtime; round-trips so frontends can persist graph layout across
	// reloads.
	Position NodePositionParam `json:"position,omitzero"`
	// Node kind discriminator. Always `tool` for a tool node.
	//
	// Any of "tool".
	Type ToolNodeReqType `json:"type,omitzero"`
	paramObj
}

func (r ToolNodeReqParam) MarshalJSON() (data []byte, err error) {
	type shadow ToolNodeReqParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ToolNodeReqParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Node kind discriminator. Always `tool` for a tool node.
type ToolNodeReqType string

const (
	ToolNodeReqTypeTool ToolNodeReqType = "tool"
)

// A second speech-to-text model that transcribes alongside `transcription.model`,
// and the rule that decides which transcript the assistant uses.
type TranscriptionChallenger struct {
	// The language booster's model. It must be the same kind of model as
	// `transcription.model`: both streaming (`deepgram/flux`, `deepgram/nova-3`,
	// `deepgram/nova-2`, `assemblyai/stt-3-7-realtime-agent` or its legacy aliases
	// `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
	// `assemblyai/universal-streaming`, `xai/grok-stt`, `soniox/stt-rt-v4`,
	// `soniox/stt-rt-v5`, `soniox/stt-rt-v6`, `humain/realtime`, `reson8/turns`,
	// `fish/transcribe-stream-2`) or both non-streaming (`azure/fast`,
	// `nvidia/parakeet-v3`, `omi-health/omi-med-stt-v1`, `cohere/ar-stt`,
	// `distil-whisper/distil-large-v2`, `openai/whisper-large-v3-turbo`,
	// `telnyx/basira`). It can be the same model as `transcription.model` on a
	// different `language`.
	//
	// Any of "deepgram/flux", "deepgram/nova-3", "deepgram/nova-2", "azure/fast",
	// "assemblyai/stt-3-7-realtime-agent", "assemblyai/universal-3-6-pro",
	// "assemblyai/universal-3-5-pro", "assemblyai/universal-streaming",
	// "xai/grok-stt", "soniox/stt-rt-v4", "soniox/stt-rt-v5", "soniox/stt-rt-v6",
	// "nvidia/parakeet-v3", "omi-health/omi-med-stt-v1", "humain/realtime",
	// "reson8/turns", "fish/transcribe-stream-2", "cohere/ar-stt", "telnyx/basira",
	// "distil-whisper/distil-large-v2", "openai/whisper-large-v3-turbo".
	Model TranscriptionChallengerModel `json:"model" api:"required"`
	// The language this model transcribes. Omit it or set it to `null` to use the
	// language of `transcription.model`. The request is rejected when this model
	// doesn't support the language it would run. It is also rejected when it would run
	// the same model on the same language as `transcription.model`.
	Language string `json:"language" api:"nullable"`
	// How the assistant picks the transcript it uses. The models are compared on how
	// complete and confident their transcripts are, not on language, so the rules work
	// best when both models understand the callers' language.
	//
	//   - `best_turn` (default): both models transcribe the whole call. Each turn uses
	//     the language booster's transcript only when it scores higher than the
	//     transcript of `transcription.model` (clearly higher with non-streaming
	//     models). With streaming models, `transcription.model` also decides when each
	//     turn ends. Available for every pair.
	//   - `best_engine`: both models transcribe the first turns, then the call continues
	//     alone on the model whose transcripts scored higher. If neither clearly leads,
	//     `transcription.model` continues. Streaming models only.
	//   - `merge_words`: both models transcribe each utterance and their words are
	//     merged, keeping Arabic and English spoken in the same sentence. Available only
	//     for `telnyx/basira` with `cohere/ar-stt`, in either order. The pair runs on
	//     the language that applies to `telnyx/basira` (its own, or that of
	//     `transcription.model`), which must be Arabic (`ar` or an `ar-` locale),
	//     `multi`, or `auto`.
	//
	// Any of "best_turn", "best_engine", "merge_words".
	Rule TranscriptionChallengerRule `json:"rule"`
	// Settings for the language booster, with the same fields and limits as
	// `transcription.settings`. Fields that don't apply to this model's provider are
	// dropped, and the provider's defaults fill in the rest. Omit it or set it to
	// `null` to use the settings of `transcription.model` where they apply to this
	// model.
	Settings TranscriptionSettingsConfig `json:"settings" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model       respjson.Field
		Language    respjson.Field
		Rule        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionChallenger) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionChallenger) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TranscriptionChallenger to a TranscriptionChallengerParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TranscriptionChallengerParam.Overrides()
func (r TranscriptionChallenger) ToParam() TranscriptionChallengerParam {
	return param.Override[TranscriptionChallengerParam](json.RawMessage(r.RawJSON()))
}

// The language booster's model. It must be the same kind of model as
// `transcription.model`: both streaming (`deepgram/flux`, `deepgram/nova-3`,
// `deepgram/nova-2`, `assemblyai/stt-3-7-realtime-agent` or its legacy aliases
// `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
// `assemblyai/universal-streaming`, `xai/grok-stt`, `soniox/stt-rt-v4`,
// `soniox/stt-rt-v5`, `soniox/stt-rt-v6`, `humain/realtime`, `reson8/turns`,
// `fish/transcribe-stream-2`) or both non-streaming (`azure/fast`,
// `nvidia/parakeet-v3`, `omi-health/omi-med-stt-v1`, `cohere/ar-stt`,
// `distil-whisper/distil-large-v2`, `openai/whisper-large-v3-turbo`,
// `telnyx/basira`). It can be the same model as `transcription.model` on a
// different `language`.
type TranscriptionChallengerModel string

const (
	TranscriptionChallengerModelDeepgramFlux                  TranscriptionChallengerModel = "deepgram/flux"
	TranscriptionChallengerModelDeepgramNova3                 TranscriptionChallengerModel = "deepgram/nova-3"
	TranscriptionChallengerModelDeepgramNova2                 TranscriptionChallengerModel = "deepgram/nova-2"
	TranscriptionChallengerModelAzureFast                     TranscriptionChallengerModel = "azure/fast"
	TranscriptionChallengerModelAssemblyaiStt3_7RealtimeAgent TranscriptionChallengerModel = "assemblyai/stt-3-7-realtime-agent"
	TranscriptionChallengerModelAssemblyaiUniversal3_6Pro     TranscriptionChallengerModel = "assemblyai/universal-3-6-pro"
	TranscriptionChallengerModelAssemblyaiUniversal3_5Pro     TranscriptionChallengerModel = "assemblyai/universal-3-5-pro"
	TranscriptionChallengerModelAssemblyaiUniversalStreaming  TranscriptionChallengerModel = "assemblyai/universal-streaming"
	TranscriptionChallengerModelXaiGrokStt                    TranscriptionChallengerModel = "xai/grok-stt"
	TranscriptionChallengerModelSonioxSttRtV4                 TranscriptionChallengerModel = "soniox/stt-rt-v4"
	TranscriptionChallengerModelSonioxSttRtV5                 TranscriptionChallengerModel = "soniox/stt-rt-v5"
	TranscriptionChallengerModelSonioxSttRtV6                 TranscriptionChallengerModel = "soniox/stt-rt-v6"
	TranscriptionChallengerModelNvidiaParakeetV3              TranscriptionChallengerModel = "nvidia/parakeet-v3"
	TranscriptionChallengerModelOmiHealthOmiMedSttV1          TranscriptionChallengerModel = "omi-health/omi-med-stt-v1"
	TranscriptionChallengerModelHumainRealtime                TranscriptionChallengerModel = "humain/realtime"
	TranscriptionChallengerModelReson8Turns                   TranscriptionChallengerModel = "reson8/turns"
	TranscriptionChallengerModelFishTranscribeStream2         TranscriptionChallengerModel = "fish/transcribe-stream-2"
	TranscriptionChallengerModelCohereArStt                   TranscriptionChallengerModel = "cohere/ar-stt"
	TranscriptionChallengerModelTelnyxBasira                  TranscriptionChallengerModel = "telnyx/basira"
	TranscriptionChallengerModelDistilWhisperDistilLargeV2    TranscriptionChallengerModel = "distil-whisper/distil-large-v2"
	TranscriptionChallengerModelOpenAIWhisperLargeV3Turbo     TranscriptionChallengerModel = "openai/whisper-large-v3-turbo"
)

// How the assistant picks the transcript it uses. The models are compared on how
// complete and confident their transcripts are, not on language, so the rules work
// best when both models understand the callers' language.
//
//   - `best_turn` (default): both models transcribe the whole call. Each turn uses
//     the language booster's transcript only when it scores higher than the
//     transcript of `transcription.model` (clearly higher with non-streaming
//     models). With streaming models, `transcription.model` also decides when each
//     turn ends. Available for every pair.
//   - `best_engine`: both models transcribe the first turns, then the call continues
//     alone on the model whose transcripts scored higher. If neither clearly leads,
//     `transcription.model` continues. Streaming models only.
//   - `merge_words`: both models transcribe each utterance and their words are
//     merged, keeping Arabic and English spoken in the same sentence. Available only
//     for `telnyx/basira` with `cohere/ar-stt`, in either order. The pair runs on
//     the language that applies to `telnyx/basira` (its own, or that of
//     `transcription.model`), which must be Arabic (`ar` or an `ar-` locale),
//     `multi`, or `auto`.
type TranscriptionChallengerRule string

const (
	TranscriptionChallengerRuleBestTurn   TranscriptionChallengerRule = "best_turn"
	TranscriptionChallengerRuleBestEngine TranscriptionChallengerRule = "best_engine"
	TranscriptionChallengerRuleMergeWords TranscriptionChallengerRule = "merge_words"
)

// A second speech-to-text model that transcribes alongside `transcription.model`,
// and the rule that decides which transcript the assistant uses.
//
// The property Model is required.
type TranscriptionChallengerParam struct {
	// The language booster's model. It must be the same kind of model as
	// `transcription.model`: both streaming (`deepgram/flux`, `deepgram/nova-3`,
	// `deepgram/nova-2`, `assemblyai/stt-3-7-realtime-agent` or its legacy aliases
	// `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
	// `assemblyai/universal-streaming`, `xai/grok-stt`, `soniox/stt-rt-v4`,
	// `soniox/stt-rt-v5`, `soniox/stt-rt-v6`, `humain/realtime`, `reson8/turns`,
	// `fish/transcribe-stream-2`) or both non-streaming (`azure/fast`,
	// `nvidia/parakeet-v3`, `omi-health/omi-med-stt-v1`, `cohere/ar-stt`,
	// `distil-whisper/distil-large-v2`, `openai/whisper-large-v3-turbo`,
	// `telnyx/basira`). It can be the same model as `transcription.model` on a
	// different `language`.
	//
	// Any of "deepgram/flux", "deepgram/nova-3", "deepgram/nova-2", "azure/fast",
	// "assemblyai/stt-3-7-realtime-agent", "assemblyai/universal-3-6-pro",
	// "assemblyai/universal-3-5-pro", "assemblyai/universal-streaming",
	// "xai/grok-stt", "soniox/stt-rt-v4", "soniox/stt-rt-v5", "soniox/stt-rt-v6",
	// "nvidia/parakeet-v3", "omi-health/omi-med-stt-v1", "humain/realtime",
	// "reson8/turns", "fish/transcribe-stream-2", "cohere/ar-stt", "telnyx/basira",
	// "distil-whisper/distil-large-v2", "openai/whisper-large-v3-turbo".
	Model TranscriptionChallengerModel `json:"model,omitzero" api:"required"`
	// The language this model transcribes. Omit it or set it to `null` to use the
	// language of `transcription.model`. The request is rejected when this model
	// doesn't support the language it would run. It is also rejected when it would run
	// the same model on the same language as `transcription.model`.
	Language param.Opt[string] `json:"language,omitzero"`
	// How the assistant picks the transcript it uses. The models are compared on how
	// complete and confident their transcripts are, not on language, so the rules work
	// best when both models understand the callers' language.
	//
	//   - `best_turn` (default): both models transcribe the whole call. Each turn uses
	//     the language booster's transcript only when it scores higher than the
	//     transcript of `transcription.model` (clearly higher with non-streaming
	//     models). With streaming models, `transcription.model` also decides when each
	//     turn ends. Available for every pair.
	//   - `best_engine`: both models transcribe the first turns, then the call continues
	//     alone on the model whose transcripts scored higher. If neither clearly leads,
	//     `transcription.model` continues. Streaming models only.
	//   - `merge_words`: both models transcribe each utterance and their words are
	//     merged, keeping Arabic and English spoken in the same sentence. Available only
	//     for `telnyx/basira` with `cohere/ar-stt`, in either order. The pair runs on
	//     the language that applies to `telnyx/basira` (its own, or that of
	//     `transcription.model`), which must be Arabic (`ar` or an `ar-` locale),
	//     `multi`, or `auto`.
	//
	// Any of "best_turn", "best_engine", "merge_words".
	Rule TranscriptionChallengerRule `json:"rule,omitzero"`
	// Settings for the language booster, with the same fields and limits as
	// `transcription.settings`. Fields that don't apply to this model's provider are
	// dropped, and the provider's defaults fill in the rest. Omit it or set it to
	// `null` to use the settings of `transcription.model` where they apply to this
	// model.
	Settings TranscriptionSettingsConfigParam `json:"settings,omitzero"`
	paramObj
}

func (r TranscriptionChallengerParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionChallengerParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionChallengerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Endpointing thresholds used to decide when the user has finished speaking.
// Applies to non turn-taking transcription models. For `deepgram/flux`, use
// `transcription.settings.eot_threshold` / `eot_timeout_ms` /
// `eager_eot_threshold`. Evaluated per turn, on each caller transcript, only while
// `start_speaking_plan` is present: the tier whose suffix matches the transcript
// tail is applied (a transcript with no terminal punctuation or number falls
// through to `on_no_punctuation_seconds`); with no tiers configured (or a null
// nested plan), the per-turn wait stays on `start_speaking_plan.wait_seconds`.
type TranscriptionEndpointingPlan struct {
	// Seconds to wait after the transcript ends without punctuation.
	OnNoPunctuationSeconds float64 `json:"on_no_punctuation_seconds"`
	// Seconds to wait after the transcript ends with a number.
	OnNumberSeconds float64 `json:"on_number_seconds"`
	// Seconds to wait after the transcript ends with punctuation.
	OnPunctuationSeconds float64 `json:"on_punctuation_seconds"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OnNoPunctuationSeconds respjson.Field
		OnNumberSeconds        respjson.Field
		OnPunctuationSeconds   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionEndpointingPlan) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionEndpointingPlan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TranscriptionEndpointingPlan to a
// TranscriptionEndpointingPlanParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TranscriptionEndpointingPlanParam.Overrides()
func (r TranscriptionEndpointingPlan) ToParam() TranscriptionEndpointingPlanParam {
	return param.Override[TranscriptionEndpointingPlanParam](json.RawMessage(r.RawJSON()))
}

// Endpointing thresholds used to decide when the user has finished speaking.
// Applies to non turn-taking transcription models. For `deepgram/flux`, use
// `transcription.settings.eot_threshold` / `eot_timeout_ms` /
// `eager_eot_threshold`. Evaluated per turn, on each caller transcript, only while
// `start_speaking_plan` is present: the tier whose suffix matches the transcript
// tail is applied (a transcript with no terminal punctuation or number falls
// through to `on_no_punctuation_seconds`); with no tiers configured (or a null
// nested plan), the per-turn wait stays on `start_speaking_plan.wait_seconds`.
type TranscriptionEndpointingPlanParam struct {
	// Seconds to wait after the transcript ends without punctuation.
	OnNoPunctuationSeconds param.Opt[float64] `json:"on_no_punctuation_seconds,omitzero"`
	// Seconds to wait after the transcript ends with a number.
	OnNumberSeconds param.Opt[float64] `json:"on_number_seconds,omitzero"`
	// Seconds to wait after the transcript ends with punctuation.
	OnPunctuationSeconds param.Opt[float64] `json:"on_punctuation_seconds,omitzero"`
	paramObj
}

func (r TranscriptionEndpointingPlanParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEndpointingPlanParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEndpointingPlanParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A streaming speech-to-text model that takes over transcription when the model in
// use fails.
type TranscriptionFallbackModel struct {
	// The fallback model. It must be a streaming model other than
	// `transcription.model` and the other fallbacks: `deepgram/flux`,
	// `deepgram/nova-3`, `deepgram/nova-2`, `assemblyai/stt-3-7-realtime-agent` (or
	// its legacy aliases `assemblyai/universal-3-6-pro`,
	// `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming`),
	// `xai/grok-stt`, `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, `soniox/stt-rt-v6`,
	// `humain/realtime`, `reson8/turns`, or `fish/transcribe-stream-2`.
	//
	// Any of "deepgram/flux", "deepgram/nova-3", "deepgram/nova-2",
	// "assemblyai/stt-3-7-realtime-agent", "assemblyai/universal-3-6-pro",
	// "assemblyai/universal-3-5-pro", "assemblyai/universal-streaming",
	// "xai/grok-stt", "soniox/stt-rt-v4", "soniox/stt-rt-v5", "soniox/stt-rt-v6",
	// "humain/realtime", "reson8/turns", "fish/transcribe-stream-2".
	Model TranscriptionFallbackModelModel `json:"model" api:"required"`
	// The language the fallback transcribes. Omit it or set it to `null` to use the
	// language of `transcription.model`. The request is rejected when the fallback
	// model doesn't support the language it would run.
	Language string `json:"language" api:"nullable"`
	// Settings for the fallback, with the same fields and limits as
	// `transcription.settings`. Fields that don't apply to this model's provider are
	// dropped, and the provider's defaults fill in the rest. Omit it or set it to
	// `null` to use the settings of `transcription.model` where they apply to this
	// model.
	Settings TranscriptionSettingsConfig `json:"settings" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model       respjson.Field
		Language    respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionFallbackModel) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionFallbackModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TranscriptionFallbackModel to a
// TranscriptionFallbackModelParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TranscriptionFallbackModelParam.Overrides()
func (r TranscriptionFallbackModel) ToParam() TranscriptionFallbackModelParam {
	return param.Override[TranscriptionFallbackModelParam](json.RawMessage(r.RawJSON()))
}

// The fallback model. It must be a streaming model other than
// `transcription.model` and the other fallbacks: `deepgram/flux`,
// `deepgram/nova-3`, `deepgram/nova-2`, `assemblyai/stt-3-7-realtime-agent` (or
// its legacy aliases `assemblyai/universal-3-6-pro`,
// `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming`),
// `xai/grok-stt`, `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, `soniox/stt-rt-v6`,
// `humain/realtime`, `reson8/turns`, or `fish/transcribe-stream-2`.
type TranscriptionFallbackModelModel string

const (
	TranscriptionFallbackModelModelDeepgramFlux                  TranscriptionFallbackModelModel = "deepgram/flux"
	TranscriptionFallbackModelModelDeepgramNova3                 TranscriptionFallbackModelModel = "deepgram/nova-3"
	TranscriptionFallbackModelModelDeepgramNova2                 TranscriptionFallbackModelModel = "deepgram/nova-2"
	TranscriptionFallbackModelModelAssemblyaiStt3_7RealtimeAgent TranscriptionFallbackModelModel = "assemblyai/stt-3-7-realtime-agent"
	TranscriptionFallbackModelModelAssemblyaiUniversal3_6Pro     TranscriptionFallbackModelModel = "assemblyai/universal-3-6-pro"
	TranscriptionFallbackModelModelAssemblyaiUniversal3_5Pro     TranscriptionFallbackModelModel = "assemblyai/universal-3-5-pro"
	TranscriptionFallbackModelModelAssemblyaiUniversalStreaming  TranscriptionFallbackModelModel = "assemblyai/universal-streaming"
	TranscriptionFallbackModelModelXaiGrokStt                    TranscriptionFallbackModelModel = "xai/grok-stt"
	TranscriptionFallbackModelModelSonioxSttRtV4                 TranscriptionFallbackModelModel = "soniox/stt-rt-v4"
	TranscriptionFallbackModelModelSonioxSttRtV5                 TranscriptionFallbackModelModel = "soniox/stt-rt-v5"
	TranscriptionFallbackModelModelSonioxSttRtV6                 TranscriptionFallbackModelModel = "soniox/stt-rt-v6"
	TranscriptionFallbackModelModelHumainRealtime                TranscriptionFallbackModelModel = "humain/realtime"
	TranscriptionFallbackModelModelReson8Turns                   TranscriptionFallbackModelModel = "reson8/turns"
	TranscriptionFallbackModelModelFishTranscribeStream2         TranscriptionFallbackModelModel = "fish/transcribe-stream-2"
)

// A streaming speech-to-text model that takes over transcription when the model in
// use fails.
//
// The property Model is required.
type TranscriptionFallbackModelParam struct {
	// The fallback model. It must be a streaming model other than
	// `transcription.model` and the other fallbacks: `deepgram/flux`,
	// `deepgram/nova-3`, `deepgram/nova-2`, `assemblyai/stt-3-7-realtime-agent` (or
	// its legacy aliases `assemblyai/universal-3-6-pro`,
	// `assemblyai/universal-3-5-pro`, and `assemblyai/universal-streaming`),
	// `xai/grok-stt`, `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, `soniox/stt-rt-v6`,
	// `humain/realtime`, `reson8/turns`, or `fish/transcribe-stream-2`.
	//
	// Any of "deepgram/flux", "deepgram/nova-3", "deepgram/nova-2",
	// "assemblyai/stt-3-7-realtime-agent", "assemblyai/universal-3-6-pro",
	// "assemblyai/universal-3-5-pro", "assemblyai/universal-streaming",
	// "xai/grok-stt", "soniox/stt-rt-v4", "soniox/stt-rt-v5", "soniox/stt-rt-v6",
	// "humain/realtime", "reson8/turns", "fish/transcribe-stream-2".
	Model TranscriptionFallbackModelModel `json:"model,omitzero" api:"required"`
	// The language the fallback transcribes. Omit it or set it to `null` to use the
	// language of `transcription.model`. The request is rejected when the fallback
	// model doesn't support the language it would run.
	Language param.Opt[string] `json:"language,omitzero"`
	// Settings for the fallback, with the same fields and limits as
	// `transcription.settings`. Fields that don't apply to this model's provider are
	// dropped, and the provider's defaults fill in the rest. Omit it or set it to
	// `null` to use the settings of `transcription.model` where they apply to this
	// model.
	Settings TranscriptionSettingsConfigParam `json:"settings,omitzero"`
	paramObj
}

func (r TranscriptionFallbackModelParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionFallbackModelParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionFallbackModelParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TranscriptionSettings struct {
	// Integration secret identifier for the key the transcription provider is called
	// with. Required with a community STT engine, whose key belongs to that engine
	// (switching engines needs the new engine's key). Also used for Azure
	// transcription regions that require a customer-provided API key.
	APIKeyRef string `json:"api_key_ref"`
	// A second speech-to-text model that transcribes alongside `transcription.model`,
	// and the rule that decides which transcript the assistant uses.
	Challenger TranscriptionChallenger `json:"challenger" api:"nullable"`
	// Up to 3 streaming models that take over transcription, in this order, when the
	// model in use fails, at the start of a call or mid-call. `model` must be a
	// streaming model too, and must support `language` alongside other models. On
	// update, a list replaces the stored one: omit the field to keep the stored list,
	// or send `null` or `[]` to remove it. When an update changes `model` or
	// `language`, stored fallbacks that no longer fit are removed without an error.
	// Can't be combined with `challenger`, the language booster; to replace a stored
	// language booster, send `challenger: null` in the same request.
	FallbackModels []TranscriptionFallbackModel `json:"fallback_models" api:"nullable"`
	// The language of the audio to be transcribed. If not set, or if set to `auto`,
	// supported models will automatically detect the language. For `deepgram/flux`,
	// supported values are: `auto` (Telnyx language detection controls the language
	// hint), `multi` (no language hint), and language-specific hints `en`, `es`, `fr`,
	// `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For `soniox/stt-rt-v4`,
	// `soniox/stt-rt-v5`, and `soniox/stt-rt-v6`, `auto` omits the language hint and
	// lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward
	// that language; `settings.language_hints` can pin multiple languages at once
	// instead. For `humain/realtime`, supported values are `ar`, `en`, `codeswitch`
	// (Arabic/English code-switching), and `auto` (resolves server-side to
	// code-switching). Unlike other models, `humain/realtime` does not fall back to
	// `auto` when `language` is omitted — omitting it applies `en` instead. For
	// `reson8/turns`, supported values are `auto` (or unset) for automatic language
	// detection, and the language codes `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`,
	// `pt`, `es`, and `sv` to fix the transcription language. For `cohere/ar-stt`,
	// supported values are `ar` and `en`; unlike other models, this model does not
	// auto-detect and defaults to `ar` when `language` is omitted. For
	// `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics'
	// Realtime language list (67 language codes, including `es-bilingual-en` for
	// Spanish and English bilingual, and the spelling and script variants `en-US`,
	// `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant`; `en` alone uses the default
	// spelling); unset defaults to `en`, while an explicit `auto`, `auto_beta`, or
	// `multi` is rejected with a 400. For `fish/transcribe-stream-2`, supported values
	// are `auto` (the default) and `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`,
	// `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`,
	// `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`; Fish Audio detects the language
	// of each turn, so a code is validated but does not change recognition.
	Language string `json:"language"`
	// The speech to text model to be used by the voice assistant. All Deepgram models
	// are run on-premise.
	//
	//   - `deepgram/flux` is optimized for turn-taking with multilingual language hints.
	//   - `deepgram/nova-3` is multilingual with automatic language detection.
	//   - `deepgram/nova-2` is Deepgram's previous-generation multilingual model.
	//   - `speechmatics/standard` is a Speechmatics model self-hosted by Telnyx; it
	//     supports a fixed set of language packs (including bilingual packs such as
	//     `ar_en`) and defaults to `en`.
	//   - `speechmatics/linden-1` (preview) is a vendor-hosted streaming model with no
	//     auto-detect; set `language` from Speechmatics' Realtime language list
	//     (defaults to `en`).
	//   - `azure/fast` is a multilingual Azure transcription model.
	//   - `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) is a
	//     multilingual streaming model with configurable turn detection. The legacy
	//     aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
	//     `assemblyai/universal-streaming` are still accepted and run the same model.
	//   - `xai/grok-stt` is a multilingual Grok STT model.
	//   - `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6` are
	//     multilingual streaming models with automatic language detection, configurable
	//     endpointing, term biasing (`context`), and `language_hints`.
	//   - `nvidia/parakeet-v3` is a multilingual transcription model with automatic
	//     language detection.
	//   - `omi-health/omi-med-stt-v1` is an English-only medical transcription model
	//     (Parakeet-based).
	//   - `humain/realtime` is a streaming model with native Arabic and Arabic/English
	//     code-switching support.
	//   - `reson8/turns` is a turn-based streaming model covering 10 European languages
	//     with automatic language detection.
	//   - `fish/transcribe-stream-2` is a vendor-hosted turn-based streaming model that
	//     detects the language of each turn across 29 languages.
	//   - `cohere/ar-stt` is a non-streaming Arabic and English transcription model.
	//   - `telnyx/basira` is a non-streaming Arabic transcription model.
	//   - Any other `model` is the name of a community STT engine published by another
	//     organization or registered by you (its default model is used), or
	//     `<engine>/<model>` for one of that engine's own models, called with your own
	//     key (`api_key_ref`, required). See
	//     [Community STT engines](/docs/voice/stt/community-engines) and the
	//     [Community STT Engines API](/api-reference/community-stt-engines/register-a-community-stt-engine).
	Model TranscriptionSettingsModel `json:"model"`
	// Region on third party cloud providers (currently Azure) if using one of their
	// models. Some regions require `api_key_ref`.
	Region   string                      `json:"region"`
	Settings TranscriptionSettingsConfig `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKeyRef      respjson.Field
		Challenger     respjson.Field
		FallbackModels respjson.Field
		Language       respjson.Field
		Model          respjson.Field
		Region         respjson.Field
		Settings       respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionSettings) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TranscriptionSettings to a TranscriptionSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TranscriptionSettingsParam.Overrides()
func (r TranscriptionSettings) ToParam() TranscriptionSettingsParam {
	return param.Override[TranscriptionSettingsParam](json.RawMessage(r.RawJSON()))
}

// The speech to text model to be used by the voice assistant. All Deepgram models
// are run on-premise.
//
//   - `deepgram/flux` is optimized for turn-taking with multilingual language hints.
//   - `deepgram/nova-3` is multilingual with automatic language detection.
//   - `deepgram/nova-2` is Deepgram's previous-generation multilingual model.
//   - `speechmatics/standard` is a Speechmatics model self-hosted by Telnyx; it
//     supports a fixed set of language packs (including bilingual packs such as
//     `ar_en`) and defaults to `en`.
//   - `speechmatics/linden-1` (preview) is a vendor-hosted streaming model with no
//     auto-detect; set `language` from Speechmatics' Realtime language list
//     (defaults to `en`).
//   - `azure/fast` is a multilingual Azure transcription model.
//   - `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) is a
//     multilingual streaming model with configurable turn detection. The legacy
//     aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
//     `assemblyai/universal-streaming` are still accepted and run the same model.
//   - `xai/grok-stt` is a multilingual Grok STT model.
//   - `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6` are
//     multilingual streaming models with automatic language detection, configurable
//     endpointing, term biasing (`context`), and `language_hints`.
//   - `nvidia/parakeet-v3` is a multilingual transcription model with automatic
//     language detection.
//   - `omi-health/omi-med-stt-v1` is an English-only medical transcription model
//     (Parakeet-based).
//   - `humain/realtime` is a streaming model with native Arabic and Arabic/English
//     code-switching support.
//   - `reson8/turns` is a turn-based streaming model covering 10 European languages
//     with automatic language detection.
//   - `fish/transcribe-stream-2` is a vendor-hosted turn-based streaming model that
//     detects the language of each turn across 29 languages.
//   - `cohere/ar-stt` is a non-streaming Arabic and English transcription model.
//   - `telnyx/basira` is a non-streaming Arabic transcription model.
//   - Any other `model` is the name of a community STT engine published by another
//     organization or registered by you (its default model is used), or
//     `<engine>/<model>` for one of that engine's own models, called with your own
//     key (`api_key_ref`, required). See
//     [Community STT engines](/docs/voice/stt/community-engines) and the
//     [Community STT Engines API](/api-reference/community-stt-engines/register-a-community-stt-engine).
type TranscriptionSettingsModel string

const (
	TranscriptionSettingsModelDeepgramFlux                  TranscriptionSettingsModel = "deepgram/flux"
	TranscriptionSettingsModelDeepgramNova3                 TranscriptionSettingsModel = "deepgram/nova-3"
	TranscriptionSettingsModelDeepgramNova2                 TranscriptionSettingsModel = "deepgram/nova-2"
	TranscriptionSettingsModelSpeechmaticsStandard          TranscriptionSettingsModel = "speechmatics/standard"
	TranscriptionSettingsModelSpeechmaticsLinden1           TranscriptionSettingsModel = "speechmatics/linden-1"
	TranscriptionSettingsModelAzureFast                     TranscriptionSettingsModel = "azure/fast"
	TranscriptionSettingsModelAssemblyaiStt3_7RealtimeAgent TranscriptionSettingsModel = "assemblyai/stt-3-7-realtime-agent"
	TranscriptionSettingsModelAssemblyaiUniversal3_6Pro     TranscriptionSettingsModel = "assemblyai/universal-3-6-pro"
	TranscriptionSettingsModelAssemblyaiUniversal3_5Pro     TranscriptionSettingsModel = "assemblyai/universal-3-5-pro"
	TranscriptionSettingsModelAssemblyaiUniversalStreaming  TranscriptionSettingsModel = "assemblyai/universal-streaming"
	TranscriptionSettingsModelXaiGrokStt                    TranscriptionSettingsModel = "xai/grok-stt"
	TranscriptionSettingsModelSonioxSttRtV4                 TranscriptionSettingsModel = "soniox/stt-rt-v4"
	TranscriptionSettingsModelSonioxSttRtV5                 TranscriptionSettingsModel = "soniox/stt-rt-v5"
	TranscriptionSettingsModelSonioxSttRtV6                 TranscriptionSettingsModel = "soniox/stt-rt-v6"
	TranscriptionSettingsModelNvidiaParakeetV3              TranscriptionSettingsModel = "nvidia/parakeet-v3"
	TranscriptionSettingsModelOmiHealthOmiMedSttV1          TranscriptionSettingsModel = "omi-health/omi-med-stt-v1"
	TranscriptionSettingsModelHumainRealtime                TranscriptionSettingsModel = "humain/realtime"
	TranscriptionSettingsModelReson8Turns                   TranscriptionSettingsModel = "reson8/turns"
	TranscriptionSettingsModelFishTranscribeStream2         TranscriptionSettingsModel = "fish/transcribe-stream-2"
	TranscriptionSettingsModelCohereArStt                   TranscriptionSettingsModel = "cohere/ar-stt"
	TranscriptionSettingsModelTelnyxBasira                  TranscriptionSettingsModel = "telnyx/basira"
	TranscriptionSettingsModelDistilWhisperDistilLargeV2    TranscriptionSettingsModel = "distil-whisper/distil-large-v2"
	TranscriptionSettingsModelOpenAIWhisperLargeV3Turbo     TranscriptionSettingsModel = "openai/whisper-large-v3-turbo"
)

type TranscriptionSettingsParam struct {
	// Integration secret identifier for the key the transcription provider is called
	// with. Required with a community STT engine, whose key belongs to that engine
	// (switching engines needs the new engine's key). Also used for Azure
	// transcription regions that require a customer-provided API key.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	// The language of the audio to be transcribed. If not set, or if set to `auto`,
	// supported models will automatically detect the language. For `deepgram/flux`,
	// supported values are: `auto` (Telnyx language detection controls the language
	// hint), `multi` (no language hint), and language-specific hints `en`, `es`, `fr`,
	// `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For `soniox/stt-rt-v4`,
	// `soniox/stt-rt-v5`, and `soniox/stt-rt-v6`, `auto` omits the language hint and
	// lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward
	// that language; `settings.language_hints` can pin multiple languages at once
	// instead. For `humain/realtime`, supported values are `ar`, `en`, `codeswitch`
	// (Arabic/English code-switching), and `auto` (resolves server-side to
	// code-switching). Unlike other models, `humain/realtime` does not fall back to
	// `auto` when `language` is omitted — omitting it applies `en` instead. For
	// `reson8/turns`, supported values are `auto` (or unset) for automatic language
	// detection, and the language codes `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`,
	// `pt`, `es`, and `sv` to fix the transcription language. For `cohere/ar-stt`,
	// supported values are `ar` and `en`; unlike other models, this model does not
	// auto-detect and defaults to `ar` when `language` is omitted. For
	// `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics'
	// Realtime language list (67 language codes, including `es-bilingual-en` for
	// Spanish and English bilingual, and the spelling and script variants `en-US`,
	// `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant`; `en` alone uses the default
	// spelling); unset defaults to `en`, while an explicit `auto`, `auto_beta`, or
	// `multi` is rejected with a 400. For `fish/transcribe-stream-2`, supported values
	// are `auto` (the default) and `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`,
	// `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`,
	// `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`; Fish Audio detects the language
	// of each turn, so a code is validated but does not change recognition.
	Language param.Opt[string] `json:"language,omitzero"`
	// Region on third party cloud providers (currently Azure) if using one of their
	// models. Some regions require `api_key_ref`.
	Region param.Opt[string] `json:"region,omitzero"`
	// Up to 3 streaming models that take over transcription, in this order, when the
	// model in use fails, at the start of a call or mid-call. `model` must be a
	// streaming model too, and must support `language` alongside other models. On
	// update, a list replaces the stored one: omit the field to keep the stored list,
	// or send `null` or `[]` to remove it. When an update changes `model` or
	// `language`, stored fallbacks that no longer fit are removed without an error.
	// Can't be combined with `challenger`, the language booster; to replace a stored
	// language booster, send `challenger: null` in the same request.
	FallbackModels []TranscriptionFallbackModelParam `json:"fallback_models,omitzero"`
	// A second speech-to-text model that transcribes alongside `transcription.model`,
	// and the rule that decides which transcript the assistant uses.
	Challenger TranscriptionChallengerParam `json:"challenger,omitzero"`
	// The speech to text model to be used by the voice assistant. All Deepgram models
	// are run on-premise.
	//
	//   - `deepgram/flux` is optimized for turn-taking with multilingual language hints.
	//   - `deepgram/nova-3` is multilingual with automatic language detection.
	//   - `deepgram/nova-2` is Deepgram's previous-generation multilingual model.
	//   - `speechmatics/standard` is a Speechmatics model self-hosted by Telnyx; it
	//     supports a fixed set of language packs (including bilingual packs such as
	//     `ar_en`) and defaults to `en`.
	//   - `speechmatics/linden-1` (preview) is a vendor-hosted streaming model with no
	//     auto-detect; set `language` from Speechmatics' Realtime language list
	//     (defaults to `en`).
	//   - `azure/fast` is a multilingual Azure transcription model.
	//   - `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) is a
	//     multilingual streaming model with configurable turn detection. The legacy
	//     aliases `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
	//     `assemblyai/universal-streaming` are still accepted and run the same model.
	//   - `xai/grok-stt` is a multilingual Grok STT model.
	//   - `soniox/stt-rt-v4`, `soniox/stt-rt-v5`, and `soniox/stt-rt-v6` are
	//     multilingual streaming models with automatic language detection, configurable
	//     endpointing, term biasing (`context`), and `language_hints`.
	//   - `nvidia/parakeet-v3` is a multilingual transcription model with automatic
	//     language detection.
	//   - `omi-health/omi-med-stt-v1` is an English-only medical transcription model
	//     (Parakeet-based).
	//   - `humain/realtime` is a streaming model with native Arabic and Arabic/English
	//     code-switching support.
	//   - `reson8/turns` is a turn-based streaming model covering 10 European languages
	//     with automatic language detection.
	//   - `fish/transcribe-stream-2` is a vendor-hosted turn-based streaming model that
	//     detects the language of each turn across 29 languages.
	//   - `cohere/ar-stt` is a non-streaming Arabic and English transcription model.
	//   - `telnyx/basira` is a non-streaming Arabic transcription model.
	//   - Any other `model` is the name of a community STT engine published by another
	//     organization or registered by you (its default model is used), or
	//     `<engine>/<model>` for one of that engine's own models, called with your own
	//     key (`api_key_ref`, required). See
	//     [Community STT engines](/docs/voice/stt/community-engines) and the
	//     [Community STT Engines API](/api-reference/community-stt-engines/register-a-community-stt-engine).
	Model    TranscriptionSettingsModel       `json:"model,omitzero"`
	Settings TranscriptionSettingsConfigParam `json:"settings,omitzero"`
	paramObj
}

func (r TranscriptionSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TranscriptionSettingsConfig struct {
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6. A
	// comma-separated list of terms to boost for recognition during transcription, for
	// staff names, building names, or other domain-specific vocabulary. This field may
	// be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx,{{customer_name}},VoIP`). Variables are
	// resolved at call time before the value is sent to Soniox.
	Context string `json:"context"`
	// Available only for deepgram/flux. Confidence threshold for eager end of turn
	// detection. Must be lower than or equal to eot_threshold. Setting this equal to
	// eot_threshold effectively disables eager end of turn.
	EagerEotThreshold float64 `json:"eager_eot_threshold"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6.
	// When true, Soniox emits end-of-utterance events at the cadence configured by
	// `max_endpoint_delay_ms`.
	EnableEndpointDetection bool `json:"enable_endpoint_detection"`
	// Deprecated and ignored. Accepted for backwards compatibility. AssemblyAI turn
	// detection is configured with min_turn_silence and max_turn_silence.
	//
	// Deprecated: Ignored. Configure AssemblyAI turn detection with min_turn_silence
	// and max_turn_silence instead.
	EndOfTurnConfidenceThreshold float64 `json:"end_of_turn_confidence_threshold"`
	// Available only for deepgram/flux. Confidence required to trigger an end of turn.
	// Higher values = more reliable turn detection but slightly increased latency.
	EotThreshold float64 `json:"eot_threshold"`
	// Available only for deepgram/flux. Maximum milliseconds of silence before forcing
	// an end of turn, regardless of confidence. Telnyx passes this value to Deepgram
	// Flux, which applies it only after it has detected the start of a turn: it caps
	// the silence that follows speech inside that turn. It does not bound silence when
	// no turn was detected, for example when the caller has not spoken.
	EotTimeoutMs int64 `json:"eot_timeout_ms"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6.
	// When true, Soniox streams interim (non-final) results in addition to finalized
	// transcripts.
	InterimResults bool `json:"interim_results"`
	// A comma-separated list of key terms to boost for recognition during
	// transcription, used by Deepgram, Reson8, Speechmatics Linden 1, AssemblyAI and
	// Fish Audio fish/transcribe-stream-2 models. Helps improve accuracy for
	// domain-specific terminology, proper nouns, or uncommon words. At most 1000
	// characters in total. For assemblyai/stt-3-7-realtime-agent (and its legacy
	// aliases assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming), also at most 100 terms of up to 50 characters
	// each. For fish/transcribe-stream-2, the first 100 distinct terms are used, each
	// shortened to 32 characters. This field may be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx,{{customer_name}},VoIP`). Variables are
	// resolved at call time before the value is sent to the speech-to-text engine.
	Keyterm string `json:"keyterm"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6. A
	// list of ISO 639-1 language codes (e.g. `["nl", "fr"]`) to pin recognition to
	// multiple languages at once, overriding the single hint derived from `language`.
	LanguageHints []string `json:"language_hints"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6.
	// Maximum silence (in milliseconds) before Soniox emits an end-of-utterance event.
	// Only honored when `enable_endpoint_detection` is true.
	MaxEndpointDelayMs int64 `json:"max_endpoint_delay_ms"`
	// Available only for assemblyai/stt-3-7-realtime-agent (and its legacy aliases
	// assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming). Maximum duration of silence in milliseconds
	// before forcing an end of turn.
	MaxTurnSilence int64 `json:"max_turn_silence"`
	// Available only for assemblyai/stt-3-7-realtime-agent (and its legacy aliases
	// assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming). Minimum duration of silence in milliseconds
	// before a turn can end. Must be less than or equal to max_turn_silence.
	MinTurnSilence int64 `json:"min_turn_silence"`
	Numerals       bool  `json:"numerals"`
	// Available only for assemblyai/stt-3-7-realtime-agent (and its legacy aliases
	// assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming). Context about the conversation (domain, names,
	// terms) to improve transcription; describe the content, do not give instructions.
	// Leave empty unless needed. At most 1750 characters.
	Prompt string `json:"prompt"`
	// Available only for speechmatics/linden-1. When true, filler words such as "um"
	// and "uh" are removed from the transcript. Disfluency removal is supported only
	// for `ar`, `cmn`, `da`, `de`, `el`, `en`, `es`, `fr`, `he`, `hi`, `hu`, `it`,
	// `ja`, `nl`, `pl`, `pt`, and `ru`, determined by the base language (so `en-US`,
	// `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant` are supported); for other
	// languages, filler words remain in the transcript.
	RemoveDisfluencies bool `json:"remove_disfluencies"`
	SmartFormat        bool `json:"smart_format"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Context                      respjson.Field
		EagerEotThreshold            respjson.Field
		EnableEndpointDetection      respjson.Field
		EndOfTurnConfidenceThreshold respjson.Field
		EotThreshold                 respjson.Field
		EotTimeoutMs                 respjson.Field
		InterimResults               respjson.Field
		Keyterm                      respjson.Field
		LanguageHints                respjson.Field
		MaxEndpointDelayMs           respjson.Field
		MaxTurnSilence               respjson.Field
		MinTurnSilence               respjson.Field
		Numerals                     respjson.Field
		Prompt                       respjson.Field
		RemoveDisfluencies           respjson.Field
		SmartFormat                  respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranscriptionSettingsConfig) RawJSON() string { return r.JSON.raw }
func (r *TranscriptionSettingsConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TranscriptionSettingsConfig to a
// TranscriptionSettingsConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TranscriptionSettingsConfigParam.Overrides()
func (r TranscriptionSettingsConfig) ToParam() TranscriptionSettingsConfigParam {
	return param.Override[TranscriptionSettingsConfigParam](json.RawMessage(r.RawJSON()))
}

type TranscriptionSettingsConfigParam struct {
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6. A
	// comma-separated list of terms to boost for recognition during transcription, for
	// staff names, building names, or other domain-specific vocabulary. This field may
	// be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx,{{customer_name}},VoIP`). Variables are
	// resolved at call time before the value is sent to Soniox.
	Context param.Opt[string] `json:"context,omitzero"`
	// Available only for deepgram/flux. Confidence threshold for eager end of turn
	// detection. Must be lower than or equal to eot_threshold. Setting this equal to
	// eot_threshold effectively disables eager end of turn.
	EagerEotThreshold param.Opt[float64] `json:"eager_eot_threshold,omitzero"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6.
	// When true, Soniox emits end-of-utterance events at the cadence configured by
	// `max_endpoint_delay_ms`.
	EnableEndpointDetection param.Opt[bool] `json:"enable_endpoint_detection,omitzero"`
	// Deprecated and ignored. Accepted for backwards compatibility. AssemblyAI turn
	// detection is configured with min_turn_silence and max_turn_silence.
	//
	// Deprecated: Ignored. Configure AssemblyAI turn detection with min_turn_silence
	// and max_turn_silence instead.
	EndOfTurnConfidenceThreshold param.Opt[float64] `json:"end_of_turn_confidence_threshold,omitzero"`
	// Available only for deepgram/flux. Confidence required to trigger an end of turn.
	// Higher values = more reliable turn detection but slightly increased latency.
	EotThreshold param.Opt[float64] `json:"eot_threshold,omitzero"`
	// Available only for deepgram/flux. Maximum milliseconds of silence before forcing
	// an end of turn, regardless of confidence. Telnyx passes this value to Deepgram
	// Flux, which applies it only after it has detected the start of a turn: it caps
	// the silence that follows speech inside that turn. It does not bound silence when
	// no turn was detected, for example when the caller has not spoken.
	EotTimeoutMs param.Opt[int64] `json:"eot_timeout_ms,omitzero"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6.
	// When true, Soniox streams interim (non-final) results in addition to finalized
	// transcripts.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// A comma-separated list of key terms to boost for recognition during
	// transcription, used by Deepgram, Reson8, Speechmatics Linden 1, AssemblyAI and
	// Fish Audio fish/transcribe-stream-2 models. Helps improve accuracy for
	// domain-specific terminology, proper nouns, or uncommon words. At most 1000
	// characters in total. For assemblyai/stt-3-7-realtime-agent (and its legacy
	// aliases assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming), also at most 100 terms of up to 50 characters
	// each. For fish/transcribe-stream-2, the first 100 distinct terms are used, each
	// shortened to 32 characters. This field may be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx,{{customer_name}},VoIP`). Variables are
	// resolved at call time before the value is sent to the speech-to-text engine.
	Keyterm param.Opt[string] `json:"keyterm,omitzero"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6.
	// Maximum silence (in milliseconds) before Soniox emits an end-of-utterance event.
	// Only honored when `enable_endpoint_detection` is true.
	MaxEndpointDelayMs param.Opt[int64] `json:"max_endpoint_delay_ms,omitzero"`
	// Available only for assemblyai/stt-3-7-realtime-agent (and its legacy aliases
	// assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming). Maximum duration of silence in milliseconds
	// before forcing an end of turn.
	MaxTurnSilence param.Opt[int64] `json:"max_turn_silence,omitzero"`
	// Available only for assemblyai/stt-3-7-realtime-agent (and its legacy aliases
	// assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming). Minimum duration of silence in milliseconds
	// before a turn can end. Must be less than or equal to max_turn_silence.
	MinTurnSilence param.Opt[int64] `json:"min_turn_silence,omitzero"`
	Numerals       param.Opt[bool]  `json:"numerals,omitzero"`
	// Available only for assemblyai/stt-3-7-realtime-agent (and its legacy aliases
	// assemblyai/universal-3-6-pro, assemblyai/universal-3-5-pro, and
	// assemblyai/universal-streaming). Context about the conversation (domain, names,
	// terms) to improve transcription; describe the content, do not give instructions.
	// Leave empty unless needed. At most 1750 characters.
	Prompt param.Opt[string] `json:"prompt,omitzero"`
	// Available only for speechmatics/linden-1. When true, filler words such as "um"
	// and "uh" are removed from the transcript. Disfluency removal is supported only
	// for `ar`, `cmn`, `da`, `de`, `el`, `en`, `es`, `fr`, `he`, `hi`, `hu`, `it`,
	// `ja`, `nl`, `pl`, `pt`, and `ru`, determined by the base language (so `en-US`,
	// `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant` are supported); for other
	// languages, filler words remain in the transcript.
	RemoveDisfluencies param.Opt[bool] `json:"remove_disfluencies,omitzero"`
	SmartFormat        param.Opt[bool] `json:"smart_format,omitzero"`
	// Available only for soniox/stt-rt-v4, soniox/stt-rt-v5, and soniox/stt-rt-v6. A
	// list of ISO 639-1 language codes (e.g. `["nl", "fr"]`) to pin recognition to
	// multiple languages at once, overriding the single hint derived from `language`.
	LanguageHints []string `json:"language_hints,omitzero"`
	paramObj
}

func (r TranscriptionSettingsConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionSettingsConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionSettingsConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Transfer, Type are required.
type TransferToolParam struct {
	Transfer TransferToolTransferParam `json:"transfer,omitzero" api:"required"`
	// Any of "transfer".
	Type TransferToolType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r TransferToolParam) MarshalJSON() (data []byte, err error) {
	type shadow TransferToolParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties From, Targets are required.
type TransferToolTransferParam struct {
	// Number or SIP URI placing the call.
	From string `json:"from" api:"required"`
	// The different possible targets of the transfer. The assistant will be able to
	// choose one of the targets to transfer the call to. This can also be a dynamic
	// variable string like `{{ targets }}` where `targets` is returned by the dynamic
	// variables webhook and resolves to an array of target objects at runtime.
	Targets TransferToolTransferTargetsUnionParam `json:"targets,omitzero" api:"required"`
	paramObj
}

func (r TransferToolTransferParam) MarshalJSON() (data []byte, err error) {
	type shadow TransferToolTransferParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferToolTransferParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TransferToolTransferTargetsUnionParam struct {
	OfTargetsList []TransferToolTransferTargetsTargetsListItemParam `json:",omitzero,inline"`
	OfString      param.Opt[string]                                 `json:",omitzero,inline"`
	paramUnion
}

func (u TransferToolTransferTargetsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTargetsList, u.OfString)
}
func (u *TransferToolTransferTargetsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *TransferToolTransferTargetsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTargetsList) {
		return &u.OfTargetsList
	} else if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	}
	return nil
}

// The property To is required.
type TransferToolTransferTargetsTargetsListItemParam struct {
	// The destination number or SIP URI of the call.
	To string `json:"to" api:"required"`
	// The name of the target.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TransferToolTransferTargetsTargetsListItemParam) MarshalJSON() (data []byte, err error) {
	type shadow TransferToolTransferTargetsTargetsListItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransferToolTransferTargetsTargetsListItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransferToolType string

const (
	TransferToolTypeTransfer TransferToolType = "transfer"
)

// The property Voice is required.
type VoiceSettingsParam struct {
	// The voice to be used by the voice assistant. Check the full list of
	// [available voices](https://developers.telnyx.com/docs/tts-stt/tts-available-voices)
	// via our voices API. To use ElevenLabs, you must reference your ElevenLabs API
	// key as an integration secret under the `api_key_ref` field. See
	// [integration secrets documentation](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// for details. For Telnyx voices, use `Telnyx.<model_id>.<voice_id>` (e.g.
	// Telnyx.KokoroTTS.af_heart). The voice portion of the identifier supports
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// using mustache syntax (e.g. `Telnyx.Ultra.{{voice_id}}`). The variable is
	// resolved at call time from your dynamic variables webhook, allowing you to
	// select the voice dynamically per call.
	Voice string `json:"voice" api:"required"`
	// The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that refers to your ElevenLabs API key. Warning: Free plans are unlikely to work
	// with this integration.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	// Enables emotionally expressive speech using SSML emotion tags. When enabled, the
	// assistant uses audio tags like angry, excited, content, and sad to add emotional
	// nuance. Only supported for Telnyx Ultra voices.
	ExpressiveMode param.Opt[bool] `json:"expressive_mode,omitzero"`
	// Determines how closely the AI should adhere to the original voice when
	// attempting to replicate it. Only applicable when using ElevenLabs.
	SimilarityBoost param.Opt[float64] `json:"similarity_boost,omitzero"`
	// Adjusts speech velocity. 1.0 is default speed; values less than 1.0 slow speech;
	// values greater than 1.0 accelerate it. Only applicable when using ElevenLabs.
	Speed param.Opt[float64] `json:"speed,omitzero"`
	// Determines the style exaggeration of the voice. Amplifies speaker style but
	// consumes additional resources when set above 0. Only applicable when using
	// ElevenLabs.
	Style param.Opt[float64] `json:"style,omitzero"`
	// Determines how stable the voice is and the randomness between each generation.
	// Lower values create a broader emotional range; higher values produce more
	// consistent, monotonous output. Only applicable when using ElevenLabs.
	Temperature param.Opt[float64] `json:"temperature,omitzero"`
	// Amplifies similarity to the original speaker voice. Increases computational load
	// and latency slightly. Only applicable when using ElevenLabs.
	UseSpeakerBoost param.Opt[bool] `json:"use_speaker_boost,omitzero"`
	// The speed of the voice in the range [0.6, 1.5]. 1.0 is the default speed. Larger
	// numbers make the voice faster, smaller numbers make it slower. Applies to Telnyx
	// `Ultra` voices; values outside this range are rejected by the synthesis engine.
	VoiceSpeed param.Opt[float64] `json:"voice_speed,omitzero"`
	// Enhances recognition for specific languages and dialects during MiniMax TTS
	// synthesis. Default is null (no boost). Set to 'auto' for automatic language
	// detection. Only applicable when using MiniMax voices.
	//
	// Any of "auto", "Chinese", "Chinese,Yue", "English", "Arabic", "Russian",
	// "Spanish", "French", "Portuguese", "German", "Turkish", "Dutch", "Ukrainian",
	// "Vietnamese", "Indonesian", "Japanese", "Italian", "Korean", "Thai", "Polish",
	// "Romanian", "Greek", "Czech", "Finnish", "Hindi", "Bulgarian", "Danish",
	// "Hebrew", "Malay", "Persian", "Slovak", "Swedish", "Croatian", "Filipino",
	// "Hungarian", "Norwegian", "Slovenian", "Catalan", "Nynorsk", "Tamil",
	// "Afrikaans".
	LanguageBoost VoiceSettingsLanguageBoost `json:"language_boost,omitzero"`
	// Optional background audio to play on the call. Use a predefined media bed, or
	// supply a looped MP3 URL. If a media URL is chosen in the portal, customers can
	// preview it before saving.
	BackgroundAudio VoiceSettingsBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	paramObj
}

func (r VoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow VoiceSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type VoiceSettingsBackgroundAudioUnionParam struct {
	OfPredefinedMedia *VoiceSettingsBackgroundAudioPredefinedMediaParam `json:",omitzero,inline"`
	OfMediaURL        *VoiceSettingsBackgroundAudioMediaURLParam        `json:",omitzero,inline"`
	OfMediaName       *VoiceSettingsBackgroundAudioMediaNameParam       `json:",omitzero,inline"`
	paramUnion
}

func (u VoiceSettingsBackgroundAudioUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfPredefinedMedia, u.OfMediaURL, u.OfMediaName)
}
func (u *VoiceSettingsBackgroundAudioUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *VoiceSettingsBackgroundAudioUnionParam) asAny() any {
	if !param.IsOmitted(u.OfPredefinedMedia) {
		return u.OfPredefinedMedia
	} else if !param.IsOmitted(u.OfMediaURL) {
		return u.OfMediaURL
	} else if !param.IsOmitted(u.OfMediaName) {
		return u.OfMediaName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VoiceSettingsBackgroundAudioUnionParam) GetVolume() *float64 {
	if vt := u.OfPredefinedMedia; vt != nil && vt.Volume.Valid() {
		return &vt.Volume.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VoiceSettingsBackgroundAudioUnionParam) GetType() *string {
	if vt := u.OfPredefinedMedia; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMediaURL; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMediaName; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u VoiceSettingsBackgroundAudioUnionParam) GetValue() *string {
	if vt := u.OfPredefinedMedia; vt != nil {
		return (*string)(&vt.Value)
	} else if vt := u.OfMediaURL; vt != nil {
		return (*string)(&vt.Value)
	} else if vt := u.OfMediaName; vt != nil {
		return (*string)(&vt.Value)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[VoiceSettingsBackgroundAudioUnionParam](
		"type",
		apijson.Discriminator[VoiceSettingsBackgroundAudioPredefinedMediaParam]("predefined_media"),
		apijson.Discriminator[VoiceSettingsBackgroundAudioMediaURLParam]("media_url"),
		apijson.Discriminator[VoiceSettingsBackgroundAudioMediaNameParam]("media_name"),
	)
}

// The properties Type, Value are required.
type VoiceSettingsBackgroundAudioPredefinedMediaParam struct {
	// The predefined media to use. `silence` disables background audio.
	//
	// Any of "silence", "office".
	Value string `json:"value,omitzero" api:"required"`
	// Volume level for the predefined background audio. Supports values from 0.1 to
	// 1.0 in 0.1 increments.
	Volume param.Opt[float64] `json:"volume,omitzero"`
	// Select from predefined media options.
	//
	// This field can be elided, and will marshal its zero value as "predefined_media".
	Type constant.PredefinedMedia `json:"type" default:"predefined_media"`
	paramObj
}

func (r VoiceSettingsBackgroundAudioPredefinedMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow VoiceSettingsBackgroundAudioPredefinedMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceSettingsBackgroundAudioPredefinedMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceSettingsBackgroundAudioPredefinedMediaParam](
		"value", "silence", "office",
	)
}

// The properties Type, Value are required.
type VoiceSettingsBackgroundAudioMediaURLParam struct {
	// HTTPS URL to an MP3 file.
	Value string `json:"value" api:"required" format:"uri"`
	// Provide a direct URL to an MP3 file. The audio will loop during the call.
	//
	// This field can be elided, and will marshal its zero value as "media_url".
	Type constant.MediaURL `json:"type" default:"media_url"`
	paramObj
}

func (r VoiceSettingsBackgroundAudioMediaURLParam) MarshalJSON() (data []byte, err error) {
	type shadow VoiceSettingsBackgroundAudioMediaURLParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceSettingsBackgroundAudioMediaURLParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Type, Value are required.
type VoiceSettingsBackgroundAudioMediaNameParam struct {
	// The `name` of a media asset created via
	// [Media Storage API](https://developers.telnyx.com/api/media-storage/create-media-storage).
	// The audio will loop during the call.
	Value string `json:"value" api:"required"`
	// Reference a previously uploaded media by its name from Telnyx Media Storage.
	//
	// This field can be elided, and will marshal its zero value as "media_name".
	Type constant.MediaName `json:"type" default:"media_name"`
	paramObj
}

func (r VoiceSettingsBackgroundAudioMediaNameParam) MarshalJSON() (data []byte, err error) {
	type shadow VoiceSettingsBackgroundAudioMediaNameParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceSettingsBackgroundAudioMediaNameParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Enhances recognition for specific languages and dialects during MiniMax TTS
// synthesis. Default is null (no boost). Set to 'auto' for automatic language
// detection. Only applicable when using MiniMax voices.
type VoiceSettingsLanguageBoost string

const (
	VoiceSettingsLanguageBoostAuto       VoiceSettingsLanguageBoost = "auto"
	VoiceSettingsLanguageBoostChinese    VoiceSettingsLanguageBoost = "Chinese"
	VoiceSettingsLanguageBoostChineseYue VoiceSettingsLanguageBoost = "Chinese,Yue"
	VoiceSettingsLanguageBoostEnglish    VoiceSettingsLanguageBoost = "English"
	VoiceSettingsLanguageBoostArabic     VoiceSettingsLanguageBoost = "Arabic"
	VoiceSettingsLanguageBoostRussian    VoiceSettingsLanguageBoost = "Russian"
	VoiceSettingsLanguageBoostSpanish    VoiceSettingsLanguageBoost = "Spanish"
	VoiceSettingsLanguageBoostFrench     VoiceSettingsLanguageBoost = "French"
	VoiceSettingsLanguageBoostPortuguese VoiceSettingsLanguageBoost = "Portuguese"
	VoiceSettingsLanguageBoostGerman     VoiceSettingsLanguageBoost = "German"
	VoiceSettingsLanguageBoostTurkish    VoiceSettingsLanguageBoost = "Turkish"
	VoiceSettingsLanguageBoostDutch      VoiceSettingsLanguageBoost = "Dutch"
	VoiceSettingsLanguageBoostUkrainian  VoiceSettingsLanguageBoost = "Ukrainian"
	VoiceSettingsLanguageBoostVietnamese VoiceSettingsLanguageBoost = "Vietnamese"
	VoiceSettingsLanguageBoostIndonesian VoiceSettingsLanguageBoost = "Indonesian"
	VoiceSettingsLanguageBoostJapanese   VoiceSettingsLanguageBoost = "Japanese"
	VoiceSettingsLanguageBoostItalian    VoiceSettingsLanguageBoost = "Italian"
	VoiceSettingsLanguageBoostKorean     VoiceSettingsLanguageBoost = "Korean"
	VoiceSettingsLanguageBoostThai       VoiceSettingsLanguageBoost = "Thai"
	VoiceSettingsLanguageBoostPolish     VoiceSettingsLanguageBoost = "Polish"
	VoiceSettingsLanguageBoostRomanian   VoiceSettingsLanguageBoost = "Romanian"
	VoiceSettingsLanguageBoostGreek      VoiceSettingsLanguageBoost = "Greek"
	VoiceSettingsLanguageBoostCzech      VoiceSettingsLanguageBoost = "Czech"
	VoiceSettingsLanguageBoostFinnish    VoiceSettingsLanguageBoost = "Finnish"
	VoiceSettingsLanguageBoostHindi      VoiceSettingsLanguageBoost = "Hindi"
	VoiceSettingsLanguageBoostBulgarian  VoiceSettingsLanguageBoost = "Bulgarian"
	VoiceSettingsLanguageBoostDanish     VoiceSettingsLanguageBoost = "Danish"
	VoiceSettingsLanguageBoostHebrew     VoiceSettingsLanguageBoost = "Hebrew"
	VoiceSettingsLanguageBoostMalay      VoiceSettingsLanguageBoost = "Malay"
	VoiceSettingsLanguageBoostPersian    VoiceSettingsLanguageBoost = "Persian"
	VoiceSettingsLanguageBoostSlovak     VoiceSettingsLanguageBoost = "Slovak"
	VoiceSettingsLanguageBoostSwedish    VoiceSettingsLanguageBoost = "Swedish"
	VoiceSettingsLanguageBoostCroatian   VoiceSettingsLanguageBoost = "Croatian"
	VoiceSettingsLanguageBoostFilipino   VoiceSettingsLanguageBoost = "Filipino"
	VoiceSettingsLanguageBoostHungarian  VoiceSettingsLanguageBoost = "Hungarian"
	VoiceSettingsLanguageBoostNorwegian  VoiceSettingsLanguageBoost = "Norwegian"
	VoiceSettingsLanguageBoostSlovenian  VoiceSettingsLanguageBoost = "Slovenian"
	VoiceSettingsLanguageBoostCatalan    VoiceSettingsLanguageBoost = "Catalan"
	VoiceSettingsLanguageBoostNynorsk    VoiceSettingsLanguageBoost = "Nynorsk"
	VoiceSettingsLanguageBoostTamil      VoiceSettingsLanguageBoost = "Tamil"
	VoiceSettingsLanguageBoostAfrikaans  VoiceSettingsLanguageBoost = "Afrikaans"
)

// The properties Type, Webhook are required.
type WebhookToolParam struct {
	// Any of "webhook".
	Type    WebhookToolType         `json:"type,omitzero" api:"required"`
	Webhook WebhookToolWebhookParam `json:"webhook,omitzero" api:"required"`
	// The maximum number of milliseconds to wait for the webhook to respond before the
	// tool call is aborted. Set this at the tool level, as a sibling of `type` — a
	// `timeout_ms` nested inside the `webhook` object is not applied, and the tool
	// runs at this default instead.
	TimeoutMs param.Opt[int64] `json:"timeout_ms,omitzero"`
	paramObj
}

func (r WebhookToolParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToolParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookToolType string

const (
	WebhookToolTypeWebhook WebhookToolType = "webhook"
)

// The properties Description, Name, URL are required.
type WebhookToolWebhookParam struct {
	// The description of the tool.
	Description string `json:"description" api:"required"`
	// The name of the tool.
	Name string `json:"name" api:"required"`
	// The URL of the external tool to be called. This URL is going to be used by the
	// assistant. The URL can be templated like: `https://example.com/api/v1/{id}`,
	// where `{id}` is a placeholder for a value that will be provided by the assistant
	// if `path_parameters` are provided with the `id` attribute.
	URL string `json:"url" api:"required"`
	// The body parameters the webhook tool accepts, described as a JSON Schema object.
	// These parameters will be passed to the webhook as the body of the request. See
	// the [JSON Schema reference](https://json-schema.org/understanding-json-schema)
	// for documentation about the format
	BodyParameters WebhookToolWebhookBodyParametersParam `json:"body_parameters,omitzero"`
	// The headers to be sent to the external tool.
	Headers []WebhookToolWebhookHeaderParam `json:"headers,omitzero"`
	// The HTTP method to be used when calling the external tool.
	//
	// Any of "GET", "POST", "PUT", "DELETE", "PATCH".
	Method string `json:"method,omitzero"`
	// The path parameters the webhook tool accepts, described as a JSON Schema object.
	// These parameters will be passed to the webhook as the path of the request if the
	// URL contains a placeholder for a value. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	PathParameters WebhookToolWebhookPathParametersParam `json:"path_parameters,omitzero"`
	// The query parameters the webhook tool accepts, described as a JSON Schema
	// object. These parameters will be passed to the webhook as the query of the
	// request. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	QueryParameters WebhookToolWebhookQueryParametersParam `json:"query_parameters,omitzero"`
	paramObj
}

func (r WebhookToolWebhookParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToolWebhookParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToolWebhookParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WebhookToolWebhookParam](
		"method", "GET", "POST", "PUT", "DELETE", "PATCH",
	)
}

// The body parameters the webhook tool accepts, described as a JSON Schema object.
// These parameters will be passed to the webhook as the body of the request. See
// the [JSON Schema reference](https://json-schema.org/understanding-json-schema)
// for documentation about the format
type WebhookToolWebhookBodyParametersParam struct {
	// The properties of the body parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the body parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WebhookToolWebhookBodyParametersParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToolWebhookBodyParametersParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToolWebhookBodyParametersParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WebhookToolWebhookBodyParametersParam](
		"type", "object",
	)
}

type WebhookToolWebhookHeaderParam struct {
	Name param.Opt[string] `json:"name,omitzero"`
	// The value of the header. Note that we support mustache templating for the value.
	// For example you can use
	// `Bearer {{#integration_secret}}test-secret{{/integration_secret}}` to pass the
	// value of the integration secret as the bearer token.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r WebhookToolWebhookHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToolWebhookHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToolWebhookHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The path parameters the webhook tool accepts, described as a JSON Schema object.
// These parameters will be passed to the webhook as the path of the request if the
// URL contains a placeholder for a value. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type WebhookToolWebhookPathParametersParam struct {
	// The properties of the path parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the path parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WebhookToolWebhookPathParametersParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToolWebhookPathParametersParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToolWebhookPathParametersParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WebhookToolWebhookPathParametersParam](
		"type", "object",
	)
}

// The query parameters the webhook tool accepts, described as a JSON Schema
// object. These parameters will be passed to the webhook as the query of the
// request. See the
// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
// documentation about the format
type WebhookToolWebhookQueryParametersParam struct {
	// The properties of the query parameters.
	Properties map[string]any `json:"properties,omitzero"`
	// The required properties of the query parameters.
	Required []string `json:"required,omitzero"`
	// Any of "object".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WebhookToolWebhookQueryParametersParam) MarshalJSON() (data []byte, err error) {
	type shadow WebhookToolWebhookQueryParametersParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebhookToolWebhookQueryParametersParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WebhookToolWebhookQueryParametersParam](
		"type", "object",
	)
}

// Streams conversation and telephony events to a WebSocket server you host, and
// accepts messages injected back into the conversation. Telnyx opens the
// connection as a client, once per conversation. Delivery is best effort
// throughout: while the connection is down events are dropped rather than queued,
// and no socket failure is ever allowed to affect the call.
type WebsocketSettings struct {
	// Integration secret identifier whose value Telnyx sends as an
	// `Authorization: Bearer <value>` header on the upgrade request. Resolved on every
	// connection attempt, so a rotated secret is picked up by the next reconnect.
	AuthRef string `json:"auth_ref"`
	// Whether Telnyx opens a WebSocket to `url` for each of this assistant's
	// conversations. Defaults to `false`.
	Enabled bool `json:"enabled"`
	// The `ws://` or `wss://` endpoint Telnyx connects to. Required when `enabled` is
	// `true`. Must be externally reachable — localhost, private IP ranges and `.local`
	// domains are rejected.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthRef     respjson.Field
		Enabled     respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebsocketSettings) RawJSON() string { return r.JSON.raw }
func (r *WebsocketSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WebsocketSettings to a WebsocketSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WebsocketSettingsParam.Overrides()
func (r WebsocketSettings) ToParam() WebsocketSettingsParam {
	return param.Override[WebsocketSettingsParam](json.RawMessage(r.RawJSON()))
}

// Streams conversation and telephony events to a WebSocket server you host, and
// accepts messages injected back into the conversation. Telnyx opens the
// connection as a client, once per conversation. Delivery is best effort
// throughout: while the connection is down events are dropped rather than queued,
// and no socket failure is ever allowed to affect the call.
type WebsocketSettingsParam struct {
	// Integration secret identifier whose value Telnyx sends as an
	// `Authorization: Bearer <value>` header on the upgrade request. Resolved on every
	// connection attempt, so a rotated secret is picked up by the next reconnect.
	AuthRef param.Opt[string] `json:"auth_ref,omitzero"`
	// Whether Telnyx opens a WebSocket to `url` for each of this assistant's
	// conversations. Defaults to `false`.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// The `ws://` or `wss://` endpoint Telnyx connects to. Required when `enabled` is
	// `true`. Must be externally reachable — localhost, private IP ranges and `.local`
	// domains are rejected.
	URL param.Opt[string] `json:"url,omitzero"`
	paramObj
}

func (r WebsocketSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow WebsocketSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WebsocketSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration settings for the assistant's web widget.
type WidgetSettings struct {
	// Text displayed while the agent is processing.
	AgentThinkingText     string                `json:"agent_thinking_text"`
	AudioVisualizerConfig AudioVisualizerConfig `json:"audio_visualizer_config"`
	// The default state of the widget.
	//
	// Any of "expanded", "collapsed".
	DefaultState WidgetSettingsDefaultState `json:"default_state"`
	// URL for users to give feedback.
	GiveFeedbackURL string `json:"give_feedback_url" api:"nullable"`
	// URL to a custom logo icon for the widget.
	LogoIconURL string `json:"logo_icon_url" api:"nullable"`
	// The positioning style for the widget.
	//
	// Any of "fixed", "static".
	Position WidgetSettingsPosition `json:"position"`
	// URL for users to report issues.
	ReportIssueURL string `json:"report_issue_url" api:"nullable"`
	// Text prompting users to speak to interrupt.
	SpeakToInterruptText string `json:"speak_to_interrupt_text"`
	// Custom text displayed on the start call button.
	StartCallText string `json:"start_call_text"`
	// The visual theme for the widget.
	//
	// Any of "light", "dark".
	Theme WidgetSettingsTheme `json:"theme"`
	// URL to view conversation history.
	ViewHistoryURL string `json:"view_history_url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AgentThinkingText     respjson.Field
		AudioVisualizerConfig respjson.Field
		DefaultState          respjson.Field
		GiveFeedbackURL       respjson.Field
		LogoIconURL           respjson.Field
		Position              respjson.Field
		ReportIssueURL        respjson.Field
		SpeakToInterruptText  respjson.Field
		StartCallText         respjson.Field
		Theme                 respjson.Field
		ViewHistoryURL        respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WidgetSettings) RawJSON() string { return r.JSON.raw }
func (r *WidgetSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WidgetSettings to a WidgetSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WidgetSettingsParam.Overrides()
func (r WidgetSettings) ToParam() WidgetSettingsParam {
	return param.Override[WidgetSettingsParam](json.RawMessage(r.RawJSON()))
}

// The default state of the widget.
type WidgetSettingsDefaultState string

const (
	WidgetSettingsDefaultStateExpanded  WidgetSettingsDefaultState = "expanded"
	WidgetSettingsDefaultStateCollapsed WidgetSettingsDefaultState = "collapsed"
)

// The positioning style for the widget.
type WidgetSettingsPosition string

const (
	WidgetSettingsPositionFixed  WidgetSettingsPosition = "fixed"
	WidgetSettingsPositionStatic WidgetSettingsPosition = "static"
)

// The visual theme for the widget.
type WidgetSettingsTheme string

const (
	WidgetSettingsThemeLight WidgetSettingsTheme = "light"
	WidgetSettingsThemeDark  WidgetSettingsTheme = "dark"
)

// Configuration settings for the assistant's web widget.
type WidgetSettingsParam struct {
	// URL for users to give feedback.
	GiveFeedbackURL param.Opt[string] `json:"give_feedback_url,omitzero"`
	// URL to a custom logo icon for the widget.
	LogoIconURL param.Opt[string] `json:"logo_icon_url,omitzero"`
	// URL for users to report issues.
	ReportIssueURL param.Opt[string] `json:"report_issue_url,omitzero"`
	// URL to view conversation history.
	ViewHistoryURL param.Opt[string] `json:"view_history_url,omitzero"`
	// Text displayed while the agent is processing.
	AgentThinkingText param.Opt[string] `json:"agent_thinking_text,omitzero"`
	// Text prompting users to speak to interrupt.
	SpeakToInterruptText param.Opt[string] `json:"speak_to_interrupt_text,omitzero"`
	// Custom text displayed on the start call button.
	StartCallText         param.Opt[string]          `json:"start_call_text,omitzero"`
	AudioVisualizerConfig AudioVisualizerConfigParam `json:"audio_visualizer_config,omitzero"`
	// The default state of the widget.
	//
	// Any of "expanded", "collapsed".
	DefaultState WidgetSettingsDefaultState `json:"default_state,omitzero"`
	// The positioning style for the widget.
	//
	// Any of "fixed", "static".
	Position WidgetSettingsPosition `json:"position,omitzero"`
	// The visual theme for the widget.
	//
	// Any of "light", "dark".
	Theme WidgetSettingsTheme `json:"theme,omitzero"`
	paramObj
}

func (r WidgetSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow WidgetSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WidgetSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aligns with the OpenAI API:
// https://platform.openai.com/docs/api-reference/assistants/deleteAssistant
type AIAssistantDeleteResponse struct {
	ID      string `json:"id" api:"required"`
	Deleted bool   `json:"deleted" api:"required"`
	Object  string `json:"object" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Deleted     respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIAssistantDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *AIAssistantDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantChatResponse struct {
	// The assistant's generated response based on the input message and context.
	Content string `json:"content" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIAssistantChatResponse) RawJSON() string { return r.JSON.raw }
func (r *AIAssistantChatResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantSendSMSResponse struct {
	ConversationID string `json:"conversation_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationID respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIAssistantSendSMSResponse) RawJSON() string { return r.JSON.raw }
func (r *AIAssistantSendSMSResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantWhatsappResponse struct {
	// ID of the conversation created for this WhatsApp chat.
	ConversationID string `json:"conversation_id" api:"required"`
	// ID of the WhatsApp template message that was sent.
	MessageID string `json:"message_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationID respjson.Field
		MessageID      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIAssistantWhatsappResponse) RawJSON() string { return r.JSON.raw }
func (r *AIAssistantWhatsappResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantNewParams struct {
	// System instructions for the assistant. These may be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	Instructions string            `json:"instructions" api:"required"`
	Name         string            `json:"name" api:"required"`
	Description  param.Opt[string] `json:"description,omitzero"`
	// Timeout in milliseconds for the dynamic variables webhook. Must be between 1 and
	// 10000 ms. If the webhook does not respond within this timeout, the call proceeds
	// with default values. See the
	// [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).
	DynamicVariablesWebhookTimeoutMs param.Opt[int64] `json:"dynamic_variables_webhook_timeout_ms,omitzero"`
	// If `dynamic_variables_webhook_url` is set, Telnyx sends a POST request to this
	// URL at the start of the conversation to resolve dynamic variables. **Gotcha:**
	// the webhook response must wrap variables under a top-level `dynamic_variables`
	// object, e.g. `{"dynamic_variables": {"customer_name": "Jane"}}`. Returning a
	// flat object will be ignored and variables will fall back to their defaults. See
	// the
	// [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// for the full request/response format and timeout behavior.
	DynamicVariablesWebhookURL param.Opt[string] `json:"dynamic_variables_webhook_url,omitzero"`
	// Text that the assistant will use to start the conversation. This may be
	// templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).
	// Use an empty string to have the assistant wait for the user to speak first. Use
	// the special value `<assistant-speaks-first-with-model-generated-message>` to
	// have the assistant generate the greeting based on the system instructions.
	Greeting param.Opt[string] `json:"greeting,omitzero"`
	// This is only needed when using third-party inference providers selected by
	// `model`. The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that refers to your LLM provider's API key. For bring-your-own endpoint
	// authentication, use `external_llm.llm_api_key_ref` instead. Warning: Free plans
	// are unlikely to work with this integration.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// ID of the model to use when `external_llm` is not set. You can use the
	// [Get models API](https://developers.telnyx.com/api-reference/openai-chat/get-available-models-openai-compatible)
	// to see available models. If `external_llm` is provided, the assistant uses
	// `external_llm` instead of this field. If neither `model` nor `external_llm` is
	// provided, Telnyx applies the default model.
	Model          param.Opt[string] `json:"model,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// A2A agents this assistant can delegate to. Tools are not stored here: at the
	// start of every conversation each agent's card is fetched and one tool is derived
	// per skill the card advertises, named `a2a_<name>_<skill_id>`. The following
	// limits are not enforced when the assistant is saved, and anything past them is
	// dropped when the conversation starts: 64 agents per assistant, 64 skills per
	// card, 128 derived tools per assistant, and a 6 second budget for all card
	// fetches combined. An agent whose card cannot be fetched costs the assistant that
	// capability for the conversation; it does not fail the call.
	A2aAgents []AssistantA2AAgentParam `json:"a2a_agents,omitzero"`
	// Configuration for the Telnyx open-source avatar provider. Use a stock avatar or
	// an organization-owned custom avatar returned by the Avatars API. Discover the
	// available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock;
	// follow meta.total_pages to load every page. Set exactly one non-null background
	// selector: `background_id` for a preset, or `background_color` for a solid color.
	// Omit the unused selector or set it to null. Both set, neither set, or an invalid
	// color returns HTTP 400. Saved configurations return only the selected background
	// field. The selected background is composited behind the avatar across the full
	// video frame before video encoding; it applies when a new avatar session starts.
	// Updating the saved configuration does not change an active session.
	AvatarSettings AvatarSettingsRequestParam `json:"avatar_settings,omitzero"`
	// Conversation flow as supplied by API clients (create / update).
	//
	// A directed graph of `FlowNodeReq` connected by `FlowEdge`s. Validation enforces
	// unique node/edge IDs, that `start_node_id` references a real node, and that
	// every edge's endpoints reference real nodes.
	ConversationFlow ConversationFlowReqParam `json:"conversation_flow,omitzero"`
	// Splits the conversation between a frontend model that talks to the caller and a
	// backend model that does the work. On the GPT-Live route the frontend model
	// cannot call tools at all — when it needs something done it raises a delegation
	// and waits. On the chat completion route the frontend keeps a single `delegate`
	// tool that returns immediately, so the conversation carries on while the backend
	// works. Either way the backend's answer is spoken as commentary or kept as silent
	// context, depending on `speak_results`.
	DelegationSettings DelegationSettingsParam `json:"delegation_settings,omitzero"`
	// Map of dynamic variables and their default values
	DynamicVariables map[string]any         `json:"dynamic_variables,omitzero"`
	EnabledFeatures  []EnabledFeatures      `json:"enabled_features,omitzero"`
	ExternalLlm      ExternalLlmReqParam    `json:"external_llm,omitzero"`
	FallbackConfig   FallbackConfigReqParam `json:"fallback_config,omitzero"`
	InsightSettings  InsightSettingsParam   `json:"insight_settings,omitzero"`
	// Connected integrations attached to the assistant. The catalog of available
	// integrations is at `/ai/integrations`; the user's connected integrations are at
	// `/ai/integrations/connections`. Each item references a catalog integration by
	// `integration_id`.
	Integrations []AssistantIntegrationParam `json:"integrations,omitzero"`
	// Settings for interruptions and how the assistant decides the user has finished
	// speaking. These timings are most relevant when using non turn-taking
	// transcription models. For turn-taking models like `deepgram/flux`, end-of-turn
	// behavior is controlled by the transcription end-of-turn settings under
	// `transcription.settings` (`eot_threshold`, `eot_timeout_ms`,
	// `eager_eot_threshold`).
	InterruptionSettings InferenceEmbeddingInterruptionSettingsParam `json:"interruption_settings,omitzero"`
	// MCP servers attached to the assistant. Create MCP servers with
	// `/ai/mcp_servers`, then reference them by `id` here.
	McpServers            []AssistantMcpServerParam `json:"mcp_servers,omitzero"`
	MessagingSettings     MessagingSettingsParam    `json:"messaging_settings,omitzero"`
	ObservabilitySettings ObservabilityReqParam     `json:"observability_settings,omitzero"`
	// Configuration for post-conversation processing. When enabled, the assistant
	// receives one additional LLM turn after the conversation ends, allowing it to
	// execute final tool calls such as sending a summary or updating a record via
	// webhook or function tools. Integration and MCP server tools are not available
	// post-conversation; call-control tools (e.g. hangup, transfer) are also
	// unavailable.
	PostConversationSettings PostConversationSettingsReqParam `json:"post_conversation_settings,omitzero"`
	PrivacySettings          PrivacySettingsParam             `json:"privacy_settings,omitzero"`
	// Tags associated with the assistant. Tags can also be managed with the assistant
	// tag endpoints.
	Tags              []string               `json:"tags,omitzero"`
	TelephonySettings TelephonySettingsParam `json:"telephony_settings,omitzero"`
	// IDs of shared tools to attach to the assistant. New integrations should prefer
	// `tool_ids` over inline `tools`. Single-instance tool types are counted across
	// inline `tools` and `tool_ids` combined, so attaching a shared tool of such a
	// type when an instance already exists returns HTTP 400 with error code 10015.
	ToolIDs []string `json:"tool_ids,omitzero"`
	// Deprecated for new integrations. Inline tool definitions available to the
	// assistant. Prefer `tool_ids` to attach shared tools created with the AI Tools
	// endpoints. Each tool type except `function`, `webhook`, and `client_side_tool`
	// allows at most one instance per assistant, counted across inline `tools` and
	// shared `tool_ids` combined — sending a duplicate of such a type returns HTTP 400
	// with error code 10015.
	Tools         []AssistantToolUnionParam            `json:"tools,omitzero"`
	Transcription TranscriptionSettingsParam           `json:"transcription,omitzero"`
	VoiceSettings InferenceEmbeddingVoiceSettingsParam `json:"voice_settings,omitzero"`
	// Streams conversation and telephony events to a WebSocket server you host, and
	// accepts messages injected back into the conversation. Telnyx opens the
	// connection as a client, once per conversation. Delivery is best effort
	// throughout: while the connection is down events are dropped rather than queued,
	// and no socket failure is ever allowed to affect the call.
	WebsocketSettings WebsocketSettingsParam `json:"websocket_settings,omitzero"`
	// Configuration settings for the assistant's web widget.
	WidgetSettings WidgetSettingsParam `json:"widget_settings,omitzero"`
	paramObj
}

func (r AIAssistantNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantGetParams struct {
	// Filter results by call control id.
	CallControlID param.Opt[string] `query:"call_control_id,omitzero" json:"-"`
	// Whether to fetch dynamic variables from the configured webhook.
	FetchDynamicVariablesFromWebhook param.Opt[bool] `query:"fetch_dynamic_variables_from_webhook,omitzero" json:"-"`
	// Start of the filter range.
	From param.Opt[string] `query:"from,omitzero" json:"-"`
	// End of the filter range.
	To param.Opt[string] `query:"to,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIAssistantGetParams]'s query parameters as `url.Values`.
func (r AIAssistantGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AIAssistantUpdateParams struct {
	Description param.Opt[string] `json:"description,omitzero"`
	// Timeout in milliseconds for the dynamic variables webhook. Must be between 1 and
	// 10000 ms. If the webhook does not respond within this timeout, the call proceeds
	// with default values. See the
	// [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).
	DynamicVariablesWebhookTimeoutMs param.Opt[int64] `json:"dynamic_variables_webhook_timeout_ms,omitzero"`
	// If `dynamic_variables_webhook_url` is set, Telnyx sends a POST request to this
	// URL at the start of the conversation to resolve dynamic variables. **Gotcha:**
	// the webhook response must wrap variables under a top-level `dynamic_variables`
	// object, e.g. `{"dynamic_variables": {"customer_name": "Jane"}}`. Returning a
	// flat object will be ignored and variables will fall back to their defaults. See
	// the
	// [dynamic variables guide](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	// for the full request/response format and timeout behavior.
	DynamicVariablesWebhookURL param.Opt[string] `json:"dynamic_variables_webhook_url,omitzero"`
	// Text that the assistant will use to start the conversation. This may be
	// templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables).
	// Use an empty string to have the assistant wait for the user to speak first. Use
	// the special value `<assistant-speaks-first-with-model-generated-message>` to
	// have the assistant generate the greeting based on the system instructions.
	Greeting param.Opt[string] `json:"greeting,omitzero"`
	// System instructions for the assistant. These may be templated with
	// [dynamic variables](https://developers.telnyx.com/docs/inference/ai-assistants/dynamic-variables)
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// This is only needed when using third-party inference providers selected by
	// `model`. The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that refers to your LLM provider's API key. For bring-your-own endpoint
	// authentication, use `external_llm.llm_api_key_ref` instead. Warning: Free plans
	// are unlikely to work with this integration.
	LlmAPIKeyRef param.Opt[string] `json:"llm_api_key_ref,omitzero"`
	// ID of the model to use when `external_llm` is not set. You can use the
	// [Get models API](https://developers.telnyx.com/api-reference/openai-chat/get-available-models-openai-compatible)
	// to see available models. If `external_llm` is provided, the assistant uses
	// `external_llm` instead of this field. If neither `model` nor `external_llm` is
	// provided, Telnyx applies the default model.
	Model param.Opt[string] `json:"model,omitzero"`
	Name  param.Opt[string] `json:"name,omitzero"`
	// Indicates whether the assistant should be promoted to the main version. Defaults
	// to true.
	PromoteToMain param.Opt[bool] `json:"promote_to_main,omitzero"`
	// Human-readable name for the assistant version.
	VersionName param.Opt[string] `json:"version_name,omitzero"`
	// A2A agents this assistant can delegate to. Tools are not stored here: at the
	// start of every conversation each agent's card is fetched and one tool is derived
	// per skill the card advertises, named `a2a_<name>_<skill_id>`. The following
	// limits are not enforced when the assistant is saved, and anything past them is
	// dropped when the conversation starts: 64 agents per assistant, 64 skills per
	// card, 128 derived tools per assistant, and a 6 second budget for all card
	// fetches combined. An agent whose card cannot be fetched costs the assistant that
	// capability for the conversation; it does not fail the call. Omit this field to
	// leave the assistant's agents unchanged; send an empty array to remove them all.
	A2aAgents []AssistantA2AAgentParam `json:"a2a_agents,omitzero"`
	// Configuration for the Telnyx open-source avatar provider. Use a stock avatar or
	// an organization-owned custom avatar returned by the Avatars API. Discover the
	// available stock catalog with GET /v2/ai/avatars and filter[avatar_type]=stock;
	// follow meta.total_pages to load every page. Set exactly one non-null background
	// selector: `background_id` for a preset, or `background_color` for a solid color.
	// Omit the unused selector or set it to null. Both set, neither set, or an invalid
	// color returns HTTP 400. Saved configurations return only the selected background
	// field. The selected background is composited behind the avatar across the full
	// video frame before video encoding; it applies when a new avatar session starts.
	// Updating the saved configuration does not change an active session.
	AvatarSettings AvatarSettingsRequestParam `json:"avatar_settings,omitzero"`
	// Conversation flow as supplied by API clients (create / update).
	//
	// A directed graph of `FlowNodeReq` connected by `FlowEdge`s. Validation enforces
	// unique node/edge IDs, that `start_node_id` references a real node, and that
	// every edge's endpoints reference real nodes.
	ConversationFlow ConversationFlowReqParam `json:"conversation_flow,omitzero"`
	// Splits the conversation between a frontend model that talks to the caller and a
	// backend model that does the work. On the GPT-Live route the frontend model
	// cannot call tools at all — when it needs something done it raises a delegation
	// and waits. On the chat completion route the frontend keeps a single `delegate`
	// tool that returns immediately, so the conversation carries on while the backend
	// works. Either way the backend's answer is spoken as commentary or kept as silent
	// context, depending on `speak_results`.
	DelegationSettings DelegationSettingsParam `json:"delegation_settings,omitzero"`
	// Map of dynamic variables and their default values
	DynamicVariables map[string]any         `json:"dynamic_variables,omitzero"`
	EnabledFeatures  []EnabledFeatures      `json:"enabled_features,omitzero"`
	ExternalLlm      ExternalLlmReqParam    `json:"external_llm,omitzero"`
	FallbackConfig   FallbackConfigReqParam `json:"fallback_config,omitzero"`
	InsightSettings  InsightSettingsParam   `json:"insight_settings,omitzero"`
	// Connected integrations attached to the assistant. The catalog of available
	// integrations is at `/ai/integrations`; the user's connected integrations are at
	// `/ai/integrations/connections`. Each item references a catalog integration by
	// `integration_id`.
	Integrations []AssistantIntegrationParam `json:"integrations,omitzero"`
	// Settings for interruptions and how the assistant decides the user has finished
	// speaking. These timings are most relevant when using non turn-taking
	// transcription models. For turn-taking models like `deepgram/flux`, end-of-turn
	// behavior is controlled by the transcription end-of-turn settings under
	// `transcription.settings` (`eot_threshold`, `eot_timeout_ms`,
	// `eager_eot_threshold`).
	InterruptionSettings InferenceEmbeddingInterruptionSettingsParam `json:"interruption_settings,omitzero"`
	// MCP servers attached to the assistant. Create MCP servers with
	// `/ai/mcp_servers`, then reference them by `id` here.
	McpServers            []AssistantMcpServerParam `json:"mcp_servers,omitzero"`
	MessagingSettings     MessagingSettingsParam    `json:"messaging_settings,omitzero"`
	ObservabilitySettings ObservabilityReqParam     `json:"observability_settings,omitzero"`
	// Configuration for post-conversation processing. When enabled, the assistant
	// receives one additional LLM turn after the conversation ends, allowing it to
	// execute final tool calls such as sending a summary or updating a record via
	// webhook or function tools. Integration and MCP server tools are not available
	// post-conversation; call-control tools (e.g. hangup, transfer) are also
	// unavailable.
	PostConversationSettings PostConversationSettingsReqParam `json:"post_conversation_settings,omitzero"`
	PrivacySettings          PrivacySettingsParam             `json:"privacy_settings,omitzero"`
	// Tags associated with the assistant. Tags can also be managed with the assistant
	// tag endpoints.
	Tags              []string               `json:"tags,omitzero"`
	TelephonySettings TelephonySettingsParam `json:"telephony_settings,omitzero"`
	// IDs of shared tools to attach to the assistant. New integrations should prefer
	// `tool_ids` over inline `tools`. On update, a sent `tool_ids` array fully
	// replaces the assistant's attached shared tools; omit the field to leave them
	// unchanged. Single-instance tool types are counted across inline `tools` and
	// `tool_ids` combined, so attaching a shared tool of such a type when an instance
	// already exists returns HTTP 400 with error code 10015.
	ToolIDs []string `json:"tool_ids,omitzero"`
	// Deprecated for new integrations. Inline tool definitions available to the
	// assistant. Prefer `tool_ids` to attach shared tools created with the AI Tools
	// endpoints. On update, a sent `tools` array fully replaces the assistant's inline
	// tools; omit the field to leave the inline tools unchanged. Each tool type except
	// `function`, `webhook`, and `client_side_tool` allows at most one instance per
	// assistant, counted across inline `tools` and shared `tool_ids` combined —
	// sending a duplicate of such a type returns HTTP 400 with error code 10015.
	// Responses merge shared tools into `tools` with `shared: true`; when updating,
	// omit those tools from the `tools` array and manage them through `tool_ids`
	// instead.
	Tools         []AssistantToolUnionParam            `json:"tools,omitzero"`
	Transcription TranscriptionSettingsParam           `json:"transcription,omitzero"`
	VoiceSettings InferenceEmbeddingVoiceSettingsParam `json:"voice_settings,omitzero"`
	// Streams conversation and telephony events to a WebSocket server you host, and
	// accepts messages injected back into the conversation. Telnyx opens the
	// connection as a client, once per conversation. Delivery is best effort
	// throughout: while the connection is down events are dropped rather than queued,
	// and no socket failure is ever allowed to affect the call.
	WebsocketSettings WebsocketSettingsParam `json:"websocket_settings,omitzero"`
	// Configuration settings for the assistant's web widget.
	WidgetSettings WidgetSettingsParam `json:"widget_settings,omitzero"`
	paramObj
}

func (r AIAssistantUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantDeleteParams struct {
	// Permanently delete the assistant immediately instead of soft-deleting it to the
	// Recently Deleted list, where it stays restorable for 30 days.
	HardDelete param.Opt[bool] `query:"hard_delete,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIAssistantDeleteParams]'s query parameters as
// `url.Values`.
func (r AIAssistantDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AIAssistantChatParams struct {
	// The message content sent by the client to the assistant
	Content string `json:"content" api:"required"`
	// A unique identifier for the conversation thread, used to maintain context
	ConversationID string `json:"conversation_id" api:"required"`
	// The optional display name of the user sending the message
	Name param.Opt[string] `json:"name,omitzero"`
	// When true, the response is streamed as Server-Sent Events (`text/event-stream`):
	// `delta` events carry content fragments as they are generated, a final `done`
	// event carries the full content plus `whatsapp_template`, and a terminal `error`
	// event reports failures that happen after streaming started. When false
	// (default), the response is a single JSON object.
	Stream param.Opt[bool] `json:"stream,omitzero"`
	paramObj
}

func (r AIAssistantChatParams) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantChatParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantChatParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIAssistantCloneParams struct {
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

type AIAssistantImportsParams struct {
	// Integration secret pointer that refers to the API key for the external provider.
	// This should be an identifier for an integration secret created via
	// /v2/integration_secrets.
	APIKeyRef string `json:"api_key_ref" api:"required"`
	// The external provider to import assistants from.
	//
	// Any of "elevenlabs", "vapi", "retell".
	Provider       AIAssistantImportsParamsProvider `json:"provider,omitzero" api:"required"`
	IdempotencyKey param.Opt[string]                `header:"Idempotency-Key,omitzero" json:"-"`
	// Optional list of assistant IDs to import from the external provider. If not
	// provided, all assistants will be imported.
	ImportIDs []string `json:"import_ids,omitzero"`
	paramObj
}

func (r AIAssistantImportsParams) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantImportsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantImportsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The external provider to import assistants from.
type AIAssistantImportsParamsProvider string

const (
	AIAssistantImportsParamsProviderElevenlabs AIAssistantImportsParamsProvider = "elevenlabs"
	AIAssistantImportsParamsProviderVapi       AIAssistantImportsParamsProvider = "vapi"
	AIAssistantImportsParamsProviderRetell     AIAssistantImportsParamsProvider = "retell"
)

type AIAssistantSendSMSParams struct {
	From                     string                                                       `json:"from" api:"required"`
	To                       string                                                       `json:"to" api:"required"`
	ShouldCreateConversation param.Opt[bool]                                              `json:"should_create_conversation,omitzero"`
	Text                     param.Opt[string]                                            `json:"text,omitzero"`
	IdempotencyKey           param.Opt[string]                                            `header:"Idempotency-Key,omitzero" json:"-"`
	ConversationMetadata     map[string]AIAssistantSendSMSParamsConversationMetadataUnion `json:"conversation_metadata,omitzero"`
	paramObj
}

func (r AIAssistantSendSMSParams) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantSendSMSParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantSendSMSParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AIAssistantSendSMSParamsConversationMetadataUnion struct {
	OfString param.Opt[string] `json:",omitzero,inline"`
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfBool   param.Opt[bool]   `json:",omitzero,inline"`
	paramUnion
}

func (u AIAssistantSendSMSParamsConversationMetadataUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfInt, u.OfBool)
}
func (u *AIAssistantSendSMSParamsConversationMetadataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AIAssistantSendSMSParamsConversationMetadataUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfInt) {
		return &u.OfInt.Value
	} else if !param.IsOmitted(u.OfBool) {
		return &u.OfBool.Value
	}
	return nil
}

type AIAssistantWhatsappParams struct {
	// Instruction for the assistant, including the values for the template variables,
	// e.g. `Send the login verification code 482913 to the customer.`
	Content string `json:"content" api:"required"`
	// WhatsApp number on your account to send from, in E.164 format. Its messaging
	// profile must have this assistant configured.
	From string `json:"from" api:"required"`
	// Customer to message, as an E.164 phone number or a WhatsApp business-scoped user
	// ID (BSUID).
	To             string            `json:"to" api:"required"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Metadata stored on the conversation. Keys starting with `telnyx_` and the
	// `assistant_id` key are reserved.
	ConversationMetadata map[string]AIAssistantWhatsappParamsConversationMetadataUnion `json:"conversation_metadata,omitzero"`
	paramObj
}

func (r AIAssistantWhatsappParams) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantWhatsappParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantWhatsappParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AIAssistantWhatsappParamsConversationMetadataUnion struct {
	OfString param.Opt[string] `json:",omitzero,inline"`
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfBool   param.Opt[bool]   `json:",omitzero,inline"`
	paramUnion
}

func (u AIAssistantWhatsappParamsConversationMetadataUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfInt, u.OfBool)
}
func (u *AIAssistantWhatsappParamsConversationMetadataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AIAssistantWhatsappParamsConversationMetadataUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfInt) {
		return &u.OfInt.Value
	} else if !param.IsOmitted(u.OfBool) {
		return &u.OfBool.Value
	}
	return nil
}
