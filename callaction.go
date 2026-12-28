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
	shimjson "github.com/team-telnyx/telnyx-go/v4/internal/encoding/json"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/team-telnyx/telnyx-go/v4/shared"
	"github.com/tidwall/gjson"
)

// Call Control command operations
//
// CallActionService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCallActionService] method instead.
type CallActionService struct {
	Options []option.RequestOption
}

// NewCallActionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCallActionService(opts ...option.RequestOption) (r CallActionService) {
	r = CallActionService{}
	r.Options = opts
	return
}

// Add messages to the conversation started by an AI assistant on the call.
func (r *CallActionService) AddAIAssistantMessages(ctx context.Context, callControlID string, body CallActionAddAIAssistantMessagesParams, opts ...option.RequestOption) (res *CallActionAddAIAssistantMessagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/ai_assistant_add_messages", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Answer an incoming call. You must issue this command before executing subsequent
// commands on an incoming call.
//
// To answer with an AI assistant, include `assistant.id` and any per-call
// overrides in the `assistant` object. Telnyx attempts to warm up the assistant
// before answering the call, then starts the assistant automatically when the call
// is answered. Do not also send `ai_assistant_start` for this flow. The HTTP
// success response can arrive before the call is answered; use the `call.answered`
// webhook to track the answer. If warm-up fails, Telnyx falls back to starting the
// assistant after answering.
//
// When `assistant.id` is supplied, obtain the conversation ID from
// `data.payload.conversation_id` in the
// [call.conversation.created](/api-reference/callbacks/call-conversation-created)
// webhook and correlate it using `data.payload.call_control_id`. The `answer` HTTP
// response does not include `conversation_id`. The created event is emitted during
// assistant startup and does not indicate that the assistant is ready to speak.
//
// Set the assistant voice with `assistant.voice_settings.voice` and speech-to-text
// settings with `assistant.transcription`. You can reuse one stored assistant with
// different per-call settings. Warm-up prepares assistant configuration and
// dependencies; it does not wait for the greeting audio to be ready or guarantee
// zero silence after answer. A plain `answer` followed by `ai_assistant_start`
// performs assistant startup after the call has already been answered.
//
// **Expected Webhooks:**
//
//   - `call.answered`
//   - `call.conversation.created` when the requested assistant conversation is
//     created
//   - `call.hold` and `call.unhold` if the call is held/unheld
//   - `call.deepfake_detection.result` if `deepfake_detection` was enabled
//   - `call.deepfake_detection.error` if `deepfake_detection` was enabled and an
//     error occurred
//   - `streaming.started`, `streaming.stopped` or `streaming.failed` if `stream_url`
//     was set
//
// When the `record` parameter is set to `record-from-answer`, the response will
// include a `recording_id` field.
func (r *CallActionService) Answer(ctx context.Context, callControlID string, body CallActionAnswerParams, opts ...option.RequestOption) (res *CallActionAnswerResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/answer", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Bridge two call control calls.
//
// **Expected Webhooks:**
//
// - `call.bridged` for Leg A
// - `call.bridged` for Leg B
func (r *CallActionService) Bridge(ctx context.Context, callControlIDToBridge string, body CallActionBridgeParams, opts ...option.RequestOption) (res *CallActionBridgeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlIDToBridge == "" {
		err = errors.New("missing required call_control_id_to_bridge parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/bridge", url.PathEscape(callControlIDToBridge))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Places the call into a queue, where it waits until it is removed or bridged to
// another leg. Queue behavior is configured through the request body.
func (r *CallActionService) Enqueue(ctx context.Context, callControlID string, body CallActionEnqueueParams, opts ...option.RequestOption) (res *CallActionEnqueueResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/enqueue", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Gather DTMF signals to build interactive menus.
//
// You can pass a list of valid digits. The `Answer` command must be issued before
// the `gather` command.
//
// **Expected Webhooks:**
//
// - `call.dtmf.received` (you may receive many of these webhooks)
// - `call.gather.ended`
func (r *CallActionService) Gather(ctx context.Context, callControlID string, body CallActionGatherParams, opts ...option.RequestOption) (res *CallActionGatherResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/gather", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Gather parameters defined in the request payload using a voice assistant.
//
// You can pass parameters described as a JSON Schema object and the voice
// assistant will attempt to gather these informations.
//
// **Expected Webhooks:**
//
//   - [`call.conversation.created`](/api-reference/callbacks/call-conversation-created)
//     includes `conversation_id` during startup
//   - `call.ai_gather.ended`
//   - `call.conversation.ended`
//   - `call.ai_gather.partial_results` (if `send_partial_results` is set to `true`)
//   - `call.ai_gather.message_history_updated` (if `send_message_history_updates` is
//     set to `true`)
func (r *CallActionService) GatherUsingAI(ctx context.Context, callControlID string, body CallActionGatherUsingAIParams, opts ...option.RequestOption) (res *CallActionGatherUsingAIResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/gather_using_ai", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Play an audio file on the call until the required DTMF signals are gathered to
// build interactive menus.
//
// You can pass a list of valid digits along with an 'invalid_audio_url', which
// will be played back at the beginning of each prompt. Playback will be
// interrupted when a DTMF signal is received. The
// `Answer command must be issued before the `gather_using_audio` command.
//
// **Expected Webhooks:**
//
// - `call.playback.started`
// - `call.playback.ended`
// - `call.dtmf.received` (you may receive many of these webhooks)
// - `call.gather.ended`
func (r *CallActionService) GatherUsingAudio(ctx context.Context, callControlID string, body CallActionGatherUsingAudioParams, opts ...option.RequestOption) (res *CallActionGatherUsingAudioResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/gather_using_audio", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Convert text to speech and play it on the call until the required DTMF signals
// are gathered to build interactive menus.
//
// You can pass a list of valid digits along with an 'invalid_payload', which will
// be played back at the beginning of each prompt. Speech will be interrupted when
// a DTMF signal is received. The `Answer` command must be issued before the
// `gather_using_speak` command.
//
// **Expected Webhooks:**
//
// - `call.dtmf.received` (you may receive many of these webhooks)
// - `call.gather.ended`
func (r *CallActionService) GatherUsingSpeak(ctx context.Context, callControlID string, body CallActionGatherUsingSpeakParams, opts ...option.RequestOption) (res *CallActionGatherUsingSpeakResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/gather_using_speak", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Hang up the call.
//
// **Expected Webhooks:**
//
// - `call.hangup`
// - `call.recording.saved`
func (r *CallActionService) Hangup(ctx context.Context, callControlID string, body CallActionHangupParams, opts ...option.RequestOption) (res *CallActionHangupResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/hangup", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Add a participant to an existing AI assistant conversation. Use this command to
// bring an additional call leg into a running AI conversation.
func (r *CallActionService) JoinAIAssistant(ctx context.Context, callControlID string, body CallActionJoinAIAssistantParams, opts ...option.RequestOption) (res *CallActionJoinAIAssistantResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/ai_assistant_join", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Removes the call from the queue it is currently waiting in. The call remains
// active and can be directed with further call commands.
func (r *CallActionService) LeaveQueue(ctx context.Context, callControlID string, body CallActionLeaveQueueParams, opts ...option.RequestOption) (res *CallActionLeaveQueueResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/leave_queue", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Pause recording the call. Recording can be resumed via Resume recording command.
//
// **Expected Webhooks:**
//
// There are no webhooks associated with this command.
func (r *CallActionService) PauseRecording(ctx context.Context, callControlID string, body CallActionPauseRecordingParams, opts ...option.RequestOption) (res *CallActionPauseRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/record_pause", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Collect payment details from the caller using DTMF and either charge or tokenize
// the payment method through a configured Pay connector. Pay pauses active call
// recordings while sensitive payment details are collected.
//
// When `payment_token` is supplied, the DTMF collection steps are skipped and the
// existing token is sent to the connector.
//
// **Expected Webhooks:**
//
// - `call.payment.progress`
// - `call.payment.completed`
// - `call.speak.failed` (only when a prompt cannot be played)
//
// **Test mode card numbers:** `4111111111111111` (Visa), `5555555555554444`
// (Mastercard), `378282246310005` (American Express), `6011111111111117`
// (Discover), `3065930009020004` (Diners Club), `3566002020360505` (JCB),
// `6200000000000005` (UnionPay), and `6771798021000008` (Maestro). Test-mode
// connectors reject other card numbers before contacting the configured processor.
// The UnionPay and Maestro numbers are accepted for processor testing, but Pay
// currently does not emit a card type for them.
func (r *CallActionService) Pay(ctx context.Context, callControlID string, body CallActionPayParams, opts ...option.RequestOption) (res *CallActionPayResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/pay", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Initiate a SIP Refer on a Call Control call. You can initiate a SIP Refer at any
// point in the duration of a call.
//
// **Expected Webhooks:**
//
// - `call.refer.started`
// - `call.refer.completed`
// - `call.refer.failed`
func (r *CallActionService) Refer(ctx context.Context, callControlID string, body CallActionReferParams, opts ...option.RequestOption) (res *CallActionReferResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/refer", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Reject an incoming call.
//
// **Expected Webhooks:**
//
// - `call.hangup`
func (r *CallActionService) Reject(ctx context.Context, callControlID string, body CallActionRejectParams, opts ...option.RequestOption) (res *CallActionRejectResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/reject", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Resume recording the call.
//
// **Expected Webhooks:**
//
// There are no webhooks associated with this command.
func (r *CallActionService) ResumeRecording(ctx context.Context, callControlID string, body CallActionResumeRecordingParams, opts ...option.RequestOption) (res *CallActionResumeRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/record_resume", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Sends DTMF tones from this leg. DTMF tones will be heard by the other end of the
// call.
//
// **Expected Webhooks:**
//
// There are no webhooks associated with this command.
func (r *CallActionService) SendDtmf(ctx context.Context, callControlID string, body CallActionSendDtmfParams, opts ...option.RequestOption) (res *CallActionSendDtmfResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/send_dtmf", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Sends SIP info from this leg.
//
// **Expected Webhooks:**
//
// - `call.sip_info.received` (to be received on the target call leg)
func (r *CallActionService) SendSipInfo(ctx context.Context, callControlID string, body CallActionSendSipInfoParams, opts ...option.RequestOption) (res *CallActionSendSipInfoResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/send_sip_info", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Convert text to speech and play it back on the call. If multiple speak text
// commands are issued consecutively, the audio files will be placed in a queue
// awaiting playback.
//
// **Expected Webhooks:**
//
// - `call.speak.started`
// - `call.speak.ended`
func (r *CallActionService) Speak(ctx context.Context, callControlID string, body CallActionSpeakParams, opts ...option.RequestOption) (res *CallActionSpeakResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/speak", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start an AI assistant on the call.
//
// **Expected Webhooks:**
//
//   - [`call.conversation.created`](/api-reference/callbacks/call-conversation-created)
//     includes `conversation_id` during startup
//   - `call.conversation.ended`
//   - `call.conversation_insights.generated`
//   - [`call.conversation.messages_added`](/api-reference/callbacks/call-conversation-messages-added)
//     (if the assistant has `telephony_settings.send_conversation_message_events`
//     enabled)
//   - `call.ai_gather.message_history_updated` (if `send_message_history_updates` is
//     set to `true`, or the assistant has
//     `telephony_settings.send_message_history_updates` enabled)
func (r *CallActionService) StartAIAssistant(ctx context.Context, callControlID string, body CallActionStartAIAssistantParams, opts ...option.RequestOption) (res *CallActionStartAIAssistantResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/ai_assistant_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start a Conversation Relay session on an active call. Conversation Relay
// connects the call audio to your WebSocket so your application can exchange
// realtime messages with the caller while Telnyx handles speech recognition and
// text-to-speech. Only one AI Assistant or Conversation Relay session can be
// active on a call at a time.
//
// **Expected Webhooks:**
//
//   - `call.conversation.ended` - Sent when the Conversation Relay session ends. If
//     the customer WebSocket disconnects, the webhook payload `reason` is
//     `customer_disconnect`.
func (r *CallActionService) StartConversationRelay(ctx context.Context, callControlID string, body CallActionStartConversationRelayParams, opts ...option.RequestOption) (res *CallActionStartConversationRelayResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/conversation_relay_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Call forking allows you to stream the media from a call to a specific target in
// realtime. This stream can be used to enable realtime audio analysis to support a
// variety of use cases, including fraud detection, or the creation of AI-generated
// audio responses. Requests must specify either the `target` attribute or the `rx`
// and `tx` attributes.
//
// **Expected Webhooks:**
//
// - `call.fork.started`
// - `call.fork.stopped`
func (r *CallActionService) StartForking(ctx context.Context, callControlID string, body CallActionStartForkingParams, opts ...option.RequestOption) (res *CallActionStartForkingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/fork_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start noise suppression on an active call to reduce background noise.
func (r *CallActionService) StartNoiseSuppression(ctx context.Context, callControlID string, body CallActionStartNoiseSuppressionParams, opts ...option.RequestOption) (res *CallActionStartNoiseSuppressionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/suppression_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Play an audio file on the call. If multiple play audio commands are issued
// consecutively, the audio files will be placed in a queue awaiting playback.
//
// _Notes:_
//
//   - When `overlay` is enabled, `target_legs` is limited to `self`.
//   - A customer cannot Play Audio with `overlay=true` unless there is a Play Audio
//     with `overlay=false` actively playing.
//
// **Expected Webhooks:**
//
// - `call.playback.started`
// - `call.playback.ended`
func (r *CallActionService) StartPlayback(ctx context.Context, callControlID string, body CallActionStartPlaybackParams, opts ...option.RequestOption) (res *CallActionStartPlaybackResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/playback_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start recording the call. Recording will stop on call hang-up, or can be
// initiated via the Stop Recording command.
//
// **Expected Webhooks:**
//
// - `call.recording.saved`
// - `call.recording.transcription.saved`
// - `call.recording.error`
func (r *CallActionService) StartRecording(ctx context.Context, callControlID string, body CallActionStartRecordingParams, opts ...option.RequestOption) (res *CallActionStartRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/record_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start siprec session to configured in SIPREC connector SRS.
//
// **Expected Webhooks:**
//
// - `siprec.started`
// - `siprec.stopped`
// - `siprec.failed`
func (r *CallActionService) StartSiprec(ctx context.Context, callControlID string, body CallActionStartSiprecParams, opts ...option.RequestOption) (res *CallActionStartSiprecResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/siprec_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start streaming the media from a call to a specific WebSocket address or
// Dialogflow connection in near-realtime. Audio will be delivered as
// base64-encoded RTP payload (raw audio), wrapped in JSON payloads.
//
// Please find more details about media streaming messages specification under the
// [link](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming).
//
// **Expected Webhooks:**
//
// - `streaming.started`
// - `streaming.stopped`
// - `streaming.failed`
func (r *CallActionService) StartStreaming(ctx context.Context, callControlID string, body CallActionStartStreamingParams, opts ...option.RequestOption) (res *CallActionStartStreamingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/streaming_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Start real-time transcription. Transcription will stop on call hang-up, or can
// be initiated via the Transcription stop command.
//
// **Expected Webhooks:**
//
// - `call.transcription`
func (r *CallActionService) StartTranscription(ctx context.Context, callControlID string, body CallActionStartTranscriptionParams, opts ...option.RequestOption) (res *CallActionStartTranscriptionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/transcription_start", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stops the AI assistant currently engaged on the call. The call remains active
// and can continue with other call control commands.
func (r *CallActionService) StopAIAssistant(ctx context.Context, callControlID string, body CallActionStopAIAssistantParams, opts ...option.RequestOption) (res *CallActionStopAIAssistantResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/ai_assistant_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop the active Conversation Relay session on a call.
func (r *CallActionService) StopConversationRelay(ctx context.Context, callControlID string, body CallActionStopConversationRelayParams, opts ...option.RequestOption) (res *CallActionStopConversationRelayResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/conversation_relay_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop forking a call.
//
// **Expected Webhooks:**
//
// - `call.fork.stopped`
func (r *CallActionService) StopForking(ctx context.Context, callControlID string, body CallActionStopForkingParams, opts ...option.RequestOption) (res *CallActionStopForkingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/fork_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop current gather.
//
// **Expected Webhooks:**
//
// - `call.gather.ended`
func (r *CallActionService) StopGather(ctx context.Context, callControlID string, body CallActionStopGatherParams, opts ...option.RequestOption) (res *CallActionStopGatherResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/gather_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop noise suppression previously started on an active call.
func (r *CallActionService) StopNoiseSuppression(ctx context.Context, callControlID string, body CallActionStopNoiseSuppressionParams, opts ...option.RequestOption) (res *CallActionStopNoiseSuppressionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/suppression_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop audio being played on the call.
//
// **Expected Webhooks:**
//
// - `call.playback.ended` or `call.speak.ended`
func (r *CallActionService) StopPlayback(ctx context.Context, callControlID string, body CallActionStopPlaybackParams, opts ...option.RequestOption) (res *CallActionStopPlaybackResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/playback_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop recording the call.
//
// **Expected Webhooks:**
//
// - `call.recording.saved`
func (r *CallActionService) StopRecording(ctx context.Context, callControlID string, body CallActionStopRecordingParams, opts ...option.RequestOption) (res *CallActionStopRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/record_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop SIPREC session.
//
// **Expected Webhooks:**
//
// - `siprec.stopped`
func (r *CallActionService) StopSiprec(ctx context.Context, callControlID string, body CallActionStopSiprecParams, opts ...option.RequestOption) (res *CallActionStopSiprecResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/siprec_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop streaming a call to a WebSocket.
//
// **Expected Webhooks:**
//
// - `streaming.stopped`
func (r *CallActionService) StopStreaming(ctx context.Context, callControlID string, body CallActionStopStreamingParams, opts ...option.RequestOption) (res *CallActionStopStreamingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/streaming_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stops real-time transcription on the call. Transcription webhooks cease once the
// command takes effect; the call itself is unaffected.
func (r *CallActionService) StopTranscription(ctx context.Context, callControlID string, body CallActionStopTranscriptionParams, opts ...option.RequestOption) (res *CallActionStopTranscriptionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/transcription_stop", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Switch the supervisor role for a bridged call. This allows switching between
// different supervisor modes during an active call
func (r *CallActionService) SwitchSupervisorRole(ctx context.Context, callControlID string, body CallActionSwitchSupervisorRoleParams, opts ...option.RequestOption) (res *CallActionSwitchSupervisorRoleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/switch_supervisor_role", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Transfer a call to a new destination. If the transfer is unsuccessful, a
// `call.hangup` webhook for the other call (Leg B) will be sent indicating that
// the transfer could not be completed. The original call will remain active and
// may be issued additional commands, potentially transfering the call to an
// alternate destination.
//
// **Expected Webhooks:**
//
//   - `call.initiated`
//   - `call.bridged` to Leg B
//   - `call.answered` or `call.hangup`
//   - `call.machine.detection.ended` if `answering_machine_detection` was requested
//   - `call.machine.greeting.ended` if `answering_machine_detection` was requested
//     to detect the end of machine greeting
//   - `call.machine.premium.detection.ended` if
//     `answering_machine_detection=premium` was requested
//   - `call.machine.premium.greeting.ended` if `answering_machine_detection=premium`
//     was requested and a beep was detected
//   - `call.machine.premium.call_screening.detected` if
//     `answering_machine_detection=premium_ios_call_screening_detection` was
//     requested and an Apple Call Screening tone was detected
func (r *CallActionService) Transfer(ctx context.Context, callControlID string, body CallActionTransferParams, opts ...option.RequestOption) (res *CallActionTransferResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/transfer", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Updates the client state associated with the call. Client state is an opaque
// value echoed back in subsequent webhooks for the call, letting you correlate
// events with your application's state.
func (r *CallActionService) UpdateClientState(ctx context.Context, callControlID string, body CallActionUpdateClientStateParams, opts ...option.RequestOption) (res *CallActionUpdateClientStateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if callControlID == "" {
		err = errors.New("missing required call_control_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("calls/%s/actions/client_state_update", url.PathEscape(callControlID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// The properties ID, Role are required.
type AIAssistantJoinParticipantParam struct {
	// The call_control_id of the participant to add to the conversation.
	ID string `json:"id" api:"required"`
	// The role of the participant in the conversation.
	//
	// Any of "user".
	Role AIAssistantJoinParticipantRole `json:"role,omitzero" api:"required"`
	// Display name for the participant.
	Name param.Opt[string] `json:"name,omitzero"`
	// Determines what happens to the conversation when this participant hangs up.
	//
	// Any of "continue_conversation", "end_conversation".
	OnHangup AIAssistantJoinParticipantOnHangup `json:"on_hangup,omitzero"`
	paramObj
}

func (r AIAssistantJoinParticipantParam) MarshalJSON() (data []byte, err error) {
	type shadow AIAssistantJoinParticipantParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIAssistantJoinParticipantParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role of the participant in the conversation.
type AIAssistantJoinParticipantRole string

const (
	AIAssistantJoinParticipantRoleUser AIAssistantJoinParticipantRole = "user"
)

// Determines what happens to the conversation when this participant hangs up.
type AIAssistantJoinParticipantOnHangup string

const (
	AIAssistantJoinParticipantOnHangupContinueConversation AIAssistantJoinParticipantOnHangup = "continue_conversation"
	AIAssistantJoinParticipantOnHangupEndConversation      AIAssistantJoinParticipantOnHangup = "end_conversation"
)

// Messages sent by the model in response to user messages.
//
// The property Role is required.
type AssistantMessageParam struct {
	// The role of the messages author, in this case `assistant`.
	//
	// Any of "assistant".
	Role AssistantMessageRole `json:"role,omitzero" api:"required"`
	// The contents of the assistant message. Required unless `tool_calls`
	Content param.Opt[string] `json:"content,omitzero"`
	// Metadata to add to the message
	Metadata map[string]any `json:"metadata,omitzero"`
	// The tool calls generated by the model, such as function calls.
	ToolCalls []AssistantMessageToolCallParam `json:"tool_calls,omitzero"`
	paramObj
}

func (r AssistantMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role of the messages author, in this case `assistant`.
type AssistantMessageRole string

const (
	AssistantMessageRoleAssistant AssistantMessageRole = "assistant"
)

// A call to a function tool created by the model.
//
// The properties ID, Function, Type are required.
type AssistantMessageToolCallParam struct {
	// The ID of the tool call.
	ID string `json:"id" api:"required"`
	// The function that the model called.
	Function AssistantMessageToolCallsFunctionParam `json:"function,omitzero" api:"required"`
	// The type of the tool. Currently, only `function` is supported.
	//
	// Any of "function".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r AssistantMessageToolCallParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantMessageToolCallParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantMessageToolCallParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AssistantMessageToolCallParam](
		"type", "function",
	)
}

// The function that the model called.
//
// The property Name is required.
type AssistantMessageToolCallsFunctionParam struct {
	// The name of the function to call.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r AssistantMessageToolCallsFunctionParam) MarshalJSON() (data []byte, err error) {
	type shadow AssistantMessageToolCallsFunctionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssistantMessageToolCallsFunctionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Type is required.
type AwsVoiceSettingsParam struct {
	// Voice settings provider type
	//
	// Any of "aws".
	Type        AwsVoiceSettingsType `json:"type,omitzero" api:"required"`
	ExtraFields map[string]any       `json:"-"`
	paramObj
}

func (r AwsVoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow AwsVoiceSettingsParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *AwsVoiceSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Voice settings provider type
type AwsVoiceSettingsType string

const (
	AwsVoiceSettingsTypeAws AwsVoiceSettingsType = "aws"
)

type CallControlCommandResult struct {
	Result string `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallControlCommandResult) RawJSON() string { return r.JSON.raw }
func (r *CallControlCommandResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallControlCommandResultWithConversationID struct {
	// The ID of the conversation created by the command.
	ConversationID string `json:"conversation_id" format:"uuid"`
	Result         string `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationID respjson.Field
		Result         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallControlCommandResultWithConversationID) RawJSON() string { return r.JSON.raw }
func (r *CallControlCommandResultWithConversationID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func ConversationRelayBackgroundAudioParamOfPredefinedMedia(type_ string, value string) ConversationRelayBackgroundAudioUnionParam {
	var variant ConversationRelayBackgroundAudioPredefinedMediaParam
	variant.Type = type_
	variant.Value = value
	return ConversationRelayBackgroundAudioUnionParam{OfPredefinedMedia: &variant}
}

func ConversationRelayBackgroundAudioParamOfMediaURL(type_ string, value string) ConversationRelayBackgroundAudioUnionParam {
	var variant ConversationRelayBackgroundAudioMediaURLParam
	variant.Type = type_
	variant.Value = value
	return ConversationRelayBackgroundAudioUnionParam{OfMediaURL: &variant}
}

func ConversationRelayBackgroundAudioParamOfMediaName(type_ string, value string) ConversationRelayBackgroundAudioUnionParam {
	var variant ConversationRelayBackgroundAudioMediaNameParam
	variant.Type = type_
	variant.Value = value
	return ConversationRelayBackgroundAudioUnionParam{OfMediaName: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ConversationRelayBackgroundAudioUnionParam struct {
	OfPredefinedMedia *ConversationRelayBackgroundAudioPredefinedMediaParam `json:",omitzero,inline"`
	OfMediaURL        *ConversationRelayBackgroundAudioMediaURLParam        `json:",omitzero,inline"`
	OfMediaName       *ConversationRelayBackgroundAudioMediaNameParam       `json:",omitzero,inline"`
	paramUnion
}

func (u ConversationRelayBackgroundAudioUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfPredefinedMedia, u.OfMediaURL, u.OfMediaName)
}
func (u *ConversationRelayBackgroundAudioUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *ConversationRelayBackgroundAudioUnionParam) asAny() any {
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
func (u ConversationRelayBackgroundAudioUnionParam) GetVolume() *float64 {
	if vt := u.OfPredefinedMedia; vt != nil {
		return &vt.Volume
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u ConversationRelayBackgroundAudioUnionParam) GetType() *string {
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
func (u ConversationRelayBackgroundAudioUnionParam) GetValue() *string {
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
	apijson.RegisterUnion[ConversationRelayBackgroundAudioUnionParam](
		"",
		apijson.Variant[ConversationRelayBackgroundAudioPredefinedMediaParam](gjson.JSON),
		apijson.Variant[ConversationRelayBackgroundAudioMediaURLParam](gjson.JSON),
		apijson.Variant[ConversationRelayBackgroundAudioMediaNameParam](gjson.JSON),
	)
}

// The properties Type, Value are required.
type ConversationRelayBackgroundAudioPredefinedMediaParam struct {
	// Select from predefined media options.
	//
	// Any of "predefined_media".
	Type string `json:"type,omitzero" api:"required"`
	// The predefined media to use. `silence` plays no background audio.
	//
	// Any of "office", "silence".
	Value string `json:"value,omitzero" api:"required"`
	// Volume level for the predefined background audio, from 0.0 to 1.0 in 0.1
	// increments. `0.0` plays silence.
	//
	// Any of 0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1.
	Volume float64 `json:"volume,omitzero"`
	paramObj
}

func (r ConversationRelayBackgroundAudioPredefinedMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow ConversationRelayBackgroundAudioPredefinedMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ConversationRelayBackgroundAudioPredefinedMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ConversationRelayBackgroundAudioPredefinedMediaParam](
		"type", "predefined_media",
	)
	apijson.RegisterFieldValidator[ConversationRelayBackgroundAudioPredefinedMediaParam](
		"value", "office", "silence",
	)
	apijson.RegisterFieldValidator[ConversationRelayBackgroundAudioPredefinedMediaParam](
		"volume", 0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1,
	)
}

// The properties Type, Value are required.
type ConversationRelayBackgroundAudioMediaURLParam struct {
	// Provide a direct URL to an audio file. The audio loops during the relay session.
	//
	// Any of "media_url".
	Type string `json:"type,omitzero" api:"required"`
	// Absolute HTTP(S) URL of an MP3 or WAV file.
	Value string `json:"value" api:"required" format:"uri"`
	paramObj
}

func (r ConversationRelayBackgroundAudioMediaURLParam) MarshalJSON() (data []byte, err error) {
	type shadow ConversationRelayBackgroundAudioMediaURLParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ConversationRelayBackgroundAudioMediaURLParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ConversationRelayBackgroundAudioMediaURLParam](
		"type", "media_url",
	)
}

// The properties Type, Value are required.
type ConversationRelayBackgroundAudioMediaNameParam struct {
	// Reference a previously uploaded media by its name from Telnyx Media Storage.
	//
	// Any of "media_name".
	Type string `json:"type,omitzero" api:"required"`
	// The `media_name` of a media asset created with the
	// [Media Storage API](/api-reference/media-storage-api/upload-media). The audio
	// loops during the relay session.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r ConversationRelayBackgroundAudioMediaNameParam) MarshalJSON() (data []byte, err error) {
	type shadow ConversationRelayBackgroundAudioMediaNameParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ConversationRelayBackgroundAudioMediaNameParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ConversationRelayBackgroundAudioMediaNameParam](
		"type", "media_name",
	)
}

// Controls when caller input can interrupt assistant speech. `any` allows speech
// or DTMF interruptions; `none` disables interruptions; `speech` allows speech
// only; `dtmf` allows DTMF only.
type ConversationRelayInterruptible string

const (
	ConversationRelayInterruptibleNone   ConversationRelayInterruptible = "none"
	ConversationRelayInterruptibleAny    ConversationRelayInterruptible = "any"
	ConversationRelayInterruptibleSpeech ConversationRelayInterruptible = "speech"
	ConversationRelayInterruptibleDtmf   ConversationRelayInterruptible = "dtmf"
)

// Engine-specific transcription settings for Conversation Relay. This accepts the
// same provider-specific options used by the Call Transcription Start command,
// such as `transcription_model`, without requiring the engine discriminator to be
// repeated inside this object. With Deepgram Flux (`deepgram/flux`),
// `interim_results`, `eot_threshold` and `eager_eot_threshold` control the interim
// prompts and the `eagerEndOfTurn` and `turnResumed` frames sent to your WebSocket
// server.
type ConversationRelayTranscriptionEngineConfigParam struct {
	// Deepgram Flux: confidence at which an `eagerEndOfTurn` frame is sent before the
	// final prompt, followed by `turnResumed` if the caller keeps talking. When
	// omitted, these frames are not sent.
	EagerEotThreshold param.Opt[float64] `json:"eager_eot_threshold,omitzero"`
	// Deepgram Flux: confidence required to end the caller's turn.
	EotThreshold param.Opt[float64] `json:"eot_threshold,omitzero"`
	// Deepgram Flux: send interim transcripts as `prompt` frames with `last: false`.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	ExtraFields    map[string]any  `json:"-"`
	paramObj
}

func (r ConversationRelayTranscriptionEngineConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow ConversationRelayTranscriptionEngineConfigParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ConversationRelayTranscriptionEngineConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Language to transcribe. Deepgram's medical and phonecall models support English
// only.
type DeepgramEnglishTranscriptionLanguage string

const (
	DeepgramEnglishTranscriptionLanguageEn   DeepgramEnglishTranscriptionLanguage = "en"
	DeepgramEnglishTranscriptionLanguageEnUs DeepgramEnglishTranscriptionLanguage = "en-US"
	DeepgramEnglishTranscriptionLanguageEnAu DeepgramEnglishTranscriptionLanguage = "en-AU"
	DeepgramEnglishTranscriptionLanguageEnGB DeepgramEnglishTranscriptionLanguage = "en-GB"
	DeepgramEnglishTranscriptionLanguageEnIn DeepgramEnglishTranscriptionLanguage = "en-IN"
	DeepgramEnglishTranscriptionLanguageEnNz DeepgramEnglishTranscriptionLanguage = "en-NZ"
)

// Deepgram Flux (English), a conversational speech recognition model with built-in
// end-of-turn detection. `smart_format`, `utterance_end_ms`, `hints` and
// `keywords_boosting` do not apply to Flux.
//
// The properties TranscriptionEngine, TranscriptionModel are required.
type DeepgramFluxConfigParam struct {
	// Any of "Deepgram".
	TranscriptionEngine DeepgramFluxConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Any of "deepgram/flux".
	TranscriptionModel DeepgramFluxConfigTranscriptionModel `json:"transcription_model,omitzero" api:"required"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Keyterm prompting. Up to 100 domain-specific terms or brand names to bias
	// recognition toward. Supported on Nova-3 and Flux models (`deepgram/nova-3`,
	// `deepgram/nova-3-medical`, `deepgram/flux`, `deepgram/flux-multi`); use `hints`
	// on Nova-2.
	Keyterms []string `json:"keyterms,omitzero"`
	// Language to transcribe. `deepgram/flux` supports English only.
	//
	// Any of "en".
	Language DeepgramFluxConfigLanguage `json:"language,omitzero"`
	paramObj
}

func (r DeepgramFluxConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow DeepgramFluxConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeepgramFluxConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeepgramFluxConfigTranscriptionEngine string

const (
	DeepgramFluxConfigTranscriptionEngineDeepgram DeepgramFluxConfigTranscriptionEngine = "Deepgram"
)

type DeepgramFluxConfigTranscriptionModel string

const (
	DeepgramFluxConfigTranscriptionModelDeepgramFlux DeepgramFluxConfigTranscriptionModel = "deepgram/flux"
)

// Language to transcribe. `deepgram/flux` supports English only.
type DeepgramFluxConfigLanguage string

const (
	DeepgramFluxConfigLanguageEn DeepgramFluxConfigLanguage = "en"
)

// Deepgram Flux multilingual, a conversational speech recognition model with
// built-in end-of-turn detection. `smart_format`, `utterance_end_ms`, `hints` and
// `keywords_boosting` do not apply to Flux.
//
// The properties TranscriptionEngine, TranscriptionModel are required.
type DeepgramFluxMultiConfigParam struct {
	// Any of "Deepgram".
	TranscriptionEngine DeepgramFluxMultiConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Any of "deepgram/flux-multi".
	TranscriptionModel DeepgramFluxMultiConfigTranscriptionModel `json:"transcription_model,omitzero" api:"required"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Keyterm prompting. Up to 100 domain-specific terms or brand names to bias
	// recognition toward. Supported on Nova-3 and Flux models (`deepgram/nova-3`,
	// `deepgram/nova-3-medical`, `deepgram/flux`, `deepgram/flux-multi`); use `hints`
	// on Nova-2.
	Keyterms []string `json:"keyterms,omitzero"`
	// Language to transcribe. Flux-multi uses the language as a hint; `auto` lets Flux
	// detect the language.
	//
	// Any of "en", "es", "fr", "de", "hi", "ru", "pt", "ja", "it", "nl", "auto".
	Language DeepgramFluxMultiConfigLanguage `json:"language,omitzero"`
	paramObj
}

func (r DeepgramFluxMultiConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow DeepgramFluxMultiConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeepgramFluxMultiConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeepgramFluxMultiConfigTranscriptionEngine string

const (
	DeepgramFluxMultiConfigTranscriptionEngineDeepgram DeepgramFluxMultiConfigTranscriptionEngine = "Deepgram"
)

type DeepgramFluxMultiConfigTranscriptionModel string

const (
	DeepgramFluxMultiConfigTranscriptionModelDeepgramFluxMulti DeepgramFluxMultiConfigTranscriptionModel = "deepgram/flux-multi"
)

// Language to transcribe. Flux-multi uses the language as a hint; `auto` lets Flux
// detect the language.
type DeepgramFluxMultiConfigLanguage string

const (
	DeepgramFluxMultiConfigLanguageEn   DeepgramFluxMultiConfigLanguage = "en"
	DeepgramFluxMultiConfigLanguageEs   DeepgramFluxMultiConfigLanguage = "es"
	DeepgramFluxMultiConfigLanguageFr   DeepgramFluxMultiConfigLanguage = "fr"
	DeepgramFluxMultiConfigLanguageDe   DeepgramFluxMultiConfigLanguage = "de"
	DeepgramFluxMultiConfigLanguageHi   DeepgramFluxMultiConfigLanguage = "hi"
	DeepgramFluxMultiConfigLanguageRu   DeepgramFluxMultiConfigLanguage = "ru"
	DeepgramFluxMultiConfigLanguagePt   DeepgramFluxMultiConfigLanguage = "pt"
	DeepgramFluxMultiConfigLanguageJa   DeepgramFluxMultiConfigLanguage = "ja"
	DeepgramFluxMultiConfigLanguageIt   DeepgramFluxMultiConfigLanguage = "it"
	DeepgramFluxMultiConfigLanguageNl   DeepgramFluxMultiConfigLanguage = "nl"
	DeepgramFluxMultiConfigLanguageAuto DeepgramFluxMultiConfigLanguage = "auto"
)

// The properties TranscriptionEngine, TranscriptionModel are required.
type DeepgramNova2ConfigParam struct {
	// Any of "deepgram/nova-2".
	TranscriptionEngine DeepgramNova2ConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Any of "deepgram/nova-2".
	TranscriptionModel DeepgramNova2ConfigTranscriptionModel `json:"transcription_model,omitzero" api:"required"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Enable Deepgram's smart formatting (capitalization, punctuation, and digit
	// normalization). Note: Telnyx defaults this to `true`, overriding Deepgram's
	// underlying default of `false` — omit the field to get a smart-formatted
	// transcript, or set it to `false` to receive the raw lowercase transcript without
	// punctuation.
	SmartFormat param.Opt[bool] `json:"smart_format,omitzero"`
	// Number of milliseconds of silence to consider an utterance ended. Ranges from 0
	// to 5000 ms.
	UtteranceEndMs param.Opt[int64] `json:"utterance_end_ms,omitzero"`
	// Nova-2 keyword biasing without intensifiers. Up to 100 terms to bias recognition
	// toward. For weighted biasing, use `keywords_boosting` instead. Supported on
	// Nova-2 models only (`deepgram/nova-2`, `deepgram/nova-2-medical`,
	// `deepgram/nova-2-phonecall`); use `keyterms` on Nova-3 and Flux.
	Hints []string `json:"hints,omitzero"`
	// Keywords and their respective intensifiers (boosting values) to improve
	// transcription accuracy for specific words or phrases. The intensifier should be
	// a numeric value. Example: `{"snuffleupagus": 5, "systrom": 2, "krieger": 1}`.
	KeywordsBoosting map[string]float64 `json:"keywords_boosting,omitzero"`
	// Language to use for speech recognition with nova-2 model
	//
	// Any of "bg", "ca", "zh-CN", "zh-Hans", "zh-TW", "zh-Hant", "zh-HK", "cs",
	// "da-DK", "nl-BE", "en-US", "en-AU", "en-GB", "en-NZ", "en-IN", "et", "fi", "fr",
	// "fr-CA", "de-CH", "el", "hi", "hu", "id", "it", "ja", "ko-KR", "lv", "lt", "ms",
	// "no", "pl", "pt-BR", "pt-PT", "ro", "ru", "sk", "es-419", "sv-SE", "th-TH",
	// "tr", "uk", "vi", "auto_detect".
	Language DeepgramNova2ConfigLanguage `json:"language,omitzero"`
	paramObj
}

func (r DeepgramNova2ConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow DeepgramNova2ConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeepgramNova2ConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeepgramNova2ConfigTranscriptionEngine string

const (
	DeepgramNova2ConfigTranscriptionEngineDeepgramNova2 DeepgramNova2ConfigTranscriptionEngine = "deepgram/nova-2"
)

type DeepgramNova2ConfigTranscriptionModel string

const (
	DeepgramNova2ConfigTranscriptionModelDeepgramNova2 DeepgramNova2ConfigTranscriptionModel = "deepgram/nova-2"
)

// Language to use for speech recognition with nova-2 model
type DeepgramNova2ConfigLanguage string

const (
	DeepgramNova2ConfigLanguageBg         DeepgramNova2ConfigLanguage = "bg"
	DeepgramNova2ConfigLanguageCa         DeepgramNova2ConfigLanguage = "ca"
	DeepgramNova2ConfigLanguageZhCn       DeepgramNova2ConfigLanguage = "zh-CN"
	DeepgramNova2ConfigLanguageZhHans     DeepgramNova2ConfigLanguage = "zh-Hans"
	DeepgramNova2ConfigLanguageZhTw       DeepgramNova2ConfigLanguage = "zh-TW"
	DeepgramNova2ConfigLanguageZhHant     DeepgramNova2ConfigLanguage = "zh-Hant"
	DeepgramNova2ConfigLanguageZhHk       DeepgramNova2ConfigLanguage = "zh-HK"
	DeepgramNova2ConfigLanguageCs         DeepgramNova2ConfigLanguage = "cs"
	DeepgramNova2ConfigLanguageDaDk       DeepgramNova2ConfigLanguage = "da-DK"
	DeepgramNova2ConfigLanguageNlBe       DeepgramNova2ConfigLanguage = "nl-BE"
	DeepgramNova2ConfigLanguageEnUs       DeepgramNova2ConfigLanguage = "en-US"
	DeepgramNova2ConfigLanguageEnAu       DeepgramNova2ConfigLanguage = "en-AU"
	DeepgramNova2ConfigLanguageEnGB       DeepgramNova2ConfigLanguage = "en-GB"
	DeepgramNova2ConfigLanguageEnNz       DeepgramNova2ConfigLanguage = "en-NZ"
	DeepgramNova2ConfigLanguageEnIn       DeepgramNova2ConfigLanguage = "en-IN"
	DeepgramNova2ConfigLanguageEt         DeepgramNova2ConfigLanguage = "et"
	DeepgramNova2ConfigLanguageFi         DeepgramNova2ConfigLanguage = "fi"
	DeepgramNova2ConfigLanguageFr         DeepgramNova2ConfigLanguage = "fr"
	DeepgramNova2ConfigLanguageFrCa       DeepgramNova2ConfigLanguage = "fr-CA"
	DeepgramNova2ConfigLanguageDeCh       DeepgramNova2ConfigLanguage = "de-CH"
	DeepgramNova2ConfigLanguageEl         DeepgramNova2ConfigLanguage = "el"
	DeepgramNova2ConfigLanguageHi         DeepgramNova2ConfigLanguage = "hi"
	DeepgramNova2ConfigLanguageHu         DeepgramNova2ConfigLanguage = "hu"
	DeepgramNova2ConfigLanguageID         DeepgramNova2ConfigLanguage = "id"
	DeepgramNova2ConfigLanguageIt         DeepgramNova2ConfigLanguage = "it"
	DeepgramNova2ConfigLanguageJa         DeepgramNova2ConfigLanguage = "ja"
	DeepgramNova2ConfigLanguageKoKr       DeepgramNova2ConfigLanguage = "ko-KR"
	DeepgramNova2ConfigLanguageLv         DeepgramNova2ConfigLanguage = "lv"
	DeepgramNova2ConfigLanguageLt         DeepgramNova2ConfigLanguage = "lt"
	DeepgramNova2ConfigLanguageMs         DeepgramNova2ConfigLanguage = "ms"
	DeepgramNova2ConfigLanguageNo         DeepgramNova2ConfigLanguage = "no"
	DeepgramNova2ConfigLanguagePl         DeepgramNova2ConfigLanguage = "pl"
	DeepgramNova2ConfigLanguagePtBr       DeepgramNova2ConfigLanguage = "pt-BR"
	DeepgramNova2ConfigLanguagePtPt       DeepgramNova2ConfigLanguage = "pt-PT"
	DeepgramNova2ConfigLanguageRo         DeepgramNova2ConfigLanguage = "ro"
	DeepgramNova2ConfigLanguageRu         DeepgramNova2ConfigLanguage = "ru"
	DeepgramNova2ConfigLanguageSk         DeepgramNova2ConfigLanguage = "sk"
	DeepgramNova2ConfigLanguageEs419      DeepgramNova2ConfigLanguage = "es-419"
	DeepgramNova2ConfigLanguageSvSe       DeepgramNova2ConfigLanguage = "sv-SE"
	DeepgramNova2ConfigLanguageThTh       DeepgramNova2ConfigLanguage = "th-TH"
	DeepgramNova2ConfigLanguageTr         DeepgramNova2ConfigLanguage = "tr"
	DeepgramNova2ConfigLanguageUk         DeepgramNova2ConfigLanguage = "uk"
	DeepgramNova2ConfigLanguageVi         DeepgramNova2ConfigLanguage = "vi"
	DeepgramNova2ConfigLanguageAutoDetect DeepgramNova2ConfigLanguage = "auto_detect"
)

// Deepgram Nova-2 specialty models: `deepgram/nova-2-medical` (medical vocabulary)
// and `deepgram/nova-2-phonecall` (low-bandwidth phone audio). English only.
//
// The properties TranscriptionEngine, TranscriptionModel are required.
type DeepgramNova2SpecialtyConfigParam struct {
	// Any of "Deepgram".
	TranscriptionEngine DeepgramNova2SpecialtyConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Any of "deepgram/nova-2-medical", "deepgram/nova-2-phonecall".
	TranscriptionModel DeepgramNova2SpecialtyConfigTranscriptionModel `json:"transcription_model,omitzero" api:"required"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Enable Deepgram's smart formatting (capitalization, punctuation, and digit
	// normalization). Note: Telnyx defaults this to `true`, overriding Deepgram's
	// underlying default of `false` — omit the field to get a smart-formatted
	// transcript, or set it to `false` to receive the raw lowercase transcript without
	// punctuation.
	SmartFormat param.Opt[bool] `json:"smart_format,omitzero"`
	// Number of milliseconds of silence to consider an utterance ended. Ranges from 0
	// to 5000 ms.
	UtteranceEndMs param.Opt[int64] `json:"utterance_end_ms,omitzero"`
	// Nova-2 keyword biasing without intensifiers. Up to 100 terms to bias recognition
	// toward. For weighted biasing, use `keywords_boosting` instead. Supported on
	// Nova-2 models only (`deepgram/nova-2`, `deepgram/nova-2-medical`,
	// `deepgram/nova-2-phonecall`); use `keyterms` on Nova-3 and Flux.
	Hints []string `json:"hints,omitzero"`
	// Keywords and their respective intensifiers (boosting values) to improve
	// transcription accuracy for specific words or phrases. The intensifier should be
	// a numeric value. Example: `{"snuffleupagus": 5, "systrom": 2, "krieger": 1}`.
	KeywordsBoosting map[string]float64 `json:"keywords_boosting,omitzero"`
	// Language to transcribe. Deepgram's medical and phonecall models support English
	// only.
	//
	// Any of "en", "en-US", "en-AU", "en-GB", "en-IN", "en-NZ".
	Language DeepgramEnglishTranscriptionLanguage `json:"language,omitzero"`
	paramObj
}

func (r DeepgramNova2SpecialtyConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow DeepgramNova2SpecialtyConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeepgramNova2SpecialtyConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeepgramNova2SpecialtyConfigTranscriptionEngine string

const (
	DeepgramNova2SpecialtyConfigTranscriptionEngineDeepgram DeepgramNova2SpecialtyConfigTranscriptionEngine = "Deepgram"
)

type DeepgramNova2SpecialtyConfigTranscriptionModel string

const (
	DeepgramNova2SpecialtyConfigTranscriptionModelDeepgramNova2Medical   DeepgramNova2SpecialtyConfigTranscriptionModel = "deepgram/nova-2-medical"
	DeepgramNova2SpecialtyConfigTranscriptionModelDeepgramNova2Phonecall DeepgramNova2SpecialtyConfigTranscriptionModel = "deepgram/nova-2-phonecall"
)

// The properties TranscriptionEngine, TranscriptionModel are required.
type DeepgramNova3ConfigParam struct {
	// Any of "deepgram/nova-3".
	TranscriptionEngine DeepgramNova3ConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Any of "deepgram/nova-3".
	TranscriptionModel DeepgramNova3ConfigTranscriptionModel `json:"transcription_model,omitzero" api:"required"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Enable Deepgram's smart formatting (capitalization, punctuation, and digit
	// normalization). Note: Telnyx defaults this to `true`, overriding Deepgram's
	// underlying default of `false` — omit the field to get a smart-formatted
	// transcript, or set it to `false` to receive the raw lowercase transcript without
	// punctuation.
	SmartFormat param.Opt[bool] `json:"smart_format,omitzero"`
	// Number of milliseconds of silence to consider an utterance ended. Ranges from 0
	// to 5000 ms.
	UtteranceEndMs param.Opt[int64] `json:"utterance_end_ms,omitzero"`
	// Keyterm prompting. Up to 100 domain-specific terms or brand names to bias
	// recognition toward. Supported on Nova-3 and Flux models (`deepgram/nova-3`,
	// `deepgram/nova-3-medical`, `deepgram/flux`, `deepgram/flux-multi`); use `hints`
	// on Nova-2.
	Keyterms []string `json:"keyterms,omitzero"`
	// Keywords and their respective intensifiers (boosting values) to improve
	// transcription accuracy for specific words or phrases. The intensifier should be
	// a numeric value. Example: `{"snuffleupagus": 5, "systrom": 2, "krieger": 1}`.
	KeywordsBoosting map[string]float64 `json:"keywords_boosting,omitzero"`
	// Language to use for speech recognition with nova-3 model
	//
	// Any of "en-US", "en-AU", "en-GB", "en-IN", "en-NZ", "de", "nl", "sv-SE",
	// "da-DK", "es", "es-419", "fr", "fr-CA", "pt-BR", "pt-PT", "auto_detect".
	Language DeepgramNova3ConfigLanguage `json:"language,omitzero"`
	paramObj
}

func (r DeepgramNova3ConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow DeepgramNova3ConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeepgramNova3ConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeepgramNova3ConfigTranscriptionEngine string

const (
	DeepgramNova3ConfigTranscriptionEngineDeepgramNova3 DeepgramNova3ConfigTranscriptionEngine = "deepgram/nova-3"
)

type DeepgramNova3ConfigTranscriptionModel string

const (
	DeepgramNova3ConfigTranscriptionModelDeepgramNova3 DeepgramNova3ConfigTranscriptionModel = "deepgram/nova-3"
)

// Language to use for speech recognition with nova-3 model
type DeepgramNova3ConfigLanguage string

const (
	DeepgramNova3ConfigLanguageEnUs       DeepgramNova3ConfigLanguage = "en-US"
	DeepgramNova3ConfigLanguageEnAu       DeepgramNova3ConfigLanguage = "en-AU"
	DeepgramNova3ConfigLanguageEnGB       DeepgramNova3ConfigLanguage = "en-GB"
	DeepgramNova3ConfigLanguageEnIn       DeepgramNova3ConfigLanguage = "en-IN"
	DeepgramNova3ConfigLanguageEnNz       DeepgramNova3ConfigLanguage = "en-NZ"
	DeepgramNova3ConfigLanguageDe         DeepgramNova3ConfigLanguage = "de"
	DeepgramNova3ConfigLanguageNl         DeepgramNova3ConfigLanguage = "nl"
	DeepgramNova3ConfigLanguageSvSe       DeepgramNova3ConfigLanguage = "sv-SE"
	DeepgramNova3ConfigLanguageDaDk       DeepgramNova3ConfigLanguage = "da-DK"
	DeepgramNova3ConfigLanguageEs         DeepgramNova3ConfigLanguage = "es"
	DeepgramNova3ConfigLanguageEs419      DeepgramNova3ConfigLanguage = "es-419"
	DeepgramNova3ConfigLanguageFr         DeepgramNova3ConfigLanguage = "fr"
	DeepgramNova3ConfigLanguageFrCa       DeepgramNova3ConfigLanguage = "fr-CA"
	DeepgramNova3ConfigLanguagePtBr       DeepgramNova3ConfigLanguage = "pt-BR"
	DeepgramNova3ConfigLanguagePtPt       DeepgramNova3ConfigLanguage = "pt-PT"
	DeepgramNova3ConfigLanguageAutoDetect DeepgramNova3ConfigLanguage = "auto_detect"
)

// Deepgram Nova-3 medical model, tuned for medical vocabulary. English only.
//
// The properties TranscriptionEngine, TranscriptionModel are required.
type DeepgramNova3MedicalConfigParam struct {
	// Any of "Deepgram".
	TranscriptionEngine DeepgramNova3MedicalConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Any of "deepgram/nova-3-medical".
	TranscriptionModel DeepgramNova3MedicalConfigTranscriptionModel `json:"transcription_model,omitzero" api:"required"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Enable Deepgram's smart formatting (capitalization, punctuation, and digit
	// normalization). Note: Telnyx defaults this to `true`, overriding Deepgram's
	// underlying default of `false` — omit the field to get a smart-formatted
	// transcript, or set it to `false` to receive the raw lowercase transcript without
	// punctuation.
	SmartFormat param.Opt[bool] `json:"smart_format,omitzero"`
	// Number of milliseconds of silence to consider an utterance ended. Ranges from 0
	// to 5000 ms.
	UtteranceEndMs param.Opt[int64] `json:"utterance_end_ms,omitzero"`
	// Keyterm prompting. Up to 100 domain-specific terms or brand names to bias
	// recognition toward. Supported on Nova-3 and Flux models (`deepgram/nova-3`,
	// `deepgram/nova-3-medical`, `deepgram/flux`, `deepgram/flux-multi`); use `hints`
	// on Nova-2.
	Keyterms []string `json:"keyterms,omitzero"`
	// Keywords and their respective intensifiers (boosting values) to improve
	// transcription accuracy for specific words or phrases. The intensifier should be
	// a numeric value. Example: `{"snuffleupagus": 5, "systrom": 2, "krieger": 1}`.
	KeywordsBoosting map[string]float64 `json:"keywords_boosting,omitzero"`
	// Language to transcribe. Deepgram's medical and phonecall models support English
	// only.
	//
	// Any of "en", "en-US", "en-AU", "en-GB", "en-IN", "en-NZ".
	Language DeepgramEnglishTranscriptionLanguage `json:"language,omitzero"`
	paramObj
}

func (r DeepgramNova3MedicalConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow DeepgramNova3MedicalConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeepgramNova3MedicalConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeepgramNova3MedicalConfigTranscriptionEngine string

const (
	DeepgramNova3MedicalConfigTranscriptionEngineDeepgram DeepgramNova3MedicalConfigTranscriptionEngine = "Deepgram"
)

type DeepgramNova3MedicalConfigTranscriptionModel string

const (
	DeepgramNova3MedicalConfigTranscriptionModelDeepgramNova3Medical DeepgramNova3MedicalConfigTranscriptionModel = "deepgram/nova-3-medical"
)

// Developer-provided instructions that the model should follow, regardless of
// messages sent by the user.
//
// The properties Content, Role are required.
type DeveloperMessageParam struct {
	// The contents of the developer message.
	Content string `json:"content" api:"required"`
	// The role of the messages author, in this case developer.
	//
	// Any of "developer".
	Role DeveloperMessageRole `json:"role,omitzero" api:"required"`
	// Metadata to add to the message
	Metadata map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r DeveloperMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow DeveloperMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeveloperMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role of the messages author, in this case developer.
type DeveloperMessageRole string

const (
	DeveloperMessageRoleDeveloper DeveloperMessageRole = "developer"
)

// The property Type is required.
type ElevenLabsVoiceSettingsParam struct {
	// Voice settings provider type
	//
	// Any of "elevenlabs".
	Type ElevenLabsVoiceSettingsType `json:"type,omitzero" api:"required"`
	// The `identifier` for an integration secret
	// [/v2/integration_secrets](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	// that refers to your ElevenLabs API key. Warning: Free plans are unlikely to work
	// with this integration.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	paramObj
}

func (r ElevenLabsVoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow ElevenLabsVoiceSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ElevenLabsVoiceSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Voice settings provider type
type ElevenLabsVoiceSettingsType string

const (
	ElevenLabsVoiceSettingsTypeElevenlabs ElevenLabsVoiceSettingsType = "elevenlabs"
)

// Language to use for speech recognition
type GoogleTranscriptionLanguage string

const (
	GoogleTranscriptionLanguageAf  GoogleTranscriptionLanguage = "af"
	GoogleTranscriptionLanguageSq  GoogleTranscriptionLanguage = "sq"
	GoogleTranscriptionLanguageAm  GoogleTranscriptionLanguage = "am"
	GoogleTranscriptionLanguageAr  GoogleTranscriptionLanguage = "ar"
	GoogleTranscriptionLanguageHy  GoogleTranscriptionLanguage = "hy"
	GoogleTranscriptionLanguageAz  GoogleTranscriptionLanguage = "az"
	GoogleTranscriptionLanguageEu  GoogleTranscriptionLanguage = "eu"
	GoogleTranscriptionLanguageBn  GoogleTranscriptionLanguage = "bn"
	GoogleTranscriptionLanguageBs  GoogleTranscriptionLanguage = "bs"
	GoogleTranscriptionLanguageBg  GoogleTranscriptionLanguage = "bg"
	GoogleTranscriptionLanguageMy  GoogleTranscriptionLanguage = "my"
	GoogleTranscriptionLanguageCa  GoogleTranscriptionLanguage = "ca"
	GoogleTranscriptionLanguageYue GoogleTranscriptionLanguage = "yue"
	GoogleTranscriptionLanguageZh  GoogleTranscriptionLanguage = "zh"
	GoogleTranscriptionLanguageHr  GoogleTranscriptionLanguage = "hr"
	GoogleTranscriptionLanguageCs  GoogleTranscriptionLanguage = "cs"
	GoogleTranscriptionLanguageDa  GoogleTranscriptionLanguage = "da"
	GoogleTranscriptionLanguageNl  GoogleTranscriptionLanguage = "nl"
	GoogleTranscriptionLanguageEn  GoogleTranscriptionLanguage = "en"
	GoogleTranscriptionLanguageEt  GoogleTranscriptionLanguage = "et"
	GoogleTranscriptionLanguageFil GoogleTranscriptionLanguage = "fil"
	GoogleTranscriptionLanguageFi  GoogleTranscriptionLanguage = "fi"
	GoogleTranscriptionLanguageFr  GoogleTranscriptionLanguage = "fr"
	GoogleTranscriptionLanguageGl  GoogleTranscriptionLanguage = "gl"
	GoogleTranscriptionLanguageKa  GoogleTranscriptionLanguage = "ka"
	GoogleTranscriptionLanguageDe  GoogleTranscriptionLanguage = "de"
	GoogleTranscriptionLanguageEl  GoogleTranscriptionLanguage = "el"
	GoogleTranscriptionLanguageGu  GoogleTranscriptionLanguage = "gu"
	GoogleTranscriptionLanguageIw  GoogleTranscriptionLanguage = "iw"
	GoogleTranscriptionLanguageHi  GoogleTranscriptionLanguage = "hi"
	GoogleTranscriptionLanguageHu  GoogleTranscriptionLanguage = "hu"
	GoogleTranscriptionLanguageIs  GoogleTranscriptionLanguage = "is"
	GoogleTranscriptionLanguageID  GoogleTranscriptionLanguage = "id"
	GoogleTranscriptionLanguageIt  GoogleTranscriptionLanguage = "it"
	GoogleTranscriptionLanguageJa  GoogleTranscriptionLanguage = "ja"
	GoogleTranscriptionLanguageJv  GoogleTranscriptionLanguage = "jv"
	GoogleTranscriptionLanguageKn  GoogleTranscriptionLanguage = "kn"
	GoogleTranscriptionLanguageKk  GoogleTranscriptionLanguage = "kk"
	GoogleTranscriptionLanguageKm  GoogleTranscriptionLanguage = "km"
	GoogleTranscriptionLanguageKo  GoogleTranscriptionLanguage = "ko"
	GoogleTranscriptionLanguageLo  GoogleTranscriptionLanguage = "lo"
	GoogleTranscriptionLanguageLv  GoogleTranscriptionLanguage = "lv"
	GoogleTranscriptionLanguageLt  GoogleTranscriptionLanguage = "lt"
	GoogleTranscriptionLanguageMk  GoogleTranscriptionLanguage = "mk"
	GoogleTranscriptionLanguageMs  GoogleTranscriptionLanguage = "ms"
	GoogleTranscriptionLanguageMl  GoogleTranscriptionLanguage = "ml"
	GoogleTranscriptionLanguageMr  GoogleTranscriptionLanguage = "mr"
	GoogleTranscriptionLanguageMn  GoogleTranscriptionLanguage = "mn"
	GoogleTranscriptionLanguageNe  GoogleTranscriptionLanguage = "ne"
	GoogleTranscriptionLanguageNo  GoogleTranscriptionLanguage = "no"
	GoogleTranscriptionLanguageFa  GoogleTranscriptionLanguage = "fa"
	GoogleTranscriptionLanguagePl  GoogleTranscriptionLanguage = "pl"
	GoogleTranscriptionLanguagePt  GoogleTranscriptionLanguage = "pt"
	GoogleTranscriptionLanguagePa  GoogleTranscriptionLanguage = "pa"
	GoogleTranscriptionLanguageRo  GoogleTranscriptionLanguage = "ro"
	GoogleTranscriptionLanguageRu  GoogleTranscriptionLanguage = "ru"
	GoogleTranscriptionLanguageRw  GoogleTranscriptionLanguage = "rw"
	GoogleTranscriptionLanguageSr  GoogleTranscriptionLanguage = "sr"
	GoogleTranscriptionLanguageSi  GoogleTranscriptionLanguage = "si"
	GoogleTranscriptionLanguageSk  GoogleTranscriptionLanguage = "sk"
	GoogleTranscriptionLanguageSl  GoogleTranscriptionLanguage = "sl"
	GoogleTranscriptionLanguageSS  GoogleTranscriptionLanguage = "ss"
	GoogleTranscriptionLanguageSt  GoogleTranscriptionLanguage = "st"
	GoogleTranscriptionLanguageEs  GoogleTranscriptionLanguage = "es"
	GoogleTranscriptionLanguageSu  GoogleTranscriptionLanguage = "su"
	GoogleTranscriptionLanguageSw  GoogleTranscriptionLanguage = "sw"
	GoogleTranscriptionLanguageSv  GoogleTranscriptionLanguage = "sv"
	GoogleTranscriptionLanguageTa  GoogleTranscriptionLanguage = "ta"
	GoogleTranscriptionLanguageTe  GoogleTranscriptionLanguage = "te"
	GoogleTranscriptionLanguageTh  GoogleTranscriptionLanguage = "th"
	GoogleTranscriptionLanguageTn  GoogleTranscriptionLanguage = "tn"
	GoogleTranscriptionLanguageTr  GoogleTranscriptionLanguage = "tr"
	GoogleTranscriptionLanguageTs  GoogleTranscriptionLanguage = "ts"
	GoogleTranscriptionLanguageUk  GoogleTranscriptionLanguage = "uk"
	GoogleTranscriptionLanguageUr  GoogleTranscriptionLanguage = "ur"
	GoogleTranscriptionLanguageUz  GoogleTranscriptionLanguage = "uz"
	GoogleTranscriptionLanguageVe  GoogleTranscriptionLanguage = "ve"
	GoogleTranscriptionLanguageVi  GoogleTranscriptionLanguage = "vi"
	GoogleTranscriptionLanguageXh  GoogleTranscriptionLanguage = "xh"
	GoogleTranscriptionLanguageZu  GoogleTranscriptionLanguage = "zu"
)

// Settings for handling user interruptions during assistant speech
type InterruptionSettingsParam struct {
	// When true, allows users to interrupt the assistant while speaking
	Enable param.Opt[bool] `json:"enable,omitzero"`
	paramObj
}

func (r InterruptionSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow InterruptionSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InterruptionSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type LoopcountUnionParam struct {
	OfString param.Opt[string] `json:",omitzero,inline"`
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	paramUnion
}

func (u LoopcountUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfInt)
}
func (u *LoopcountUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *LoopcountUnionParam) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfInt) {
		return &u.OfInt.Value
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type PayPromptValueUnionParam struct {
	OfString        param.Opt[string]                      `json:",omitzero,inline"`
	OfPayPromptList []PayPromptValuePayPromptListItemParam `json:",omitzero,inline"`
	paramUnion
}

func (u PayPromptValueUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfPayPromptList)
}
func (u *PayPromptValueUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *PayPromptValueUnionParam) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfPayPromptList) {
		return &u.OfPayPromptList
	}
	return nil
}

// A text-to-speech prompt with optional matching qualifiers.
//
// The property Text is required.
type PayPromptValuePayPromptListItemParam struct {
	// Text spoken for the payment collection step.
	Text string `json:"text" api:"required"`
	// Space-separated 1-based attempt numbers for which this prompt applies.
	Attempt param.Opt[string] `json:"attempt,omitzero"`
	// Lowercase, case-sensitive detected card type for which this prompt applies.
	//
	// Any of "visa", "mastercard", "amex", "optima", "discover", "diners-club", "jcb",
	// "maestro", "enroute".
	CardType string `json:"card_type,omitzero"`
	// Step error for which this prompt applies.
	//
	// Any of "timeout", "invalid-card-number", "invalid-card-type", "invalid-date",
	// "invalid-security-code", "invalid-postal-code", "invalid-bank-routing-number",
	// "invalid-bank-account-number", "input-matching-failed".
	ErrorType string `json:"error_type,omitzero"`
	paramObj
}

func (r PayPromptValuePayPromptListItemParam) MarshalJSON() (data []byte, err error) {
	type shadow PayPromptValuePayPromptListItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PayPromptValuePayPromptListItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[PayPromptValuePayPromptListItemParam](
		"card_type", "visa", "mastercard", "amex", "optima", "discover", "diners-club", "jcb", "maestro", "enroute",
	)
	apijson.RegisterFieldValidator[PayPromptValuePayPromptListItemParam](
		"error_type", "timeout", "invalid-card-number", "invalid-card-type", "invalid-date", "invalid-security-code", "invalid-postal-code", "invalid-bank-routing-number", "invalid-bank-account-number", "input-matching-failed",
	)
}

// The property Type is required.
type SonioxVoiceSettingsParam struct {
	// Voice settings provider type
	//
	// Any of "soniox".
	Type SonioxVoiceSettingsType `json:"type,omitzero" api:"required"`
	// Shortens the pauses between words.
	ReduceSilence param.Opt[bool] `json:"reduce_silence,omitzero"`
	// Speaking rate. 1.0 is normal speed.
	Speed param.Opt[float64] `json:"speed,omitzero"`
	paramObj
}

func (r SonioxVoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow SonioxVoiceSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SonioxVoiceSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Voice settings provider type
type SonioxVoiceSettingsType string

const (
	SonioxVoiceSettingsTypeSoniox SonioxVoiceSettingsType = "soniox"
)

type StopRecordingRequestParam struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Uniquely identifies the resource.
	RecordingID param.Opt[string] `json:"recording_id,omitzero" format:"uuid"`
	paramObj
}

func (r StopRecordingRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow StopRecordingRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StopRecordingRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Developer-provided instructions that the model should follow, regardless of
// messages sent by the user.
//
// The properties Content, Role are required.
type SystemMessageParam struct {
	// The contents of the system message.
	Content string `json:"content" api:"required"`
	// The role of the messages author, in this case `system`.
	//
	// Any of "system".
	Role SystemMessageRole `json:"role,omitzero" api:"required"`
	// Metadata to add to the message
	Metadata map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r SystemMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow SystemMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SystemMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role of the messages author, in this case `system`.
type SystemMessageRole string

const (
	SystemMessageRoleSystem SystemMessageRole = "system"
)

// Language to use for speech recognition
type TelnyxTranscriptionLanguage string

const (
	TelnyxTranscriptionLanguageEn         TelnyxTranscriptionLanguage = "en"
	TelnyxTranscriptionLanguageZh         TelnyxTranscriptionLanguage = "zh"
	TelnyxTranscriptionLanguageDe         TelnyxTranscriptionLanguage = "de"
	TelnyxTranscriptionLanguageEs         TelnyxTranscriptionLanguage = "es"
	TelnyxTranscriptionLanguageRu         TelnyxTranscriptionLanguage = "ru"
	TelnyxTranscriptionLanguageKo         TelnyxTranscriptionLanguage = "ko"
	TelnyxTranscriptionLanguageFr         TelnyxTranscriptionLanguage = "fr"
	TelnyxTranscriptionLanguageJa         TelnyxTranscriptionLanguage = "ja"
	TelnyxTranscriptionLanguagePt         TelnyxTranscriptionLanguage = "pt"
	TelnyxTranscriptionLanguageTr         TelnyxTranscriptionLanguage = "tr"
	TelnyxTranscriptionLanguagePl         TelnyxTranscriptionLanguage = "pl"
	TelnyxTranscriptionLanguageCa         TelnyxTranscriptionLanguage = "ca"
	TelnyxTranscriptionLanguageNl         TelnyxTranscriptionLanguage = "nl"
	TelnyxTranscriptionLanguageAr         TelnyxTranscriptionLanguage = "ar"
	TelnyxTranscriptionLanguageSv         TelnyxTranscriptionLanguage = "sv"
	TelnyxTranscriptionLanguageIt         TelnyxTranscriptionLanguage = "it"
	TelnyxTranscriptionLanguageID         TelnyxTranscriptionLanguage = "id"
	TelnyxTranscriptionLanguageHi         TelnyxTranscriptionLanguage = "hi"
	TelnyxTranscriptionLanguageFi         TelnyxTranscriptionLanguage = "fi"
	TelnyxTranscriptionLanguageVi         TelnyxTranscriptionLanguage = "vi"
	TelnyxTranscriptionLanguageHe         TelnyxTranscriptionLanguage = "he"
	TelnyxTranscriptionLanguageUk         TelnyxTranscriptionLanguage = "uk"
	TelnyxTranscriptionLanguageEl         TelnyxTranscriptionLanguage = "el"
	TelnyxTranscriptionLanguageMs         TelnyxTranscriptionLanguage = "ms"
	TelnyxTranscriptionLanguageCs         TelnyxTranscriptionLanguage = "cs"
	TelnyxTranscriptionLanguageRo         TelnyxTranscriptionLanguage = "ro"
	TelnyxTranscriptionLanguageDa         TelnyxTranscriptionLanguage = "da"
	TelnyxTranscriptionLanguageHu         TelnyxTranscriptionLanguage = "hu"
	TelnyxTranscriptionLanguageTa         TelnyxTranscriptionLanguage = "ta"
	TelnyxTranscriptionLanguageNo         TelnyxTranscriptionLanguage = "no"
	TelnyxTranscriptionLanguageTh         TelnyxTranscriptionLanguage = "th"
	TelnyxTranscriptionLanguageUr         TelnyxTranscriptionLanguage = "ur"
	TelnyxTranscriptionLanguageHr         TelnyxTranscriptionLanguage = "hr"
	TelnyxTranscriptionLanguageBg         TelnyxTranscriptionLanguage = "bg"
	TelnyxTranscriptionLanguageLt         TelnyxTranscriptionLanguage = "lt"
	TelnyxTranscriptionLanguageLa         TelnyxTranscriptionLanguage = "la"
	TelnyxTranscriptionLanguageMi         TelnyxTranscriptionLanguage = "mi"
	TelnyxTranscriptionLanguageMl         TelnyxTranscriptionLanguage = "ml"
	TelnyxTranscriptionLanguageCy         TelnyxTranscriptionLanguage = "cy"
	TelnyxTranscriptionLanguageSk         TelnyxTranscriptionLanguage = "sk"
	TelnyxTranscriptionLanguageTe         TelnyxTranscriptionLanguage = "te"
	TelnyxTranscriptionLanguageFa         TelnyxTranscriptionLanguage = "fa"
	TelnyxTranscriptionLanguageLv         TelnyxTranscriptionLanguage = "lv"
	TelnyxTranscriptionLanguageBn         TelnyxTranscriptionLanguage = "bn"
	TelnyxTranscriptionLanguageSr         TelnyxTranscriptionLanguage = "sr"
	TelnyxTranscriptionLanguageAz         TelnyxTranscriptionLanguage = "az"
	TelnyxTranscriptionLanguageSl         TelnyxTranscriptionLanguage = "sl"
	TelnyxTranscriptionLanguageKn         TelnyxTranscriptionLanguage = "kn"
	TelnyxTranscriptionLanguageEt         TelnyxTranscriptionLanguage = "et"
	TelnyxTranscriptionLanguageMk         TelnyxTranscriptionLanguage = "mk"
	TelnyxTranscriptionLanguageBr         TelnyxTranscriptionLanguage = "br"
	TelnyxTranscriptionLanguageEu         TelnyxTranscriptionLanguage = "eu"
	TelnyxTranscriptionLanguageIs         TelnyxTranscriptionLanguage = "is"
	TelnyxTranscriptionLanguageHy         TelnyxTranscriptionLanguage = "hy"
	TelnyxTranscriptionLanguageNe         TelnyxTranscriptionLanguage = "ne"
	TelnyxTranscriptionLanguageMn         TelnyxTranscriptionLanguage = "mn"
	TelnyxTranscriptionLanguageBs         TelnyxTranscriptionLanguage = "bs"
	TelnyxTranscriptionLanguageKk         TelnyxTranscriptionLanguage = "kk"
	TelnyxTranscriptionLanguageSq         TelnyxTranscriptionLanguage = "sq"
	TelnyxTranscriptionLanguageSw         TelnyxTranscriptionLanguage = "sw"
	TelnyxTranscriptionLanguageGl         TelnyxTranscriptionLanguage = "gl"
	TelnyxTranscriptionLanguageMr         TelnyxTranscriptionLanguage = "mr"
	TelnyxTranscriptionLanguagePa         TelnyxTranscriptionLanguage = "pa"
	TelnyxTranscriptionLanguageSi         TelnyxTranscriptionLanguage = "si"
	TelnyxTranscriptionLanguageKm         TelnyxTranscriptionLanguage = "km"
	TelnyxTranscriptionLanguageSn         TelnyxTranscriptionLanguage = "sn"
	TelnyxTranscriptionLanguageYo         TelnyxTranscriptionLanguage = "yo"
	TelnyxTranscriptionLanguageSo         TelnyxTranscriptionLanguage = "so"
	TelnyxTranscriptionLanguageAf         TelnyxTranscriptionLanguage = "af"
	TelnyxTranscriptionLanguageOc         TelnyxTranscriptionLanguage = "oc"
	TelnyxTranscriptionLanguageKa         TelnyxTranscriptionLanguage = "ka"
	TelnyxTranscriptionLanguageBe         TelnyxTranscriptionLanguage = "be"
	TelnyxTranscriptionLanguageTg         TelnyxTranscriptionLanguage = "tg"
	TelnyxTranscriptionLanguageSd         TelnyxTranscriptionLanguage = "sd"
	TelnyxTranscriptionLanguageGu         TelnyxTranscriptionLanguage = "gu"
	TelnyxTranscriptionLanguageAm         TelnyxTranscriptionLanguage = "am"
	TelnyxTranscriptionLanguageYi         TelnyxTranscriptionLanguage = "yi"
	TelnyxTranscriptionLanguageLo         TelnyxTranscriptionLanguage = "lo"
	TelnyxTranscriptionLanguageUz         TelnyxTranscriptionLanguage = "uz"
	TelnyxTranscriptionLanguageFo         TelnyxTranscriptionLanguage = "fo"
	TelnyxTranscriptionLanguageHt         TelnyxTranscriptionLanguage = "ht"
	TelnyxTranscriptionLanguagePs         TelnyxTranscriptionLanguage = "ps"
	TelnyxTranscriptionLanguageTk         TelnyxTranscriptionLanguage = "tk"
	TelnyxTranscriptionLanguageNn         TelnyxTranscriptionLanguage = "nn"
	TelnyxTranscriptionLanguageMt         TelnyxTranscriptionLanguage = "mt"
	TelnyxTranscriptionLanguageSa         TelnyxTranscriptionLanguage = "sa"
	TelnyxTranscriptionLanguageLb         TelnyxTranscriptionLanguage = "lb"
	TelnyxTranscriptionLanguageMy         TelnyxTranscriptionLanguage = "my"
	TelnyxTranscriptionLanguageBo         TelnyxTranscriptionLanguage = "bo"
	TelnyxTranscriptionLanguageTl         TelnyxTranscriptionLanguage = "tl"
	TelnyxTranscriptionLanguageMg         TelnyxTranscriptionLanguage = "mg"
	TelnyxTranscriptionLanguageAs         TelnyxTranscriptionLanguage = "as"
	TelnyxTranscriptionLanguageTt         TelnyxTranscriptionLanguage = "tt"
	TelnyxTranscriptionLanguageHaw        TelnyxTranscriptionLanguage = "haw"
	TelnyxTranscriptionLanguageLn         TelnyxTranscriptionLanguage = "ln"
	TelnyxTranscriptionLanguageHa         TelnyxTranscriptionLanguage = "ha"
	TelnyxTranscriptionLanguageBa         TelnyxTranscriptionLanguage = "ba"
	TelnyxTranscriptionLanguageJw         TelnyxTranscriptionLanguage = "jw"
	TelnyxTranscriptionLanguageSu         TelnyxTranscriptionLanguage = "su"
	TelnyxTranscriptionLanguageAutoDetect TelnyxTranscriptionLanguage = "auto_detect"
)

// The property Type is required.
type TelnyxVoiceSettingsParam struct {
	// Voice settings provider type
	//
	// Any of "telnyx".
	Type TelnyxVoiceSettingsType `json:"type,omitzero" api:"required"`
	// The voice speed to be used for the voice. Telnyx `Ultra` voices accept values
	// from 0.6 to 1.5; values outside that range are rejected by the synthesis engine.
	// `Qwen3TTS` and `KokoroTTS` accept the field but do not apply it. Default value
	// is 1.0. Not supported for `Telnyx.Bayan.*` or `Telnyx.Sukhan.*` voices.
	VoiceSpeed param.Opt[float64] `json:"voice_speed,omitzero"`
	paramObj
}

func (r TelnyxVoiceSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow TelnyxVoiceSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TelnyxVoiceSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Voice settings provider type
type TelnyxVoiceSettingsType string

const (
	TelnyxVoiceSettingsTypeTelnyx TelnyxVoiceSettingsType = "telnyx"
)

// The properties Content, Role, ToolCallID are required.
type ToolMessageParam struct {
	// The contents of the tool message.
	Content string `json:"content" api:"required"`
	// The role of the messages author, in this case `tool`.
	//
	// Any of "tool".
	Role ToolMessageRole `json:"role,omitzero" api:"required"`
	// Tool call that this message is responding to.
	ToolCallID string `json:"tool_call_id" api:"required"`
	// Metadata to add to the message
	Metadata map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r ToolMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow ToolMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ToolMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role of the messages author, in this case `tool`.
type ToolMessageRole string

const (
	ToolMessageRoleTool ToolMessageRole = "tool"
)

// The settings associated with speech to text for the voice assistant. This is
// only relevant if the assistant uses a text-to-text language model. Any assistant
// using a model with native audio support (e.g. `fixie-ai/ultravox-v0_4`) will
// ignore this field.
type TranscriptionConfigParam struct {
	// Integration secret identifier for the key the transcription provider is called
	// with. Required with a community STT engine, whose key belongs to that engine.
	// Also used for Azure transcription regions that require a customer-provided key.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	// The language of the audio to be transcribed. If not set, or if set to `auto`,
	// supported models will automatically detect the language. Supported and
	// meaningful values depend on the selected transcription `model`. For
	// `deepgram/flux`, supported values are: `auto` (Telnyx language detection
	// controls the language hint), `multi` (no language hint), and language-specific
	// hints `en`, `es`, `fr`, `de`, `hi`, `ru`, `pt`, `ja`, `it`, and `nl`. For
	// `soniox/stt-rt-v4` and `soniox/stt-rt-v6`, `auto` omits the language hint and
	// lets Soniox auto-detect; ISO 639-1 codes (e.g. `en`, `es`) bias detection toward
	// that language. For `assemblyai/stt-3-7-realtime-agent` (and its legacy aliases
	// `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
	// `assemblyai/universal-streaming`), `auto` (or unset) enables native multilingual
	// code-switching; language codes (`en`, `es`, `de`, `fr`, `pt`, `it`, `tr`, `nl`,
	// `sv`, `no`, `da`, `fi`, `hi`, `vi`, `ar`, `he`, `ja`, `zh`, `ur`, `ru`, `ko`,
	// `ca`, `gl`, `ro`, `et`, `fa`, `yue`, `af`, `mr`, `zu`, `xh`, `nn`) bias the
	// session to that language. For `humain/realtime`, supported values are `ar`,
	// `en`, `codeswitch` (Arabic/English code-switching), and `auto` (resolves
	// server-side to code-switching). Unlike other models, `humain/realtime` does not
	// fall back to `auto` when `language` is omitted — omitting it applies `en`
	// instead. For `reson8/turns`, supported values are `auto` (or unset) for
	// automatic language detection, and the language codes `nl`, `en`, `fr`, `fy`,
	// `de`, `it`, `pl`, `pt`, `es`, and `sv` to fix the transcription language. For
	// `cohere/ar-stt`, supported values are `ar` and `en`; unlike other models, this
	// model does not auto-detect and defaults to `ar` when `language` is omitted. For
	// `speechmatics/linden-1`, there is no auto-detect; set a code from Speechmatics'
	// Realtime language list (see `SpeechmaticsTranscriptionLanguage`); unset defaults
	// to `en`, while an explicit `auto`, `auto_beta`, or `multi` is rejected (unlike
	// `speechmatics/standard`, which defaults to `en`). For
	// `fish/transcribe-stream-2`, supported values are `auto` (or unset) and `ar`,
	// `cs`, `da`, `de`, `el`, `en`, `es`, `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`,
	// `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`,
	// `vi`, `zh`; Fish Audio detects the language of each turn, so a code is validated
	// but does not change recognition.
	Language param.Opt[string] `json:"language,omitzero"`
	// The speech to text model to be used by the voice assistant. Supported models
	// include:
	//
	//   - `deepgram/flux` (or `flux`) for live streaming turn-taking.
	//   - `deepgram/nova-3` and `deepgram/nova-2` for live streaming transcription.
	//   - `speechmatics/standard` and `speechmatics/enhanced` for live streaming
	//     transcription.
	//   - `speechmatics/linden-1` (preview, vendor-hosted) for live streaming
	//     transcription; no auto-detect, so set `language` from Speechmatics' Realtime
	//     language list (defaults to `en`).
	//   - `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) for
	//     live streaming transcription. The legacy aliases
	//     `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
	//     `assemblyai/universal-streaming` are still accepted and run the same STT-3.7
	//     Realtime Agent model.
	//   - `xai/grok-stt` for live streaming transcription.
	//   - `soniox/stt-rt-v4` and `soniox/stt-rt-v6` for live streaming multilingual
	//     transcription with automatic language detection.
	//   - `nvidia/parakeet-v3` for multilingual transcription with automatic language
	//     detection.
	//   - `omi-health/omi-med-stt-v1` for English-only medical transcription
	//     (Parakeet-based).
	//   - `humain/realtime` for live streaming transcription with native Arabic and
	//     Arabic/English code-switching support.
	//   - `reson8/turns` for live streaming turn-based transcription of 10 European
	//     languages with automatic language detection.
	//   - `fish/transcribe-stream-2` for live streaming turn-based transcription with
	//     automatic language detection across 29 languages.
	//   - `cohere/ar-stt` for non-streaming Arabic and English transcription.
	//   - `azure/fast` and `azure/realtime`; Azure models require `region`, and
	//     unsupported regions require `api_key_ref`.
	//   - `google/latest_long` for non-streaming multilingual transcription.
	//   - `distil-whisper/distil-large-v2` for lower-latency English-only non-streaming
	//     transcription.
	//   - `openai/whisper-large-v3-turbo` for multilingual non-streaming transcription
	//     with automatic language detection.
	//   - Any other `model` is the name of a community STT engine published by another
	//     organization or registered by you (its default model is used), or
	//     `<engine>/<model>` for one of that engine's own models, called with your own
	//     key (`api_key_ref`, required). See
	//     [Community STT engines](/docs/voice/stt/community-engines).
	Model TranscriptionConfigModel `json:"model,omitzero"`
	paramObj
}

func (r TranscriptionConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The speech to text model to be used by the voice assistant. Supported models
// include:
//
//   - `deepgram/flux` (or `flux`) for live streaming turn-taking.
//   - `deepgram/nova-3` and `deepgram/nova-2` for live streaming transcription.
//   - `speechmatics/standard` and `speechmatics/enhanced` for live streaming
//     transcription.
//   - `speechmatics/linden-1` (preview, vendor-hosted) for live streaming
//     transcription; no auto-detect, so set `language` from Speechmatics' Realtime
//     language list (defaults to `en`).
//   - `assemblyai/stt-3-7-realtime-agent` (AssemblyAI STT-3.7 Realtime Agent) for
//     live streaming transcription. The legacy aliases
//     `assemblyai/universal-3-6-pro`, `assemblyai/universal-3-5-pro`, and
//     `assemblyai/universal-streaming` are still accepted and run the same STT-3.7
//     Realtime Agent model.
//   - `xai/grok-stt` for live streaming transcription.
//   - `soniox/stt-rt-v4` and `soniox/stt-rt-v6` for live streaming multilingual
//     transcription with automatic language detection.
//   - `nvidia/parakeet-v3` for multilingual transcription with automatic language
//     detection.
//   - `omi-health/omi-med-stt-v1` for English-only medical transcription
//     (Parakeet-based).
//   - `humain/realtime` for live streaming transcription with native Arabic and
//     Arabic/English code-switching support.
//   - `reson8/turns` for live streaming turn-based transcription of 10 European
//     languages with automatic language detection.
//   - `fish/transcribe-stream-2` for live streaming turn-based transcription with
//     automatic language detection across 29 languages.
//   - `cohere/ar-stt` for non-streaming Arabic and English transcription.
//   - `azure/fast` and `azure/realtime`; Azure models require `region`, and
//     unsupported regions require `api_key_ref`.
//   - `google/latest_long` for non-streaming multilingual transcription.
//   - `distil-whisper/distil-large-v2` for lower-latency English-only non-streaming
//     transcription.
//   - `openai/whisper-large-v3-turbo` for multilingual non-streaming transcription
//     with automatic language detection.
//   - Any other `model` is the name of a community STT engine published by another
//     organization or registered by you (its default model is used), or
//     `<engine>/<model>` for one of that engine's own models, called with your own
//     key (`api_key_ref`, required). See
//     [Community STT engines](/docs/voice/stt/community-engines).
type TranscriptionConfigModel string

const (
	TranscriptionConfigModelDeepgramFlux                  TranscriptionConfigModel = "deepgram/flux"
	TranscriptionConfigModelFlux                          TranscriptionConfigModel = "flux"
	TranscriptionConfigModelDeepgramNova3                 TranscriptionConfigModel = "deepgram/nova-3"
	TranscriptionConfigModelDeepgramNova2                 TranscriptionConfigModel = "deepgram/nova-2"
	TranscriptionConfigModelSpeechmaticsStandard          TranscriptionConfigModel = "speechmatics/standard"
	TranscriptionConfigModelSpeechmaticsEnhanced          TranscriptionConfigModel = "speechmatics/enhanced"
	TranscriptionConfigModelSpeechmaticsLinden1           TranscriptionConfigModel = "speechmatics/linden-1"
	TranscriptionConfigModelAssemblyaiStt3_7RealtimeAgent TranscriptionConfigModel = "assemblyai/stt-3-7-realtime-agent"
	TranscriptionConfigModelAssemblyaiUniversal3_6Pro     TranscriptionConfigModel = "assemblyai/universal-3-6-pro"
	TranscriptionConfigModelAssemblyaiUniversal3_5Pro     TranscriptionConfigModel = "assemblyai/universal-3-5-pro"
	TranscriptionConfigModelAssemblyaiUniversalStreaming  TranscriptionConfigModel = "assemblyai/universal-streaming"
	TranscriptionConfigModelXaiGrokStt                    TranscriptionConfigModel = "xai/grok-stt"
	TranscriptionConfigModelSonioxSttRtV4                 TranscriptionConfigModel = "soniox/stt-rt-v4"
	TranscriptionConfigModelSonioxSttRtV6                 TranscriptionConfigModel = "soniox/stt-rt-v6"
	TranscriptionConfigModelNvidiaParakeetV3              TranscriptionConfigModel = "nvidia/parakeet-v3"
	TranscriptionConfigModelOmiHealthOmiMedSttV1          TranscriptionConfigModel = "omi-health/omi-med-stt-v1"
	TranscriptionConfigModelHumainRealtime                TranscriptionConfigModel = "humain/realtime"
	TranscriptionConfigModelReson8Turns                   TranscriptionConfigModel = "reson8/turns"
	TranscriptionConfigModelFishTranscribeStream2         TranscriptionConfigModel = "fish/transcribe-stream-2"
	TranscriptionConfigModelCohereArStt                   TranscriptionConfigModel = "cohere/ar-stt"
	TranscriptionConfigModelAzureFast                     TranscriptionConfigModel = "azure/fast"
	TranscriptionConfigModelAzureRealtime                 TranscriptionConfigModel = "azure/realtime"
	TranscriptionConfigModelGoogleLatestLong              TranscriptionConfigModel = "google/latest_long"
	TranscriptionConfigModelDistilWhisperDistilLargeV2    TranscriptionConfigModel = "distil-whisper/distil-large-v2"
	TranscriptionConfigModelOpenAIWhisperLargeV3Turbo     TranscriptionConfigModel = "openai/whisper-large-v3-turbo"
)

type TranscriptionEngineAConfigParam struct {
	// Enables speaker diarization.
	EnableSpeakerDiarization param.Opt[bool] `json:"enable_speaker_diarization,omitzero"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Defines maximum number of speakers in the conversation.
	MaxSpeakerCount param.Opt[int64] `json:"max_speaker_count,omitzero"`
	// Defines minimum number of speakers in the conversation.
	MinSpeakerCount param.Opt[int64] `json:"min_speaker_count,omitzero"`
	// Enables profanity_filter.
	ProfanityFilter param.Opt[bool] `json:"profanity_filter,omitzero"`
	// Enables enhanced transcription, this works for models `phone_call` and `video`.
	UseEnhanced param.Opt[bool] `json:"use_enhanced,omitzero"`
	// Hints to improve transcription accuracy.
	Hints []string `json:"hints,omitzero"`
	// Language to use for speech recognition
	//
	// Any of "af", "sq", "am", "ar", "hy", "az", "eu", "bn", "bs", "bg", "my", "ca",
	// "yue", "zh", "hr", "cs", "da", "nl", "en", "et", "fil", "fi", "fr", "gl", "ka",
	// "de", "el", "gu", "iw", "hi", "hu", "is", "id", "it", "ja", "jv", "kn", "kk",
	// "km", "ko", "lo", "lv", "lt", "mk", "ms", "ml", "mr", "mn", "ne", "no", "fa",
	// "pl", "pt", "pa", "ro", "ru", "rw", "sr", "si", "sk", "sl", "ss", "st", "es",
	// "su", "sw", "sv", "ta", "te", "th", "tn", "tr", "ts", "uk", "ur", "uz", "ve",
	// "vi", "xh", "zu".
	Language GoogleTranscriptionLanguage `json:"language,omitzero"`
	// The model to use for transcription.
	//
	// Any of "latest_long", "latest_short", "command_and_search", "phone_call",
	// "video", "default", "medical_conversation", "medical_dictation".
	Model TranscriptionEngineAConfigModel `json:"model,omitzero"`
	// Speech context to improve transcription accuracy.
	SpeechContext []TranscriptionEngineAConfigSpeechContextParam `json:"speech_context,omitzero"`
	// Engine identifier for Google transcription service
	//
	// Any of "A".
	TranscriptionEngine TranscriptionEngineAConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	paramObj
}

func (r TranscriptionEngineAConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineAConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineAConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The model to use for transcription.
type TranscriptionEngineAConfigModel string

const (
	TranscriptionEngineAConfigModelLatestLong          TranscriptionEngineAConfigModel = "latest_long"
	TranscriptionEngineAConfigModelLatestShort         TranscriptionEngineAConfigModel = "latest_short"
	TranscriptionEngineAConfigModelCommandAndSearch    TranscriptionEngineAConfigModel = "command_and_search"
	TranscriptionEngineAConfigModelPhoneCall           TranscriptionEngineAConfigModel = "phone_call"
	TranscriptionEngineAConfigModelVideo               TranscriptionEngineAConfigModel = "video"
	TranscriptionEngineAConfigModelDefault             TranscriptionEngineAConfigModel = "default"
	TranscriptionEngineAConfigModelMedicalConversation TranscriptionEngineAConfigModel = "medical_conversation"
	TranscriptionEngineAConfigModelMedicalDictation    TranscriptionEngineAConfigModel = "medical_dictation"
)

type TranscriptionEngineAConfigSpeechContextParam struct {
	// Boost factor for the speech context.
	Boost   param.Opt[float64] `json:"boost,omitzero"`
	Phrases []string           `json:"phrases,omitzero"`
	paramObj
}

func (r TranscriptionEngineAConfigSpeechContextParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineAConfigSpeechContextParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineAConfigSpeechContextParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Google transcription service
type TranscriptionEngineAConfigTranscriptionEngine string

const (
	TranscriptionEngineAConfigTranscriptionEngineA TranscriptionEngineAConfigTranscriptionEngine = "A"
)

type TranscriptionEngineAssemblyaiConfigParam struct {
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Engine identifier for AssemblyAI transcription service
	//
	// Any of "AssemblyAI".
	TranscriptionEngine TranscriptionEngineAssemblyaiConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription. `assemblyai/stt-3-7-realtime-agent` is the
	// AssemblyAI STT-3.7 Realtime Agent model. `assemblyai/universal-3-6-pro`,
	// `assemblyai/universal-3-5-pro` (the default), and
	// `assemblyai/universal-streaming` are legacy aliases that run the same STT-3.7
	// Realtime Agent model.
	//
	// Any of "assemblyai/stt-3-7-realtime-agent", "assemblyai/universal-3-6-pro",
	// "assemblyai/universal-3-5-pro", "assemblyai/universal-streaming".
	TranscriptionModel TranscriptionEngineAssemblyaiConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineAssemblyaiConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineAssemblyaiConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineAssemblyaiConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for AssemblyAI transcription service
type TranscriptionEngineAssemblyaiConfigTranscriptionEngine string

const (
	TranscriptionEngineAssemblyaiConfigTranscriptionEngineAssemblyAI TranscriptionEngineAssemblyaiConfigTranscriptionEngine = "AssemblyAI"
)

// The model to use for transcription. `assemblyai/stt-3-7-realtime-agent` is the
// AssemblyAI STT-3.7 Realtime Agent model. `assemblyai/universal-3-6-pro`,
// `assemblyai/universal-3-5-pro` (the default), and
// `assemblyai/universal-streaming` are legacy aliases that run the same STT-3.7
// Realtime Agent model.
type TranscriptionEngineAssemblyaiConfigTranscriptionModel string

const (
	TranscriptionEngineAssemblyaiConfigTranscriptionModelAssemblyaiStt3_7RealtimeAgent TranscriptionEngineAssemblyaiConfigTranscriptionModel = "assemblyai/stt-3-7-realtime-agent"
	TranscriptionEngineAssemblyaiConfigTranscriptionModelAssemblyaiUniversal3_6Pro     TranscriptionEngineAssemblyaiConfigTranscriptionModel = "assemblyai/universal-3-6-pro"
	TranscriptionEngineAssemblyaiConfigTranscriptionModelAssemblyaiUniversal3_5Pro     TranscriptionEngineAssemblyaiConfigTranscriptionModel = "assemblyai/universal-3-5-pro"
	TranscriptionEngineAssemblyaiConfigTranscriptionModelAssemblyaiUniversalStreaming  TranscriptionEngineAssemblyaiConfigTranscriptionModel = "assemblyai/universal-streaming"
)

// The properties Region, TranscriptionEngine are required.
type TranscriptionEngineAzureConfigParam struct {
	// Azure region to use for speech recognition
	//
	// Any of "australiaeast", "centralindia", "eastus", "northcentralus",
	// "westeurope", "westus2".
	Region TranscriptionEngineAzureConfigRegion `json:"region,omitzero" api:"required"`
	// Engine identifier for Azure transcription service
	//
	// Any of "Azure".
	TranscriptionEngine TranscriptionEngineAzureConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// Reference to the API key for authentication. See
	// [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	// for details. The parameter is optional as defaults are available for some
	// regions.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	// Language to use for speech recognition
	//
	// Any of "af", "am", "ar", "bg", "bn", "bs", "ca", "cs", "cy", "da", "de", "el",
	// "en", "es", "et", "eu", "fa", "fi", "fr", "ga", "gl", "gu", "he", "hi", "hr",
	// "hu", "hy", "id", "is", "it", "ja", "ka", "kk", "km", "kn", "ko", "lo", "lt",
	// "lv", "mk", "ml", "mn", "mr", "ms", "mt", "my", "nb", "ne", "nl", "pl", "ps",
	// "pt", "ro", "ru", "si", "sk", "sl", "so", "sq", "sr", "sv", "sw", "ta", "te",
	// "th", "tr", "uk", "ur", "uz", "vi", "wuu", "yue", "zh", "zu", "auto".
	Language TranscriptionEngineAzureConfigLanguage `json:"language,omitzero"`
	paramObj
}

func (r TranscriptionEngineAzureConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineAzureConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineAzureConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Azure region to use for speech recognition
type TranscriptionEngineAzureConfigRegion string

const (
	TranscriptionEngineAzureConfigRegionAustraliaeast  TranscriptionEngineAzureConfigRegion = "australiaeast"
	TranscriptionEngineAzureConfigRegionCentralindia   TranscriptionEngineAzureConfigRegion = "centralindia"
	TranscriptionEngineAzureConfigRegionEastus         TranscriptionEngineAzureConfigRegion = "eastus"
	TranscriptionEngineAzureConfigRegionNorthcentralus TranscriptionEngineAzureConfigRegion = "northcentralus"
	TranscriptionEngineAzureConfigRegionWesteurope     TranscriptionEngineAzureConfigRegion = "westeurope"
	TranscriptionEngineAzureConfigRegionWestus2        TranscriptionEngineAzureConfigRegion = "westus2"
)

// Engine identifier for Azure transcription service
type TranscriptionEngineAzureConfigTranscriptionEngine string

const (
	TranscriptionEngineAzureConfigTranscriptionEngineAzure TranscriptionEngineAzureConfigTranscriptionEngine = "Azure"
)

// Language to use for speech recognition
type TranscriptionEngineAzureConfigLanguage string

const (
	TranscriptionEngineAzureConfigLanguageAf   TranscriptionEngineAzureConfigLanguage = "af"
	TranscriptionEngineAzureConfigLanguageAm   TranscriptionEngineAzureConfigLanguage = "am"
	TranscriptionEngineAzureConfigLanguageAr   TranscriptionEngineAzureConfigLanguage = "ar"
	TranscriptionEngineAzureConfigLanguageBg   TranscriptionEngineAzureConfigLanguage = "bg"
	TranscriptionEngineAzureConfigLanguageBn   TranscriptionEngineAzureConfigLanguage = "bn"
	TranscriptionEngineAzureConfigLanguageBs   TranscriptionEngineAzureConfigLanguage = "bs"
	TranscriptionEngineAzureConfigLanguageCa   TranscriptionEngineAzureConfigLanguage = "ca"
	TranscriptionEngineAzureConfigLanguageCs   TranscriptionEngineAzureConfigLanguage = "cs"
	TranscriptionEngineAzureConfigLanguageCy   TranscriptionEngineAzureConfigLanguage = "cy"
	TranscriptionEngineAzureConfigLanguageDa   TranscriptionEngineAzureConfigLanguage = "da"
	TranscriptionEngineAzureConfigLanguageDe   TranscriptionEngineAzureConfigLanguage = "de"
	TranscriptionEngineAzureConfigLanguageEl   TranscriptionEngineAzureConfigLanguage = "el"
	TranscriptionEngineAzureConfigLanguageEn   TranscriptionEngineAzureConfigLanguage = "en"
	TranscriptionEngineAzureConfigLanguageEs   TranscriptionEngineAzureConfigLanguage = "es"
	TranscriptionEngineAzureConfigLanguageEt   TranscriptionEngineAzureConfigLanguage = "et"
	TranscriptionEngineAzureConfigLanguageEu   TranscriptionEngineAzureConfigLanguage = "eu"
	TranscriptionEngineAzureConfigLanguageFa   TranscriptionEngineAzureConfigLanguage = "fa"
	TranscriptionEngineAzureConfigLanguageFi   TranscriptionEngineAzureConfigLanguage = "fi"
	TranscriptionEngineAzureConfigLanguageFr   TranscriptionEngineAzureConfigLanguage = "fr"
	TranscriptionEngineAzureConfigLanguageGa   TranscriptionEngineAzureConfigLanguage = "ga"
	TranscriptionEngineAzureConfigLanguageGl   TranscriptionEngineAzureConfigLanguage = "gl"
	TranscriptionEngineAzureConfigLanguageGu   TranscriptionEngineAzureConfigLanguage = "gu"
	TranscriptionEngineAzureConfigLanguageHe   TranscriptionEngineAzureConfigLanguage = "he"
	TranscriptionEngineAzureConfigLanguageHi   TranscriptionEngineAzureConfigLanguage = "hi"
	TranscriptionEngineAzureConfigLanguageHr   TranscriptionEngineAzureConfigLanguage = "hr"
	TranscriptionEngineAzureConfigLanguageHu   TranscriptionEngineAzureConfigLanguage = "hu"
	TranscriptionEngineAzureConfigLanguageHy   TranscriptionEngineAzureConfigLanguage = "hy"
	TranscriptionEngineAzureConfigLanguageID   TranscriptionEngineAzureConfigLanguage = "id"
	TranscriptionEngineAzureConfigLanguageIs   TranscriptionEngineAzureConfigLanguage = "is"
	TranscriptionEngineAzureConfigLanguageIt   TranscriptionEngineAzureConfigLanguage = "it"
	TranscriptionEngineAzureConfigLanguageJa   TranscriptionEngineAzureConfigLanguage = "ja"
	TranscriptionEngineAzureConfigLanguageKa   TranscriptionEngineAzureConfigLanguage = "ka"
	TranscriptionEngineAzureConfigLanguageKk   TranscriptionEngineAzureConfigLanguage = "kk"
	TranscriptionEngineAzureConfigLanguageKm   TranscriptionEngineAzureConfigLanguage = "km"
	TranscriptionEngineAzureConfigLanguageKn   TranscriptionEngineAzureConfigLanguage = "kn"
	TranscriptionEngineAzureConfigLanguageKo   TranscriptionEngineAzureConfigLanguage = "ko"
	TranscriptionEngineAzureConfigLanguageLo   TranscriptionEngineAzureConfigLanguage = "lo"
	TranscriptionEngineAzureConfigLanguageLt   TranscriptionEngineAzureConfigLanguage = "lt"
	TranscriptionEngineAzureConfigLanguageLv   TranscriptionEngineAzureConfigLanguage = "lv"
	TranscriptionEngineAzureConfigLanguageMk   TranscriptionEngineAzureConfigLanguage = "mk"
	TranscriptionEngineAzureConfigLanguageMl   TranscriptionEngineAzureConfigLanguage = "ml"
	TranscriptionEngineAzureConfigLanguageMn   TranscriptionEngineAzureConfigLanguage = "mn"
	TranscriptionEngineAzureConfigLanguageMr   TranscriptionEngineAzureConfigLanguage = "mr"
	TranscriptionEngineAzureConfigLanguageMs   TranscriptionEngineAzureConfigLanguage = "ms"
	TranscriptionEngineAzureConfigLanguageMt   TranscriptionEngineAzureConfigLanguage = "mt"
	TranscriptionEngineAzureConfigLanguageMy   TranscriptionEngineAzureConfigLanguage = "my"
	TranscriptionEngineAzureConfigLanguageNb   TranscriptionEngineAzureConfigLanguage = "nb"
	TranscriptionEngineAzureConfigLanguageNe   TranscriptionEngineAzureConfigLanguage = "ne"
	TranscriptionEngineAzureConfigLanguageNl   TranscriptionEngineAzureConfigLanguage = "nl"
	TranscriptionEngineAzureConfigLanguagePl   TranscriptionEngineAzureConfigLanguage = "pl"
	TranscriptionEngineAzureConfigLanguagePs   TranscriptionEngineAzureConfigLanguage = "ps"
	TranscriptionEngineAzureConfigLanguagePt   TranscriptionEngineAzureConfigLanguage = "pt"
	TranscriptionEngineAzureConfigLanguageRo   TranscriptionEngineAzureConfigLanguage = "ro"
	TranscriptionEngineAzureConfigLanguageRu   TranscriptionEngineAzureConfigLanguage = "ru"
	TranscriptionEngineAzureConfigLanguageSi   TranscriptionEngineAzureConfigLanguage = "si"
	TranscriptionEngineAzureConfigLanguageSk   TranscriptionEngineAzureConfigLanguage = "sk"
	TranscriptionEngineAzureConfigLanguageSl   TranscriptionEngineAzureConfigLanguage = "sl"
	TranscriptionEngineAzureConfigLanguageSo   TranscriptionEngineAzureConfigLanguage = "so"
	TranscriptionEngineAzureConfigLanguageSq   TranscriptionEngineAzureConfigLanguage = "sq"
	TranscriptionEngineAzureConfigLanguageSr   TranscriptionEngineAzureConfigLanguage = "sr"
	TranscriptionEngineAzureConfigLanguageSv   TranscriptionEngineAzureConfigLanguage = "sv"
	TranscriptionEngineAzureConfigLanguageSw   TranscriptionEngineAzureConfigLanguage = "sw"
	TranscriptionEngineAzureConfigLanguageTa   TranscriptionEngineAzureConfigLanguage = "ta"
	TranscriptionEngineAzureConfigLanguageTe   TranscriptionEngineAzureConfigLanguage = "te"
	TranscriptionEngineAzureConfigLanguageTh   TranscriptionEngineAzureConfigLanguage = "th"
	TranscriptionEngineAzureConfigLanguageTr   TranscriptionEngineAzureConfigLanguage = "tr"
	TranscriptionEngineAzureConfigLanguageUk   TranscriptionEngineAzureConfigLanguage = "uk"
	TranscriptionEngineAzureConfigLanguageUr   TranscriptionEngineAzureConfigLanguage = "ur"
	TranscriptionEngineAzureConfigLanguageUz   TranscriptionEngineAzureConfigLanguage = "uz"
	TranscriptionEngineAzureConfigLanguageVi   TranscriptionEngineAzureConfigLanguage = "vi"
	TranscriptionEngineAzureConfigLanguageWuu  TranscriptionEngineAzureConfigLanguage = "wuu"
	TranscriptionEngineAzureConfigLanguageYue  TranscriptionEngineAzureConfigLanguage = "yue"
	TranscriptionEngineAzureConfigLanguageZh   TranscriptionEngineAzureConfigLanguage = "zh"
	TranscriptionEngineAzureConfigLanguageZu   TranscriptionEngineAzureConfigLanguage = "zu"
	TranscriptionEngineAzureConfigLanguageAuto TranscriptionEngineAzureConfigLanguage = "auto"
)

type TranscriptionEngineBConfigParam struct {
	// Language to use for speech recognition
	//
	// Any of "en", "zh", "de", "es", "ru", "ko", "fr", "ja", "pt", "tr", "pl", "ca",
	// "nl", "ar", "sv", "it", "id", "hi", "fi", "vi", "he", "uk", "el", "ms", "cs",
	// "ro", "da", "hu", "ta", "no", "th", "ur", "hr", "bg", "lt", "la", "mi", "ml",
	// "cy", "sk", "te", "fa", "lv", "bn", "sr", "az", "sl", "kn", "et", "mk", "br",
	// "eu", "is", "hy", "ne", "mn", "bs", "kk", "sq", "sw", "gl", "mr", "pa", "si",
	// "km", "sn", "yo", "so", "af", "oc", "ka", "be", "tg", "sd", "gu", "am", "yi",
	// "lo", "uz", "fo", "ht", "ps", "tk", "nn", "mt", "sa", "lb", "my", "bo", "tl",
	// "mg", "as", "tt", "haw", "ln", "ha", "ba", "jw", "su", "auto_detect".
	Language TelnyxTranscriptionLanguage `json:"language,omitzero"`
	// Engine identifier for Telnyx transcription service
	//
	// Any of "B".
	TranscriptionEngine TranscriptionEngineBConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "openai/whisper-tiny", "openai/whisper-large-v3-turbo".
	TranscriptionModel TranscriptionEngineBConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineBConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineBConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineBConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Telnyx transcription service
type TranscriptionEngineBConfigTranscriptionEngine string

const (
	TranscriptionEngineBConfigTranscriptionEngineB TranscriptionEngineBConfigTranscriptionEngine = "B"
)

// The model to use for transcription.
type TranscriptionEngineBConfigTranscriptionModel string

const (
	TranscriptionEngineBConfigTranscriptionModelOpenAIWhisperTiny         TranscriptionEngineBConfigTranscriptionModel = "openai/whisper-tiny"
	TranscriptionEngineBConfigTranscriptionModelOpenAIWhisperLargeV3Turbo TranscriptionEngineBConfigTranscriptionModel = "openai/whisper-large-v3-turbo"
)

type TranscriptionEngineCohereConfigParam struct {
	// The language of the audio to be transcribed. Unlike other self-hosted models,
	// Cohere does not auto-detect the language; `auto` is not supported.
	//
	// Any of "ar", "en".
	Language TranscriptionEngineCohereConfigLanguage `json:"language,omitzero"`
	// Engine identifier for Cohere transcription service
	//
	// Any of "Cohere".
	TranscriptionEngine TranscriptionEngineCohereConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "cohere/ar-stt".
	TranscriptionModel TranscriptionEngineCohereConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineCohereConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineCohereConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineCohereConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The language of the audio to be transcribed. Unlike other self-hosted models,
// Cohere does not auto-detect the language; `auto` is not supported.
type TranscriptionEngineCohereConfigLanguage string

const (
	TranscriptionEngineCohereConfigLanguageAr TranscriptionEngineCohereConfigLanguage = "ar"
	TranscriptionEngineCohereConfigLanguageEn TranscriptionEngineCohereConfigLanguage = "en"
)

// Engine identifier for Cohere transcription service
type TranscriptionEngineCohereConfigTranscriptionEngine string

const (
	TranscriptionEngineCohereConfigTranscriptionEngineCohere TranscriptionEngineCohereConfigTranscriptionEngine = "Cohere"
)

// The model to use for transcription.
type TranscriptionEngineCohereConfigTranscriptionModel string

const (
	TranscriptionEngineCohereConfigTranscriptionModelCohereArStt TranscriptionEngineCohereConfigTranscriptionModel = "cohere/ar-stt"
)

// Settings for a community STT engine, used with the engine's name in
// `transcription_engine` (any name that is not a built-in engine). See
// [Community STT engines](/docs/voice/stt/community-engines).
//
// The property APIKeyRef is required.
type TranscriptionEngineCommunityConfigParam struct {
	// The identifier of the
	// [integration secret](/api-reference/integration-secrets/create-a-secret) in your
	// organization that holds the key the engine expects. The engine is called with
	// your own key: Telnyx holds none for it.
	APIKeyRef string `json:"api_key_ref" api:"required"`
	// Whether to send interim (non-final) transcription results in addition to final
	// ones.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// The language of the audio to be transcribed. Unlike the built-in engines, this
	// isn't checked against a fixed list: it is passed through to the registered
	// engine, which accepts the languages its selected model lists. `auto` resolves to
	// that model's language when it lists only one.
	Language param.Opt[string] `json:"language,omitzero"`
	// One of the community engine's own models, as listed in its `models`. Without it,
	// the engine's default model is used.
	TranscriptionModel param.Opt[string] `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineCommunityConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineCommunityConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineCommunityConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TranscriptionEngineFishAudioConfigParam struct {
	// The language of the audio to be transcribed: `auto` (the default, also applied
	// when `language` is omitted) or one of `ar`, `cs`, `da`, `de`, `el`, `en`, `es`,
	// `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`,
	// `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh`. A regional tag is reduced
	// to its base code (`en-US` becomes `en`, `es-ES` becomes `es`), and `fil` or
	// `fil-PH` becomes `tl`. Any other value returns 422. Fish Audio detects the
	// language of each turn and takes no language hint, so a code does not change
	// recognition.
	Language param.Opt[string] `json:"language,omitzero"`
	// Key terms to boost during recognition, such as product names or acronyms. At
	// most 12 terms of at most 32 bytes each (UTF-8); more terms, or a longer term,
	// return 422.
	Keyterms []string `json:"keyterms,omitzero"`
	// Engine identifier for Fish Audio transcription service
	//
	// Any of "FishAudio".
	TranscriptionEngine TranscriptionEngineFishAudioConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription. `fish/transcribe-stream-2` is a
	// vendor-hosted streaming model that delivers transcripts per turn of speech.
	//
	// Any of "fish/transcribe-stream-2".
	TranscriptionModel TranscriptionEngineFishAudioConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineFishAudioConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineFishAudioConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineFishAudioConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Fish Audio transcription service
type TranscriptionEngineFishAudioConfigTranscriptionEngine string

const (
	TranscriptionEngineFishAudioConfigTranscriptionEngineFishAudio TranscriptionEngineFishAudioConfigTranscriptionEngine = "FishAudio"
)

// The model to use for transcription. `fish/transcribe-stream-2` is a
// vendor-hosted streaming model that delivers transcripts per turn of speech.
type TranscriptionEngineFishAudioConfigTranscriptionModel string

const (
	TranscriptionEngineFishAudioConfigTranscriptionModelFishTranscribeStream2 TranscriptionEngineFishAudioConfigTranscriptionModel = "fish/transcribe-stream-2"
)

type TranscriptionEngineGoogleConfigParam struct {
	// Enables speaker diarization.
	EnableSpeakerDiarization param.Opt[bool] `json:"enable_speaker_diarization,omitzero"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Defines maximum number of speakers in the conversation.
	MaxSpeakerCount param.Opt[int64] `json:"max_speaker_count,omitzero"`
	// Defines minimum number of speakers in the conversation.
	MinSpeakerCount param.Opt[int64] `json:"min_speaker_count,omitzero"`
	// Enables profanity_filter.
	ProfanityFilter param.Opt[bool] `json:"profanity_filter,omitzero"`
	// Enables enhanced transcription, this works for models `phone_call` and `video`.
	UseEnhanced param.Opt[bool] `json:"use_enhanced,omitzero"`
	// Hints to improve transcription accuracy.
	Hints []string `json:"hints,omitzero"`
	// Language to use for speech recognition
	//
	// Any of "af", "sq", "am", "ar", "hy", "az", "eu", "bn", "bs", "bg", "my", "ca",
	// "yue", "zh", "hr", "cs", "da", "nl", "en", "et", "fil", "fi", "fr", "gl", "ka",
	// "de", "el", "gu", "iw", "hi", "hu", "is", "id", "it", "ja", "jv", "kn", "kk",
	// "km", "ko", "lo", "lv", "lt", "mk", "ms", "ml", "mr", "mn", "ne", "no", "fa",
	// "pl", "pt", "pa", "ro", "ru", "rw", "sr", "si", "sk", "sl", "ss", "st", "es",
	// "su", "sw", "sv", "ta", "te", "th", "tn", "tr", "ts", "uk", "ur", "uz", "ve",
	// "vi", "xh", "zu".
	Language GoogleTranscriptionLanguage `json:"language,omitzero"`
	// The model to use for transcription.
	//
	// Any of "latest_long", "latest_short", "command_and_search", "phone_call",
	// "video", "default", "medical_conversation", "medical_dictation".
	Model TranscriptionEngineGoogleConfigModel `json:"model,omitzero"`
	// Speech context to improve transcription accuracy.
	SpeechContext []TranscriptionEngineGoogleConfigSpeechContextParam `json:"speech_context,omitzero"`
	// Engine identifier for Google transcription service
	//
	// Any of "Google".
	TranscriptionEngine TranscriptionEngineGoogleConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	paramObj
}

func (r TranscriptionEngineGoogleConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineGoogleConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineGoogleConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The model to use for transcription.
type TranscriptionEngineGoogleConfigModel string

const (
	TranscriptionEngineGoogleConfigModelLatestLong          TranscriptionEngineGoogleConfigModel = "latest_long"
	TranscriptionEngineGoogleConfigModelLatestShort         TranscriptionEngineGoogleConfigModel = "latest_short"
	TranscriptionEngineGoogleConfigModelCommandAndSearch    TranscriptionEngineGoogleConfigModel = "command_and_search"
	TranscriptionEngineGoogleConfigModelPhoneCall           TranscriptionEngineGoogleConfigModel = "phone_call"
	TranscriptionEngineGoogleConfigModelVideo               TranscriptionEngineGoogleConfigModel = "video"
	TranscriptionEngineGoogleConfigModelDefault             TranscriptionEngineGoogleConfigModel = "default"
	TranscriptionEngineGoogleConfigModelMedicalConversation TranscriptionEngineGoogleConfigModel = "medical_conversation"
	TranscriptionEngineGoogleConfigModelMedicalDictation    TranscriptionEngineGoogleConfigModel = "medical_dictation"
)

type TranscriptionEngineGoogleConfigSpeechContextParam struct {
	// Boost factor for the speech context.
	Boost   param.Opt[float64] `json:"boost,omitzero"`
	Phrases []string           `json:"phrases,omitzero"`
	paramObj
}

func (r TranscriptionEngineGoogleConfigSpeechContextParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineGoogleConfigSpeechContextParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineGoogleConfigSpeechContextParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Google transcription service
type TranscriptionEngineGoogleConfigTranscriptionEngine string

const (
	TranscriptionEngineGoogleConfigTranscriptionEngineGoogle TranscriptionEngineGoogleConfigTranscriptionEngine = "Google"
)

type TranscriptionEngineParakeetConfigParam struct {
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Engine identifier for Parakeet transcription service
	//
	// Any of "Parakeet".
	TranscriptionEngine TranscriptionEngineParakeetConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "nvidia/parakeet-v3", "omi-health/omi-med-stt-v1".
	TranscriptionModel TranscriptionEngineParakeetConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineParakeetConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineParakeetConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineParakeetConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Parakeet transcription service
type TranscriptionEngineParakeetConfigTranscriptionEngine string

const (
	TranscriptionEngineParakeetConfigTranscriptionEngineParakeet TranscriptionEngineParakeetConfigTranscriptionEngine = "Parakeet"
)

// The model to use for transcription.
type TranscriptionEngineParakeetConfigTranscriptionModel string

const (
	TranscriptionEngineParakeetConfigTranscriptionModelNvidiaParakeetV3     TranscriptionEngineParakeetConfigTranscriptionModel = "nvidia/parakeet-v3"
	TranscriptionEngineParakeetConfigTranscriptionModelOmiHealthOmiMedSttV1 TranscriptionEngineParakeetConfigTranscriptionModel = "omi-health/omi-med-stt-v1"
)

type TranscriptionEngineReson8ConfigParam struct {
	// The language of the audio to be transcribed. `auto` (the default, also applied
	// when `language` is omitted) enables automatic language detection.
	//
	// Any of "auto", "nl", "en", "fr", "fy", "de", "it", "pl", "pt", "es", "sv".
	Language TranscriptionEngineReson8ConfigLanguage `json:"language,omitzero"`
	// Engine identifier for Reson8 transcription service
	//
	// Any of "Reson8".
	TranscriptionEngine TranscriptionEngineReson8ConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "reson8/turns".
	TranscriptionModel TranscriptionEngineReson8ConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineReson8ConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineReson8ConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineReson8ConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The language of the audio to be transcribed. `auto` (the default, also applied
// when `language` is omitted) enables automatic language detection.
type TranscriptionEngineReson8ConfigLanguage string

const (
	TranscriptionEngineReson8ConfigLanguageAuto TranscriptionEngineReson8ConfigLanguage = "auto"
	TranscriptionEngineReson8ConfigLanguageNl   TranscriptionEngineReson8ConfigLanguage = "nl"
	TranscriptionEngineReson8ConfigLanguageEn   TranscriptionEngineReson8ConfigLanguage = "en"
	TranscriptionEngineReson8ConfigLanguageFr   TranscriptionEngineReson8ConfigLanguage = "fr"
	TranscriptionEngineReson8ConfigLanguageFy   TranscriptionEngineReson8ConfigLanguage = "fy"
	TranscriptionEngineReson8ConfigLanguageDe   TranscriptionEngineReson8ConfigLanguage = "de"
	TranscriptionEngineReson8ConfigLanguageIt   TranscriptionEngineReson8ConfigLanguage = "it"
	TranscriptionEngineReson8ConfigLanguagePl   TranscriptionEngineReson8ConfigLanguage = "pl"
	TranscriptionEngineReson8ConfigLanguagePt   TranscriptionEngineReson8ConfigLanguage = "pt"
	TranscriptionEngineReson8ConfigLanguageEs   TranscriptionEngineReson8ConfigLanguage = "es"
	TranscriptionEngineReson8ConfigLanguageSv   TranscriptionEngineReson8ConfigLanguage = "sv"
)

// Engine identifier for Reson8 transcription service
type TranscriptionEngineReson8ConfigTranscriptionEngine string

const (
	TranscriptionEngineReson8ConfigTranscriptionEngineReson8 TranscriptionEngineReson8ConfigTranscriptionEngine = "Reson8"
)

// The model to use for transcription.
type TranscriptionEngineReson8ConfigTranscriptionModel string

const (
	TranscriptionEngineReson8ConfigTranscriptionModelReson8Turns TranscriptionEngineReson8ConfigTranscriptionModel = "reson8/turns"
)

// The property TranscriptionEngine is required.
type TranscriptionEngineSonioxConfigParam struct {
	// Engine identifier for Soniox transcription service
	//
	// Any of "Soniox".
	TranscriptionEngine TranscriptionEngineSonioxConfigTranscriptionEngine `json:"transcription_engine,omitzero" api:"required"`
	// When true, Soniox emits end-of-utterance events at the cadence configured by
	// `max_endpoint_delay_ms`.
	EnableEndpointDetection param.Opt[bool] `json:"enable_endpoint_detection,omitzero"`
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// ISO 639-1 language hint (e.g. `en`, `es`), or `auto` to omit the hint and let
	// Soniox auto-detect supported languages multilingually.
	Language param.Opt[string] `json:"language,omitzero"`
	// Maximum silence (in milliseconds) before Soniox emits an end-of-utterance event.
	// Only honored when `enable_endpoint_detection` is true. Range: 500-3000 ms.
	MaxEndpointDelayMs param.Opt[int64] `json:"max_endpoint_delay_ms,omitzero"`
	// The model to use for transcription.
	//
	// Any of "soniox/stt-rt-v4", "soniox/stt-rt-v6".
	TranscriptionModel TranscriptionEngineSonioxConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineSonioxConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineSonioxConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineSonioxConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Soniox transcription service
type TranscriptionEngineSonioxConfigTranscriptionEngine string

const (
	TranscriptionEngineSonioxConfigTranscriptionEngineSoniox TranscriptionEngineSonioxConfigTranscriptionEngine = "Soniox"
)

// The model to use for transcription.
type TranscriptionEngineSonioxConfigTranscriptionModel string

const (
	TranscriptionEngineSonioxConfigTranscriptionModelSonioxSttRtV4 TranscriptionEngineSonioxConfigTranscriptionModel = "soniox/stt-rt-v4"
	TranscriptionEngineSonioxConfigTranscriptionModelSonioxSttRtV6 TranscriptionEngineSonioxConfigTranscriptionModel = "soniox/stt-rt-v6"
)

type TranscriptionEngineSpeechmaticsConfigParam struct {
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Language to use for speech recognition. Accepted values depend on the selected
	// `transcription_model`. `speechmatics/standard` supports: `en`, `ba`, `eu`, `gl`,
	// `ga`, `mt`, `mn`, `sw`, `ug`, `cy`, `ar_en`, `cmn_en`, `en_ms`, `en_ta`, `tl`,
	// `es-bilingual-en`, `cmn_en_ms_ta`. `speechmatics/linden-1` (preview) supports
	// the same languages as Speechmatics Realtime: `ar`, `ar_en`, `ba`, `be`, `bg`,
	// `bn`, `ca`, `cmn`, `cmn_en`, `cmn_en_ms_ta`, `cs`, `cy`, `da`, `de`, `el`, `en`,
	// `en_ms`, `en_ta`, `eo`, `es`, `es-bilingual-en`, `et`, `eu`, `fa`, `fi`, `fr`,
	// `ga`, `gl`, `he`, `hi`, `hr`, `hu`, `ia`, `id`, `it`, `ja`, `ko`, `lt`, `lv`,
	// `mn`, `mr`, `ms`, `mt`, `nl`, `no`, `pl`, `pt`, `ro`, `ru`, `sk`, `sl`, `sv`,
	// `sw`, `ta`, `th`, `tl`, `tr`, `ug`, `uk`, `ur`, `vi`, `yue`, plus the spelling
	// and script variants `en-US`, `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant` (`en`
	// alone uses the default spelling). A value outside the selected model's list is
	// rejected. For `speechmatics/standard`, unset, blank, `auto`, `auto_beta`, or
	// `multi` defaults to `en`; for `speechmatics/linden-1`, only an unset language
	// defaults to `en`, and `auto`, `auto_beta`, or `multi` is rejected.
	//
	// Any of "en", "ba", "eu", "gl", "ga", "mt", "mn", "sw", "ug", "cy", "ar_en",
	// "cmn_en", "en_ms", "en_ta", "tl", "es-bilingual-en", "cmn_en_ms_ta", "ar", "be",
	// "bg", "bn", "ca", "cmn", "cs", "da", "de", "el", "eo", "es", "et", "fa", "fi",
	// "fr", "he", "hi", "hr", "hu", "ia", "id", "it", "ja", "ko", "lt", "lv", "mr",
	// "ms", "nl", "no", "pl", "pt", "ro", "ru", "sk", "sl", "sv", "ta", "th", "tr",
	// "uk", "ur", "vi", "yue", "en-US", "en-GB", "en-AU", "cmn-Hans", "cmn-Hant".
	Language TranscriptionEngineSpeechmaticsConfigLanguage `json:"language,omitzero"`
	// Engine identifier for Speechmatics transcription service
	//
	// Any of "Speechmatics".
	TranscriptionEngine TranscriptionEngineSpeechmaticsConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription. `speechmatics/linden-1` is a preview,
	// vendor-hosted model with its own language support (see `language`).
	//
	// Any of "speechmatics/standard", "speechmatics/linden-1".
	TranscriptionModel TranscriptionEngineSpeechmaticsConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineSpeechmaticsConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineSpeechmaticsConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineSpeechmaticsConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Language to use for speech recognition. Accepted values depend on the selected
// `transcription_model`. `speechmatics/standard` supports: `en`, `ba`, `eu`, `gl`,
// `ga`, `mt`, `mn`, `sw`, `ug`, `cy`, `ar_en`, `cmn_en`, `en_ms`, `en_ta`, `tl`,
// `es-bilingual-en`, `cmn_en_ms_ta`. `speechmatics/linden-1` (preview) supports
// the same languages as Speechmatics Realtime: `ar`, `ar_en`, `ba`, `be`, `bg`,
// `bn`, `ca`, `cmn`, `cmn_en`, `cmn_en_ms_ta`, `cs`, `cy`, `da`, `de`, `el`, `en`,
// `en_ms`, `en_ta`, `eo`, `es`, `es-bilingual-en`, `et`, `eu`, `fa`, `fi`, `fr`,
// `ga`, `gl`, `he`, `hi`, `hr`, `hu`, `ia`, `id`, `it`, `ja`, `ko`, `lt`, `lv`,
// `mn`, `mr`, `ms`, `mt`, `nl`, `no`, `pl`, `pt`, `ro`, `ru`, `sk`, `sl`, `sv`,
// `sw`, `ta`, `th`, `tl`, `tr`, `ug`, `uk`, `ur`, `vi`, `yue`, plus the spelling
// and script variants `en-US`, `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant` (`en`
// alone uses the default spelling). A value outside the selected model's list is
// rejected. For `speechmatics/standard`, unset, blank, `auto`, `auto_beta`, or
// `multi` defaults to `en`; for `speechmatics/linden-1`, only an unset language
// defaults to `en`, and `auto`, `auto_beta`, or `multi` is rejected.
type TranscriptionEngineSpeechmaticsConfigLanguage string

const (
	TranscriptionEngineSpeechmaticsConfigLanguageEn            TranscriptionEngineSpeechmaticsConfigLanguage = "en"
	TranscriptionEngineSpeechmaticsConfigLanguageBa            TranscriptionEngineSpeechmaticsConfigLanguage = "ba"
	TranscriptionEngineSpeechmaticsConfigLanguageEu            TranscriptionEngineSpeechmaticsConfigLanguage = "eu"
	TranscriptionEngineSpeechmaticsConfigLanguageGl            TranscriptionEngineSpeechmaticsConfigLanguage = "gl"
	TranscriptionEngineSpeechmaticsConfigLanguageGa            TranscriptionEngineSpeechmaticsConfigLanguage = "ga"
	TranscriptionEngineSpeechmaticsConfigLanguageMt            TranscriptionEngineSpeechmaticsConfigLanguage = "mt"
	TranscriptionEngineSpeechmaticsConfigLanguageMn            TranscriptionEngineSpeechmaticsConfigLanguage = "mn"
	TranscriptionEngineSpeechmaticsConfigLanguageSw            TranscriptionEngineSpeechmaticsConfigLanguage = "sw"
	TranscriptionEngineSpeechmaticsConfigLanguageUg            TranscriptionEngineSpeechmaticsConfigLanguage = "ug"
	TranscriptionEngineSpeechmaticsConfigLanguageCy            TranscriptionEngineSpeechmaticsConfigLanguage = "cy"
	TranscriptionEngineSpeechmaticsConfigLanguageArEn          TranscriptionEngineSpeechmaticsConfigLanguage = "ar_en"
	TranscriptionEngineSpeechmaticsConfigLanguageCmnEn         TranscriptionEngineSpeechmaticsConfigLanguage = "cmn_en"
	TranscriptionEngineSpeechmaticsConfigLanguageEnMs          TranscriptionEngineSpeechmaticsConfigLanguage = "en_ms"
	TranscriptionEngineSpeechmaticsConfigLanguageEnTa          TranscriptionEngineSpeechmaticsConfigLanguage = "en_ta"
	TranscriptionEngineSpeechmaticsConfigLanguageTl            TranscriptionEngineSpeechmaticsConfigLanguage = "tl"
	TranscriptionEngineSpeechmaticsConfigLanguageEsBilingualEn TranscriptionEngineSpeechmaticsConfigLanguage = "es-bilingual-en"
	TranscriptionEngineSpeechmaticsConfigLanguageCmnEnMsTa     TranscriptionEngineSpeechmaticsConfigLanguage = "cmn_en_ms_ta"
	TranscriptionEngineSpeechmaticsConfigLanguageAr            TranscriptionEngineSpeechmaticsConfigLanguage = "ar"
	TranscriptionEngineSpeechmaticsConfigLanguageBe            TranscriptionEngineSpeechmaticsConfigLanguage = "be"
	TranscriptionEngineSpeechmaticsConfigLanguageBg            TranscriptionEngineSpeechmaticsConfigLanguage = "bg"
	TranscriptionEngineSpeechmaticsConfigLanguageBn            TranscriptionEngineSpeechmaticsConfigLanguage = "bn"
	TranscriptionEngineSpeechmaticsConfigLanguageCa            TranscriptionEngineSpeechmaticsConfigLanguage = "ca"
	TranscriptionEngineSpeechmaticsConfigLanguageCmn           TranscriptionEngineSpeechmaticsConfigLanguage = "cmn"
	TranscriptionEngineSpeechmaticsConfigLanguageCs            TranscriptionEngineSpeechmaticsConfigLanguage = "cs"
	TranscriptionEngineSpeechmaticsConfigLanguageDa            TranscriptionEngineSpeechmaticsConfigLanguage = "da"
	TranscriptionEngineSpeechmaticsConfigLanguageDe            TranscriptionEngineSpeechmaticsConfigLanguage = "de"
	TranscriptionEngineSpeechmaticsConfigLanguageEl            TranscriptionEngineSpeechmaticsConfigLanguage = "el"
	TranscriptionEngineSpeechmaticsConfigLanguageEo            TranscriptionEngineSpeechmaticsConfigLanguage = "eo"
	TranscriptionEngineSpeechmaticsConfigLanguageEs            TranscriptionEngineSpeechmaticsConfigLanguage = "es"
	TranscriptionEngineSpeechmaticsConfigLanguageEt            TranscriptionEngineSpeechmaticsConfigLanguage = "et"
	TranscriptionEngineSpeechmaticsConfigLanguageFa            TranscriptionEngineSpeechmaticsConfigLanguage = "fa"
	TranscriptionEngineSpeechmaticsConfigLanguageFi            TranscriptionEngineSpeechmaticsConfigLanguage = "fi"
	TranscriptionEngineSpeechmaticsConfigLanguageFr            TranscriptionEngineSpeechmaticsConfigLanguage = "fr"
	TranscriptionEngineSpeechmaticsConfigLanguageHe            TranscriptionEngineSpeechmaticsConfigLanguage = "he"
	TranscriptionEngineSpeechmaticsConfigLanguageHi            TranscriptionEngineSpeechmaticsConfigLanguage = "hi"
	TranscriptionEngineSpeechmaticsConfigLanguageHr            TranscriptionEngineSpeechmaticsConfigLanguage = "hr"
	TranscriptionEngineSpeechmaticsConfigLanguageHu            TranscriptionEngineSpeechmaticsConfigLanguage = "hu"
	TranscriptionEngineSpeechmaticsConfigLanguageIa            TranscriptionEngineSpeechmaticsConfigLanguage = "ia"
	TranscriptionEngineSpeechmaticsConfigLanguageID            TranscriptionEngineSpeechmaticsConfigLanguage = "id"
	TranscriptionEngineSpeechmaticsConfigLanguageIt            TranscriptionEngineSpeechmaticsConfigLanguage = "it"
	TranscriptionEngineSpeechmaticsConfigLanguageJa            TranscriptionEngineSpeechmaticsConfigLanguage = "ja"
	TranscriptionEngineSpeechmaticsConfigLanguageKo            TranscriptionEngineSpeechmaticsConfigLanguage = "ko"
	TranscriptionEngineSpeechmaticsConfigLanguageLt            TranscriptionEngineSpeechmaticsConfigLanguage = "lt"
	TranscriptionEngineSpeechmaticsConfigLanguageLv            TranscriptionEngineSpeechmaticsConfigLanguage = "lv"
	TranscriptionEngineSpeechmaticsConfigLanguageMr            TranscriptionEngineSpeechmaticsConfigLanguage = "mr"
	TranscriptionEngineSpeechmaticsConfigLanguageMs            TranscriptionEngineSpeechmaticsConfigLanguage = "ms"
	TranscriptionEngineSpeechmaticsConfigLanguageNl            TranscriptionEngineSpeechmaticsConfigLanguage = "nl"
	TranscriptionEngineSpeechmaticsConfigLanguageNo            TranscriptionEngineSpeechmaticsConfigLanguage = "no"
	TranscriptionEngineSpeechmaticsConfigLanguagePl            TranscriptionEngineSpeechmaticsConfigLanguage = "pl"
	TranscriptionEngineSpeechmaticsConfigLanguagePt            TranscriptionEngineSpeechmaticsConfigLanguage = "pt"
	TranscriptionEngineSpeechmaticsConfigLanguageRo            TranscriptionEngineSpeechmaticsConfigLanguage = "ro"
	TranscriptionEngineSpeechmaticsConfigLanguageRu            TranscriptionEngineSpeechmaticsConfigLanguage = "ru"
	TranscriptionEngineSpeechmaticsConfigLanguageSk            TranscriptionEngineSpeechmaticsConfigLanguage = "sk"
	TranscriptionEngineSpeechmaticsConfigLanguageSl            TranscriptionEngineSpeechmaticsConfigLanguage = "sl"
	TranscriptionEngineSpeechmaticsConfigLanguageSv            TranscriptionEngineSpeechmaticsConfigLanguage = "sv"
	TranscriptionEngineSpeechmaticsConfigLanguageTa            TranscriptionEngineSpeechmaticsConfigLanguage = "ta"
	TranscriptionEngineSpeechmaticsConfigLanguageTh            TranscriptionEngineSpeechmaticsConfigLanguage = "th"
	TranscriptionEngineSpeechmaticsConfigLanguageTr            TranscriptionEngineSpeechmaticsConfigLanguage = "tr"
	TranscriptionEngineSpeechmaticsConfigLanguageUk            TranscriptionEngineSpeechmaticsConfigLanguage = "uk"
	TranscriptionEngineSpeechmaticsConfigLanguageUr            TranscriptionEngineSpeechmaticsConfigLanguage = "ur"
	TranscriptionEngineSpeechmaticsConfigLanguageVi            TranscriptionEngineSpeechmaticsConfigLanguage = "vi"
	TranscriptionEngineSpeechmaticsConfigLanguageYue           TranscriptionEngineSpeechmaticsConfigLanguage = "yue"
	TranscriptionEngineSpeechmaticsConfigLanguageEnUs          TranscriptionEngineSpeechmaticsConfigLanguage = "en-US"
	TranscriptionEngineSpeechmaticsConfigLanguageEnGB          TranscriptionEngineSpeechmaticsConfigLanguage = "en-GB"
	TranscriptionEngineSpeechmaticsConfigLanguageEnAu          TranscriptionEngineSpeechmaticsConfigLanguage = "en-AU"
	TranscriptionEngineSpeechmaticsConfigLanguageCmnHans       TranscriptionEngineSpeechmaticsConfigLanguage = "cmn-Hans"
	TranscriptionEngineSpeechmaticsConfigLanguageCmnHant       TranscriptionEngineSpeechmaticsConfigLanguage = "cmn-Hant"
)

// Engine identifier for Speechmatics transcription service
type TranscriptionEngineSpeechmaticsConfigTranscriptionEngine string

const (
	TranscriptionEngineSpeechmaticsConfigTranscriptionEngineSpeechmatics TranscriptionEngineSpeechmaticsConfigTranscriptionEngine = "Speechmatics"
)

// The model to use for transcription. `speechmatics/linden-1` is a preview,
// vendor-hosted model with its own language support (see `language`).
type TranscriptionEngineSpeechmaticsConfigTranscriptionModel string

const (
	TranscriptionEngineSpeechmaticsConfigTranscriptionModelSpeechmaticsStandard TranscriptionEngineSpeechmaticsConfigTranscriptionModel = "speechmatics/standard"
	TranscriptionEngineSpeechmaticsConfigTranscriptionModelSpeechmaticsLinden1  TranscriptionEngineSpeechmaticsConfigTranscriptionModel = "speechmatics/linden-1"
)

type TranscriptionEngineTelnyxConfigParam struct {
	// Language to use for speech recognition
	//
	// Any of "en", "zh", "de", "es", "ru", "ko", "fr", "ja", "pt", "tr", "pl", "ca",
	// "nl", "ar", "sv", "it", "id", "hi", "fi", "vi", "he", "uk", "el", "ms", "cs",
	// "ro", "da", "hu", "ta", "no", "th", "ur", "hr", "bg", "lt", "la", "mi", "ml",
	// "cy", "sk", "te", "fa", "lv", "bn", "sr", "az", "sl", "kn", "et", "mk", "br",
	// "eu", "is", "hy", "ne", "mn", "bs", "kk", "sq", "sw", "gl", "mr", "pa", "si",
	// "km", "sn", "yo", "so", "af", "oc", "ka", "be", "tg", "sd", "gu", "am", "yi",
	// "lo", "uz", "fo", "ht", "ps", "tk", "nn", "mt", "sa", "lb", "my", "bo", "tl",
	// "mg", "as", "tt", "haw", "ln", "ha", "ba", "jw", "su", "auto_detect".
	Language TelnyxTranscriptionLanguage `json:"language,omitzero"`
	// Engine identifier for Telnyx transcription service
	//
	// Any of "Telnyx".
	TranscriptionEngine TranscriptionEngineTelnyxConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "openai/whisper-tiny", "openai/whisper-large-v3-turbo".
	TranscriptionModel TranscriptionEngineTelnyxConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineTelnyxConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineTelnyxConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineTelnyxConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine identifier for Telnyx transcription service
type TranscriptionEngineTelnyxConfigTranscriptionEngine string

const (
	TranscriptionEngineTelnyxConfigTranscriptionEngineTelnyx TranscriptionEngineTelnyxConfigTranscriptionEngine = "Telnyx"
)

// The model to use for transcription.
type TranscriptionEngineTelnyxConfigTranscriptionModel string

const (
	TranscriptionEngineTelnyxConfigTranscriptionModelOpenAIWhisperTiny         TranscriptionEngineTelnyxConfigTranscriptionModel = "openai/whisper-tiny"
	TranscriptionEngineTelnyxConfigTranscriptionModelOpenAIWhisperLargeV3Turbo TranscriptionEngineTelnyxConfigTranscriptionModel = "openai/whisper-large-v3-turbo"
)

type TranscriptionEngineXaiConfigParam struct {
	// Whether to send also interim results. If set to false, only final results will
	// be sent.
	InterimResults param.Opt[bool] `json:"interim_results,omitzero"`
	// Language to use for speech recognition
	//
	// Any of "ar", "cs", "da", "de", "en", "es", "fa", "fil", "fr", "hi", "id", "it",
	// "ja", "ko", "mk", "ms", "nl", "pl", "pt", "ro", "ru", "sv", "th", "tr", "vi".
	Language TranscriptionEngineXaiConfigLanguage `json:"language,omitzero"`
	// Engine identifier for xAI transcription service
	//
	// Any of "xAI".
	TranscriptionEngine TranscriptionEngineXaiConfigTranscriptionEngine `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "xai/grok-stt".
	TranscriptionModel TranscriptionEngineXaiConfigTranscriptionModel `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionEngineXaiConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionEngineXaiConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionEngineXaiConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Language to use for speech recognition
type TranscriptionEngineXaiConfigLanguage string

const (
	TranscriptionEngineXaiConfigLanguageAr  TranscriptionEngineXaiConfigLanguage = "ar"
	TranscriptionEngineXaiConfigLanguageCs  TranscriptionEngineXaiConfigLanguage = "cs"
	TranscriptionEngineXaiConfigLanguageDa  TranscriptionEngineXaiConfigLanguage = "da"
	TranscriptionEngineXaiConfigLanguageDe  TranscriptionEngineXaiConfigLanguage = "de"
	TranscriptionEngineXaiConfigLanguageEn  TranscriptionEngineXaiConfigLanguage = "en"
	TranscriptionEngineXaiConfigLanguageEs  TranscriptionEngineXaiConfigLanguage = "es"
	TranscriptionEngineXaiConfigLanguageFa  TranscriptionEngineXaiConfigLanguage = "fa"
	TranscriptionEngineXaiConfigLanguageFil TranscriptionEngineXaiConfigLanguage = "fil"
	TranscriptionEngineXaiConfigLanguageFr  TranscriptionEngineXaiConfigLanguage = "fr"
	TranscriptionEngineXaiConfigLanguageHi  TranscriptionEngineXaiConfigLanguage = "hi"
	TranscriptionEngineXaiConfigLanguageID  TranscriptionEngineXaiConfigLanguage = "id"
	TranscriptionEngineXaiConfigLanguageIt  TranscriptionEngineXaiConfigLanguage = "it"
	TranscriptionEngineXaiConfigLanguageJa  TranscriptionEngineXaiConfigLanguage = "ja"
	TranscriptionEngineXaiConfigLanguageKo  TranscriptionEngineXaiConfigLanguage = "ko"
	TranscriptionEngineXaiConfigLanguageMk  TranscriptionEngineXaiConfigLanguage = "mk"
	TranscriptionEngineXaiConfigLanguageMs  TranscriptionEngineXaiConfigLanguage = "ms"
	TranscriptionEngineXaiConfigLanguageNl  TranscriptionEngineXaiConfigLanguage = "nl"
	TranscriptionEngineXaiConfigLanguagePl  TranscriptionEngineXaiConfigLanguage = "pl"
	TranscriptionEngineXaiConfigLanguagePt  TranscriptionEngineXaiConfigLanguage = "pt"
	TranscriptionEngineXaiConfigLanguageRo  TranscriptionEngineXaiConfigLanguage = "ro"
	TranscriptionEngineXaiConfigLanguageRu  TranscriptionEngineXaiConfigLanguage = "ru"
	TranscriptionEngineXaiConfigLanguageSv  TranscriptionEngineXaiConfigLanguage = "sv"
	TranscriptionEngineXaiConfigLanguageTh  TranscriptionEngineXaiConfigLanguage = "th"
	TranscriptionEngineXaiConfigLanguageTr  TranscriptionEngineXaiConfigLanguage = "tr"
	TranscriptionEngineXaiConfigLanguageVi  TranscriptionEngineXaiConfigLanguage = "vi"
)

// Engine identifier for xAI transcription service
type TranscriptionEngineXaiConfigTranscriptionEngine string

const (
	TranscriptionEngineXaiConfigTranscriptionEngineXAI TranscriptionEngineXaiConfigTranscriptionEngine = "xAI"
)

// The model to use for transcription.
type TranscriptionEngineXaiConfigTranscriptionModel string

const (
	TranscriptionEngineXaiConfigTranscriptionModelXaiGrokStt TranscriptionEngineXaiConfigTranscriptionModel = "xai/grok-stt"
)

type TranscriptionStartRequestParam struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Indicates which leg of the call will be transcribed. Use `inbound` for the leg
	// that requested the transcription, `outbound` for the other leg, and `both` for
	// both legs of the call. Will default to `inbound`.
	TranscriptionTracks param.Opt[string] `json:"transcription_tracks,omitzero"`
	// Engine to use for speech recognition. Legacy values `A` - `Google`, `B` -
	// `Telnyx` are supported for backward compatibility. Any other name is the unique
	// name of a community-registered STT engine, called with the key in
	// `transcription_engine_config.api_key_ref` — see
	// [Community STT engines](/docs/voice/stt/community-engines).
	TranscriptionEngine TranscriptionStartRequestTranscriptionEngine `json:"transcription_engine,omitzero"`
	// Engine-specific settings. For a built-in engine, the object matching
	// `transcription_engine`. For a community engine, its settings: the required
	// `api_key_ref`, and an optional `transcription_model`, `language` and
	// `interim_results`.
	TranscriptionEngineConfig TranscriptionStartRequestTranscriptionEngineConfigUnionParam `json:"transcription_engine_config,omitzero"`
	paramObj
}

func (r TranscriptionStartRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionStartRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionStartRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine to use for speech recognition. Legacy values `A` - `Google`, `B` -
// `Telnyx` are supported for backward compatibility. Any other name is the unique
// name of a community-registered STT engine, called with the key in
// `transcription_engine_config.api_key_ref` — see
// [Community STT engines](/docs/voice/stt/community-engines).
type TranscriptionStartRequestTranscriptionEngine string

const (
	TranscriptionStartRequestTranscriptionEngineGoogle       TranscriptionStartRequestTranscriptionEngine = "Google"
	TranscriptionStartRequestTranscriptionEngineTelnyx       TranscriptionStartRequestTranscriptionEngine = "Telnyx"
	TranscriptionStartRequestTranscriptionEngineDeepgram     TranscriptionStartRequestTranscriptionEngine = "Deepgram"
	TranscriptionStartRequestTranscriptionEngineAzure        TranscriptionStartRequestTranscriptionEngine = "Azure"
	TranscriptionStartRequestTranscriptionEngineXAI          TranscriptionStartRequestTranscriptionEngine = "xAI"
	TranscriptionStartRequestTranscriptionEngineAssemblyAI   TranscriptionStartRequestTranscriptionEngine = "AssemblyAI"
	TranscriptionStartRequestTranscriptionEngineSpeechmatics TranscriptionStartRequestTranscriptionEngine = "Speechmatics"
	TranscriptionStartRequestTranscriptionEngineSoniox       TranscriptionStartRequestTranscriptionEngine = "Soniox"
	TranscriptionStartRequestTranscriptionEngineParakeet     TranscriptionStartRequestTranscriptionEngine = "Parakeet"
	TranscriptionStartRequestTranscriptionEngineHumain       TranscriptionStartRequestTranscriptionEngine = "Humain"
	TranscriptionStartRequestTranscriptionEngineReson8       TranscriptionStartRequestTranscriptionEngine = "Reson8"
	TranscriptionStartRequestTranscriptionEngineCohere       TranscriptionStartRequestTranscriptionEngine = "Cohere"
	TranscriptionStartRequestTranscriptionEngineFishAudio    TranscriptionStartRequestTranscriptionEngine = "FishAudio"
	TranscriptionStartRequestTranscriptionEngineA            TranscriptionStartRequestTranscriptionEngine = "A"
	TranscriptionStartRequestTranscriptionEngineB            TranscriptionStartRequestTranscriptionEngine = "B"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TranscriptionStartRequestTranscriptionEngineConfigUnionParam struct {
	OfTranscriptionEngineGoogleConfig       *TranscriptionEngineGoogleConfigParam                                                   `json:",omitzero,inline"`
	OfTranscriptionEngineTelnyxConfig       *TranscriptionEngineTelnyxConfigParam                                                   `json:",omitzero,inline"`
	OfDeepgramNova2Config                   *DeepgramNova2ConfigParam                                                               `json:",omitzero,inline"`
	OfDeepgramNova2SpecialtyConfig          *DeepgramNova2SpecialtyConfigParam                                                      `json:",omitzero,inline"`
	OfDeepgramNova3Config                   *DeepgramNova3ConfigParam                                                               `json:",omitzero,inline"`
	OfDeepgramNova3MedicalConfig            *DeepgramNova3MedicalConfigParam                                                        `json:",omitzero,inline"`
	OfDeepgramFluxConfig                    *DeepgramFluxConfigParam                                                                `json:",omitzero,inline"`
	OfDeepgramFluxMultiConfig               *DeepgramFluxMultiConfigParam                                                           `json:",omitzero,inline"`
	OfTranscriptionEngineAzureConfig        *TranscriptionEngineAzureConfigParam                                                    `json:",omitzero,inline"`
	OfTranscriptionEngineXAIConfig          *TranscriptionEngineXaiConfigParam                                                      `json:",omitzero,inline"`
	OfTranscriptionEngineAssemblyAIConfig   *TranscriptionEngineAssemblyaiConfigParam                                               `json:",omitzero,inline"`
	OfTranscriptionEngineSpeechmaticsConfig *TranscriptionEngineSpeechmaticsConfigParam                                             `json:",omitzero,inline"`
	OfTranscriptionEngineSonioxConfig       *TranscriptionEngineSonioxConfigParam                                                   `json:",omitzero,inline"`
	OfTranscriptionEngineParakeetConfig     *TranscriptionEngineParakeetConfigParam                                                 `json:",omitzero,inline"`
	OfTranscriptionEngineHumainConfig       *TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam `json:",omitzero,inline"`
	OfTranscriptionEngineReson8Config       *TranscriptionEngineReson8ConfigParam                                                   `json:",omitzero,inline"`
	OfTranscriptionEngineFishAudioConfig    *TranscriptionEngineFishAudioConfigParam                                                `json:",omitzero,inline"`
	OfTranscriptionEngineCohereConfig       *TranscriptionEngineCohereConfigParam                                                   `json:",omitzero,inline"`
	OfTranscriptionEngineAConfig            *TranscriptionEngineAConfigParam                                                        `json:",omitzero,inline"`
	OfTranscriptionEngineBConfig            *TranscriptionEngineBConfigParam                                                        `json:",omitzero,inline"`
	OfTranscriptionEngineCommunityConfig    *TranscriptionEngineCommunityConfigParam                                                `json:",omitzero,inline"`
	paramUnion
}

func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTranscriptionEngineGoogleConfig,
		u.OfTranscriptionEngineTelnyxConfig,
		u.OfDeepgramNova2Config,
		u.OfDeepgramNova2SpecialtyConfig,
		u.OfDeepgramNova3Config,
		u.OfDeepgramNova3MedicalConfig,
		u.OfDeepgramFluxConfig,
		u.OfDeepgramFluxMultiConfig,
		u.OfTranscriptionEngineAzureConfig,
		u.OfTranscriptionEngineXAIConfig,
		u.OfTranscriptionEngineAssemblyAIConfig,
		u.OfTranscriptionEngineSpeechmaticsConfig,
		u.OfTranscriptionEngineSonioxConfig,
		u.OfTranscriptionEngineParakeetConfig,
		u.OfTranscriptionEngineHumainConfig,
		u.OfTranscriptionEngineReson8Config,
		u.OfTranscriptionEngineFishAudioConfig,
		u.OfTranscriptionEngineCohereConfig,
		u.OfTranscriptionEngineAConfig,
		u.OfTranscriptionEngineBConfig,
		u.OfTranscriptionEngineCommunityConfig)
}
func (u *TranscriptionStartRequestTranscriptionEngineConfigUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *TranscriptionStartRequestTranscriptionEngineConfigUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTranscriptionEngineGoogleConfig) {
		return u.OfTranscriptionEngineGoogleConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineTelnyxConfig) {
		return u.OfTranscriptionEngineTelnyxConfig
	} else if !param.IsOmitted(u.OfDeepgramNova2Config) {
		return u.OfDeepgramNova2Config
	} else if !param.IsOmitted(u.OfDeepgramNova2SpecialtyConfig) {
		return u.OfDeepgramNova2SpecialtyConfig
	} else if !param.IsOmitted(u.OfDeepgramNova3Config) {
		return u.OfDeepgramNova3Config
	} else if !param.IsOmitted(u.OfDeepgramNova3MedicalConfig) {
		return u.OfDeepgramNova3MedicalConfig
	} else if !param.IsOmitted(u.OfDeepgramFluxConfig) {
		return u.OfDeepgramFluxConfig
	} else if !param.IsOmitted(u.OfDeepgramFluxMultiConfig) {
		return u.OfDeepgramFluxMultiConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineAzureConfig) {
		return u.OfTranscriptionEngineAzureConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineXAIConfig) {
		return u.OfTranscriptionEngineXAIConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineAssemblyAIConfig) {
		return u.OfTranscriptionEngineAssemblyAIConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineSpeechmaticsConfig) {
		return u.OfTranscriptionEngineSpeechmaticsConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineSonioxConfig) {
		return u.OfTranscriptionEngineSonioxConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineParakeetConfig) {
		return u.OfTranscriptionEngineParakeetConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineHumainConfig) {
		return u.OfTranscriptionEngineHumainConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineReson8Config) {
		return u.OfTranscriptionEngineReson8Config
	} else if !param.IsOmitted(u.OfTranscriptionEngineFishAudioConfig) {
		return u.OfTranscriptionEngineFishAudioConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineCohereConfig) {
		return u.OfTranscriptionEngineCohereConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineAConfig) {
		return u.OfTranscriptionEngineAConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineBConfig) {
		return u.OfTranscriptionEngineBConfig
	} else if !param.IsOmitted(u.OfTranscriptionEngineCommunityConfig) {
		return u.OfTranscriptionEngineCommunityConfig
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetRegion() *string {
	if vt := u.OfTranscriptionEngineAzureConfig; vt != nil {
		return (*string)(&vt.Region)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetEnableEndpointDetection() *bool {
	if vt := u.OfTranscriptionEngineSonioxConfig; vt != nil && vt.EnableEndpointDetection.Valid() {
		return &vt.EnableEndpointDetection.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetMaxEndpointDelayMs() *int64 {
	if vt := u.OfTranscriptionEngineSonioxConfig; vt != nil && vt.MaxEndpointDelayMs.Valid() {
		return &vt.MaxEndpointDelayMs.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetEnableSpeakerDiarization() *bool {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil && vt.EnableSpeakerDiarization.Valid() {
		return &vt.EnableSpeakerDiarization.Value
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil && vt.EnableSpeakerDiarization.Valid() {
		return &vt.EnableSpeakerDiarization.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetInterimResults() *bool {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfDeepgramNova2Config; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfDeepgramNova3Config; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfDeepgramFluxConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfDeepgramFluxMultiConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineXAIConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineAssemblyAIConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineSpeechmaticsConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineSonioxConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineParakeetConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	} else if vt := u.OfTranscriptionEngineCommunityConfig; vt != nil && vt.InterimResults.Valid() {
		return &vt.InterimResults.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetLanguage() *string {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineTelnyxConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfDeepgramNova2Config; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfDeepgramNova3Config; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfDeepgramFluxConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfDeepgramFluxMultiConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineAzureConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineXAIConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineSpeechmaticsConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineSonioxConfig; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	} else if vt := u.OfTranscriptionEngineHumainConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineReson8Config; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineFishAudioConfig; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	} else if vt := u.OfTranscriptionEngineCohereConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineBConfig; vt != nil {
		return (*string)(&vt.Language)
	} else if vt := u.OfTranscriptionEngineCommunityConfig; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetMaxSpeakerCount() *int64 {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil && vt.MaxSpeakerCount.Valid() {
		return &vt.MaxSpeakerCount.Value
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil && vt.MaxSpeakerCount.Valid() {
		return &vt.MaxSpeakerCount.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetMinSpeakerCount() *int64 {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil && vt.MinSpeakerCount.Valid() {
		return &vt.MinSpeakerCount.Value
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil && vt.MinSpeakerCount.Valid() {
		return &vt.MinSpeakerCount.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetModel() *string {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil {
		return (*string)(&vt.Model)
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil {
		return (*string)(&vt.Model)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetProfanityFilter() *bool {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil && vt.ProfanityFilter.Valid() {
		return &vt.ProfanityFilter.Value
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil && vt.ProfanityFilter.Valid() {
		return &vt.ProfanityFilter.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetTranscriptionEngine() *string {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineTelnyxConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfDeepgramNova2Config; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfDeepgramNova3Config; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfDeepgramFluxConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfDeepgramFluxMultiConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineAzureConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineXAIConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineAssemblyAIConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineSpeechmaticsConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineSonioxConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineParakeetConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineHumainConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineReson8Config; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineFishAudioConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineCohereConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	} else if vt := u.OfTranscriptionEngineBConfig; vt != nil {
		return (*string)(&vt.TranscriptionEngine)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetUseEnhanced() *bool {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil && vt.UseEnhanced.Valid() {
		return &vt.UseEnhanced.Value
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil && vt.UseEnhanced.Valid() {
		return &vt.UseEnhanced.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetTranscriptionModel() *string {
	if vt := u.OfTranscriptionEngineTelnyxConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfDeepgramNova2Config; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfDeepgramNova3Config; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfDeepgramFluxConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfDeepgramFluxMultiConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineXAIConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineAssemblyAIConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineSpeechmaticsConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineSonioxConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineParakeetConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineHumainConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineReson8Config; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineFishAudioConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineCohereConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineBConfig; vt != nil {
		return (*string)(&vt.TranscriptionModel)
	} else if vt := u.OfTranscriptionEngineCommunityConfig; vt != nil && vt.TranscriptionModel.Valid() {
		return &vt.TranscriptionModel.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetSmartFormat() *bool {
	if vt := u.OfDeepgramNova2Config; vt != nil && vt.SmartFormat.Valid() {
		return &vt.SmartFormat.Value
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil && vt.SmartFormat.Valid() {
		return &vt.SmartFormat.Value
	} else if vt := u.OfDeepgramNova3Config; vt != nil && vt.SmartFormat.Valid() {
		return &vt.SmartFormat.Value
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil && vt.SmartFormat.Valid() {
		return &vt.SmartFormat.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetUtteranceEndMs() *int64 {
	if vt := u.OfDeepgramNova2Config; vt != nil && vt.UtteranceEndMs.Valid() {
		return &vt.UtteranceEndMs.Value
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil && vt.UtteranceEndMs.Valid() {
		return &vt.UtteranceEndMs.Value
	} else if vt := u.OfDeepgramNova3Config; vt != nil && vt.UtteranceEndMs.Valid() {
		return &vt.UtteranceEndMs.Value
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil && vt.UtteranceEndMs.Valid() {
		return &vt.UtteranceEndMs.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetAPIKeyRef() *string {
	if vt := u.OfTranscriptionEngineAzureConfig; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	} else if vt := u.OfTranscriptionEngineCommunityConfig; vt != nil {
		return (*string)(&vt.APIKeyRef)
	}
	return nil
}

// Returns a pointer to the underlying variant's Hints property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetHints() []string {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil {
		return vt.Hints
	} else if vt := u.OfDeepgramNova2Config; vt != nil {
		return vt.Hints
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil {
		return vt.Hints
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil {
		return vt.Hints
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetSpeechContext() (res transcriptionStartRequestTranscriptionEngineConfigUnionParamSpeechContext) {
	if vt := u.OfTranscriptionEngineGoogleConfig; vt != nil {
		res.any = &vt.SpeechContext
	} else if vt := u.OfTranscriptionEngineAConfig; vt != nil {
		res.any = &vt.SpeechContext
	}
	return
}

// Can have the runtime types
// [_[]TranscriptionEngineGoogleConfigSpeechContextParam],
// [_[]TranscriptionEngineAConfigSpeechContextParam]
type transcriptionStartRequestTranscriptionEngineConfigUnionParamSpeechContext struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]telnyx.TranscriptionEngineGoogleConfigSpeechContextParam:
//	case *[]telnyx.TranscriptionEngineAConfigSpeechContextParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u transcriptionStartRequestTranscriptionEngineConfigUnionParamSpeechContext) AsAny() any {
	return u.any
}

// Returns a pointer to the underlying variant's KeywordsBoosting property, if
// present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetKeywordsBoosting() map[string]float64 {
	if vt := u.OfDeepgramNova2Config; vt != nil {
		return vt.KeywordsBoosting
	} else if vt := u.OfDeepgramNova2SpecialtyConfig; vt != nil {
		return vt.KeywordsBoosting
	} else if vt := u.OfDeepgramNova3Config; vt != nil {
		return vt.KeywordsBoosting
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil {
		return vt.KeywordsBoosting
	}
	return nil
}

// Returns a pointer to the underlying variant's Keyterms property, if present.
func (u TranscriptionStartRequestTranscriptionEngineConfigUnionParam) GetKeyterms() []string {
	if vt := u.OfDeepgramNova3Config; vt != nil {
		return vt.Keyterms
	} else if vt := u.OfDeepgramNova3MedicalConfig; vt != nil {
		return vt.Keyterms
	} else if vt := u.OfDeepgramFluxConfig; vt != nil {
		return vt.Keyterms
	} else if vt := u.OfDeepgramFluxMultiConfig; vt != nil {
		return vt.Keyterms
	} else if vt := u.OfTranscriptionEngineFishAudioConfig; vt != nil {
		return vt.Keyterms
	}
	return nil
}

func init() {
	apijson.RegisterUnion[TranscriptionStartRequestTranscriptionEngineConfigUnionParam](
		"",
		apijson.Variant[TranscriptionEngineGoogleConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineTelnyxConfigParam](gjson.JSON),
		apijson.Variant[DeepgramNova2ConfigParam](gjson.JSON),
		apijson.Variant[DeepgramNova2SpecialtyConfigParam](gjson.JSON),
		apijson.Variant[DeepgramNova3ConfigParam](gjson.JSON),
		apijson.Variant[DeepgramNova3MedicalConfigParam](gjson.JSON),
		apijson.Variant[DeepgramFluxConfigParam](gjson.JSON),
		apijson.Variant[DeepgramFluxMultiConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineAzureConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineXaiConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineAssemblyaiConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineSpeechmaticsConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineSonioxConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineParakeetConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineReson8ConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineFishAudioConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineCohereConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineAConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineBConfigParam](gjson.JSON),
		apijson.Variant[TranscriptionEngineCommunityConfigParam](gjson.JSON),
	)
}

type TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam struct {
	// The language of the audio to be transcribed. `codeswitch` enables Arabic/English
	// code-switching. `auto` resolves server-side to code-switching.
	//
	// Any of "ar", "en", "codeswitch", "auto".
	Language string `json:"language,omitzero"`
	// Engine identifier for Humain transcription service
	//
	// Any of "Humain".
	TranscriptionEngine string `json:"transcription_engine,omitzero"`
	// The model to use for transcription.
	//
	// Any of "humain/realtime".
	TranscriptionModel string `json:"transcription_model,omitzero"`
	paramObj
}

func (r TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam](
		"language", "ar", "en", "codeswitch", "auto",
	)
	apijson.RegisterFieldValidator[TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam](
		"transcription_engine", "Humain",
	)
	apijson.RegisterFieldValidator[TranscriptionStartRequestTranscriptionEngineConfigTranscriptionEngineHumainConfigParam](
		"transcription_model", "humain/realtime",
	)
}

// Messages sent by an end user
//
// The properties Content, Role are required.
type UserMessageParam struct {
	// The contents of the user message.
	Content string `json:"content" api:"required"`
	// The role of the messages author, in this case `user`.
	//
	// Any of "user".
	Role UserMessageRole `json:"role,omitzero" api:"required"`
	// Metadata to add to the message
	Metadata map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r UserMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow UserMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UserMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role of the messages author, in this case `user`.
type UserMessageRole string

const (
	UserMessageRoleUser UserMessageRole = "user"
)

type CallActionAddAIAssistantMessagesResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionAddAIAssistantMessagesResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionAddAIAssistantMessagesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionAnswerResponse struct {
	Data CallActionAnswerResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionAnswerResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionAnswerResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionAnswerResponseData struct {
	// The ID of the recording. Only present when the record parameter is set to
	// record-from-answer.
	RecordingID string `json:"recording_id" format:"uuid"`
	Result      string `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RecordingID respjson.Field
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionAnswerResponseData) RawJSON() string { return r.JSON.raw }
func (r *CallActionAnswerResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionBridgeResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionBridgeResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionBridgeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionEnqueueResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionEnqueueResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionEnqueueResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionGatherResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionGatherResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherUsingAIResponse struct {
	Data CallControlCommandResultWithConversationID `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionGatherUsingAIResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionGatherUsingAIResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherUsingAudioResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionGatherUsingAudioResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionGatherUsingAudioResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherUsingSpeakResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionGatherUsingSpeakResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionGatherUsingSpeakResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionHangupResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionHangupResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionHangupResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionJoinAIAssistantResponse struct {
	Data CallControlCommandResultWithConversationID `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionJoinAIAssistantResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionJoinAIAssistantResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionLeaveQueueResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionLeaveQueueResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionLeaveQueueResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionPauseRecordingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionPauseRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionPauseRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionPayResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionPayResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionPayResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionReferResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionReferResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionReferResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionRejectResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionRejectResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionRejectResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionResumeRecordingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionResumeRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionResumeRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSendDtmfResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionSendDtmfResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionSendDtmfResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSendSipInfoResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionSendSipInfoResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionSendSipInfoResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSpeakResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionSpeakResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionSpeakResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartAIAssistantResponse struct {
	Data CallControlCommandResultWithConversationID `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartAIAssistantResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartAIAssistantResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartConversationRelayResponse struct {
	Data CallActionStartConversationRelayResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartConversationRelayResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartConversationRelayResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartConversationRelayResponseData struct {
	// The ID of the Conversation Relay session created by the command.
	ConversationRelayID string `json:"conversation_relay_id"`
	Result              string `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConversationRelayID respjson.Field
		Result              respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartConversationRelayResponseData) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartConversationRelayResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartForkingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartForkingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartForkingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartNoiseSuppressionResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartNoiseSuppressionResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartNoiseSuppressionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartPlaybackResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartPlaybackResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartPlaybackResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartRecordingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartSiprecResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartSiprecResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartSiprecResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartStreamingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartStreamingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartStreamingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartTranscriptionResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStartTranscriptionResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStartTranscriptionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopAIAssistantResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopAIAssistantResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopAIAssistantResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopConversationRelayResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopConversationRelayResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopConversationRelayResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopForkingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopForkingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopForkingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopGatherResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopGatherResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopGatherResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopNoiseSuppressionResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopNoiseSuppressionResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopNoiseSuppressionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopPlaybackResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopPlaybackResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopPlaybackResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopRecordingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopSiprecResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopSiprecResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopSiprecResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopStreamingResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopStreamingResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopStreamingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopTranscriptionResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionStopTranscriptionResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionStopTranscriptionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSwitchSupervisorRoleResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionSwitchSupervisorRoleResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionSwitchSupervisorRoleResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionTransferResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionTransferResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionTransferResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionUpdateClientStateResponse struct {
	Data CallControlCommandResult `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallActionUpdateClientStateResponse) RawJSON() string { return r.JSON.raw }
func (r *CallActionUpdateClientStateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionAddAIAssistantMessagesParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// When `true`, the injected messages immediately trigger an assistant
	// response/turn instead of waiting for the next natural turn or idle timeout. This
	// may interrupt a user who is still speaking. How the turn starts depends on the
	// last message in `messages`: if it is a `user` message, the assistant responds to
	// that message as if the caller had said it, whether or not `trigger_response` is
	// set. Any other last role (`system`, `developer`, `assistant`, `tool`) starts a
	// turn with no new user input, as after a long silence. When `trigger_response` is
	// not set, a payload that does not end in a `user` message is context only and
	// does not start a turn. GPT Live models (`openai/gpt-live-*`) do not support a
	// forced mid-session turn: injected `system`, `developer`, and `assistant` content
	// is appended to the Live session's instructions and the model brings it into its
	// next turn on its own; an injected `tool` record is not forwarded to the Live
	// session, so it stays context only and never reaches the Live model. Any of
	// `user`, `system`, `developer`, or `assistant` is the supported way to get
	// content into the Live session.
	TriggerResponse param.Opt[bool] `json:"trigger_response,omitzero"`
	// The messages to add to the conversation.
	Messages []CallActionAddAIAssistantMessagesParamsMessageUnion `json:"messages,omitzero"`
	paramObj
}

func (r CallActionAddAIAssistantMessagesParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionAddAIAssistantMessagesParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionAddAIAssistantMessagesParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionAddAIAssistantMessagesParamsMessageUnion struct {
	OfUser      *UserMessageParam      `json:",omitzero,inline"`
	OfAssistant *AssistantMessageParam `json:",omitzero,inline"`
	OfTool      *ToolMessageParam      `json:",omitzero,inline"`
	OfSystem    *SystemMessageParam    `json:",omitzero,inline"`
	OfDeveloper *DeveloperMessageParam `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionAddAIAssistantMessagesParamsMessageUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfUser,
		u.OfAssistant,
		u.OfTool,
		u.OfSystem,
		u.OfDeveloper)
}
func (u *CallActionAddAIAssistantMessagesParamsMessageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionAddAIAssistantMessagesParamsMessageUnion) asAny() any {
	if !param.IsOmitted(u.OfUser) {
		return u.OfUser
	} else if !param.IsOmitted(u.OfAssistant) {
		return u.OfAssistant
	} else if !param.IsOmitted(u.OfTool) {
		return u.OfTool
	} else if !param.IsOmitted(u.OfSystem) {
		return u.OfSystem
	} else if !param.IsOmitted(u.OfDeveloper) {
		return u.OfDeveloper
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionAddAIAssistantMessagesParamsMessageUnion) GetToolCalls() []AssistantMessageToolCallParam {
	if vt := u.OfAssistant; vt != nil {
		return vt.ToolCalls
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionAddAIAssistantMessagesParamsMessageUnion) GetToolCallID() *string {
	if vt := u.OfTool; vt != nil {
		return &vt.ToolCallID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionAddAIAssistantMessagesParamsMessageUnion) GetContent() *string {
	if vt := u.OfUser; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfAssistant; vt != nil && vt.Content.Valid() {
		return &vt.Content.Value
	} else if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfSystem; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfDeveloper; vt != nil {
		return (*string)(&vt.Content)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionAddAIAssistantMessagesParamsMessageUnion) GetRole() *string {
	if vt := u.OfUser; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfAssistant; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfSystem; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfDeveloper; vt != nil {
		return (*string)(&vt.Role)
	}
	return nil
}

// Returns a pointer to the underlying variant's Metadata property, if present.
func (u CallActionAddAIAssistantMessagesParamsMessageUnion) GetMetadata() map[string]any {
	if vt := u.OfUser; vt != nil {
		return vt.Metadata
	} else if vt := u.OfAssistant; vt != nil {
		return vt.Metadata
	} else if vt := u.OfTool; vt != nil {
		return vt.Metadata
	} else if vt := u.OfSystem; vt != nil {
		return vt.Metadata
	} else if vt := u.OfDeveloper; vt != nil {
		return vt.Metadata
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CallActionAddAIAssistantMessagesParamsMessageUnion](
		"role",
		apijson.Discriminator[UserMessageParam]("user"),
		apijson.Discriminator[AssistantMessageParam]("assistant"),
		apijson.Discriminator[ToolMessageParam]("tool"),
		apijson.Discriminator[SystemMessageParam]("system"),
		apijson.Discriminator[DeveloperMessageParam]("developer"),
	)
}

type CallActionAnswerParams struct {
	// Use this field to set the Billing Group ID for the call. Must be a valid and
	// existing Billing Group ID.
	BillingGroupID param.Opt[string] `json:"billing_group_id,omitzero" format:"uuid"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Whether Telnyx reconnects to `stream_url` when the WebSocket connection drops
	// unexpectedly. A reconnect uses the same `stream_url`, including its query
	// string, and the same authentication token. Telnyx currently makes up to 4
	// connection attempts per disconnect, over several seconds. If the connection
	// can't be restored, Telnyx sends a `streaming.failed` webhook and the call
	// continues. When `false`, a disconnect ends the stream; if streaming had already
	// started, Telnyx sends `streaming.stopped` instead of `streaming.failed`. See
	// [Reconnects](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming#reconnects).
	EnableReconnect param.Opt[bool] `json:"enable_reconnect,omitzero"`
	// The custom recording file name to be used instead of the default `call_leg_id`.
	// Telnyx will still add a Unix timestamp suffix.
	RecordCustomFileName param.Opt[string] `json:"record_custom_file_name,omitzero"`
	// Defines the maximum length for the recording in seconds when `record` is
	// specified. The minimum value is 0. The maximum value is 43200. The default value
	// is 0 (infinite).
	RecordMaxLength param.Opt[int64] `json:"record_max_length,omitzero"`
	// The number of seconds that Telnyx will wait for the recording to be stopped if
	// silence is detected when `record` is specified. The timer only starts when the
	// speech is detected. Please note that call transcription is used to detect
	// silence and the related charge will be applied. The minimum value is 0. The
	// default value is 0 (infinite).
	RecordTimeoutSecs param.Opt[int64] `json:"record_timeout_secs,omitzero"`
	// Generate silence RTP packets when no transmission available.
	SendSilenceWhenIdle param.Opt[bool] `json:"send_silence_when_idle,omitzero"`
	// The destination WebSocket address where the stream is going to be delivered.
	StreamURL param.Opt[string] `json:"stream_url,omitzero"`
	// Enable standalone call transcription upon call answer. The default value is
	// false. Configure this feature with `transcription_config`. To configure speech
	// recognition for an AI assistant, use `assistant.transcription` instead.
	Transcription param.Opt[bool] `json:"transcription,omitzero"`
	// Use this field to override the URL for which Telnyx will send subsequent
	// webhooks to for this call.
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero"`
	// AI Assistant configuration and per-call overrides. All fields except `id` are
	// optional. Omitted assistant fields use the stored configuration. Supplied
	// `voice_settings` and `transcription` objects replace their stored objects rather
	// than merging individual settings; include every setting you want to retain.
	// `dynamic_variables` are merged, with request values taking precedence.
	Assistant CallAssistantRequestParam `json:"assistant,omitzero"`
	// Starts a Conversation Relay session automatically when the answered/dialed call
	// is answered. This embedded shape is supported on `answer` and `dial`. It uses
	// public field names (`url`, `dtmf_detection`, `greeting`, `voice`, `language`,
	// etc.) and maps them to the underlying Conversation Relay action. `client_state`,
	// `tts_language`, and `transcription_language` inside this object are ignored; use
	// the parent command's `client_state` and `command_id` fields instead.
	ConversationRelayConfig ConversationRelayEmbeddedConfigParam `json:"conversation_relay_config,omitzero"`
	// Custom headers to be added to the SIP INVITE response.
	CustomHeaders []CustomSipHeaderParam `json:"custom_headers,omitzero"`
	// Enables deepfake detection on the call. When enabled, audio from the remote
	// party is streamed to a detection service that analyzes whether the voice is
	// AI-generated. Results are delivered via the `call.deepfake_detection.result`
	// webhook.
	DeepfakeDetection CallActionAnswerParamsDeepfakeDetection `json:"deepfake_detection,omitzero"`
	// The list of comma-separated codecs in a preferred order for the forked media to
	// be received.
	//
	// Any of "G722,PCMU,PCMA,G729,OPUS,VP8,H264".
	PreferredCodecs CallActionAnswerParamsPreferredCodecs `json:"preferred_codecs,omitzero"`
	// Start recording automatically after an event. Disabled by default.
	//
	// Any of "record-from-answer".
	Record CallActionAnswerParamsRecord `json:"record,omitzero"`
	// Defines which channel should be recorded ('single' or 'dual') when `record` is
	// specified.
	//
	// Any of "single", "dual".
	RecordChannels CallActionAnswerParamsRecordChannels `json:"record_channels,omitzero"`
	// Defines the format of the recording ('wav' or 'mp3') when `record` is specified.
	//
	// Any of "wav", "mp3".
	RecordFormat CallActionAnswerParamsRecordFormat `json:"record_format,omitzero"`
	// Applies to the recording started with `record`. Silences spoken details of the
	// given kinds in the recording: `pci` (card number, expiry date, security code),
	// `pii` (personal details such as names, phone numbers, addresses and other
	// identifying numbers) and `phi` (health details such as medications, doses and
	// conditions). Redaction works on English speech only. Redacted recordings are
	// charged at the Deepgram speech-to-text rate.
	//
	// Any of "pci", "pii", "phi".
	RecordRedaction []string `json:"record_redaction,omitzero"`
	// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
	// If only single track is specified (`inbound`, `outbound`), `channels`
	// configuration is ignored and it will be recorded as mono (single channel).
	//
	// Any of "both", "inbound", "outbound".
	RecordTrack CallActionAnswerParamsRecordTrack `json:"record_track,omitzero"`
	// When set to `trim-silence`, silence will be removed from the beginning and end
	// of the recording.
	//
	// Any of "trim-silence".
	RecordTrim CallActionAnswerParamsRecordTrim `json:"record_trim,omitzero"`
	// SIP headers to be added to the SIP INVITE response. Currently only User-to-User
	// header is supported.
	SipHeaders []SipHeaderParam `json:"sip_headers,omitzero"`
	// Use this field to modify sound effects, for example adjust the pitch.
	SoundModifications SoundModificationsParam `json:"sound_modifications,omitzero"`
	// Indicates codec for bidirectional streaming RTP payloads. Used only with
	// stream_bidirectional_mode=rtp. Case sensitive.
	//
	// Any of "PCMU", "PCMA", "G722", "OPUS", "AMR-WB", "L16".
	StreamBidirectionalCodec StreamBidirectionalCodec `json:"stream_bidirectional_codec,omitzero"`
	// Configures method of bidirectional streaming (mp3, rtp).
	//
	// Any of "mp3", "rtp".
	StreamBidirectionalMode StreamBidirectionalMode `json:"stream_bidirectional_mode,omitzero"`
	// Specifies which call legs should receive the bidirectional stream audio.
	//
	// Any of "both", "self", "opposite".
	StreamBidirectionalTargetLegs StreamBidirectionalTargetLegs `json:"stream_bidirectional_target_legs,omitzero"`
	// Specifies the codec to be used for the streamed audio. When set to 'default' or
	// when transcoding is not possible, the codec from the call will be used.
	//
	// Any of "PCMU", "PCMA", "G722", "OPUS", "AMR-WB", "L16", "default".
	StreamCodec StreamCodec `json:"stream_codec,omitzero"`
	// Specifies which track should be streamed.
	//
	// Any of "inbound_track", "outbound_track", "both_tracks".
	StreamTrack         CallActionAnswerParamsStreamTrack `json:"stream_track,omitzero"`
	TranscriptionConfig TranscriptionStartRequestParam    `json:"transcription_config,omitzero"`
	// A map of event types to retry policies. Each retry policy contains an array of
	// `retries_ms` specifying the delays between retry attempts in milliseconds.
	// Maximum 5 retries, total delay cannot exceed 60 seconds.
	WebhookRetriesPolicies map[string]CallActionAnswerParamsWebhookRetriesPolicies `json:"webhook_retries_policies,omitzero"`
	// HTTP request type used for `webhook_url`.
	//
	// Any of "POST", "GET".
	WebhookURLMethod CallActionAnswerParamsWebhookURLMethod `json:"webhook_url_method,omitzero"`
	// A map of event types to arrays of webhook URLs. When an event of the specified
	// type occurs, the webhook URLs associated with that event type will be called
	// instead of `webhook_url`. Events not mapped here will use the default
	// `webhook_url`.
	WebhookURLs map[string][]string `json:"webhook_urls,omitzero" format:"uri"`
	// HTTP request method to invoke `webhook_urls`.
	//
	// Any of "POST", "GET".
	WebhookURLsMethod CallActionAnswerParamsWebhookURLsMethod `json:"webhook_urls_method,omitzero"`
	paramObj
}

func (r CallActionAnswerParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionAnswerParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionAnswerParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Enables deepfake detection on the call. When enabled, audio from the remote
// party is streamed to a detection service that analyzes whether the voice is
// AI-generated. Results are delivered via the `call.deepfake_detection.result`
// webhook.
//
// The property Enabled is required.
type CallActionAnswerParamsDeepfakeDetection struct {
	// Whether deepfake detection is enabled.
	Enabled bool `json:"enabled" api:"required"`
	// Maximum time in seconds to wait for RTP audio before timing out. If no audio is
	// received within this window, detection stops with an error.
	RtpTimeout param.Opt[int64] `json:"rtp_timeout,omitzero"`
	// Maximum time in seconds to wait for a detection result before timing out.
	Timeout param.Opt[int64] `json:"timeout,omitzero"`
	paramObj
}

func (r CallActionAnswerParamsDeepfakeDetection) MarshalJSON() (data []byte, err error) {
	type shadow CallActionAnswerParamsDeepfakeDetection
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionAnswerParamsDeepfakeDetection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The list of comma-separated codecs in a preferred order for the forked media to
// be received.
type CallActionAnswerParamsPreferredCodecs string

const (
	CallActionAnswerParamsPreferredCodecsG722PcmuPcmaG729OpusVp8H264 CallActionAnswerParamsPreferredCodecs = "G722,PCMU,PCMA,G729,OPUS,VP8,H264"
)

// Start recording automatically after an event. Disabled by default.
type CallActionAnswerParamsRecord string

const (
	CallActionAnswerParamsRecordRecordFromAnswer CallActionAnswerParamsRecord = "record-from-answer"
)

// Defines which channel should be recorded ('single' or 'dual') when `record` is
// specified.
type CallActionAnswerParamsRecordChannels string

const (
	CallActionAnswerParamsRecordChannelsSingle CallActionAnswerParamsRecordChannels = "single"
	CallActionAnswerParamsRecordChannelsDual   CallActionAnswerParamsRecordChannels = "dual"
)

// Defines the format of the recording ('wav' or 'mp3') when `record` is specified.
type CallActionAnswerParamsRecordFormat string

const (
	CallActionAnswerParamsRecordFormatWav CallActionAnswerParamsRecordFormat = "wav"
	CallActionAnswerParamsRecordFormatMP3 CallActionAnswerParamsRecordFormat = "mp3"
)

// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
// If only single track is specified (`inbound`, `outbound`), `channels`
// configuration is ignored and it will be recorded as mono (single channel).
type CallActionAnswerParamsRecordTrack string

const (
	CallActionAnswerParamsRecordTrackBoth     CallActionAnswerParamsRecordTrack = "both"
	CallActionAnswerParamsRecordTrackInbound  CallActionAnswerParamsRecordTrack = "inbound"
	CallActionAnswerParamsRecordTrackOutbound CallActionAnswerParamsRecordTrack = "outbound"
)

// When set to `trim-silence`, silence will be removed from the beginning and end
// of the recording.
type CallActionAnswerParamsRecordTrim string

const (
	CallActionAnswerParamsRecordTrimTrimSilence CallActionAnswerParamsRecordTrim = "trim-silence"
)

// Specifies which track should be streamed.
type CallActionAnswerParamsStreamTrack string

const (
	CallActionAnswerParamsStreamTrackInboundTrack  CallActionAnswerParamsStreamTrack = "inbound_track"
	CallActionAnswerParamsStreamTrackOutboundTrack CallActionAnswerParamsStreamTrack = "outbound_track"
	CallActionAnswerParamsStreamTrackBothTracks    CallActionAnswerParamsStreamTrack = "both_tracks"
)

type CallActionAnswerParamsWebhookRetriesPolicies struct {
	// Array of delays in milliseconds between retry attempts. Total sum cannot exceed
	// 60000ms.
	RetriesMs []int64 `json:"retries_ms,omitzero"`
	paramObj
}

func (r CallActionAnswerParamsWebhookRetriesPolicies) MarshalJSON() (data []byte, err error) {
	type shadow CallActionAnswerParamsWebhookRetriesPolicies
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionAnswerParamsWebhookRetriesPolicies) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HTTP request type used for `webhook_url`.
type CallActionAnswerParamsWebhookURLMethod string

const (
	CallActionAnswerParamsWebhookURLMethodPost CallActionAnswerParamsWebhookURLMethod = "POST"
	CallActionAnswerParamsWebhookURLMethodGet  CallActionAnswerParamsWebhookURLMethod = "GET"
)

// HTTP request method to invoke `webhook_urls`.
type CallActionAnswerParamsWebhookURLsMethod string

const (
	CallActionAnswerParamsWebhookURLsMethodPost CallActionAnswerParamsWebhookURLsMethod = "POST"
	CallActionAnswerParamsWebhookURLsMethodGet  CallActionAnswerParamsWebhookURLsMethod = "GET"
)

type CallActionBridgeParams struct {
	// The Call Control ID of the call you want to bridge with, can't be used together
	// with queue parameter or video_room_id parameter.
	CallControlIDToBridgeWith param.Opt[string] `json:"call_control_id,omitzero"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Specifies behavior after the bridge ends. If set to `true`, the current leg will
	// be put on hold after unbridge instead of being hung up.
	HoldAfterUnbridge param.Opt[bool] `json:"hold_after_unbridge,omitzero"`
	// Specifies whether to play a ringtone if the call you want to bridge with has not
	// yet been answered.
	PlayRingtone param.Opt[bool] `json:"play_ringtone,omitzero"`
	// When set to `true`, it prevents bridging if the target call is already bridged
	// to another call. Disabled by default.
	PreventDoubleBridge param.Opt[bool] `json:"prevent_double_bridge,omitzero"`
	// The name of the queue you want to bridge with, can't be used together with
	// call_control_id parameter or video_room_id parameter. Bridging with a queue
	// means bridging with the first call in the queue. The call will always be removed
	// from the queue regardless of whether bridging succeeds. Returns an error when
	// the queue is empty.
	Queue param.Opt[string] `json:"queue,omitzero"`
	// The custom recording file name to be used instead of the default `call_leg_id`.
	// Telnyx will still add a Unix timestamp suffix.
	RecordCustomFileName param.Opt[string] `json:"record_custom_file_name,omitzero"`
	// Defines the maximum length for the recording in seconds when `record` is
	// specified. The minimum value is 0. The maximum value is 43200. The default value
	// is 0 (infinite).
	RecordMaxLength param.Opt[int64] `json:"record_max_length,omitzero"`
	// The number of seconds that Telnyx will wait for the recording to be stopped if
	// silence is detected when `record` is specified. The timer only starts when the
	// speech is detected. Please note that call transcription is used to detect
	// silence and the related charge will be applied. The minimum value is 0. The
	// default value is 0 (infinite).
	RecordTimeoutSecs param.Opt[int64] `json:"record_timeout_secs,omitzero"`
	// The additional parameter that will be passed to the video conference. It is a
	// text field and the user can decide how to use it. For example, you can set the
	// participant name or pass JSON text. It can be used only with video_room_id
	// parameter.
	VideoRoomContext param.Opt[string] `json:"video_room_context,omitzero"`
	// The ID of the video room you want to bridge with, can't be used together with
	// call_control_id parameter or queue parameter.
	VideoRoomID param.Opt[string] `json:"video_room_id,omitzero" format:"uuid"`
	// When enabled, DTMF tones are not passed to the call participant. The webhooks
	// containing the DTMF information will be sent.
	//
	// Any of "none", "both", "self", "opposite".
	MuteDtmf CallActionBridgeParamsMuteDtmf `json:"mute_dtmf,omitzero"`
	// Specifies behavior after the bridge ends (i.e. the opposite leg either hangs up
	// or is transferred). If supplied with the value `self`, the current leg will be
	// parked after unbridge. If not set, the default behavior is to hang up the leg.
	//
	// Any of "self", "both".
	ParkAfterUnbridge CallActionBridgeParamsParkAfterUnbridge `json:"park_after_unbridge,omitzero"`
	// Start recording automatically after an event. Disabled by default.
	//
	// Any of "record-from-answer".
	Record CallActionBridgeParamsRecord `json:"record,omitzero"`
	// Defines which channel should be recorded ('single' or 'dual') when `record` is
	// specified.
	//
	// Any of "single", "dual".
	RecordChannels CallActionBridgeParamsRecordChannels `json:"record_channels,omitzero"`
	// Defines the format of the recording ('wav' or 'mp3') when `record` is specified.
	//
	// Any of "wav", "mp3".
	RecordFormat CallActionBridgeParamsRecordFormat `json:"record_format,omitzero"`
	// Applies to the recording started with `record`. Silences spoken details of the
	// given kinds in the recording: `pci` (card number, expiry date, security code),
	// `pii` (personal details such as names, phone numbers, addresses and other
	// identifying numbers) and `phi` (health details such as medications, doses and
	// conditions). Redaction works on English speech only. Redacted recordings are
	// charged at the Deepgram speech-to-text rate.
	//
	// Any of "pci", "pii", "phi".
	RecordRedaction []string `json:"record_redaction,omitzero"`
	// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
	// If only single track is specified (`inbound`, `outbound`), `channels`
	// configuration is ignored and it will be recorded as mono (single channel).
	//
	// Any of "both", "inbound", "outbound".
	RecordTrack CallActionBridgeParamsRecordTrack `json:"record_track,omitzero"`
	// When set to `trim-silence`, silence will be removed from the beginning and end
	// of the recording.
	//
	// Any of "trim-silence".
	RecordTrim CallActionBridgeParamsRecordTrim `json:"record_trim,omitzero"`
	// Specifies which country ringtone to play when `play_ringtone` is set to `true`.
	// If not set, the US ringtone will be played.
	//
	// Any of "at", "au", "be", "bg", "br", "ch", "cl", "cn", "cz", "de", "dk", "ee",
	// "es", "fi", "fr", "gr", "hu", "il", "in", "it", "jp", "lt", "mx", "my", "nl",
	// "no", "nz", "ph", "pl", "pt", "ru", "se", "sg", "th", "tw", "uk", "us-old",
	// "us", "ve", "za".
	Ringtone CallActionBridgeParamsRingtone `json:"ringtone,omitzero"`
	paramObj
}

func (r CallActionBridgeParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionBridgeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionBridgeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When enabled, DTMF tones are not passed to the call participant. The webhooks
// containing the DTMF information will be sent.
type CallActionBridgeParamsMuteDtmf string

const (
	CallActionBridgeParamsMuteDtmfNone     CallActionBridgeParamsMuteDtmf = "none"
	CallActionBridgeParamsMuteDtmfBoth     CallActionBridgeParamsMuteDtmf = "both"
	CallActionBridgeParamsMuteDtmfSelf     CallActionBridgeParamsMuteDtmf = "self"
	CallActionBridgeParamsMuteDtmfOpposite CallActionBridgeParamsMuteDtmf = "opposite"
)

// Specifies behavior after the bridge ends (i.e. the opposite leg either hangs up
// or is transferred). If supplied with the value `self`, the current leg will be
// parked after unbridge. If not set, the default behavior is to hang up the leg.
type CallActionBridgeParamsParkAfterUnbridge string

const (
	CallActionBridgeParamsParkAfterUnbridgeSelf CallActionBridgeParamsParkAfterUnbridge = "self"
	CallActionBridgeParamsParkAfterUnbridgeBoth CallActionBridgeParamsParkAfterUnbridge = "both"
)

// Start recording automatically after an event. Disabled by default.
type CallActionBridgeParamsRecord string

const (
	CallActionBridgeParamsRecordRecordFromAnswer CallActionBridgeParamsRecord = "record-from-answer"
)

// Defines which channel should be recorded ('single' or 'dual') when `record` is
// specified.
type CallActionBridgeParamsRecordChannels string

const (
	CallActionBridgeParamsRecordChannelsSingle CallActionBridgeParamsRecordChannels = "single"
	CallActionBridgeParamsRecordChannelsDual   CallActionBridgeParamsRecordChannels = "dual"
)

// Defines the format of the recording ('wav' or 'mp3') when `record` is specified.
type CallActionBridgeParamsRecordFormat string

const (
	CallActionBridgeParamsRecordFormatWav CallActionBridgeParamsRecordFormat = "wav"
	CallActionBridgeParamsRecordFormatMP3 CallActionBridgeParamsRecordFormat = "mp3"
)

// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
// If only single track is specified (`inbound`, `outbound`), `channels`
// configuration is ignored and it will be recorded as mono (single channel).
type CallActionBridgeParamsRecordTrack string

const (
	CallActionBridgeParamsRecordTrackBoth     CallActionBridgeParamsRecordTrack = "both"
	CallActionBridgeParamsRecordTrackInbound  CallActionBridgeParamsRecordTrack = "inbound"
	CallActionBridgeParamsRecordTrackOutbound CallActionBridgeParamsRecordTrack = "outbound"
)

// When set to `trim-silence`, silence will be removed from the beginning and end
// of the recording.
type CallActionBridgeParamsRecordTrim string

const (
	CallActionBridgeParamsRecordTrimTrimSilence CallActionBridgeParamsRecordTrim = "trim-silence"
)

// Specifies which country ringtone to play when `play_ringtone` is set to `true`.
// If not set, the US ringtone will be played.
type CallActionBridgeParamsRingtone string

const (
	CallActionBridgeParamsRingtoneAt    CallActionBridgeParamsRingtone = "at"
	CallActionBridgeParamsRingtoneAu    CallActionBridgeParamsRingtone = "au"
	CallActionBridgeParamsRingtoneBe    CallActionBridgeParamsRingtone = "be"
	CallActionBridgeParamsRingtoneBg    CallActionBridgeParamsRingtone = "bg"
	CallActionBridgeParamsRingtoneBr    CallActionBridgeParamsRingtone = "br"
	CallActionBridgeParamsRingtoneCh    CallActionBridgeParamsRingtone = "ch"
	CallActionBridgeParamsRingtoneCl    CallActionBridgeParamsRingtone = "cl"
	CallActionBridgeParamsRingtoneCn    CallActionBridgeParamsRingtone = "cn"
	CallActionBridgeParamsRingtoneCz    CallActionBridgeParamsRingtone = "cz"
	CallActionBridgeParamsRingtoneDe    CallActionBridgeParamsRingtone = "de"
	CallActionBridgeParamsRingtoneDk    CallActionBridgeParamsRingtone = "dk"
	CallActionBridgeParamsRingtoneEe    CallActionBridgeParamsRingtone = "ee"
	CallActionBridgeParamsRingtoneEs    CallActionBridgeParamsRingtone = "es"
	CallActionBridgeParamsRingtoneFi    CallActionBridgeParamsRingtone = "fi"
	CallActionBridgeParamsRingtoneFr    CallActionBridgeParamsRingtone = "fr"
	CallActionBridgeParamsRingtoneGr    CallActionBridgeParamsRingtone = "gr"
	CallActionBridgeParamsRingtoneHu    CallActionBridgeParamsRingtone = "hu"
	CallActionBridgeParamsRingtoneIl    CallActionBridgeParamsRingtone = "il"
	CallActionBridgeParamsRingtoneIn    CallActionBridgeParamsRingtone = "in"
	CallActionBridgeParamsRingtoneIt    CallActionBridgeParamsRingtone = "it"
	CallActionBridgeParamsRingtoneJp    CallActionBridgeParamsRingtone = "jp"
	CallActionBridgeParamsRingtoneLt    CallActionBridgeParamsRingtone = "lt"
	CallActionBridgeParamsRingtoneMx    CallActionBridgeParamsRingtone = "mx"
	CallActionBridgeParamsRingtoneMy    CallActionBridgeParamsRingtone = "my"
	CallActionBridgeParamsRingtoneNl    CallActionBridgeParamsRingtone = "nl"
	CallActionBridgeParamsRingtoneNo    CallActionBridgeParamsRingtone = "no"
	CallActionBridgeParamsRingtoneNz    CallActionBridgeParamsRingtone = "nz"
	CallActionBridgeParamsRingtonePh    CallActionBridgeParamsRingtone = "ph"
	CallActionBridgeParamsRingtonePl    CallActionBridgeParamsRingtone = "pl"
	CallActionBridgeParamsRingtonePt    CallActionBridgeParamsRingtone = "pt"
	CallActionBridgeParamsRingtoneRu    CallActionBridgeParamsRingtone = "ru"
	CallActionBridgeParamsRingtoneSe    CallActionBridgeParamsRingtone = "se"
	CallActionBridgeParamsRingtoneSg    CallActionBridgeParamsRingtone = "sg"
	CallActionBridgeParamsRingtoneTh    CallActionBridgeParamsRingtone = "th"
	CallActionBridgeParamsRingtoneTw    CallActionBridgeParamsRingtone = "tw"
	CallActionBridgeParamsRingtoneUk    CallActionBridgeParamsRingtone = "uk"
	CallActionBridgeParamsRingtoneUsOld CallActionBridgeParamsRingtone = "us-old"
	CallActionBridgeParamsRingtoneUs    CallActionBridgeParamsRingtone = "us"
	CallActionBridgeParamsRingtoneVe    CallActionBridgeParamsRingtone = "ve"
	CallActionBridgeParamsRingtoneZa    CallActionBridgeParamsRingtone = "za"
)

type CallActionEnqueueParams struct {
	// The name of the queue the call should be put in. If a queue with a given name
	// doesn't exist yet it will be created.
	QueueName string `json:"queue_name" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// If set to true, the call will remain in the queue after hangup. In this case
	// bridging to such call will fail with necessary information needed to
	// re-establish the call.
	KeepAfterHangup param.Opt[bool] `json:"keep_after_hangup,omitzero"`
	// The maximum number of calls allowed in the queue at a given time. Can't be
	// modified for an existing queue.
	MaxSize param.Opt[int64] `json:"max_size,omitzero"`
	// The number of seconds after which the call will be removed from the queue.
	MaxWaitTimeSecs param.Opt[int64] `json:"max_wait_time_secs,omitzero"`
	paramObj
}

func (r CallActionEnqueueParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionEnqueueParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionEnqueueParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// An id that will be sent back in the corresponding `call.gather.ended` webhook.
	// Will be randomly generated if not specified.
	GatherID param.Opt[string] `json:"gather_id,omitzero"`
	// The number of milliseconds to wait for the first DTMF.
	InitialTimeoutMillis param.Opt[int64] `json:"initial_timeout_millis,omitzero"`
	// The number of milliseconds to wait for input between digits.
	InterDigitTimeoutMillis param.Opt[int64] `json:"inter_digit_timeout_millis,omitzero"`
	// The maximum number of digits to fetch. This parameter has a maximum value
	// of 128.
	MaximumDigits param.Opt[int64] `json:"maximum_digits,omitzero"`
	// The minimum number of digits to fetch. This parameter has a minimum value of 1.
	MinimumDigits param.Opt[int64] `json:"minimum_digits,omitzero"`
	// The digit used to terminate input if fewer than `maximum_digits` digits have
	// been gathered. Set to an empty string to disable the terminating digit entirely,
	// so that a digit such as `#` can be collected as input per `valid_digits`.
	TerminatingDigit param.Opt[string] `json:"terminating_digit,omitzero"`
	// The number of milliseconds to wait to complete the request.
	TimeoutMillis param.Opt[int64] `json:"timeout_millis,omitzero"`
	// A list of all digits accepted as valid.
	ValidDigits param.Opt[string] `json:"valid_digits,omitzero"`
	paramObj
}

func (r CallActionGatherParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionGatherParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionGatherParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherUsingAIParams struct {
	// The parameters described as a JSON Schema object that needs to be gathered by
	// the voice assistant. See the
	// [JSON Schema reference](https://json-schema.org/understanding-json-schema) for
	// documentation about the format
	Parameters map[string]any `json:"parameters,omitzero" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Text that will be played when the gathering has finished. There is a 3,000
	// character limit.
	GatherEndedSpeech param.Opt[string] `json:"gather_ended_speech,omitzero"`
	// Text that will be played when the gathering starts, if none then nothing will be
	// played when the gathering starts. The greeting can be text for any voice or SSML
	// for `AWS.Polly.<voice_id>` voices. There is a 3,000 character limit.
	Greeting param.Opt[string] `json:"greeting,omitzero"`
	// The ID of a pronunciation dictionary to use for this gather.
	PronunciationDictID param.Opt[string] `json:"pronunciation_dict_id,omitzero" format:"uuid"`
	// Default is `false`. If set to `true`, the voice assistant will send updates to
	// the message history via the `call.ai_gather.message_history_updated` callback in
	// real time as the message history is updated.
	SendMessageHistoryUpdates param.Opt[bool] `json:"send_message_history_updates,omitzero"`
	// Default is `false`. If set to `true`, the voice assistant will send partial
	// results via the `call.ai_gather.partial_results` callback in real time as
	// individual fields are gathered. If set to `false`, the voice assistant will only
	// send the final result via the `call.ai_gather.ended` callback.
	SendPartialResults param.Opt[bool] `json:"send_partial_results,omitzero"`
	// Override the time to wait for the user response (in milliseconds).
	TimeoutMillis param.Opt[int64] `json:"timeout_millis,omitzero"`
	// The maximum time in milliseconds to wait for user response before timing out.
	UserResponseTimeoutMs param.Opt[int64] `json:"user_response_timeout_ms,omitzero"`
	// The voice to be used by the voice assistant. Currently we support ElevenLabs,
	// Telnyx and AWS voices.
	//
	// **Supported Providers:**
	//
	//   - **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural
	//     voices, which provide more realistic, human-like speech, append `-Neural` to
	//     the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the
	//     [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html)
	//     for compatibility.
	//   - **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`,
	//     `Azure.en-CA-LiamNeural`, `Azure.en-US-BrianMultilingualNeural`,
	//     `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to
	//     [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery).
	//   - **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g.,
	//     `ElevenLabs.BaseModel.John`). The `ModelId` part is optional. To use
	//     ElevenLabs, you must provide your ElevenLabs API key as an integration secret
	//     under `"voice_settings": {"api_key_ref": "<secret_id>"}`. See
	//     [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	//     for details. Check
	//     [available voices](https://elevenlabs.io/docs/api-reference/get-voices).
	//   - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>`
	//   - **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`,
	//     `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`,
	//     `Max`, `TTS2`.
	//   - **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g.,
	//     `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`,
	//     `s2-pro`, `drama-3`. `VoiceId` is a Fish Voice-Library reference ID.
	//   - **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`).
	//     Supported model: `tts-rt-v2`. Browse the catalog via the
	//     [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices).
	//     Every voice speaks all supported languages; set `language` to the two-letter
	//     ISO 639-1 code of the text, for example `it`. SSML is not supported. Use
	//     `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.
	//   - **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`,
	//     `ara`, `rex`, `sal`, `leo`.
	//   - **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices:
	//     `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`,
	//     `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no
	//     `ModelId` segment.
	Voice param.Opt[string] `json:"voice,omitzero"`
	// Assistant configuration including choice of LLM, custom instructions, and tools.
	Assistant AssistantParam `json:"assistant,omitzero"`
	// Settings for handling user interruptions during assistant speech
	InterruptionSettings InterruptionSettingsParam `json:"interruption_settings,omitzero"`
	// Language to use for speech recognition
	//
	// Any of "af", "sq", "am", "ar", "hy", "az", "eu", "bn", "bs", "bg", "my", "ca",
	// "yue", "zh", "hr", "cs", "da", "nl", "en", "et", "fil", "fi", "fr", "gl", "ka",
	// "de", "el", "gu", "iw", "hi", "hu", "is", "id", "it", "ja", "jv", "kn", "kk",
	// "km", "ko", "lo", "lv", "lt", "mk", "ms", "ml", "mr", "mn", "ne", "no", "fa",
	// "pl", "pt", "pa", "ro", "ru", "rw", "sr", "si", "sk", "sl", "ss", "st", "es",
	// "su", "sw", "sv", "ta", "te", "th", "tn", "tr", "ts", "uk", "ur", "uz", "ve",
	// "vi", "xh", "zu".
	Language GoogleTranscriptionLanguage `json:"language,omitzero"`
	// The message history you want the voice assistant to be aware of, this can be
	// useful to keep the context of the conversation, or to pass additional
	// information to the voice assistant.
	MessageHistory []CallActionGatherUsingAIParamsMessageHistory `json:"message_history,omitzero"`
	// The settings associated with speech to text for the voice assistant. This is
	// only relevant if the assistant uses a text-to-text language model. Any assistant
	// using a model with native audio support (e.g. `fixie-ai/ultravox-v0_4`) will
	// ignore this field.
	Transcription TranscriptionConfigParam `json:"transcription,omitzero"`
	// The settings associated with the voice selected
	VoiceSettings CallActionGatherUsingAIParamsVoiceSettingsUnion `json:"voice_settings,omitzero"`
	paramObj
}

func (r CallActionGatherUsingAIParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionGatherUsingAIParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionGatherUsingAIParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherUsingAIParamsMessageHistory struct {
	// The content of the message
	Content param.Opt[string] `json:"content,omitzero"`
	// The role of the message sender
	//
	// Any of "assistant", "user".
	Role string `json:"role,omitzero"`
	paramObj
}

func (r CallActionGatherUsingAIParamsMessageHistory) MarshalJSON() (data []byte, err error) {
	type shadow CallActionGatherUsingAIParamsMessageHistory
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionGatherUsingAIParamsMessageHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CallActionGatherUsingAIParamsMessageHistory](
		"role", "assistant", "user",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionGatherUsingAIParamsVoiceSettingsUnion struct {
	OfElevenlabs *ElevenLabsVoiceSettingsParam      `json:",omitzero,inline"`
	OfTelnyx     *TelnyxVoiceSettingsParam          `json:",omitzero,inline"`
	OfAws        *AwsVoiceSettingsParam             `json:",omitzero,inline"`
	OfAzure      *shared.AzureVoiceSettingsParam    `json:",omitzero,inline"`
	OfResemble   *shared.ResembleVoiceSettingsParam `json:",omitzero,inline"`
	OfXai        *shared.XaiVoiceSettingsParam      `json:",omitzero,inline"`
	OfSoniox     *SonioxVoiceSettingsParam          `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfElevenlabs,
		u.OfTelnyx,
		u.OfAws,
		u.OfAzure,
		u.OfResemble,
		u.OfXai,
		u.OfSoniox)
}
func (u *CallActionGatherUsingAIParamsVoiceSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionGatherUsingAIParamsVoiceSettingsUnion) asAny() any {
	if !param.IsOmitted(u.OfElevenlabs) {
		return u.OfElevenlabs
	} else if !param.IsOmitted(u.OfTelnyx) {
		return u.OfTelnyx
	} else if !param.IsOmitted(u.OfAws) {
		return u.OfAws
	} else if !param.IsOmitted(u.OfAzure) {
		return u.OfAzure
	} else if !param.IsOmitted(u.OfResemble) {
		return u.OfResemble
	} else if !param.IsOmitted(u.OfXai) {
		return u.OfXai
	} else if !param.IsOmitted(u.OfSoniox) {
		return u.OfSoniox
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetVoiceSpeed() *float64 {
	if vt := u.OfTelnyx; vt != nil && vt.VoiceSpeed.Valid() {
		return &vt.VoiceSpeed.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetDeploymentID() *string {
	if vt := u.OfAzure; vt != nil && vt.DeploymentID.Valid() {
		return &vt.DeploymentID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetEffect() *string {
	if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Effect)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetGender() *string {
	if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Gender)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetRegion() *string {
	if vt := u.OfAzure; vt != nil && vt.Region.Valid() {
		return &vt.Region.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetFormat() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Format)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetPrecision() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Precision)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetSampleRate() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.SampleRate)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetLanguage() *string {
	if vt := u.OfXai; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetReduceSilence() *bool {
	if vt := u.OfSoniox; vt != nil && vt.ReduceSilence.Valid() {
		return &vt.ReduceSilence.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetSpeed() *float64 {
	if vt := u.OfSoniox; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetType() *string {
	if vt := u.OfElevenlabs; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTelnyx; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAws; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfXai; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSoniox; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingAIParamsVoiceSettingsUnion) GetAPIKeyRef() *string {
	if vt := u.OfElevenlabs; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	} else if vt := u.OfAzure; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CallActionGatherUsingAIParamsVoiceSettingsUnion](
		"type",
		apijson.Discriminator[ElevenLabsVoiceSettingsParam]("elevenlabs"),
		apijson.Discriminator[TelnyxVoiceSettingsParam]("telnyx"),
		apijson.Discriminator[AwsVoiceSettingsParam]("aws"),
		apijson.Discriminator[shared.AzureVoiceSettingsParam]("azure"),
		apijson.Discriminator[shared.ResembleVoiceSettingsParam]("resemble"),
		apijson.Discriminator[shared.XaiVoiceSettingsParam]("xai"),
		apijson.Discriminator[SonioxVoiceSettingsParam]("soniox"),
	)
}

type CallActionGatherUsingAudioParams struct {
	// The URL of a file to be played back at the beginning of each prompt. The URL can
	// point to either a WAV or MP3 file. media_name and audio_url cannot be used
	// together in one request.
	AudioURL param.Opt[string] `json:"audio_url,omitzero"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The number of milliseconds to wait for input between digits.
	InterDigitTimeoutMillis param.Opt[int64] `json:"inter_digit_timeout_millis,omitzero"`
	// The URL of a file to play when digits don't match the `valid_digits` parameter
	// or the number of digits is not between `min` and `max`. The URL can point to
	// either a WAV or MP3 file. invalid_media_name and invalid_audio_url cannot be
	// used together in one request.
	InvalidAudioURL param.Opt[string] `json:"invalid_audio_url,omitzero"`
	// The media_name of a file to be played back when digits don't match the
	// `valid_digits` parameter or the number of digits is not between `min` and `max`.
	// The media_name must point to a file previously uploaded to
	// api.telnyx.com/v2/media by the same user/organization. The file must either be a
	// WAV or MP3 file.
	InvalidMediaName param.Opt[string] `json:"invalid_media_name,omitzero"`
	// The maximum number of digits to fetch. This parameter has a maximum value
	// of 128.
	MaximumDigits param.Opt[int64] `json:"maximum_digits,omitzero"`
	// The maximum number of times the file should be played if there is no input from
	// the user on the call.
	MaximumTries param.Opt[int64] `json:"maximum_tries,omitzero"`
	// The media_name of a file to be played back at the beginning of each prompt. The
	// media_name must point to a file previously uploaded to api.telnyx.com/v2/media
	// by the same user/organization. The file must either be a WAV or MP3 file.
	MediaName param.Opt[string] `json:"media_name,omitzero"`
	// The minimum number of digits to fetch. This parameter has a minimum value of 1.
	MinimumDigits param.Opt[int64] `json:"minimum_digits,omitzero"`
	// The digit used to terminate input if fewer than `maximum_digits` digits have
	// been gathered. Set to an empty string to disable the terminating digit entirely,
	// so that a digit such as `#` can be collected as input per `valid_digits`.
	TerminatingDigit param.Opt[string] `json:"terminating_digit,omitzero"`
	// The number of milliseconds to wait for a DTMF response after file playback ends
	// before a replaying the sound file.
	TimeoutMillis param.Opt[int64] `json:"timeout_millis,omitzero"`
	// A list of all digits accepted as valid.
	ValidDigits param.Opt[string] `json:"valid_digits,omitzero"`
	paramObj
}

func (r CallActionGatherUsingAudioParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionGatherUsingAudioParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionGatherUsingAudioParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionGatherUsingSpeakParams struct {
	// The text or SSML to be converted into speech. There is a 3,000 character limit.
	Payload string `json:"payload" api:"required"`
	// Specifies the voice used in speech synthesis.
	//
	//   - Define voices using the format `<Provider>.<Model>.<VoiceId>`. Specifying only
	//     the provider will give default values for voice_id and model_id.
	//
	//     **Supported Providers:**
	//
	//   - **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural
	//     voices, which provide more realistic, human-like speech, append `-Neural` to
	//     the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the
	//     [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html)
	//     for compatibility.
	//   - **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`,
	//     `Azure.en-US-BrianMultilingualNeural`,
	//     `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to
	//     [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery). Use
	//     `voice_settings` to configure custom deployments, regions, or API keys.
	//   - **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g.,
	//     `ElevenLabs.eleven_multilingual_v2.21m00Tcm4TlvDq8ikWAM`). The `ModelId` part
	//     is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an
	//     integration identifier secret in
	//     `"voice_settings": {"api_key_ref": "<secret_identifier>"}`. See
	//     [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	//     for details. Check
	//     [available voices](https://elevenlabs.io/docs/api-reference/get-voices).
	//   - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>` (e.g., `Telnyx.KokoroTTS.af`).
	//     Use `voice_settings` to configure voice_speed and other synthesis parameters.
	//     `Bayan` provides Arabic (multiple dialects) and English voices (e.g.,
	//     `Telnyx.Bayan.Ahmed`, `Telnyx.Bayan.Amanda`). `Sukhan` provides Urdu voices
	//     (e.g., `Telnyx.Sukhan.urdu-professor`); `voice_speed` is not supported.
	//   - **Minimax:** Use `Minimax.<ModelId>.<VoiceId>` (e.g.,
	//     `Minimax.speech-02-hd.Wise_Woman`). Supported models: `speech-02-turbo`,
	//     `speech-02-hd`, `speech-2.6-turbo`, `speech-2.8-turbo`. Use `voice_settings`
	//     to configure speed, volume, pitch, and language_boost.
	//   - **Resemble:** Use `Resemble.<ModelId>.<VoiceId>` (e.g.,
	//     `Resemble.Turbo.Aaron_en-US`). Supported models: `Pro`, `Turbo`, `Urdu`.
	//     `<VoiceId>` is a stock voice name or the ID of a Resemble voice clone. Use
	//     `voice_settings` to configure precision, sample_rate, and format.
	//   - **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`,
	//     `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`,
	//     `Max`, `TTS2`. Use `voice_settings` to configure `delivery_mode` (`STABLE`,
	//     `BALANCED`, `CREATIVE`), supported by `TTS2` only.
	//   - **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g.,
	//     `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`,
	//     `s2-pro`, `drama-3`. `VoiceId` is a Fish Voice-Library reference ID.
	//   - **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`).
	//     Supported model: `tts-rt-v2`. Browse the catalog via the
	//     [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices).
	//     Every voice speaks all supported languages; set `language` to the two-letter
	//     ISO 639-1 code of the text, for example `it`. SSML is not supported. Use
	//     `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.
	//   - **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`,
	//     `ara`, `rex`, `sal`, `leo`.
	//   - **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices:
	//     `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`,
	//     `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no
	//     `ModelId` segment.
	//
	// For service_level basic, you may define the gender of the speaker (male or
	// female).
	Voice string `json:"voice" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The number of milliseconds to wait for input between digits.
	InterDigitTimeoutMillis param.Opt[int64] `json:"inter_digit_timeout_millis,omitzero"`
	// The text or SSML to be converted into speech when digits don't match the
	// `valid_digits` parameter or the number of digits is not between `min` and `max`.
	// There is a 3,000 character limit.
	InvalidPayload param.Opt[string] `json:"invalid_payload,omitzero"`
	// The maximum number of digits to fetch. This parameter has a maximum value
	// of 128.
	MaximumDigits param.Opt[int64] `json:"maximum_digits,omitzero"`
	// The maximum number of times that a file should be played back if there is no
	// input from the user on the call.
	MaximumTries param.Opt[int64] `json:"maximum_tries,omitzero"`
	// The minimum number of digits to fetch. This parameter has a minimum value of 1.
	MinimumDigits param.Opt[int64] `json:"minimum_digits,omitzero"`
	// The digit used to terminate input if fewer than `maximum_digits` digits have
	// been gathered. Set to an empty string to disable the terminating digit entirely,
	// so that a digit such as `#` can be collected as input per `valid_digits`.
	TerminatingDigit param.Opt[string] `json:"terminating_digit,omitzero"`
	// The number of milliseconds to wait for a DTMF response after speak ends before a
	// replaying the sound file.
	TimeoutMillis param.Opt[int64] `json:"timeout_millis,omitzero"`
	// A list of all digits accepted as valid.
	ValidDigits param.Opt[string] `json:"valid_digits,omitzero"`
	// The language you want spoken. This parameter is ignored when a `Polly.*` voice
	// is specified.
	//
	// Any of "arb", "cmn-CN", "cy-GB", "da-DK", "de-DE", "en-AU", "en-GB",
	// "en-GB-WLS", "en-IN", "en-US", "es-ES", "es-MX", "es-US", "fr-CA", "fr-FR",
	// "hi-IN", "is-IS", "it-IT", "ja-JP", "ko-KR", "nb-NO", "nl-NL", "pl-PL", "pt-BR",
	// "pt-PT", "ro-RO", "ru-RU", "sv-SE", "tr-TR".
	Language CallActionGatherUsingSpeakParamsLanguage `json:"language,omitzero"`
	// The type of the provided payload. The payload can either be plain text, or
	// Speech Synthesis Markup Language (SSML).
	//
	// Any of "text", "ssml".
	PayloadType CallActionGatherUsingSpeakParamsPayloadType `json:"payload_type,omitzero"`
	// This parameter impacts speech quality, language options and payload types. When
	// using `basic`, only the `en-US` language and payload type `text` are allowed.
	//
	// Any of "basic", "premium".
	ServiceLevel CallActionGatherUsingSpeakParamsServiceLevel `json:"service_level,omitzero"`
	// The settings associated with the voice selected
	VoiceSettings CallActionGatherUsingSpeakParamsVoiceSettingsUnion `json:"voice_settings,omitzero"`
	paramObj
}

func (r CallActionGatherUsingSpeakParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionGatherUsingSpeakParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionGatherUsingSpeakParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The language you want spoken. This parameter is ignored when a `Polly.*` voice
// is specified.
type CallActionGatherUsingSpeakParamsLanguage string

const (
	CallActionGatherUsingSpeakParamsLanguageArb     CallActionGatherUsingSpeakParamsLanguage = "arb"
	CallActionGatherUsingSpeakParamsLanguageCmnCn   CallActionGatherUsingSpeakParamsLanguage = "cmn-CN"
	CallActionGatherUsingSpeakParamsLanguageCyGB    CallActionGatherUsingSpeakParamsLanguage = "cy-GB"
	CallActionGatherUsingSpeakParamsLanguageDaDk    CallActionGatherUsingSpeakParamsLanguage = "da-DK"
	CallActionGatherUsingSpeakParamsLanguageDeDe    CallActionGatherUsingSpeakParamsLanguage = "de-DE"
	CallActionGatherUsingSpeakParamsLanguageEnAu    CallActionGatherUsingSpeakParamsLanguage = "en-AU"
	CallActionGatherUsingSpeakParamsLanguageEnGB    CallActionGatherUsingSpeakParamsLanguage = "en-GB"
	CallActionGatherUsingSpeakParamsLanguageEnGBWls CallActionGatherUsingSpeakParamsLanguage = "en-GB-WLS"
	CallActionGatherUsingSpeakParamsLanguageEnIn    CallActionGatherUsingSpeakParamsLanguage = "en-IN"
	CallActionGatherUsingSpeakParamsLanguageEnUs    CallActionGatherUsingSpeakParamsLanguage = "en-US"
	CallActionGatherUsingSpeakParamsLanguageEsEs    CallActionGatherUsingSpeakParamsLanguage = "es-ES"
	CallActionGatherUsingSpeakParamsLanguageEsMx    CallActionGatherUsingSpeakParamsLanguage = "es-MX"
	CallActionGatherUsingSpeakParamsLanguageEsUs    CallActionGatherUsingSpeakParamsLanguage = "es-US"
	CallActionGatherUsingSpeakParamsLanguageFrCa    CallActionGatherUsingSpeakParamsLanguage = "fr-CA"
	CallActionGatherUsingSpeakParamsLanguageFrFr    CallActionGatherUsingSpeakParamsLanguage = "fr-FR"
	CallActionGatherUsingSpeakParamsLanguageHiIn    CallActionGatherUsingSpeakParamsLanguage = "hi-IN"
	CallActionGatherUsingSpeakParamsLanguageIsIs    CallActionGatherUsingSpeakParamsLanguage = "is-IS"
	CallActionGatherUsingSpeakParamsLanguageItIt    CallActionGatherUsingSpeakParamsLanguage = "it-IT"
	CallActionGatherUsingSpeakParamsLanguageJaJp    CallActionGatherUsingSpeakParamsLanguage = "ja-JP"
	CallActionGatherUsingSpeakParamsLanguageKoKr    CallActionGatherUsingSpeakParamsLanguage = "ko-KR"
	CallActionGatherUsingSpeakParamsLanguageNbNo    CallActionGatherUsingSpeakParamsLanguage = "nb-NO"
	CallActionGatherUsingSpeakParamsLanguageNlNl    CallActionGatherUsingSpeakParamsLanguage = "nl-NL"
	CallActionGatherUsingSpeakParamsLanguagePlPl    CallActionGatherUsingSpeakParamsLanguage = "pl-PL"
	CallActionGatherUsingSpeakParamsLanguagePtBr    CallActionGatherUsingSpeakParamsLanguage = "pt-BR"
	CallActionGatherUsingSpeakParamsLanguagePtPt    CallActionGatherUsingSpeakParamsLanguage = "pt-PT"
	CallActionGatherUsingSpeakParamsLanguageRoRo    CallActionGatherUsingSpeakParamsLanguage = "ro-RO"
	CallActionGatherUsingSpeakParamsLanguageRuRu    CallActionGatherUsingSpeakParamsLanguage = "ru-RU"
	CallActionGatherUsingSpeakParamsLanguageSvSe    CallActionGatherUsingSpeakParamsLanguage = "sv-SE"
	CallActionGatherUsingSpeakParamsLanguageTrTr    CallActionGatherUsingSpeakParamsLanguage = "tr-TR"
)

// The type of the provided payload. The payload can either be plain text, or
// Speech Synthesis Markup Language (SSML).
type CallActionGatherUsingSpeakParamsPayloadType string

const (
	CallActionGatherUsingSpeakParamsPayloadTypeText CallActionGatherUsingSpeakParamsPayloadType = "text"
	CallActionGatherUsingSpeakParamsPayloadTypeSsml CallActionGatherUsingSpeakParamsPayloadType = "ssml"
)

// This parameter impacts speech quality, language options and payload types. When
// using `basic`, only the `en-US` language and payload type `text` are allowed.
type CallActionGatherUsingSpeakParamsServiceLevel string

const (
	CallActionGatherUsingSpeakParamsServiceLevelBasic   CallActionGatherUsingSpeakParamsServiceLevel = "basic"
	CallActionGatherUsingSpeakParamsServiceLevelPremium CallActionGatherUsingSpeakParamsServiceLevel = "premium"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionGatherUsingSpeakParamsVoiceSettingsUnion struct {
	OfElevenlabs *ElevenLabsVoiceSettingsParam      `json:",omitzero,inline"`
	OfTelnyx     *TelnyxVoiceSettingsParam          `json:",omitzero,inline"`
	OfAws        *AwsVoiceSettingsParam             `json:",omitzero,inline"`
	OfMinimax    *shared.MinimaxVoiceSettingsParam  `json:",omitzero,inline"`
	OfAzure      *shared.AzureVoiceSettingsParam    `json:",omitzero,inline"`
	OfResemble   *shared.ResembleVoiceSettingsParam `json:",omitzero,inline"`
	OfInworld    *shared.InworldVoiceSettingsParam  `json:",omitzero,inline"`
	OfXai        *shared.XaiVoiceSettingsParam      `json:",omitzero,inline"`
	OfSoniox     *SonioxVoiceSettingsParam          `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfElevenlabs,
		u.OfTelnyx,
		u.OfAws,
		u.OfMinimax,
		u.OfAzure,
		u.OfResemble,
		u.OfInworld,
		u.OfXai,
		u.OfSoniox)
}
func (u *CallActionGatherUsingSpeakParamsVoiceSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionGatherUsingSpeakParamsVoiceSettingsUnion) asAny() any {
	if !param.IsOmitted(u.OfElevenlabs) {
		return u.OfElevenlabs
	} else if !param.IsOmitted(u.OfTelnyx) {
		return u.OfTelnyx
	} else if !param.IsOmitted(u.OfAws) {
		return u.OfAws
	} else if !param.IsOmitted(u.OfMinimax) {
		return u.OfMinimax
	} else if !param.IsOmitted(u.OfAzure) {
		return u.OfAzure
	} else if !param.IsOmitted(u.OfResemble) {
		return u.OfResemble
	} else if !param.IsOmitted(u.OfInworld) {
		return u.OfInworld
	} else if !param.IsOmitted(u.OfXai) {
		return u.OfXai
	} else if !param.IsOmitted(u.OfSoniox) {
		return u.OfSoniox
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetVoiceSpeed() *float64 {
	if vt := u.OfTelnyx; vt != nil && vt.VoiceSpeed.Valid() {
		return &vt.VoiceSpeed.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetLanguageBoost() *string {
	if vt := u.OfMinimax; vt != nil {
		return (*string)(&vt.LanguageBoost)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetPitch() *int64 {
	if vt := u.OfMinimax; vt != nil && vt.Pitch.Valid() {
		return &vt.Pitch.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetVol() *float64 {
	if vt := u.OfMinimax; vt != nil && vt.Vol.Valid() {
		return &vt.Vol.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetDeploymentID() *string {
	if vt := u.OfAzure; vt != nil && vt.DeploymentID.Valid() {
		return &vt.DeploymentID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetEffect() *string {
	if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Effect)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetGender() *string {
	if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Gender)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetRegion() *string {
	if vt := u.OfAzure; vt != nil && vt.Region.Valid() {
		return &vt.Region.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetFormat() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Format)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetPrecision() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Precision)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetSampleRate() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.SampleRate)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetDeliveryMode() *string {
	if vt := u.OfInworld; vt != nil {
		return (*string)(&vt.DeliveryMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetLanguage() *string {
	if vt := u.OfXai; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetReduceSilence() *bool {
	if vt := u.OfSoniox; vt != nil && vt.ReduceSilence.Valid() {
		return &vt.ReduceSilence.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetType() *string {
	if vt := u.OfElevenlabs; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTelnyx; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAws; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMinimax; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfInworld; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfXai; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSoniox; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetAPIKeyRef() *string {
	if vt := u.OfElevenlabs; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	} else if vt := u.OfAzure; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionGatherUsingSpeakParamsVoiceSettingsUnion) GetSpeed() *float64 {
	if vt := u.OfMinimax; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	} else if vt := u.OfSoniox; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CallActionGatherUsingSpeakParamsVoiceSettingsUnion](
		"type",
		apijson.Discriminator[ElevenLabsVoiceSettingsParam]("elevenlabs"),
		apijson.Discriminator[TelnyxVoiceSettingsParam]("telnyx"),
		apijson.Discriminator[AwsVoiceSettingsParam]("aws"),
		apijson.Discriminator[shared.MinimaxVoiceSettingsParam]("minimax"),
		apijson.Discriminator[shared.AzureVoiceSettingsParam]("azure"),
		apijson.Discriminator[shared.ResembleVoiceSettingsParam]("resemble"),
		apijson.Discriminator[shared.InworldVoiceSettingsParam]("inworld"),
		apijson.Discriminator[shared.XaiVoiceSettingsParam]("xai"),
		apijson.Discriminator[SonioxVoiceSettingsParam]("soniox"),
	)
}

type CallActionHangupParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Text for the SIP `Reason` header (RFC 3326) sent when cancelling an unanswered
	// outbound leg. The SIP CANCEL carries `Reason: SIP;cause=200;text="<reason>"`;
	// phones such as Poly and Yealink use it to suppress the missed-call entry for a
	// call answered elsewhere. Has no effect on an answered leg or an inbound leg. A
	// hangup sent before the leg's `call.initiated` webhook still hangs up the leg,
	// but without the `Reason` header. Must not contain `"`, `\`, control characters,
	// or characters outside the Basic Multilingual Plane (such as emoji); invalid
	// values are rejected with a 422.
	Reason param.Opt[string] `json:"reason,omitzero"`
	// Custom headers to be added to the SIP BYE message.
	CustomHeaders []CustomSipHeaderParam `json:"custom_headers,omitzero"`
	paramObj
}

func (r CallActionHangupParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionHangupParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionHangupParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionJoinAIAssistantParams struct {
	// The ID of the AI assistant conversation to join.
	ConversationID string                          `json:"conversation_id" api:"required"`
	Participant    AIAssistantJoinParticipantParam `json:"participant,omitzero" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionJoinAIAssistantParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionJoinAIAssistantParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionJoinAIAssistantParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionLeaveQueueParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionLeaveQueueParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionLeaveQueueParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionLeaveQueueParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionPauseRecordingParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Uniquely identifies the resource.
	RecordingID param.Opt[string] `json:"recording_id,omitzero" format:"uuid"`
	paramObj
}

func (r CallActionPauseRecordingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionPauseRecordingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionPauseRecordingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionPayParams struct {
	// Amount to charge. Required when `transaction_type` is `charge`.
	Amount param.Opt[float64] `json:"amount,omitzero"`
	// Base64-encoded state included in subsequent webhooks.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Idempotency key for the command. Telnyx ignores a duplicate command with the
	// same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Name of the Pay connector used to process the transaction.
	ConnectorName param.Opt[string] `json:"connector_name,omitzero"`
	// ISO 4217 alphabetic currency code for the transaction, in upper or lower case.
	// Pay accepts every code in ISO 4217 List One, including fund codes, except codes
	// without a minor unit (precious metals, SDR, bond-market units, `XTS`, and
	// `XXX`). Pay does not check whether the payment processor supports the currency;
	// the processor rejects unsupported currencies.
	Currency param.Opt[string] `json:"currency,omitzero"`
	// Optional description forwarded with the payment transaction.
	Description param.Opt[string] `json:"description,omitzero"`
	// Time in milliseconds to wait between consecutive DTMF digits.
	InterDigitTimeoutMillis param.Opt[int64] `json:"inter_digit_timeout_millis,omitzero"`
	// Language used for payment prompts.
	Language param.Opt[string] `json:"language,omitzero"`
	// Maximum number of attempts for each payment collection step.
	MaxAttempts param.Opt[int64] `json:"max_attempts,omitzero"`
	// Minimum number of digits the caller must enter when collecting a credit-card
	// billing postal code. Applies only when `postal_code` is `true` or `"true"` and
	// no `payment_token` is supplied. The default is 1. The maximum number of digits
	// collected is the greater of 10 and this value. This does not validate the length
	// of a postal code supplied directly in `postal_code`.
	MinPostalCodeLength param.Opt[int64] `json:"min_postal_code_length,omitzero"`
	// Existing payment token. When supplied, payment-detail collection is skipped.
	PaymentToken param.Opt[string] `json:"payment_token,omitzero"`
	// Speech synthesis service level used for payment prompts. Pay defaults to
	// `premium`.
	ServiceLevel param.Opt[string] `json:"service_level,omitzero"`
	// Time in milliseconds to wait for DTMF input for each collection step.
	TimeoutMillis param.Opt[int64] `json:"timeout_millis,omitzero"`
	// Voice used for payment prompts. Accepts `male`, `female`, or a provider voice in
	// `<Provider>.<Model>.<VoiceId>` format, for example `AWS.Polly.Joanna`,
	// `Telnyx.KokoroTTS.af`, or `ElevenLabs.eleven_flash_v2_5.<voice_id>`. ElevenLabs
	// voices, including cloned and library voices referenced by their ElevenLabs voice
	// ID, require `voice_settings.api_key_ref`. The voice is used for every prompt in
	// the Pay session, including custom `prompts`. Community TTS voices are not
	// supported for Pay prompts.
	Voice param.Opt[string] `json:"voice,omitzero"`
	// Metadata forwarded to the Pay connector.
	Metadata map[string]any `json:"metadata,omitzero"`
	// Additional parameters forwarded to the Pay connector.
	Parameters map[string]any `json:"parameters,omitzero"`
	// Payment method to collect.
	//
	// Any of "credit-card", "ach-debit".
	PaymentMethod CallActionPayParamsPaymentMethod `json:"payment_method,omitzero"`
	// Controls billing postal code collection for credit-card payments when no
	// `payment_token` is supplied. Set to `true` or the string `"true"` (the default)
	// to prompt the caller for a postal code. Set to `false` or the string `"false"`
	// to skip the postal code prompt without supplying a postal code to the payment
	// connector. Supply any other non-empty string, such as `"90210"`, to use that
	// postal code without prompting. Empty or whitespace-only strings are rejected.
	// This option does not affect ACH debit payments or payments using an existing
	// token.
	PostalCode CallActionPayParamsPostalCodeUnion `json:"postal_code,omitzero"`
	// Custom text-to-speech prompts keyed by payment collection step.
	Prompts CallActionPayParamsPrompts `json:"prompts,omitzero"`
	// Transaction to perform. If omitted, Pay infers `tokenize` when `amount` is
	// absent or zero and `charge` when `amount` is positive.
	//
	// Any of "charge", "tokenize".
	TransactionType CallActionPayParamsTransactionType `json:"transaction_type,omitzero"`
	// Restricts accepted card numbers to the listed card types. When the caller enters
	// a card number that does not match one of the listed types, Pay treats the input
	// as invalid and re-prompts for the card number. Cannot be used together with
	// `payment_token`.
	//
	// Any of "visa", "mastercard", "amex", "maestro", "discover", "optima", "jcb",
	// "diners-club", "enroute".
	ValidCardTypes []string `json:"valid_card_types,omitzero"`
	// Provider credentials for the prompt `voice`. Pay uses only `api_key_ref` and
	// ignores every other key. Required for ElevenLabs voices.
	VoiceSettings CallActionPayParamsVoiceSettings `json:"voice_settings,omitzero"`
	paramObj
}

func (r CallActionPayParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionPayParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionPayParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Payment method to collect.
type CallActionPayParamsPaymentMethod string

const (
	CallActionPayParamsPaymentMethodCreditCard CallActionPayParamsPaymentMethod = "credit-card"
	CallActionPayParamsPaymentMethodACHDebit   CallActionPayParamsPaymentMethod = "ach-debit"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionPayParamsPostalCodeUnion struct {
	OfString param.Opt[string] `json:",omitzero,inline"`
	OfBool   param.Opt[bool]   `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionPayParamsPostalCodeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfBool)
}
func (u *CallActionPayParamsPostalCodeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionPayParamsPostalCodeUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfBool) {
		return &u.OfBool.Value
	}
	return nil
}

// Custom text-to-speech prompts keyed by payment collection step.
type CallActionPayParamsPrompts struct {
	// A default prompt string or an ordered list of qualified prompts.
	BankAccountNumber PayPromptValueUnionParam `json:"bank-account-number,omitzero"`
	// A default prompt string or an ordered list of qualified prompts.
	BankRoutingNumber PayPromptValueUnionParam `json:"bank-routing-number,omitzero"`
	// A default prompt string or an ordered list of qualified prompts.
	ExpirationDate PayPromptValueUnionParam `json:"expiration-date,omitzero"`
	// A default prompt string or an ordered list of qualified prompts.
	PaymentCardNumber PayPromptValueUnionParam `json:"payment-card-number,omitzero"`
	// A default prompt string or an ordered list of qualified prompts.
	PostalCode PayPromptValueUnionParam `json:"postal-code,omitzero"`
	// A default prompt string or an ordered list of qualified prompts.
	SecurityCode PayPromptValueUnionParam `json:"security-code,omitzero"`
	paramObj
}

func (r CallActionPayParamsPrompts) MarshalJSON() (data []byte, err error) {
	type shadow CallActionPayParamsPrompts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionPayParamsPrompts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Transaction to perform. If omitted, Pay infers `tokenize` when `amount` is
// absent or zero and `charge` when `amount` is positive.
type CallActionPayParamsTransactionType string

const (
	CallActionPayParamsTransactionTypeCharge   CallActionPayParamsTransactionType = "charge"
	CallActionPayParamsTransactionTypeTokenize CallActionPayParamsTransactionType = "tokenize"
)

// Provider credentials for the prompt `voice`. Pay uses only `api_key_ref` and
// ignores every other key. Required for ElevenLabs voices.
type CallActionPayParamsVoiceSettings struct {
	// The `identifier` of an
	// [integration secret](https://developers.telnyx.com/api-reference/integration-secrets/create-a-secret)
	// that holds the ElevenLabs API key. The key must belong to a workspace on the
	// global ElevenLabs API; keys from ElevenLabs data-residency workspaces are not
	// supported for Pay prompts.
	APIKeyRef param.Opt[string] `json:"api_key_ref,omitzero"`
	paramObj
}

func (r CallActionPayParamsVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow CallActionPayParamsVoiceSettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionPayParamsVoiceSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionReferParams struct {
	// The SIP URI to which the call will be referred to.
	SipAddress string `json:"sip_address" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid execution of duplicate commands. Telnyx will ignore
	// subsequent commands with the same `command_id` as one that has already been
	// executed.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// SIP Authentication password used for SIP challenges.
	SipAuthPassword param.Opt[string] `json:"sip_auth_password,omitzero"`
	// SIP Authentication username used for SIP challenges.
	SipAuthUsername param.Opt[string] `json:"sip_auth_username,omitzero"`
	// Custom headers to be added to the SIP INVITE.
	CustomHeaders []CustomSipHeaderParam `json:"custom_headers,omitzero"`
	// SIP headers to be added to the request. Currently only User-to-User header is
	// supported.
	SipHeaders []SipHeaderParam `json:"sip_headers,omitzero"`
	paramObj
}

func (r CallActionReferParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionReferParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionReferParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionRejectParams struct {
	// Cause for call rejection. The cause sets the SIP response the caller receives:
	// `USER_BUSY` sends 486 User Busy, `CALL_REJECTED` sends 603 Decline, `NOT_FOUND`
	// sends 404 Not Found, and `TEMPORARILY_UNAVAILABLE` sends 480 Temporarily
	// Unavailable.
	//
	// Any of "CALL_REJECTED", "NOT_FOUND", "TEMPORARILY_UNAVAILABLE", "USER_BUSY".
	Cause CallActionRejectParamsCause `json:"cause,omitzero" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionRejectParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionRejectParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionRejectParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cause for call rejection. The cause sets the SIP response the caller receives:
// `USER_BUSY` sends 486 User Busy, `CALL_REJECTED` sends 603 Decline, `NOT_FOUND`
// sends 404 Not Found, and `TEMPORARILY_UNAVAILABLE` sends 480 Temporarily
// Unavailable.
type CallActionRejectParamsCause string

const (
	CallActionRejectParamsCauseCallRejected           CallActionRejectParamsCause = "CALL_REJECTED"
	CallActionRejectParamsCauseNotFound               CallActionRejectParamsCause = "NOT_FOUND"
	CallActionRejectParamsCauseTemporarilyUnavailable CallActionRejectParamsCause = "TEMPORARILY_UNAVAILABLE"
	CallActionRejectParamsCauseUserBusy               CallActionRejectParamsCause = "USER_BUSY"
)

type CallActionResumeRecordingParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Uniquely identifies the resource.
	RecordingID param.Opt[string] `json:"recording_id,omitzero" format:"uuid"`
	paramObj
}

func (r CallActionResumeRecordingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionResumeRecordingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionResumeRecordingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSendDtmfParams struct {
	// DTMF digits to send. Valid digits are 0-9, A-D, \*, and #. Pauses can be added
	// using w (0.5s) and W (1s).
	Digits string `json:"digits" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Specifies for how many milliseconds each digit will be played in the audio
	// stream. Ranges from 100 to 500ms
	DurationMillis param.Opt[int64] `json:"duration_millis,omitzero"`
	paramObj
}

func (r CallActionSendDtmfParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionSendDtmfParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionSendDtmfParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSendSipInfoParams struct {
	// Content of the SIP INFO
	Body string `json:"body" api:"required"`
	// Content type of the INFO body. Must be MIME type compliant. There is a 1,400
	// bytes limit
	ContentType string `json:"content_type" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionSendSipInfoParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionSendSipInfoParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionSendSipInfoParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSpeakParams struct {
	// The text or SSML to be converted into speech. There is a 3,000 character limit.
	Payload string `json:"payload" api:"required"`
	// Specifies the voice used in speech synthesis.
	//
	//   - Define voices using the format `<Provider>.<Model>.<VoiceId>`. Specifying only
	//     the provider will give default values for voice_id and model_id.
	//
	//     **Supported Providers:**
	//
	//   - **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural
	//     voices, which provide more realistic, human-like speech, append `-Neural` to
	//     the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the
	//     [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html)
	//     for compatibility.
	//   - **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`,
	//     `Azure.en-US-BrianMultilingualNeural`,
	//     `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to
	//     [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery). Use
	//     `voice_settings` to configure custom deployments, regions, or API keys.
	//   - **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g.,
	//     `ElevenLabs.eleven_multilingual_v2.21m00Tcm4TlvDq8ikWAM`). The `ModelId` part
	//     is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an
	//     integration identifier secret in
	//     `"voice_settings": {"api_key_ref": "<secret_identifier>"}`. See
	//     [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	//     for details. Check
	//     [available voices](https://elevenlabs.io/docs/api-reference/get-voices).
	//   - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>` (e.g., `Telnyx.KokoroTTS.af`).
	//     Use `voice_settings` to configure voice_speed and other synthesis parameters.
	//     `Bayan` provides Arabic (multiple dialects) and English voices (e.g.,
	//     `Telnyx.Bayan.Ahmed`, `Telnyx.Bayan.Amanda`). `Sukhan` provides Urdu voices
	//     (e.g., `Telnyx.Sukhan.urdu-professor`); `voice_speed` is not supported.
	//   - **Minimax:** Use `Minimax.<ModelId>.<VoiceId>` (e.g.,
	//     `Minimax.speech-02-hd.Wise_Woman`). Supported models: `speech-02-turbo`,
	//     `speech-02-hd`, `speech-2.6-turbo`, `speech-2.8-turbo`. Use `voice_settings`
	//     to configure speed, volume, pitch, and language_boost.
	//   - **Resemble:** Use `Resemble.<ModelId>.<VoiceId>` (e.g.,
	//     `Resemble.Turbo.Aaron_en-US`). Supported models: `Pro`, `Turbo`, `Urdu`.
	//     `<VoiceId>` is a stock voice name or the ID of a Resemble voice clone. Use
	//     `voice_settings` to configure precision, sample_rate, and format.
	//   - **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`,
	//     `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`,
	//     `Max`, `TTS2`. Use `voice_settings` to configure `delivery_mode` (`STABLE`,
	//     `BALANCED`, `CREATIVE`), supported by `TTS2` only.
	//   - **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g.,
	//     `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`,
	//     `s2-pro`, `drama-3`. `VoiceId` is a Fish Voice-Library reference ID.
	//   - **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`).
	//     Supported model: `tts-rt-v2`. Browse the catalog via the
	//     [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices).
	//     Every voice speaks all supported languages; set `language` to the two-letter
	//     ISO 639-1 code of the text, for example `it`. SSML is not supported. Use
	//     `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.
	//   - **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`,
	//     `ara`, `rex`, `sal`, `leo`.
	//   - **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices:
	//     `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`,
	//     `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no
	//     `ModelId` segment.
	//
	// For service_level basic, you may define the gender of the speaker (male or
	// female).
	Voice string `json:"voice" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// When specified, it stops the current audio being played. Specify `current` to
	// stop the current audio being played, and to play the next file in the queue.
	// Specify `all` to stop the current audio file being played and to also clear all
	// audio files from the queue.
	Stop param.Opt[string] `json:"stop,omitzero"`
	// The language you want spoken. This parameter is ignored when a `Polly.*` voice
	// is specified.
	//
	// Any of "arb", "cmn-CN", "cy-GB", "da-DK", "de-DE", "en-AU", "en-GB",
	// "en-GB-WLS", "en-IN", "en-US", "es-ES", "es-MX", "es-US", "fr-CA", "fr-FR",
	// "hi-IN", "is-IS", "it-IT", "ja-JP", "ko-KR", "nb-NO", "nl-NL", "pl-PL", "pt-BR",
	// "pt-PT", "ro-RO", "ru-RU", "sv-SE", "tr-TR".
	Language CallActionSpeakParamsLanguage `json:"language,omitzero"`
	// The number of times to play the audio file. Use `infinity` to loop indefinitely.
	// Defaults to 1.
	Loop LoopcountUnionParam `json:"loop,omitzero"`
	// The type of the provided payload. The payload can either be plain text, or
	// Speech Synthesis Markup Language (SSML).
	//
	// Any of "text", "ssml".
	PayloadType CallActionSpeakParamsPayloadType `json:"payload_type,omitzero"`
	// This parameter impacts speech quality, language options and payload types. When
	// using `basic`, only the `en-US` language and payload type `text` are allowed.
	//
	// Any of "basic", "premium".
	ServiceLevel CallActionSpeakParamsServiceLevel `json:"service_level,omitzero"`
	// Specifies which legs of the call should receive the spoken audio.
	//
	// Any of "self", "opposite", "both".
	TargetLegs CallActionSpeakParamsTargetLegs `json:"target_legs,omitzero"`
	// The settings associated with the voice selected
	VoiceSettings CallActionSpeakParamsVoiceSettingsUnion `json:"voice_settings,omitzero"`
	paramObj
}

func (r CallActionSpeakParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionSpeakParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionSpeakParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The language you want spoken. This parameter is ignored when a `Polly.*` voice
// is specified.
type CallActionSpeakParamsLanguage string

const (
	CallActionSpeakParamsLanguageArb     CallActionSpeakParamsLanguage = "arb"
	CallActionSpeakParamsLanguageCmnCn   CallActionSpeakParamsLanguage = "cmn-CN"
	CallActionSpeakParamsLanguageCyGB    CallActionSpeakParamsLanguage = "cy-GB"
	CallActionSpeakParamsLanguageDaDk    CallActionSpeakParamsLanguage = "da-DK"
	CallActionSpeakParamsLanguageDeDe    CallActionSpeakParamsLanguage = "de-DE"
	CallActionSpeakParamsLanguageEnAu    CallActionSpeakParamsLanguage = "en-AU"
	CallActionSpeakParamsLanguageEnGB    CallActionSpeakParamsLanguage = "en-GB"
	CallActionSpeakParamsLanguageEnGBWls CallActionSpeakParamsLanguage = "en-GB-WLS"
	CallActionSpeakParamsLanguageEnIn    CallActionSpeakParamsLanguage = "en-IN"
	CallActionSpeakParamsLanguageEnUs    CallActionSpeakParamsLanguage = "en-US"
	CallActionSpeakParamsLanguageEsEs    CallActionSpeakParamsLanguage = "es-ES"
	CallActionSpeakParamsLanguageEsMx    CallActionSpeakParamsLanguage = "es-MX"
	CallActionSpeakParamsLanguageEsUs    CallActionSpeakParamsLanguage = "es-US"
	CallActionSpeakParamsLanguageFrCa    CallActionSpeakParamsLanguage = "fr-CA"
	CallActionSpeakParamsLanguageFrFr    CallActionSpeakParamsLanguage = "fr-FR"
	CallActionSpeakParamsLanguageHiIn    CallActionSpeakParamsLanguage = "hi-IN"
	CallActionSpeakParamsLanguageIsIs    CallActionSpeakParamsLanguage = "is-IS"
	CallActionSpeakParamsLanguageItIt    CallActionSpeakParamsLanguage = "it-IT"
	CallActionSpeakParamsLanguageJaJp    CallActionSpeakParamsLanguage = "ja-JP"
	CallActionSpeakParamsLanguageKoKr    CallActionSpeakParamsLanguage = "ko-KR"
	CallActionSpeakParamsLanguageNbNo    CallActionSpeakParamsLanguage = "nb-NO"
	CallActionSpeakParamsLanguageNlNl    CallActionSpeakParamsLanguage = "nl-NL"
	CallActionSpeakParamsLanguagePlPl    CallActionSpeakParamsLanguage = "pl-PL"
	CallActionSpeakParamsLanguagePtBr    CallActionSpeakParamsLanguage = "pt-BR"
	CallActionSpeakParamsLanguagePtPt    CallActionSpeakParamsLanguage = "pt-PT"
	CallActionSpeakParamsLanguageRoRo    CallActionSpeakParamsLanguage = "ro-RO"
	CallActionSpeakParamsLanguageRuRu    CallActionSpeakParamsLanguage = "ru-RU"
	CallActionSpeakParamsLanguageSvSe    CallActionSpeakParamsLanguage = "sv-SE"
	CallActionSpeakParamsLanguageTrTr    CallActionSpeakParamsLanguage = "tr-TR"
)

// The type of the provided payload. The payload can either be plain text, or
// Speech Synthesis Markup Language (SSML).
type CallActionSpeakParamsPayloadType string

const (
	CallActionSpeakParamsPayloadTypeText CallActionSpeakParamsPayloadType = "text"
	CallActionSpeakParamsPayloadTypeSsml CallActionSpeakParamsPayloadType = "ssml"
)

// This parameter impacts speech quality, language options and payload types. When
// using `basic`, only the `en-US` language and payload type `text` are allowed.
type CallActionSpeakParamsServiceLevel string

const (
	CallActionSpeakParamsServiceLevelBasic   CallActionSpeakParamsServiceLevel = "basic"
	CallActionSpeakParamsServiceLevelPremium CallActionSpeakParamsServiceLevel = "premium"
)

// Specifies which legs of the call should receive the spoken audio.
type CallActionSpeakParamsTargetLegs string

const (
	CallActionSpeakParamsTargetLegsSelf     CallActionSpeakParamsTargetLegs = "self"
	CallActionSpeakParamsTargetLegsOpposite CallActionSpeakParamsTargetLegs = "opposite"
	CallActionSpeakParamsTargetLegsBoth     CallActionSpeakParamsTargetLegs = "both"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionSpeakParamsVoiceSettingsUnion struct {
	OfElevenlabs *ElevenLabsVoiceSettingsParam      `json:",omitzero,inline"`
	OfTelnyx     *TelnyxVoiceSettingsParam          `json:",omitzero,inline"`
	OfAws        *AwsVoiceSettingsParam             `json:",omitzero,inline"`
	OfMinimax    *shared.MinimaxVoiceSettingsParam  `json:",omitzero,inline"`
	OfAzure      *shared.AzureVoiceSettingsParam    `json:",omitzero,inline"`
	OfResemble   *shared.ResembleVoiceSettingsParam `json:",omitzero,inline"`
	OfInworld    *shared.InworldVoiceSettingsParam  `json:",omitzero,inline"`
	OfXai        *shared.XaiVoiceSettingsParam      `json:",omitzero,inline"`
	OfSoniox     *SonioxVoiceSettingsParam          `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionSpeakParamsVoiceSettingsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfElevenlabs,
		u.OfTelnyx,
		u.OfAws,
		u.OfMinimax,
		u.OfAzure,
		u.OfResemble,
		u.OfInworld,
		u.OfXai,
		u.OfSoniox)
}
func (u *CallActionSpeakParamsVoiceSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionSpeakParamsVoiceSettingsUnion) asAny() any {
	if !param.IsOmitted(u.OfElevenlabs) {
		return u.OfElevenlabs
	} else if !param.IsOmitted(u.OfTelnyx) {
		return u.OfTelnyx
	} else if !param.IsOmitted(u.OfAws) {
		return u.OfAws
	} else if !param.IsOmitted(u.OfMinimax) {
		return u.OfMinimax
	} else if !param.IsOmitted(u.OfAzure) {
		return u.OfAzure
	} else if !param.IsOmitted(u.OfResemble) {
		return u.OfResemble
	} else if !param.IsOmitted(u.OfInworld) {
		return u.OfInworld
	} else if !param.IsOmitted(u.OfXai) {
		return u.OfXai
	} else if !param.IsOmitted(u.OfSoniox) {
		return u.OfSoniox
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetVoiceSpeed() *float64 {
	if vt := u.OfTelnyx; vt != nil && vt.VoiceSpeed.Valid() {
		return &vt.VoiceSpeed.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetLanguageBoost() *string {
	if vt := u.OfMinimax; vt != nil {
		return (*string)(&vt.LanguageBoost)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetPitch() *int64 {
	if vt := u.OfMinimax; vt != nil && vt.Pitch.Valid() {
		return &vt.Pitch.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetVol() *float64 {
	if vt := u.OfMinimax; vt != nil && vt.Vol.Valid() {
		return &vt.Vol.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetDeploymentID() *string {
	if vt := u.OfAzure; vt != nil && vt.DeploymentID.Valid() {
		return &vt.DeploymentID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetEffect() *string {
	if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Effect)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetGender() *string {
	if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Gender)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetRegion() *string {
	if vt := u.OfAzure; vt != nil && vt.Region.Valid() {
		return &vt.Region.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetFormat() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Format)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetPrecision() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Precision)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetSampleRate() *string {
	if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.SampleRate)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetDeliveryMode() *string {
	if vt := u.OfInworld; vt != nil {
		return (*string)(&vt.DeliveryMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetLanguage() *string {
	if vt := u.OfXai; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetReduceSilence() *bool {
	if vt := u.OfSoniox; vt != nil && vt.ReduceSilence.Valid() {
		return &vt.ReduceSilence.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetType() *string {
	if vt := u.OfElevenlabs; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTelnyx; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAws; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMinimax; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAzure; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfResemble; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfInworld; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfXai; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSoniox; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetAPIKeyRef() *string {
	if vt := u.OfElevenlabs; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	} else if vt := u.OfAzure; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionSpeakParamsVoiceSettingsUnion) GetSpeed() *float64 {
	if vt := u.OfMinimax; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	} else if vt := u.OfSoniox; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CallActionSpeakParamsVoiceSettingsUnion](
		"type",
		apijson.Discriminator[ElevenLabsVoiceSettingsParam]("elevenlabs"),
		apijson.Discriminator[TelnyxVoiceSettingsParam]("telnyx"),
		apijson.Discriminator[AwsVoiceSettingsParam]("aws"),
		apijson.Discriminator[shared.MinimaxVoiceSettingsParam]("minimax"),
		apijson.Discriminator[shared.AzureVoiceSettingsParam]("azure"),
		apijson.Discriminator[shared.ResembleVoiceSettingsParam]("resemble"),
		apijson.Discriminator[shared.InworldVoiceSettingsParam]("inworld"),
		apijson.Discriminator[shared.XaiVoiceSettingsParam]("xai"),
		apijson.Discriminator[SonioxVoiceSettingsParam]("soniox"),
	)
}

type CallActionStartAIAssistantParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Text that will be played when the assistant starts, if none then nothing will be
	// played when the assistant starts. The greeting can be text for any voice or SSML
	// for `AWS.Polly.<voice_id>` voices. There is a 3,000 character limit.
	Greeting param.Opt[string] `json:"greeting,omitzero"`
	// When `true`, a `call.ai_gather.message_history_updated` webhook carrying the
	// full message history is sent each time the conversation message history is
	// updated. The assistant's own `telephony_settings.send_message_history_updates`
	// overrides this value when it is set.
	SendMessageHistoryUpdates param.Opt[bool] `json:"send_message_history_updates,omitzero"`
	// AI Assistant configuration and per-call overrides. All fields except `id` are
	// optional. Omitted assistant fields use the stored configuration. Supplied
	// `voice_settings` and `transcription` objects replace their stored objects rather
	// than merging individual settings; include every setting you want to retain.
	// `dynamic_variables` are merged, with request values taking precedence.
	Assistant CallAssistantRequestParam `json:"assistant,omitzero"`
	// Settings for handling user interruptions during assistant speech
	InterruptionSettings InterruptionSettingsParam `json:"interruption_settings,omitzero"`
	// A list of messages to seed the conversation history before the assistant starts.
	// Follows the same message format as the `ai_assistant_add_messages` command.
	MessageHistory []CallActionStartAIAssistantParamsMessageHistoryUnion `json:"message_history,omitzero"`
	// A list of participants to add to the conversation when it starts.
	Participants []AIAssistantJoinParticipantParam `json:"participants,omitzero"`
	// The settings associated with speech to text for the voice assistant. This is
	// only relevant if the assistant uses a text-to-text language model. Any assistant
	// using a model with native audio support (e.g. `fixie-ai/ultravox-v0_4`) will
	// ignore this field.
	Transcription TranscriptionConfigParam `json:"transcription,omitzero"`
	paramObj
}

func (r CallActionStartAIAssistantParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartAIAssistantParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartAIAssistantParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionStartAIAssistantParamsMessageHistoryUnion struct {
	OfUser      *UserMessageParam      `json:",omitzero,inline"`
	OfAssistant *AssistantMessageParam `json:",omitzero,inline"`
	OfTool      *ToolMessageParam      `json:",omitzero,inline"`
	OfSystem    *SystemMessageParam    `json:",omitzero,inline"`
	OfDeveloper *DeveloperMessageParam `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionStartAIAssistantParamsMessageHistoryUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfUser,
		u.OfAssistant,
		u.OfTool,
		u.OfSystem,
		u.OfDeveloper)
}
func (u *CallActionStartAIAssistantParamsMessageHistoryUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionStartAIAssistantParamsMessageHistoryUnion) asAny() any {
	if !param.IsOmitted(u.OfUser) {
		return u.OfUser
	} else if !param.IsOmitted(u.OfAssistant) {
		return u.OfAssistant
	} else if !param.IsOmitted(u.OfTool) {
		return u.OfTool
	} else if !param.IsOmitted(u.OfSystem) {
		return u.OfSystem
	} else if !param.IsOmitted(u.OfDeveloper) {
		return u.OfDeveloper
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartAIAssistantParamsMessageHistoryUnion) GetToolCalls() []AssistantMessageToolCallParam {
	if vt := u.OfAssistant; vt != nil {
		return vt.ToolCalls
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartAIAssistantParamsMessageHistoryUnion) GetToolCallID() *string {
	if vt := u.OfTool; vt != nil {
		return &vt.ToolCallID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartAIAssistantParamsMessageHistoryUnion) GetContent() *string {
	if vt := u.OfUser; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfAssistant; vt != nil && vt.Content.Valid() {
		return &vt.Content.Value
	} else if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfSystem; vt != nil {
		return (*string)(&vt.Content)
	} else if vt := u.OfDeveloper; vt != nil {
		return (*string)(&vt.Content)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartAIAssistantParamsMessageHistoryUnion) GetRole() *string {
	if vt := u.OfUser; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfAssistant; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfSystem; vt != nil {
		return (*string)(&vt.Role)
	} else if vt := u.OfDeveloper; vt != nil {
		return (*string)(&vt.Role)
	}
	return nil
}

// Returns a pointer to the underlying variant's Metadata property, if present.
func (u CallActionStartAIAssistantParamsMessageHistoryUnion) GetMetadata() map[string]any {
	if vt := u.OfUser; vt != nil {
		return vt.Metadata
	} else if vt := u.OfAssistant; vt != nil {
		return vt.Metadata
	} else if vt := u.OfTool; vt != nil {
		return vt.Metadata
	} else if vt := u.OfSystem; vt != nil {
		return vt.Metadata
	} else if vt := u.OfDeveloper; vt != nil {
		return vt.Metadata
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CallActionStartAIAssistantParamsMessageHistoryUnion](
		"role",
		apijson.Discriminator[UserMessageParam]("user"),
		apijson.Discriminator[AssistantMessageParam]("assistant"),
		apijson.Discriminator[ToolMessageParam]("tool"),
		apijson.Discriminator[SystemMessageParam]("system"),
		apijson.Discriminator[DeveloperMessageParam]("developer"),
	)
}

type CallActionStartConversationRelayParams struct {
	// Use this field to add state to subsequent webhooks. It must be a valid Base-64
	// encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Enable DTMF detection for the relay session.
	ConversationRelayDtmfDetection param.Opt[bool] `json:"conversation_relay_dtmf_detection,omitzero"`
	// WebSocket URL for your Conversation Relay server. Must start with `ws://` or
	// `wss://`.
	ConversationRelayURL param.Opt[string] `json:"conversation_relay_url,omitzero"`
	// Public alias for `conversation_relay_dtmf_detection`. If both are present, this
	// value wins.
	DtmfDetection param.Opt[bool] `json:"dtmf_detection,omitzero"`
	// Text played when the relay session starts.
	Greeting param.Opt[string] `json:"greeting,omitzero"`
	// Default language for the relay session. This value is used for both
	// text-to-speech and speech recognition.
	Language param.Opt[string] `json:"language,omitzero"`
	// Structured voice provider. Must be supplied together with `structured_provider`.
	Provider param.Opt[string] `json:"provider,omitzero"`
	// Text-to-speech provider. If omitted, Telnyx derives it from `voice` or
	// `provider`.
	TtsProvider param.Opt[string] `json:"tts_provider,omitzero"`
	// Public alias for `conversation_relay_url`. Must start with `ws://` or `wss://`.
	// If both are present, this value wins.
	URL param.Opt[string] `json:"url,omitzero"`
	// The voice to be used by the voice assistant. Currently we support ElevenLabs,
	// Telnyx and AWS voices.
	//
	// **Supported Providers:**
	//
	//   - **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural
	//     voices, which provide more realistic, human-like speech, append `-Neural` to
	//     the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the
	//     [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html)
	//     for compatibility.
	//   - **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`,
	//     `Azure.en-CA-LiamNeural`, `Azure.en-US-BrianMultilingualNeural`,
	//     `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to
	//     [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery).
	//   - **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g.,
	//     `ElevenLabs.BaseModel.John`). The `ModelId` part is optional. To use
	//     ElevenLabs, you must provide your ElevenLabs API key as an integration secret
	//     under `"voice_settings": {"api_key_ref": "<secret_id>"}`. See
	//     [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret)
	//     for details. Check
	//     [available voices](https://elevenlabs.io/docs/api-reference/get-voices).
	//   - **Telnyx:** Use `Telnyx.<model_id>.<voice_id>`
	//   - **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`,
	//     `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`,
	//     `Max`, `TTS2`.
	//   - **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g.,
	//     `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`,
	//     `s2-pro`, `drama-3`. `VoiceId` is a Fish Voice-Library reference ID.
	//   - **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`).
	//     Supported model: `tts-rt-v2`. Browse the catalog via the
	//     [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices).
	//     Every voice speaks all supported languages; set `language` to the two-letter
	//     ISO 639-1 code of the text, for example `it`. SSML is not supported. Use
	//     `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.
	//   - **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`,
	//     `ara`, `rex`, `sal`, `leo`.
	//   - **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices:
	//     `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`,
	//     `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no
	//     `ModelId` segment.
	Voice param.Opt[string] `json:"voice,omitzero"`
	// Custom parameters for the Conversation Relay session. Pass key-value data as
	// `assistant.dynamic_variables` to make it available to the relay session.
	Assistant CallActionStartConversationRelayParamsAssistant `json:"assistant,omitzero"`
	// Conversation Relay connection settings. This object can provide `url`,
	// `dtmf_detection`, `interruptible`, `interruptible_greeting`, and `languages`.
	// Top-level aliases override nested values when both are present.
	ConversationRelaySettings CallActionStartConversationRelayParamsConversationRelaySettings `json:"conversation_relay_settings,omitzero"`
	// Custom key-value parameters forwarded to the relay session as
	// `assistant.dynamic_variables`. If `assistant.dynamic_variables` is also present,
	// these values are merged in.
	CustomParameters map[string]any `json:"custom_parameters,omitzero"`
	// An opt-in array of outbound WebSocket message streams to subscribe to.
	// Recognized values are `speaker-events` (sends `agentSpeaking` and
	// `clientSpeaking` messages) and `tokens-played` (sends `tokensPlayed` messages
	// carrying the text just played over text-to-speech). When omitted, none of these
	// messages are sent. Unrecognized values are accepted and ignored. (The TeXML
	// `<ConversationRelay events="...">` attribute accepts the equivalent
	// space-separated string, which is normalized to this array.)
	Events []string `json:"events,omitzero"`
	// Controls when caller input can interrupt assistant speech. `any` allows speech
	// or DTMF interruptions; `none` disables interruptions; `speech` allows speech
	// only; `dtmf` allows DTMF only.
	//
	// Any of "none", "any", "speech", "dtmf".
	Interruptible ConversationRelayInterruptible `json:"interruptible,omitzero"`
	// Controls when caller input can interrupt assistant speech. `any` allows speech
	// or DTMF interruptions; `none` disables interruptions; `speech` allows speech
	// only; `dtmf` allows DTMF only.
	//
	// Any of "none", "any", "speech", "dtmf".
	InterruptibleGreeting ConversationRelayInterruptible `json:"interruptible_greeting,omitzero"`
	// Settings for handling caller interruptions during Conversation Relay speech.
	InterruptionSettings ConversationRelayInterruptionSettingsParam `json:"interruption_settings,omitzero"`
	// Per-language TTS and transcription settings.
	Languages []ConversationRelayLanguageParam `json:"languages,omitzero"`
	// Provider-specific structured voice settings. Must be supplied together with
	// `provider`; Telnyx sends the value as the nested provider configuration for
	// Conversation Relay.
	StructuredProvider map[string]any `json:"structured_provider,omitzero"`
	// Not supported for Conversation Relay start requests. Use `transcription_engine`
	// and `transcription_engine_config` instead.
	Transcription map[string]any `json:"transcription,omitzero"`
	// Engine to use for speech recognition. Legacy values `A` - `Google`, `B` -
	// `Telnyx` are supported for backward compatibility. For Conversation Relay, use
	// this field with `transcription_engine_config`; the `transcription` object is not
	// supported. Any other name is the unique name of a community-registered STT
	// engine: its key goes in `transcription_engine_config.api_key_ref` and its model,
	// if any, in `transcription_engine_config.transcription_model` — see
	// [Community STT engines](/docs/voice/stt/community-engines).
	TranscriptionEngine CallActionStartConversationRelayParamsTranscriptionEngine `json:"transcription_engine,omitzero"`
	// Engine-specific transcription settings for Conversation Relay. This accepts the
	// same provider-specific options used by the Call Transcription Start command,
	// such as `transcription_model`, without requiring the engine discriminator to be
	// repeated inside this object. With Deepgram Flux (`deepgram/flux`),
	// `interim_results`, `eot_threshold` and `eager_eot_threshold` control the interim
	// prompts and the `eagerEndOfTurn` and `turnResumed` frames sent to your WebSocket
	// server.
	TranscriptionEngineConfig ConversationRelayTranscriptionEngineConfigParam `json:"transcription_engine_config,omitzero"`
	// The settings associated with the voice selected. `background_audio` sets audio
	// that loops under the relay session for its whole duration.
	VoiceSettings CallActionStartConversationRelayParamsVoiceSettingsUnion `json:"voice_settings,omitzero"`
	paramObj
}

func (r CallActionStartConversationRelayParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartConversationRelayParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartConversationRelayParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Custom parameters for the Conversation Relay session. Pass key-value data as
// `assistant.dynamic_variables` to make it available to the relay session.
type CallActionStartConversationRelayParamsAssistant struct {
	// Custom key-value parameters forwarded to the Conversation Relay session.
	DynamicVariables map[string]string `json:"dynamic_variables,omitzero"`
	ExtraFields      map[string]any    `json:"-"`
	paramObj
}

func (r CallActionStartConversationRelayParamsAssistant) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartConversationRelayParamsAssistant
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *CallActionStartConversationRelayParamsAssistant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conversation Relay connection settings. This object can provide `url`,
// `dtmf_detection`, `interruptible`, `interruptible_greeting`, and `languages`.
// Top-level aliases override nested values when both are present.
//
// The property URL is required.
type CallActionStartConversationRelayParamsConversationRelaySettings struct {
	// WebSocket URL for your Conversation Relay server. Must start with `ws://` or
	// `wss://`.
	URL string `json:"url" api:"required"`
	// Whether to enable DTMF detection during the relay session.
	DtmfDetection param.Opt[bool] `json:"dtmf_detection,omitzero"`
	// An opt-in array of outbound WebSocket message streams to subscribe to.
	// Recognized values are `speaker-events` (sends `agentSpeaking` and
	// `clientSpeaking` messages) and `tokens-played` (sends `tokensPlayed` messages
	// carrying the text just played over text-to-speech). When omitted, none of these
	// messages are sent. Unrecognized values are accepted and ignored. (The TeXML
	// `<ConversationRelay events="...">` attribute accepts the equivalent
	// space-separated string, which is normalized to this array.)
	Events []string `json:"events,omitzero"`
	// Controls when caller input can interrupt assistant speech. `any` allows speech
	// or DTMF interruptions; `none` disables interruptions; `speech` allows speech
	// only; `dtmf` allows DTMF only.
	//
	// Any of "none", "any", "speech", "dtmf".
	Interruptible ConversationRelayInterruptible `json:"interruptible,omitzero"`
	// Controls when caller input can interrupt assistant speech. `any` allows speech
	// or DTMF interruptions; `none` disables interruptions; `speech` allows speech
	// only; `dtmf` allows DTMF only.
	//
	// Any of "none", "any", "speech", "dtmf".
	InterruptibleGreeting ConversationRelayInterruptible `json:"interruptible_greeting,omitzero"`
	// Language-specific TTS and transcription settings.
	Languages []ConversationRelayLanguageParam `json:"languages,omitzero"`
	paramObj
}

func (r CallActionStartConversationRelayParamsConversationRelaySettings) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartConversationRelayParamsConversationRelaySettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartConversationRelayParamsConversationRelaySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engine to use for speech recognition. Legacy values `A` - `Google`, `B` -
// `Telnyx` are supported for backward compatibility. For Conversation Relay, use
// this field with `transcription_engine_config`; the `transcription` object is not
// supported. Any other name is the unique name of a community-registered STT
// engine: its key goes in `transcription_engine_config.api_key_ref` and its model,
// if any, in `transcription_engine_config.transcription_model` — see
// [Community STT engines](/docs/voice/stt/community-engines).
type CallActionStartConversationRelayParamsTranscriptionEngine string

const (
	CallActionStartConversationRelayParamsTranscriptionEngineGoogle       CallActionStartConversationRelayParamsTranscriptionEngine = "Google"
	CallActionStartConversationRelayParamsTranscriptionEngineTelnyx       CallActionStartConversationRelayParamsTranscriptionEngine = "Telnyx"
	CallActionStartConversationRelayParamsTranscriptionEngineDeepgram     CallActionStartConversationRelayParamsTranscriptionEngine = "Deepgram"
	CallActionStartConversationRelayParamsTranscriptionEngineAzure        CallActionStartConversationRelayParamsTranscriptionEngine = "Azure"
	CallActionStartConversationRelayParamsTranscriptionEngineXAI          CallActionStartConversationRelayParamsTranscriptionEngine = "xAI"
	CallActionStartConversationRelayParamsTranscriptionEngineAssemblyAI   CallActionStartConversationRelayParamsTranscriptionEngine = "AssemblyAI"
	CallActionStartConversationRelayParamsTranscriptionEngineSpeechmatics CallActionStartConversationRelayParamsTranscriptionEngine = "Speechmatics"
	CallActionStartConversationRelayParamsTranscriptionEngineSoniox       CallActionStartConversationRelayParamsTranscriptionEngine = "Soniox"
	CallActionStartConversationRelayParamsTranscriptionEngineA            CallActionStartConversationRelayParamsTranscriptionEngine = "A"
	CallActionStartConversationRelayParamsTranscriptionEngineB            CallActionStartConversationRelayParamsTranscriptionEngine = "B"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type CallActionStartConversationRelayParamsVoiceSettingsUnion struct {
	OfElevenLabsVoiceSettings *CallActionStartConversationRelayParamsVoiceSettingsElevenLabsVoiceSettings `json:",omitzero,inline"`
	OfTelnyxVoiceSettings     *CallActionStartConversationRelayParamsVoiceSettingsTelnyxVoiceSettings     `json:",omitzero,inline"`
	OfAwsVoiceSettings        *CallActionStartConversationRelayParamsVoiceSettingsAwsVoiceSettings        `json:",omitzero,inline"`
	OfMinimaxVoiceSettings    *CallActionStartConversationRelayParamsVoiceSettingsMinimaxVoiceSettings    `json:",omitzero,inline"`
	OfAzureVoiceSettings      *CallActionStartConversationRelayParamsVoiceSettingsAzureVoiceSettings      `json:",omitzero,inline"`
	OfResembleVoiceSettings   *CallActionStartConversationRelayParamsVoiceSettingsResembleVoiceSettings   `json:",omitzero,inline"`
	OfInworldVoiceSettings    *CallActionStartConversationRelayParamsVoiceSettingsInworldVoiceSettings    `json:",omitzero,inline"`
	OfXAIVoiceSettings        *CallActionStartConversationRelayParamsVoiceSettingsXAIVoiceSettings        `json:",omitzero,inline"`
	OfSonioxVoiceSettings     *CallActionStartConversationRelayParamsVoiceSettingsSonioxVoiceSettings     `json:",omitzero,inline"`
	paramUnion
}

func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfElevenLabsVoiceSettings,
		u.OfTelnyxVoiceSettings,
		u.OfAwsVoiceSettings,
		u.OfMinimaxVoiceSettings,
		u.OfAzureVoiceSettings,
		u.OfResembleVoiceSettings,
		u.OfInworldVoiceSettings,
		u.OfXAIVoiceSettings,
		u.OfSonioxVoiceSettings)
}
func (u *CallActionStartConversationRelayParamsVoiceSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *CallActionStartConversationRelayParamsVoiceSettingsUnion) asAny() any {
	if !param.IsOmitted(u.OfElevenLabsVoiceSettings) {
		return u.OfElevenLabsVoiceSettings
	} else if !param.IsOmitted(u.OfTelnyxVoiceSettings) {
		return u.OfTelnyxVoiceSettings
	} else if !param.IsOmitted(u.OfAwsVoiceSettings) {
		return u.OfAwsVoiceSettings
	} else if !param.IsOmitted(u.OfMinimaxVoiceSettings) {
		return u.OfMinimaxVoiceSettings
	} else if !param.IsOmitted(u.OfAzureVoiceSettings) {
		return u.OfAzureVoiceSettings
	} else if !param.IsOmitted(u.OfResembleVoiceSettings) {
		return u.OfResembleVoiceSettings
	} else if !param.IsOmitted(u.OfInworldVoiceSettings) {
		return u.OfInworldVoiceSettings
	} else if !param.IsOmitted(u.OfXAIVoiceSettings) {
		return u.OfXAIVoiceSettings
	} else if !param.IsOmitted(u.OfSonioxVoiceSettings) {
		return u.OfSonioxVoiceSettings
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetVoiceSpeed() *float64 {
	if vt := u.OfTelnyxVoiceSettings; vt != nil && vt.VoiceSpeed.Valid() {
		return &vt.VoiceSpeed.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetLanguageBoost() *string {
	if vt := u.OfMinimaxVoiceSettings; vt != nil {
		return (*string)(&vt.LanguageBoost)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetPitch() *int64 {
	if vt := u.OfMinimaxVoiceSettings; vt != nil && vt.Pitch.Valid() {
		return &vt.Pitch.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetVol() *float64 {
	if vt := u.OfMinimaxVoiceSettings; vt != nil && vt.Vol.Valid() {
		return &vt.Vol.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetDeploymentID() *string {
	if vt := u.OfAzureVoiceSettings; vt != nil && vt.DeploymentID.Valid() {
		return &vt.DeploymentID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetEffect() *string {
	if vt := u.OfAzureVoiceSettings; vt != nil {
		return (*string)(&vt.Effect)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetGender() *string {
	if vt := u.OfAzureVoiceSettings; vt != nil {
		return (*string)(&vt.Gender)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetRegion() *string {
	if vt := u.OfAzureVoiceSettings; vt != nil && vt.Region.Valid() {
		return &vt.Region.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetFormat() *string {
	if vt := u.OfResembleVoiceSettings; vt != nil {
		return (*string)(&vt.Format)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetPrecision() *string {
	if vt := u.OfResembleVoiceSettings; vt != nil {
		return (*string)(&vt.Precision)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetSampleRate() *string {
	if vt := u.OfResembleVoiceSettings; vt != nil {
		return (*string)(&vt.SampleRate)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetDeliveryMode() *string {
	if vt := u.OfInworldVoiceSettings; vt != nil {
		return (*string)(&vt.DeliveryMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetLanguage() *string {
	if vt := u.OfXAIVoiceSettings; vt != nil && vt.Language.Valid() {
		return &vt.Language.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetReduceSilence() *bool {
	if vt := u.OfSonioxVoiceSettings; vt != nil && vt.ReduceSilence.Valid() {
		return &vt.ReduceSilence.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetType() *string {
	if vt := u.OfElevenLabsVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTelnyxVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAwsVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMinimaxVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfAzureVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfResembleVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfInworldVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfXAIVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSonioxVoiceSettings; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetAPIKeyRef() *string {
	if vt := u.OfElevenLabsVoiceSettings; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	} else if vt := u.OfAzureVoiceSettings; vt != nil && vt.APIKeyRef.Valid() {
		return &vt.APIKeyRef.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetSpeed() *float64 {
	if vt := u.OfMinimaxVoiceSettings; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	} else if vt := u.OfSonioxVoiceSettings; vt != nil && vt.Speed.Valid() {
		return &vt.Speed.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's BackgroundAudio property, if
// present.
func (u CallActionStartConversationRelayParamsVoiceSettingsUnion) GetBackgroundAudio() *ConversationRelayBackgroundAudioUnionParam {
	if vt := u.OfElevenLabsVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfTelnyxVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfAwsVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfMinimaxVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfAzureVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfResembleVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfInworldVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfXAIVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	} else if vt := u.OfSonioxVoiceSettings; vt != nil {
		return &vt.BackgroundAudio
	}
	return nil
}

func init() {
	apijson.RegisterUnion[CallActionStartConversationRelayParamsVoiceSettingsUnion](
		"type",
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsElevenLabsVoiceSettings]("elevenlabs"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsTelnyxVoiceSettings]("telnyx"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsAwsVoiceSettings]("aws"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsMinimaxVoiceSettings]("minimax"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsAzureVoiceSettings]("azure"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsResembleVoiceSettings]("resemble"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsInworldVoiceSettings]("inworld"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsXAIVoiceSettings]("xai"),
		apijson.Discriminator[CallActionStartConversationRelayParamsVoiceSettingsSonioxVoiceSettings]("soniox"),
	)
}

type CallActionStartConversationRelayParamsVoiceSettingsElevenLabsVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	ElevenLabsVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsElevenLabsVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsElevenLabsVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsTelnyxVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	TelnyxVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsTelnyxVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsTelnyxVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsAwsVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	AwsVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsAwsVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsAwsVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsMinimaxVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	shared.MinimaxVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsMinimaxVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsMinimaxVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsAzureVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	shared.AzureVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsAzureVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsAzureVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsResembleVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	shared.ResembleVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsResembleVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsResembleVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsInworldVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	shared.InworldVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsInworldVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsInworldVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsXAIVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	shared.XaiVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsXAIVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsXAIVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartConversationRelayParamsVoiceSettingsSonioxVoiceSettings struct {
	// Background audio that Conversation Relay loops under the relay session. It
	// starts with the session and stops when the session ends, so no `playback_stop`
	// command is needed. `volume` applies to `predefined_media` only. An unrecognized
	// `type` or `predefined_media` name, or a `media_url` value that isn't an absolute
	// URL, plays silence without returning an error. This is the same setting as the
	// TeXML `<ConversationRelay>` `backgroundAudioType` and `backgroundAudioValue`
	// attributes; see
	// [Background audio](/docs/voice/programmable-voice/texml-verbs/conversationrelay#background-audio).
	BackgroundAudio ConversationRelayBackgroundAudioUnionParam `json:"background_audio,omitzero"`
	SonioxVoiceSettingsParam
}

func (r CallActionStartConversationRelayParamsVoiceSettingsSonioxVoiceSettings) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*CallActionStartConversationRelayParamsVoiceSettingsSonioxVoiceSettings
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type CallActionStartForkingParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The network target, <udp:ip_address:port>, where the call's incoming RTP media
	// packets should be forwarded.
	Rx param.Opt[string] `json:"rx,omitzero"`
	// The network target, <udp:ip_address:port>, where the call's outgoing RTP media
	// packets should be forwarded.
	Tx param.Opt[string] `json:"tx,omitzero"`
	// Optionally specify a media type to stream. If `decrypted` selected, Telnyx will
	// decrypt incoming SIP media before forking to the target. `rx` and `tx` are
	// required fields if `decrypted` selected.
	//
	// Any of "decrypted".
	StreamType CallActionStartForkingParamsStreamType `json:"stream_type,omitzero"`
	paramObj
}

func (r CallActionStartForkingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartForkingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartForkingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optionally specify a media type to stream. If `decrypted` selected, Telnyx will
// decrypt incoming SIP media before forking to the target. `rx` and `tx` are
// required fields if `decrypted` selected.
type CallActionStartForkingParamsStreamType string

const (
	CallActionStartForkingParamsStreamTypeDecrypted CallActionStartForkingParamsStreamType = "decrypted"
)

type CallActionStartNoiseSuppressionParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The direction of the audio stream to be noise suppressed.
	//
	// Any of "inbound", "outbound", "both".
	Direction CallActionStartNoiseSuppressionParamsDirection `json:"direction,omitzero"`
	// The engine to use for noise suppression. For backward compatibility, engines A,
	// B, C, and D are also supported, but are deprecated: A - Denoiser B -
	// DeepFilterNet C - Krisp D - AiCoustics
	//
	// Any of "Denoiser", "DeepFilterNet", "Krisp", "AiCoustics", "aic_l_quail",
	// "aic_l_rook", "aic_s_quail", "aic_s_rook", "quail_voice_focus_s",
	// "quail_voice_focus_xs".
	NoiseSuppressionEngine CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine `json:"noise_suppression_engine,omitzero"`
	// Configuration parameters for noise suppression engines. Different engines
	// support different parameters.
	NoiseSuppressionEngineConfig CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig `json:"noise_suppression_engine_config,omitzero"`
	paramObj
}

func (r CallActionStartNoiseSuppressionParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartNoiseSuppressionParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartNoiseSuppressionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The direction of the audio stream to be noise suppressed.
type CallActionStartNoiseSuppressionParamsDirection string

const (
	CallActionStartNoiseSuppressionParamsDirectionInbound  CallActionStartNoiseSuppressionParamsDirection = "inbound"
	CallActionStartNoiseSuppressionParamsDirectionOutbound CallActionStartNoiseSuppressionParamsDirection = "outbound"
	CallActionStartNoiseSuppressionParamsDirectionBoth     CallActionStartNoiseSuppressionParamsDirection = "both"
)

// The engine to use for noise suppression. For backward compatibility, engines A,
// B, C, and D are also supported, but are deprecated: A - Denoiser B -
// DeepFilterNet C - Krisp D - AiCoustics
type CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine string

const (
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineDenoiser          CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "Denoiser"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineDeepFilterNet     CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "DeepFilterNet"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineKrisp             CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "Krisp"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineAICoustics        CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "AiCoustics"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineAicLQuail         CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "aic_l_quail"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineAicLRook          CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "aic_l_rook"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineAicSQuail         CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "aic_s_quail"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineAicSRook          CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "aic_s_rook"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineQuailVoiceFocusS  CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "quail_voice_focus_s"
	CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineQuailVoiceFocusXs CallActionStartNoiseSuppressionParamsNoiseSuppressionEngine = "quail_voice_focus_xs"
)

// Configuration parameters for noise suppression engines. Different engines
// support different parameters.
type CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig struct {
	// The attenuation limit for noise suppression (0-100). Only applicable for
	// DeepFilterNet.
	AttenuationLimit param.Opt[int64] `json:"attenuation_limit,omitzero"`
	// Enhancement intensity (0.0-1.0). Only applicable for AiCoustics.
	EnhancementLevel param.Opt[float64] `json:"enhancement_level,omitzero"`
	// Suppression level (0.0-100.0). Only applicable for Krisp.
	SuppressionLevel param.Opt[float64] `json:"suppression_level,omitzero"`
	// Voice gain multiplier (0.1-4.0). Only applicable for AiCoustics.
	VoiceGain param.Opt[float64] `json:"voice_gain,omitzero"`
	// AiCoustics model family. 'sparrow' optimized for human-to-human calls, 'quail'
	// optimized for Voice AI/STT. Only applicable for AiCoustics.
	//
	// Any of "sparrow", "quail".
	Family string `json:"family,omitzero"`
	// Processing mode. Only applicable for DeepFilterNet.
	//
	// Any of "standard", "advanced".
	Mode string `json:"mode,omitzero"`
	// The Krisp model to use. Only applicable for Krisp.
	//
	// Any of "krisp-viva-tel-v2.kef", "krisp-viva-tel-lite-v1.kef",
	// "krisp-viva-pro-v1.kef", "krisp-viva-ss-v1.kef".
	Model string `json:"model,omitzero"`
	// AiCoustics model size. 's' and 'l' work with both families. 'xs' and 'xxs' are
	// sparrow-only. 'vf_l' and 'vf_1_1_l' are quail-only. Only applicable for
	// AiCoustics.
	//
	// Any of "s", "l", "xs", "xxs", "vf_l", "vf_1_1_l".
	Size string `json:"size,omitzero"`
	paramObj
}

func (r CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig](
		"family", "sparrow", "quail",
	)
	apijson.RegisterFieldValidator[CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig](
		"mode", "standard", "advanced",
	)
	apijson.RegisterFieldValidator[CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig](
		"model", "krisp-viva-tel-v2.kef", "krisp-viva-tel-lite-v1.kef", "krisp-viva-pro-v1.kef", "krisp-viva-ss-v1.kef",
	)
	apijson.RegisterFieldValidator[CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig](
		"size", "s", "l", "xs", "xxs", "vf_l", "vf_1_1_l",
	)
}

type CallActionStartPlaybackParams struct {
	// The URL of a file to be played back on the call. The URL can point to either a
	// WAV or MP3 file. media_name and audio_url cannot be used together in one
	// request.
	AudioURL param.Opt[string] `json:"audio_url,omitzero"`
	// Caches the audio file. Useful when playing the same audio file multiple times
	// during the call.
	CacheAudio param.Opt[bool] `json:"cache_audio,omitzero"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The media_name of a file to be played back on the call. The media_name must
	// point to a file previously uploaded to api.telnyx.com/v2/media by the same
	// user/organization. The file must either be a WAV or MP3 file.
	MediaName param.Opt[string] `json:"media_name,omitzero"`
	// When enabled, audio will be mixed on top of any other audio that is actively
	// being played back. Note that `overlay: true` will only work if there is another
	// audio file already being played on the call.
	Overlay param.Opt[bool] `json:"overlay,omitzero"`
	// Allows a user to provide base64 encoded mp3 or wav. Note: when using this
	// parameter, `media_url` and `media_name` in the `playback_started` and
	// `playback_ended` webhooks will be empty
	PlaybackContent param.Opt[string] `json:"playback_content,omitzero"`
	// When specified, it stops the current audio being played. Specify `current` to
	// stop the current audio being played, and to play the next file in the queue.
	// Specify `all` to stop the current audio file being played and to also clear all
	// audio files from the queue.
	Stop param.Opt[string] `json:"stop,omitzero"`
	// Specifies the leg or legs on which audio will be played. If supplied, the value
	// must be either `self`, `opposite` or `both`.
	TargetLegs param.Opt[string] `json:"target_legs,omitzero"`
	// Specifies the type of audio provided in `audio_url` or `playback_content`.
	//
	// Any of "mp3", "wav".
	AudioType CallActionStartPlaybackParamsAudioType `json:"audio_type,omitzero"`
	// The number of times the audio file should be played. If supplied, the value must
	// be an integer between 1 and 100, or the special string `infinity` for an endless
	// loop.
	Loop LoopcountUnionParam `json:"loop,omitzero"`
	paramObj
}

func (r CallActionStartPlaybackParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartPlaybackParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartPlaybackParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Specifies the type of audio provided in `audio_url` or `playback_content`.
type CallActionStartPlaybackParamsAudioType string

const (
	CallActionStartPlaybackParamsAudioTypeMP3 CallActionStartPlaybackParamsAudioType = "mp3"
	CallActionStartPlaybackParamsAudioTypeWav CallActionStartPlaybackParamsAudioType = "wav"
)

type CallActionStartRecordingParams struct {
	// When `dual`, final audio file will be stereo recorded with the first leg on
	// channel A, and the rest on channel B.
	//
	// Any of "single", "dual".
	Channels CallActionStartRecordingParamsChannels `json:"channels,omitzero" api:"required"`
	// The audio file format used when storing the call recording. Can be either `mp3`
	// or `wav`.
	//
	// Any of "wav", "mp3".
	Format CallActionStartRecordingParamsFormat `json:"format,omitzero" api:"required"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The custom recording file name to be used instead of the default `call_leg_id`.
	// Telnyx will still add a Unix timestamp suffix.
	CustomFileName param.Opt[string] `json:"custom_file_name,omitzero"`
	// Defines the maximum length for the recording in seconds. The minimum value is 0.
	// The maximum value is 43,200. The default value is 0 (infinite)
	MaxLength param.Opt[int64] `json:"max_length,omitzero"`
	// If enabled, a beep sound will be played at the start of a recording.
	PlayBeep param.Opt[bool] `json:"play_beep,omitzero"`
	// The number of seconds that Telnyx will wait for the recording to be stopped if
	// silence is detected. The timer only starts when the speech is detected. Please
	// note that call transcription is used to detect silence and the related charge
	// will be applied. The minimum value is 0. The default value is 0 (infinite)
	TimeoutSecs param.Opt[int64] `json:"timeout_secs,omitzero"`
	// Enable post recording transcription. The default value is false.
	Transcription param.Opt[bool] `json:"transcription,omitzero"`
	// Defines maximum number of speakers in the conversation. Applies to `google` and
	// `nvidia/parakeet-v3` engines only. With `nvidia/parakeet-v3`, it must be from 1
	// to 8.
	TranscriptionMaxSpeakerCount param.Opt[int64] `json:"transcription_max_speaker_count,omitzero"`
	// Defines minimum number of speakers in the conversation. Applies to `google`
	// engine only.
	TranscriptionMinSpeakerCount param.Opt[int64] `json:"transcription_min_speaker_count,omitzero"`
	// Enables profanity_filter. Applies to `google` engine only.
	TranscriptionProfanityFilter param.Opt[bool] `json:"transcription_profanity_filter,omitzero"`
	// Enables speaker diarization. Applies to `google` and `nvidia/parakeet-v3`
	// engines only.
	TranscriptionSpeakerDiarization param.Opt[bool] `json:"transcription_speaker_diarization,omitzero"`
	// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
	// If only single track is specified (`inbound`, `outbound`), `channels`
	// configuration is ignored and it will be recorded as mono (single channel).
	//
	// Any of "both", "inbound", "outbound".
	RecordingTrack CallActionStartRecordingParamsRecordingTrack `json:"recording_track,omitzero"`
	// Silences spoken details of the given kinds in the recording: `pci` (card number,
	// expiry date, security code), `pii` (personal details such as names, phone
	// numbers, addresses and other identifying numbers) and `phi` (health details such
	// as medications, doses and conditions). Redaction works on English speech only.
	// Redacted recordings are charged at the Deepgram speech-to-text rate.
	//
	// Note: when redaction is enabled, transcription is forced on and requires a
	// Deepgram transcription engine with an English transcription language.
	//
	// Any of "pci", "pii", "phi".
	Redaction []string `json:"redaction,omitzero"`
	// Engine to use for speech recognition. `A` - `Google`, `B` - `Telnyx`,
	// `deepgram/nova-3` - `Deepgram Nova-3`, `nvidia/parakeet-v3` - `NVIDIA Parakeet`.
	// Note: `deepgram/nova-3` supports only `en` and `en-{Region}` languages. When
	// `redaction` is set, leave this out or set a Deepgram engine.
	//
	// Any of "A", "B", "deepgram", "Deepgram", "deepgram/nova-2", "deepgram/nova-3",
	// "speechmatics/standard", "nvidia/parakeet-v3".
	TranscriptionEngine CallActionStartRecordingParamsTranscriptionEngine `json:"transcription_engine,omitzero"`
	// Language code for transcription. Note: Not all languages are supported by all
	// transcription engines (google, telnyx, deepgram). See engine-specific
	// documentation for supported values.
	//
	// Any of "af", "af-ZA", "am", "am-ET", "ar", "ar-AE", "ar-BH", "ar-DZ", "ar-EG",
	// "ar-IL", "ar-IQ", "ar-JO", "ar-KW", "ar-LB", "ar-MA", "ar-MR", "ar-OM", "ar-PS",
	// "ar-QA", "ar-SA", "ar-TN", "ar-YE", "as", "auto_detect", "az", "az-AZ", "ba",
	// "be", "bg", "bg-BG", "bn", "bn-BD", "bn-IN", "bo", "br", "bs", "bs-BA", "ca",
	// "ca-ES", "cs", "cs-CZ", "cy", "da", "da-DK", "de", "de-AT", "de-CH", "de-DE",
	// "el", "el-GR", "en", "en-AU", "en-CA", "en-GB", "en-GH", "en-HK", "en-IE",
	// "en-IN", "en-KE", "en-NG", "en-NZ", "en-PH", "en-PK", "en-SG", "en-TZ", "en-US",
	// "en-ZA", "es", "es-419", "es-AR", "es-BO", "es-CL", "es-CO", "es-CR", "es-DO",
	// "es-EC", "es-ES", "es-GT", "es-HN", "es-MX", "es-NI", "es-PA", "es-PE", "es-PR",
	// "es-PY", "es-SV", "es-US", "es-UY", "es-VE", "et", "et-EE", "eu", "eu-ES", "fa",
	// "fa-IR", "fi", "fi-FI", "fil-PH", "fo", "fr", "fr-BE", "fr-CA", "fr-CH",
	// "fr-FR", "gl", "gl-ES", "gu", "gu-IN", "ha", "haw", "he", "hi", "hi-IN", "hr",
	// "hr-HR", "ht", "hu", "hu-HU", "hy", "hy-AM", "id", "id-ID", "is", "is-IS", "it",
	// "it-CH", "it-IT", "iw-IL", "ja", "ja-JP", "jv-ID", "jw", "ka", "ka-GE", "kk",
	// "kk-KZ", "km", "km-KH", "kn", "kn-IN", "ko", "ko-KR", "la", "lb", "ln", "lo",
	// "lo-LA", "lt", "lt-LT", "lv", "lv-LV", "mg", "mi", "mk", "mk-MK", "ml", "ml-IN",
	// "mn", "mn-MN", "mr", "mr-IN", "ms", "ms-MY", "mt", "my", "my-MM", "ne", "ne-NP",
	// "nl", "nl-BE", "nl-NL", "nn", "no", "no-NO", "oc", "pa", "pa-Guru-IN", "pl",
	// "pl-PL", "ps", "pt", "pt-BR", "pt-PT", "ro", "ro-RO", "ru", "ru-RU", "rw-RW",
	// "sa", "sd", "si", "si-LK", "sk", "sk-SK", "sl", "sl-SI", "sn", "so", "sq",
	// "sq-AL", "sr", "sr-RS", "ss-latn-za", "st-ZA", "su", "su-ID", "sv", "sv-SE",
	// "sw", "sw-KE", "sw-TZ", "ta", "ta-IN", "ta-LK", "ta-MY", "ta-SG", "te", "te-IN",
	// "tg", "th", "th-TH", "tk", "tl", "tn-latn-za", "tr", "tr-TR", "ts-ZA", "tt",
	// "uk", "uk-UA", "ur", "ur-IN", "ur-PK", "uz", "uz-UZ", "ve-ZA", "vi", "vi-VN",
	// "xh-ZA", "yi", "yo", "yue-Hant-HK", "zh", "zh-TW", "zu-ZA", "multi".
	TranscriptionLanguage CallActionStartRecordingParamsTranscriptionLanguage `json:"transcription_language,omitzero"`
	// When set to `trim-silence`, silence will be removed from the beginning and end
	// of the recording.
	//
	// Any of "trim-silence".
	Trim CallActionStartRecordingParamsTrim `json:"trim,omitzero"`
	paramObj
}

func (r CallActionStartRecordingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartRecordingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartRecordingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When `dual`, final audio file will be stereo recorded with the first leg on
// channel A, and the rest on channel B.
type CallActionStartRecordingParamsChannels string

const (
	CallActionStartRecordingParamsChannelsSingle CallActionStartRecordingParamsChannels = "single"
	CallActionStartRecordingParamsChannelsDual   CallActionStartRecordingParamsChannels = "dual"
)

// The audio file format used when storing the call recording. Can be either `mp3`
// or `wav`.
type CallActionStartRecordingParamsFormat string

const (
	CallActionStartRecordingParamsFormatWav CallActionStartRecordingParamsFormat = "wav"
	CallActionStartRecordingParamsFormatMP3 CallActionStartRecordingParamsFormat = "mp3"
)

// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
// If only single track is specified (`inbound`, `outbound`), `channels`
// configuration is ignored and it will be recorded as mono (single channel).
type CallActionStartRecordingParamsRecordingTrack string

const (
	CallActionStartRecordingParamsRecordingTrackBoth     CallActionStartRecordingParamsRecordingTrack = "both"
	CallActionStartRecordingParamsRecordingTrackInbound  CallActionStartRecordingParamsRecordingTrack = "inbound"
	CallActionStartRecordingParamsRecordingTrackOutbound CallActionStartRecordingParamsRecordingTrack = "outbound"
)

// Engine to use for speech recognition. `A` - `Google`, `B` - `Telnyx`,
// `deepgram/nova-3` - `Deepgram Nova-3`, `nvidia/parakeet-v3` - `NVIDIA Parakeet`.
// Note: `deepgram/nova-3` supports only `en` and `en-{Region}` languages. When
// `redaction` is set, leave this out or set a Deepgram engine.
type CallActionStartRecordingParamsTranscriptionEngine string

const (
	CallActionStartRecordingParamsTranscriptionEngineA                    CallActionStartRecordingParamsTranscriptionEngine = "A"
	CallActionStartRecordingParamsTranscriptionEngineB                    CallActionStartRecordingParamsTranscriptionEngine = "B"
	CallActionStartRecordingParamsTranscriptionEngineDeepgramLowercase    CallActionStartRecordingParamsTranscriptionEngine = "deepgram"
	CallActionStartRecordingParamsTranscriptionEngineDeepgramCapitalized  CallActionStartRecordingParamsTranscriptionEngine = "Deepgram"
	CallActionStartRecordingParamsTranscriptionEngineDeepgramNova2        CallActionStartRecordingParamsTranscriptionEngine = "deepgram/nova-2"
	CallActionStartRecordingParamsTranscriptionEngineDeepgramNova3        CallActionStartRecordingParamsTranscriptionEngine = "deepgram/nova-3"
	CallActionStartRecordingParamsTranscriptionEngineSpeechmaticsStandard CallActionStartRecordingParamsTranscriptionEngine = "speechmatics/standard"
	CallActionStartRecordingParamsTranscriptionEngineNvidiaParakeetV3     CallActionStartRecordingParamsTranscriptionEngine = "nvidia/parakeet-v3"
)

// Language code for transcription. Note: Not all languages are supported by all
// transcription engines (google, telnyx, deepgram). See engine-specific
// documentation for supported values.
type CallActionStartRecordingParamsTranscriptionLanguage string

const (
	CallActionStartRecordingParamsTranscriptionLanguageAf         CallActionStartRecordingParamsTranscriptionLanguage = "af"
	CallActionStartRecordingParamsTranscriptionLanguageAfZa       CallActionStartRecordingParamsTranscriptionLanguage = "af-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageAm         CallActionStartRecordingParamsTranscriptionLanguage = "am"
	CallActionStartRecordingParamsTranscriptionLanguageAmEt       CallActionStartRecordingParamsTranscriptionLanguage = "am-ET"
	CallActionStartRecordingParamsTranscriptionLanguageAr         CallActionStartRecordingParamsTranscriptionLanguage = "ar"
	CallActionStartRecordingParamsTranscriptionLanguageArAe       CallActionStartRecordingParamsTranscriptionLanguage = "ar-AE"
	CallActionStartRecordingParamsTranscriptionLanguageArBh       CallActionStartRecordingParamsTranscriptionLanguage = "ar-BH"
	CallActionStartRecordingParamsTranscriptionLanguageArDz       CallActionStartRecordingParamsTranscriptionLanguage = "ar-DZ"
	CallActionStartRecordingParamsTranscriptionLanguageArEg       CallActionStartRecordingParamsTranscriptionLanguage = "ar-EG"
	CallActionStartRecordingParamsTranscriptionLanguageArIl       CallActionStartRecordingParamsTranscriptionLanguage = "ar-IL"
	CallActionStartRecordingParamsTranscriptionLanguageArIq       CallActionStartRecordingParamsTranscriptionLanguage = "ar-IQ"
	CallActionStartRecordingParamsTranscriptionLanguageArJo       CallActionStartRecordingParamsTranscriptionLanguage = "ar-JO"
	CallActionStartRecordingParamsTranscriptionLanguageArKw       CallActionStartRecordingParamsTranscriptionLanguage = "ar-KW"
	CallActionStartRecordingParamsTranscriptionLanguageArLb       CallActionStartRecordingParamsTranscriptionLanguage = "ar-LB"
	CallActionStartRecordingParamsTranscriptionLanguageArMa       CallActionStartRecordingParamsTranscriptionLanguage = "ar-MA"
	CallActionStartRecordingParamsTranscriptionLanguageArMr       CallActionStartRecordingParamsTranscriptionLanguage = "ar-MR"
	CallActionStartRecordingParamsTranscriptionLanguageArOm       CallActionStartRecordingParamsTranscriptionLanguage = "ar-OM"
	CallActionStartRecordingParamsTranscriptionLanguageArPs       CallActionStartRecordingParamsTranscriptionLanguage = "ar-PS"
	CallActionStartRecordingParamsTranscriptionLanguageArQa       CallActionStartRecordingParamsTranscriptionLanguage = "ar-QA"
	CallActionStartRecordingParamsTranscriptionLanguageArSa       CallActionStartRecordingParamsTranscriptionLanguage = "ar-SA"
	CallActionStartRecordingParamsTranscriptionLanguageArTn       CallActionStartRecordingParamsTranscriptionLanguage = "ar-TN"
	CallActionStartRecordingParamsTranscriptionLanguageArYe       CallActionStartRecordingParamsTranscriptionLanguage = "ar-YE"
	CallActionStartRecordingParamsTranscriptionLanguageAs         CallActionStartRecordingParamsTranscriptionLanguage = "as"
	CallActionStartRecordingParamsTranscriptionLanguageAutoDetect CallActionStartRecordingParamsTranscriptionLanguage = "auto_detect"
	CallActionStartRecordingParamsTranscriptionLanguageAz         CallActionStartRecordingParamsTranscriptionLanguage = "az"
	CallActionStartRecordingParamsTranscriptionLanguageAzAz       CallActionStartRecordingParamsTranscriptionLanguage = "az-AZ"
	CallActionStartRecordingParamsTranscriptionLanguageBa         CallActionStartRecordingParamsTranscriptionLanguage = "ba"
	CallActionStartRecordingParamsTranscriptionLanguageBe         CallActionStartRecordingParamsTranscriptionLanguage = "be"
	CallActionStartRecordingParamsTranscriptionLanguageBg         CallActionStartRecordingParamsTranscriptionLanguage = "bg"
	CallActionStartRecordingParamsTranscriptionLanguageBgBg       CallActionStartRecordingParamsTranscriptionLanguage = "bg-BG"
	CallActionStartRecordingParamsTranscriptionLanguageBn         CallActionStartRecordingParamsTranscriptionLanguage = "bn"
	CallActionStartRecordingParamsTranscriptionLanguageBnBd       CallActionStartRecordingParamsTranscriptionLanguage = "bn-BD"
	CallActionStartRecordingParamsTranscriptionLanguageBnIn       CallActionStartRecordingParamsTranscriptionLanguage = "bn-IN"
	CallActionStartRecordingParamsTranscriptionLanguageBo         CallActionStartRecordingParamsTranscriptionLanguage = "bo"
	CallActionStartRecordingParamsTranscriptionLanguageBr         CallActionStartRecordingParamsTranscriptionLanguage = "br"
	CallActionStartRecordingParamsTranscriptionLanguageBs         CallActionStartRecordingParamsTranscriptionLanguage = "bs"
	CallActionStartRecordingParamsTranscriptionLanguageBsBa       CallActionStartRecordingParamsTranscriptionLanguage = "bs-BA"
	CallActionStartRecordingParamsTranscriptionLanguageCa         CallActionStartRecordingParamsTranscriptionLanguage = "ca"
	CallActionStartRecordingParamsTranscriptionLanguageCaEs       CallActionStartRecordingParamsTranscriptionLanguage = "ca-ES"
	CallActionStartRecordingParamsTranscriptionLanguageCs         CallActionStartRecordingParamsTranscriptionLanguage = "cs"
	CallActionStartRecordingParamsTranscriptionLanguageCsCz       CallActionStartRecordingParamsTranscriptionLanguage = "cs-CZ"
	CallActionStartRecordingParamsTranscriptionLanguageCy         CallActionStartRecordingParamsTranscriptionLanguage = "cy"
	CallActionStartRecordingParamsTranscriptionLanguageDa         CallActionStartRecordingParamsTranscriptionLanguage = "da"
	CallActionStartRecordingParamsTranscriptionLanguageDaDk       CallActionStartRecordingParamsTranscriptionLanguage = "da-DK"
	CallActionStartRecordingParamsTranscriptionLanguageDe         CallActionStartRecordingParamsTranscriptionLanguage = "de"
	CallActionStartRecordingParamsTranscriptionLanguageDeAt       CallActionStartRecordingParamsTranscriptionLanguage = "de-AT"
	CallActionStartRecordingParamsTranscriptionLanguageDeCh       CallActionStartRecordingParamsTranscriptionLanguage = "de-CH"
	CallActionStartRecordingParamsTranscriptionLanguageDeDe       CallActionStartRecordingParamsTranscriptionLanguage = "de-DE"
	CallActionStartRecordingParamsTranscriptionLanguageEl         CallActionStartRecordingParamsTranscriptionLanguage = "el"
	CallActionStartRecordingParamsTranscriptionLanguageElGr       CallActionStartRecordingParamsTranscriptionLanguage = "el-GR"
	CallActionStartRecordingParamsTranscriptionLanguageEn         CallActionStartRecordingParamsTranscriptionLanguage = "en"
	CallActionStartRecordingParamsTranscriptionLanguageEnAu       CallActionStartRecordingParamsTranscriptionLanguage = "en-AU"
	CallActionStartRecordingParamsTranscriptionLanguageEnCa       CallActionStartRecordingParamsTranscriptionLanguage = "en-CA"
	CallActionStartRecordingParamsTranscriptionLanguageEnGB       CallActionStartRecordingParamsTranscriptionLanguage = "en-GB"
	CallActionStartRecordingParamsTranscriptionLanguageEnGh       CallActionStartRecordingParamsTranscriptionLanguage = "en-GH"
	CallActionStartRecordingParamsTranscriptionLanguageEnHk       CallActionStartRecordingParamsTranscriptionLanguage = "en-HK"
	CallActionStartRecordingParamsTranscriptionLanguageEnIe       CallActionStartRecordingParamsTranscriptionLanguage = "en-IE"
	CallActionStartRecordingParamsTranscriptionLanguageEnIn       CallActionStartRecordingParamsTranscriptionLanguage = "en-IN"
	CallActionStartRecordingParamsTranscriptionLanguageEnKe       CallActionStartRecordingParamsTranscriptionLanguage = "en-KE"
	CallActionStartRecordingParamsTranscriptionLanguageEnNg       CallActionStartRecordingParamsTranscriptionLanguage = "en-NG"
	CallActionStartRecordingParamsTranscriptionLanguageEnNz       CallActionStartRecordingParamsTranscriptionLanguage = "en-NZ"
	CallActionStartRecordingParamsTranscriptionLanguageEnPh       CallActionStartRecordingParamsTranscriptionLanguage = "en-PH"
	CallActionStartRecordingParamsTranscriptionLanguageEnPk       CallActionStartRecordingParamsTranscriptionLanguage = "en-PK"
	CallActionStartRecordingParamsTranscriptionLanguageEnSg       CallActionStartRecordingParamsTranscriptionLanguage = "en-SG"
	CallActionStartRecordingParamsTranscriptionLanguageEnTz       CallActionStartRecordingParamsTranscriptionLanguage = "en-TZ"
	CallActionStartRecordingParamsTranscriptionLanguageEnUs       CallActionStartRecordingParamsTranscriptionLanguage = "en-US"
	CallActionStartRecordingParamsTranscriptionLanguageEnZa       CallActionStartRecordingParamsTranscriptionLanguage = "en-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageEs         CallActionStartRecordingParamsTranscriptionLanguage = "es"
	CallActionStartRecordingParamsTranscriptionLanguageEs419      CallActionStartRecordingParamsTranscriptionLanguage = "es-419"
	CallActionStartRecordingParamsTranscriptionLanguageEsAr       CallActionStartRecordingParamsTranscriptionLanguage = "es-AR"
	CallActionStartRecordingParamsTranscriptionLanguageEsBo       CallActionStartRecordingParamsTranscriptionLanguage = "es-BO"
	CallActionStartRecordingParamsTranscriptionLanguageEsCl       CallActionStartRecordingParamsTranscriptionLanguage = "es-CL"
	CallActionStartRecordingParamsTranscriptionLanguageEsCo       CallActionStartRecordingParamsTranscriptionLanguage = "es-CO"
	CallActionStartRecordingParamsTranscriptionLanguageEsCr       CallActionStartRecordingParamsTranscriptionLanguage = "es-CR"
	CallActionStartRecordingParamsTranscriptionLanguageEsDo       CallActionStartRecordingParamsTranscriptionLanguage = "es-DO"
	CallActionStartRecordingParamsTranscriptionLanguageEsEc       CallActionStartRecordingParamsTranscriptionLanguage = "es-EC"
	CallActionStartRecordingParamsTranscriptionLanguageEsEs       CallActionStartRecordingParamsTranscriptionLanguage = "es-ES"
	CallActionStartRecordingParamsTranscriptionLanguageEsGt       CallActionStartRecordingParamsTranscriptionLanguage = "es-GT"
	CallActionStartRecordingParamsTranscriptionLanguageEsHn       CallActionStartRecordingParamsTranscriptionLanguage = "es-HN"
	CallActionStartRecordingParamsTranscriptionLanguageEsMx       CallActionStartRecordingParamsTranscriptionLanguage = "es-MX"
	CallActionStartRecordingParamsTranscriptionLanguageEsNi       CallActionStartRecordingParamsTranscriptionLanguage = "es-NI"
	CallActionStartRecordingParamsTranscriptionLanguageEsPa       CallActionStartRecordingParamsTranscriptionLanguage = "es-PA"
	CallActionStartRecordingParamsTranscriptionLanguageEsPe       CallActionStartRecordingParamsTranscriptionLanguage = "es-PE"
	CallActionStartRecordingParamsTranscriptionLanguageEsPr       CallActionStartRecordingParamsTranscriptionLanguage = "es-PR"
	CallActionStartRecordingParamsTranscriptionLanguageEsPy       CallActionStartRecordingParamsTranscriptionLanguage = "es-PY"
	CallActionStartRecordingParamsTranscriptionLanguageEsSv       CallActionStartRecordingParamsTranscriptionLanguage = "es-SV"
	CallActionStartRecordingParamsTranscriptionLanguageEsUs       CallActionStartRecordingParamsTranscriptionLanguage = "es-US"
	CallActionStartRecordingParamsTranscriptionLanguageEsUy       CallActionStartRecordingParamsTranscriptionLanguage = "es-UY"
	CallActionStartRecordingParamsTranscriptionLanguageEsVe       CallActionStartRecordingParamsTranscriptionLanguage = "es-VE"
	CallActionStartRecordingParamsTranscriptionLanguageEt         CallActionStartRecordingParamsTranscriptionLanguage = "et"
	CallActionStartRecordingParamsTranscriptionLanguageEtEe       CallActionStartRecordingParamsTranscriptionLanguage = "et-EE"
	CallActionStartRecordingParamsTranscriptionLanguageEu         CallActionStartRecordingParamsTranscriptionLanguage = "eu"
	CallActionStartRecordingParamsTranscriptionLanguageEuEs       CallActionStartRecordingParamsTranscriptionLanguage = "eu-ES"
	CallActionStartRecordingParamsTranscriptionLanguageFa         CallActionStartRecordingParamsTranscriptionLanguage = "fa"
	CallActionStartRecordingParamsTranscriptionLanguageFaIr       CallActionStartRecordingParamsTranscriptionLanguage = "fa-IR"
	CallActionStartRecordingParamsTranscriptionLanguageFi         CallActionStartRecordingParamsTranscriptionLanguage = "fi"
	CallActionStartRecordingParamsTranscriptionLanguageFiFi       CallActionStartRecordingParamsTranscriptionLanguage = "fi-FI"
	CallActionStartRecordingParamsTranscriptionLanguageFilPh      CallActionStartRecordingParamsTranscriptionLanguage = "fil-PH"
	CallActionStartRecordingParamsTranscriptionLanguageFo         CallActionStartRecordingParamsTranscriptionLanguage = "fo"
	CallActionStartRecordingParamsTranscriptionLanguageFr         CallActionStartRecordingParamsTranscriptionLanguage = "fr"
	CallActionStartRecordingParamsTranscriptionLanguageFrBe       CallActionStartRecordingParamsTranscriptionLanguage = "fr-BE"
	CallActionStartRecordingParamsTranscriptionLanguageFrCa       CallActionStartRecordingParamsTranscriptionLanguage = "fr-CA"
	CallActionStartRecordingParamsTranscriptionLanguageFrCh       CallActionStartRecordingParamsTranscriptionLanguage = "fr-CH"
	CallActionStartRecordingParamsTranscriptionLanguageFrFr       CallActionStartRecordingParamsTranscriptionLanguage = "fr-FR"
	CallActionStartRecordingParamsTranscriptionLanguageGl         CallActionStartRecordingParamsTranscriptionLanguage = "gl"
	CallActionStartRecordingParamsTranscriptionLanguageGlEs       CallActionStartRecordingParamsTranscriptionLanguage = "gl-ES"
	CallActionStartRecordingParamsTranscriptionLanguageGu         CallActionStartRecordingParamsTranscriptionLanguage = "gu"
	CallActionStartRecordingParamsTranscriptionLanguageGuIn       CallActionStartRecordingParamsTranscriptionLanguage = "gu-IN"
	CallActionStartRecordingParamsTranscriptionLanguageHa         CallActionStartRecordingParamsTranscriptionLanguage = "ha"
	CallActionStartRecordingParamsTranscriptionLanguageHaw        CallActionStartRecordingParamsTranscriptionLanguage = "haw"
	CallActionStartRecordingParamsTranscriptionLanguageHe         CallActionStartRecordingParamsTranscriptionLanguage = "he"
	CallActionStartRecordingParamsTranscriptionLanguageHi         CallActionStartRecordingParamsTranscriptionLanguage = "hi"
	CallActionStartRecordingParamsTranscriptionLanguageHiIn       CallActionStartRecordingParamsTranscriptionLanguage = "hi-IN"
	CallActionStartRecordingParamsTranscriptionLanguageHr         CallActionStartRecordingParamsTranscriptionLanguage = "hr"
	CallActionStartRecordingParamsTranscriptionLanguageHrHr       CallActionStartRecordingParamsTranscriptionLanguage = "hr-HR"
	CallActionStartRecordingParamsTranscriptionLanguageHt         CallActionStartRecordingParamsTranscriptionLanguage = "ht"
	CallActionStartRecordingParamsTranscriptionLanguageHu         CallActionStartRecordingParamsTranscriptionLanguage = "hu"
	CallActionStartRecordingParamsTranscriptionLanguageHuHu       CallActionStartRecordingParamsTranscriptionLanguage = "hu-HU"
	CallActionStartRecordingParamsTranscriptionLanguageHy         CallActionStartRecordingParamsTranscriptionLanguage = "hy"
	CallActionStartRecordingParamsTranscriptionLanguageHyAm       CallActionStartRecordingParamsTranscriptionLanguage = "hy-AM"
	CallActionStartRecordingParamsTranscriptionLanguageID         CallActionStartRecordingParamsTranscriptionLanguage = "id"
	CallActionStartRecordingParamsTranscriptionLanguageIDID       CallActionStartRecordingParamsTranscriptionLanguage = "id-ID"
	CallActionStartRecordingParamsTranscriptionLanguageIs         CallActionStartRecordingParamsTranscriptionLanguage = "is"
	CallActionStartRecordingParamsTranscriptionLanguageIsIs       CallActionStartRecordingParamsTranscriptionLanguage = "is-IS"
	CallActionStartRecordingParamsTranscriptionLanguageIt         CallActionStartRecordingParamsTranscriptionLanguage = "it"
	CallActionStartRecordingParamsTranscriptionLanguageItCh       CallActionStartRecordingParamsTranscriptionLanguage = "it-CH"
	CallActionStartRecordingParamsTranscriptionLanguageItIt       CallActionStartRecordingParamsTranscriptionLanguage = "it-IT"
	CallActionStartRecordingParamsTranscriptionLanguageIwIl       CallActionStartRecordingParamsTranscriptionLanguage = "iw-IL"
	CallActionStartRecordingParamsTranscriptionLanguageJa         CallActionStartRecordingParamsTranscriptionLanguage = "ja"
	CallActionStartRecordingParamsTranscriptionLanguageJaJp       CallActionStartRecordingParamsTranscriptionLanguage = "ja-JP"
	CallActionStartRecordingParamsTranscriptionLanguageJvID       CallActionStartRecordingParamsTranscriptionLanguage = "jv-ID"
	CallActionStartRecordingParamsTranscriptionLanguageJw         CallActionStartRecordingParamsTranscriptionLanguage = "jw"
	CallActionStartRecordingParamsTranscriptionLanguageKa         CallActionStartRecordingParamsTranscriptionLanguage = "ka"
	CallActionStartRecordingParamsTranscriptionLanguageKaGe       CallActionStartRecordingParamsTranscriptionLanguage = "ka-GE"
	CallActionStartRecordingParamsTranscriptionLanguageKk         CallActionStartRecordingParamsTranscriptionLanguage = "kk"
	CallActionStartRecordingParamsTranscriptionLanguageKkKz       CallActionStartRecordingParamsTranscriptionLanguage = "kk-KZ"
	CallActionStartRecordingParamsTranscriptionLanguageKm         CallActionStartRecordingParamsTranscriptionLanguage = "km"
	CallActionStartRecordingParamsTranscriptionLanguageKmKh       CallActionStartRecordingParamsTranscriptionLanguage = "km-KH"
	CallActionStartRecordingParamsTranscriptionLanguageKn         CallActionStartRecordingParamsTranscriptionLanguage = "kn"
	CallActionStartRecordingParamsTranscriptionLanguageKnIn       CallActionStartRecordingParamsTranscriptionLanguage = "kn-IN"
	CallActionStartRecordingParamsTranscriptionLanguageKo         CallActionStartRecordingParamsTranscriptionLanguage = "ko"
	CallActionStartRecordingParamsTranscriptionLanguageKoKr       CallActionStartRecordingParamsTranscriptionLanguage = "ko-KR"
	CallActionStartRecordingParamsTranscriptionLanguageLa         CallActionStartRecordingParamsTranscriptionLanguage = "la"
	CallActionStartRecordingParamsTranscriptionLanguageLb         CallActionStartRecordingParamsTranscriptionLanguage = "lb"
	CallActionStartRecordingParamsTranscriptionLanguageLn         CallActionStartRecordingParamsTranscriptionLanguage = "ln"
	CallActionStartRecordingParamsTranscriptionLanguageLo         CallActionStartRecordingParamsTranscriptionLanguage = "lo"
	CallActionStartRecordingParamsTranscriptionLanguageLoLa       CallActionStartRecordingParamsTranscriptionLanguage = "lo-LA"
	CallActionStartRecordingParamsTranscriptionLanguageLt         CallActionStartRecordingParamsTranscriptionLanguage = "lt"
	CallActionStartRecordingParamsTranscriptionLanguageLtLt       CallActionStartRecordingParamsTranscriptionLanguage = "lt-LT"
	CallActionStartRecordingParamsTranscriptionLanguageLv         CallActionStartRecordingParamsTranscriptionLanguage = "lv"
	CallActionStartRecordingParamsTranscriptionLanguageLvLv       CallActionStartRecordingParamsTranscriptionLanguage = "lv-LV"
	CallActionStartRecordingParamsTranscriptionLanguageMg         CallActionStartRecordingParamsTranscriptionLanguage = "mg"
	CallActionStartRecordingParamsTranscriptionLanguageMi         CallActionStartRecordingParamsTranscriptionLanguage = "mi"
	CallActionStartRecordingParamsTranscriptionLanguageMk         CallActionStartRecordingParamsTranscriptionLanguage = "mk"
	CallActionStartRecordingParamsTranscriptionLanguageMkMk       CallActionStartRecordingParamsTranscriptionLanguage = "mk-MK"
	CallActionStartRecordingParamsTranscriptionLanguageMl         CallActionStartRecordingParamsTranscriptionLanguage = "ml"
	CallActionStartRecordingParamsTranscriptionLanguageMlIn       CallActionStartRecordingParamsTranscriptionLanguage = "ml-IN"
	CallActionStartRecordingParamsTranscriptionLanguageMn         CallActionStartRecordingParamsTranscriptionLanguage = "mn"
	CallActionStartRecordingParamsTranscriptionLanguageMnMn       CallActionStartRecordingParamsTranscriptionLanguage = "mn-MN"
	CallActionStartRecordingParamsTranscriptionLanguageMr         CallActionStartRecordingParamsTranscriptionLanguage = "mr"
	CallActionStartRecordingParamsTranscriptionLanguageMrIn       CallActionStartRecordingParamsTranscriptionLanguage = "mr-IN"
	CallActionStartRecordingParamsTranscriptionLanguageMs         CallActionStartRecordingParamsTranscriptionLanguage = "ms"
	CallActionStartRecordingParamsTranscriptionLanguageMsMy       CallActionStartRecordingParamsTranscriptionLanguage = "ms-MY"
	CallActionStartRecordingParamsTranscriptionLanguageMt         CallActionStartRecordingParamsTranscriptionLanguage = "mt"
	CallActionStartRecordingParamsTranscriptionLanguageMy         CallActionStartRecordingParamsTranscriptionLanguage = "my"
	CallActionStartRecordingParamsTranscriptionLanguageMyMm       CallActionStartRecordingParamsTranscriptionLanguage = "my-MM"
	CallActionStartRecordingParamsTranscriptionLanguageNe         CallActionStartRecordingParamsTranscriptionLanguage = "ne"
	CallActionStartRecordingParamsTranscriptionLanguageNeNp       CallActionStartRecordingParamsTranscriptionLanguage = "ne-NP"
	CallActionStartRecordingParamsTranscriptionLanguageNl         CallActionStartRecordingParamsTranscriptionLanguage = "nl"
	CallActionStartRecordingParamsTranscriptionLanguageNlBe       CallActionStartRecordingParamsTranscriptionLanguage = "nl-BE"
	CallActionStartRecordingParamsTranscriptionLanguageNlNl       CallActionStartRecordingParamsTranscriptionLanguage = "nl-NL"
	CallActionStartRecordingParamsTranscriptionLanguageNn         CallActionStartRecordingParamsTranscriptionLanguage = "nn"
	CallActionStartRecordingParamsTranscriptionLanguageNo         CallActionStartRecordingParamsTranscriptionLanguage = "no"
	CallActionStartRecordingParamsTranscriptionLanguageNoNo       CallActionStartRecordingParamsTranscriptionLanguage = "no-NO"
	CallActionStartRecordingParamsTranscriptionLanguageOc         CallActionStartRecordingParamsTranscriptionLanguage = "oc"
	CallActionStartRecordingParamsTranscriptionLanguagePa         CallActionStartRecordingParamsTranscriptionLanguage = "pa"
	CallActionStartRecordingParamsTranscriptionLanguagePaGuruIn   CallActionStartRecordingParamsTranscriptionLanguage = "pa-Guru-IN"
	CallActionStartRecordingParamsTranscriptionLanguagePl         CallActionStartRecordingParamsTranscriptionLanguage = "pl"
	CallActionStartRecordingParamsTranscriptionLanguagePlPl       CallActionStartRecordingParamsTranscriptionLanguage = "pl-PL"
	CallActionStartRecordingParamsTranscriptionLanguagePs         CallActionStartRecordingParamsTranscriptionLanguage = "ps"
	CallActionStartRecordingParamsTranscriptionLanguagePt         CallActionStartRecordingParamsTranscriptionLanguage = "pt"
	CallActionStartRecordingParamsTranscriptionLanguagePtBr       CallActionStartRecordingParamsTranscriptionLanguage = "pt-BR"
	CallActionStartRecordingParamsTranscriptionLanguagePtPt       CallActionStartRecordingParamsTranscriptionLanguage = "pt-PT"
	CallActionStartRecordingParamsTranscriptionLanguageRo         CallActionStartRecordingParamsTranscriptionLanguage = "ro"
	CallActionStartRecordingParamsTranscriptionLanguageRoRo       CallActionStartRecordingParamsTranscriptionLanguage = "ro-RO"
	CallActionStartRecordingParamsTranscriptionLanguageRu         CallActionStartRecordingParamsTranscriptionLanguage = "ru"
	CallActionStartRecordingParamsTranscriptionLanguageRuRu       CallActionStartRecordingParamsTranscriptionLanguage = "ru-RU"
	CallActionStartRecordingParamsTranscriptionLanguageRwRw       CallActionStartRecordingParamsTranscriptionLanguage = "rw-RW"
	CallActionStartRecordingParamsTranscriptionLanguageSa         CallActionStartRecordingParamsTranscriptionLanguage = "sa"
	CallActionStartRecordingParamsTranscriptionLanguageSd         CallActionStartRecordingParamsTranscriptionLanguage = "sd"
	CallActionStartRecordingParamsTranscriptionLanguageSi         CallActionStartRecordingParamsTranscriptionLanguage = "si"
	CallActionStartRecordingParamsTranscriptionLanguageSiLk       CallActionStartRecordingParamsTranscriptionLanguage = "si-LK"
	CallActionStartRecordingParamsTranscriptionLanguageSk         CallActionStartRecordingParamsTranscriptionLanguage = "sk"
	CallActionStartRecordingParamsTranscriptionLanguageSkSk       CallActionStartRecordingParamsTranscriptionLanguage = "sk-SK"
	CallActionStartRecordingParamsTranscriptionLanguageSl         CallActionStartRecordingParamsTranscriptionLanguage = "sl"
	CallActionStartRecordingParamsTranscriptionLanguageSlSi       CallActionStartRecordingParamsTranscriptionLanguage = "sl-SI"
	CallActionStartRecordingParamsTranscriptionLanguageSn         CallActionStartRecordingParamsTranscriptionLanguage = "sn"
	CallActionStartRecordingParamsTranscriptionLanguageSo         CallActionStartRecordingParamsTranscriptionLanguage = "so"
	CallActionStartRecordingParamsTranscriptionLanguageSq         CallActionStartRecordingParamsTranscriptionLanguage = "sq"
	CallActionStartRecordingParamsTranscriptionLanguageSqAl       CallActionStartRecordingParamsTranscriptionLanguage = "sq-AL"
	CallActionStartRecordingParamsTranscriptionLanguageSr         CallActionStartRecordingParamsTranscriptionLanguage = "sr"
	CallActionStartRecordingParamsTranscriptionLanguageSrRs       CallActionStartRecordingParamsTranscriptionLanguage = "sr-RS"
	CallActionStartRecordingParamsTranscriptionLanguageSSLatnZa   CallActionStartRecordingParamsTranscriptionLanguage = "ss-latn-za"
	CallActionStartRecordingParamsTranscriptionLanguageStZa       CallActionStartRecordingParamsTranscriptionLanguage = "st-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageSu         CallActionStartRecordingParamsTranscriptionLanguage = "su"
	CallActionStartRecordingParamsTranscriptionLanguageSuID       CallActionStartRecordingParamsTranscriptionLanguage = "su-ID"
	CallActionStartRecordingParamsTranscriptionLanguageSv         CallActionStartRecordingParamsTranscriptionLanguage = "sv"
	CallActionStartRecordingParamsTranscriptionLanguageSvSe       CallActionStartRecordingParamsTranscriptionLanguage = "sv-SE"
	CallActionStartRecordingParamsTranscriptionLanguageSw         CallActionStartRecordingParamsTranscriptionLanguage = "sw"
	CallActionStartRecordingParamsTranscriptionLanguageSwKe       CallActionStartRecordingParamsTranscriptionLanguage = "sw-KE"
	CallActionStartRecordingParamsTranscriptionLanguageSwTz       CallActionStartRecordingParamsTranscriptionLanguage = "sw-TZ"
	CallActionStartRecordingParamsTranscriptionLanguageTa         CallActionStartRecordingParamsTranscriptionLanguage = "ta"
	CallActionStartRecordingParamsTranscriptionLanguageTaIn       CallActionStartRecordingParamsTranscriptionLanguage = "ta-IN"
	CallActionStartRecordingParamsTranscriptionLanguageTaLk       CallActionStartRecordingParamsTranscriptionLanguage = "ta-LK"
	CallActionStartRecordingParamsTranscriptionLanguageTaMy       CallActionStartRecordingParamsTranscriptionLanguage = "ta-MY"
	CallActionStartRecordingParamsTranscriptionLanguageTaSg       CallActionStartRecordingParamsTranscriptionLanguage = "ta-SG"
	CallActionStartRecordingParamsTranscriptionLanguageTe         CallActionStartRecordingParamsTranscriptionLanguage = "te"
	CallActionStartRecordingParamsTranscriptionLanguageTeIn       CallActionStartRecordingParamsTranscriptionLanguage = "te-IN"
	CallActionStartRecordingParamsTranscriptionLanguageTg         CallActionStartRecordingParamsTranscriptionLanguage = "tg"
	CallActionStartRecordingParamsTranscriptionLanguageTh         CallActionStartRecordingParamsTranscriptionLanguage = "th"
	CallActionStartRecordingParamsTranscriptionLanguageThTh       CallActionStartRecordingParamsTranscriptionLanguage = "th-TH"
	CallActionStartRecordingParamsTranscriptionLanguageTk         CallActionStartRecordingParamsTranscriptionLanguage = "tk"
	CallActionStartRecordingParamsTranscriptionLanguageTl         CallActionStartRecordingParamsTranscriptionLanguage = "tl"
	CallActionStartRecordingParamsTranscriptionLanguageTnLatnZa   CallActionStartRecordingParamsTranscriptionLanguage = "tn-latn-za"
	CallActionStartRecordingParamsTranscriptionLanguageTr         CallActionStartRecordingParamsTranscriptionLanguage = "tr"
	CallActionStartRecordingParamsTranscriptionLanguageTrTr       CallActionStartRecordingParamsTranscriptionLanguage = "tr-TR"
	CallActionStartRecordingParamsTranscriptionLanguageTsZa       CallActionStartRecordingParamsTranscriptionLanguage = "ts-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageTt         CallActionStartRecordingParamsTranscriptionLanguage = "tt"
	CallActionStartRecordingParamsTranscriptionLanguageUk         CallActionStartRecordingParamsTranscriptionLanguage = "uk"
	CallActionStartRecordingParamsTranscriptionLanguageUkUa       CallActionStartRecordingParamsTranscriptionLanguage = "uk-UA"
	CallActionStartRecordingParamsTranscriptionLanguageUr         CallActionStartRecordingParamsTranscriptionLanguage = "ur"
	CallActionStartRecordingParamsTranscriptionLanguageUrIn       CallActionStartRecordingParamsTranscriptionLanguage = "ur-IN"
	CallActionStartRecordingParamsTranscriptionLanguageUrPk       CallActionStartRecordingParamsTranscriptionLanguage = "ur-PK"
	CallActionStartRecordingParamsTranscriptionLanguageUz         CallActionStartRecordingParamsTranscriptionLanguage = "uz"
	CallActionStartRecordingParamsTranscriptionLanguageUzUz       CallActionStartRecordingParamsTranscriptionLanguage = "uz-UZ"
	CallActionStartRecordingParamsTranscriptionLanguageVeZa       CallActionStartRecordingParamsTranscriptionLanguage = "ve-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageVi         CallActionStartRecordingParamsTranscriptionLanguage = "vi"
	CallActionStartRecordingParamsTranscriptionLanguageViVn       CallActionStartRecordingParamsTranscriptionLanguage = "vi-VN"
	CallActionStartRecordingParamsTranscriptionLanguageXhZa       CallActionStartRecordingParamsTranscriptionLanguage = "xh-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageYi         CallActionStartRecordingParamsTranscriptionLanguage = "yi"
	CallActionStartRecordingParamsTranscriptionLanguageYo         CallActionStartRecordingParamsTranscriptionLanguage = "yo"
	CallActionStartRecordingParamsTranscriptionLanguageYueHantHk  CallActionStartRecordingParamsTranscriptionLanguage = "yue-Hant-HK"
	CallActionStartRecordingParamsTranscriptionLanguageZh         CallActionStartRecordingParamsTranscriptionLanguage = "zh"
	CallActionStartRecordingParamsTranscriptionLanguageZhTw       CallActionStartRecordingParamsTranscriptionLanguage = "zh-TW"
	CallActionStartRecordingParamsTranscriptionLanguageZuZa       CallActionStartRecordingParamsTranscriptionLanguage = "zu-ZA"
	CallActionStartRecordingParamsTranscriptionLanguageMulti      CallActionStartRecordingParamsTranscriptionLanguage = "multi"
)

// When set to `trim-silence`, silence will be removed from the beginning and end
// of the recording.
type CallActionStartRecordingParamsTrim string

const (
	CallActionStartRecordingParamsTrimTrimSilence CallActionStartRecordingParamsTrim = "trim-silence"
)

type CallActionStartSiprecParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Name of configured SIPREC connector to be used.
	ConnectorName param.Opt[string] `json:"connector_name,omitzero"`
	// Sets `Session-Expires` header to the INVITE. A reinvite is sent every half the
	// value set. Usefull for session keep alive. Minimum value is 90, set to 0 to
	// disable.
	SessionTimeoutSecs param.Opt[int64] `json:"session_timeout_secs,omitzero"`
	// When set, custom parameters will be added as metadata
	// (recording.session.ExtensionParameters). Otherwise, they’ll be added to sip
	// headers.
	//
	// Any of true, false.
	IncludeMetadataCustomHeaders bool `json:"include_metadata_custom_headers,omitzero"`
	// Controls whether to encrypt media sent to your SRS using SRTP and TLS. When set
	// you need to configure SRS port in your connector to 5061.
	//
	// Any of true, false.
	Secure bool `json:"secure,omitzero"`
	// Specifies SIP transport protocol.
	//
	// Any of "udp", "tcp", "tls".
	SipTransport CallActionStartSiprecParamsSipTransport `json:"sip_transport,omitzero"`
	// Specifies which track should be sent on siprec session.
	//
	// Any of "inbound_track", "outbound_track", "both_tracks".
	SiprecTrack CallActionStartSiprecParamsSiprecTrack `json:"siprec_track,omitzero"`
	paramObj
}

func (r CallActionStartSiprecParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartSiprecParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartSiprecParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Specifies SIP transport protocol.
type CallActionStartSiprecParamsSipTransport string

const (
	CallActionStartSiprecParamsSipTransportUdp CallActionStartSiprecParamsSipTransport = "udp"
	CallActionStartSiprecParamsSipTransportTcp CallActionStartSiprecParamsSipTransport = "tcp"
	CallActionStartSiprecParamsSipTransportTls CallActionStartSiprecParamsSipTransport = "tls"
)

// Specifies which track should be sent on siprec session.
type CallActionStartSiprecParamsSiprecTrack string

const (
	CallActionStartSiprecParamsSiprecTrackInboundTrack  CallActionStartSiprecParamsSiprecTrack = "inbound_track"
	CallActionStartSiprecParamsSiprecTrackOutboundTrack CallActionStartSiprecParamsSiprecTrack = "outbound_track"
	CallActionStartSiprecParamsSiprecTrackBothTracks    CallActionStartSiprecParamsSiprecTrack = "both_tracks"
)

type CallActionStartStreamingParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Enables Dialogflow for the current call. The default value is false.
	EnableDialogflow param.Opt[bool] `json:"enable_dialogflow,omitzero"`
	// Whether Telnyx reconnects to `stream_url` when the WebSocket connection drops
	// unexpectedly. A reconnect uses the same `stream_url`, including its query
	// string, and the same authentication token. Telnyx currently makes up to 4
	// connection attempts per disconnect, over several seconds. If the connection
	// can't be restored, Telnyx sends a `streaming.failed` webhook and the call
	// continues. When `false`, a disconnect ends the stream; if streaming had already
	// started, Telnyx sends `streaming.stopped` instead of `streaming.failed`. See
	// [Reconnects](https://developers.telnyx.com/docs/voice/programmable-voice/media-streaming#reconnects).
	EnableReconnect param.Opt[bool] `json:"enable_reconnect,omitzero"`
	// An authentication token to be sent as part of the WebSocket connection. Maximum
	// length is 4000 characters.
	StreamAuthToken param.Opt[string] `json:"stream_auth_token,omitzero"`
	// The destination WebSocket address where the stream is going to be delivered.
	StreamURL param.Opt[string] `json:"stream_url,omitzero"`
	// Custom parameters to be sent as part of the WebSocket connection.
	CustomParameters []CallActionStartStreamingParamsCustomParameter `json:"custom_parameters,omitzero"`
	DialogflowConfig DialogflowConfigParam                           `json:"dialogflow_config,omitzero"`
	// Indicates codec for bidirectional streaming RTP payloads. Used only with
	// stream_bidirectional_mode=rtp. Case sensitive.
	//
	// Any of "PCMU", "PCMA", "G722", "OPUS", "AMR-WB", "L16".
	StreamBidirectionalCodec StreamBidirectionalCodec `json:"stream_bidirectional_codec,omitzero"`
	// Configures method of bidirectional streaming (mp3, rtp).
	//
	// Any of "mp3", "rtp".
	StreamBidirectionalMode StreamBidirectionalMode `json:"stream_bidirectional_mode,omitzero"`
	// Audio sampling rate.
	//
	// Any of 8000, 16000, 22050, 24000, 48000.
	StreamBidirectionalSamplingRate int64 `json:"stream_bidirectional_sampling_rate,omitzero"`
	// Specifies which call legs should receive the bidirectional stream audio.
	//
	// Any of "both", "self", "opposite".
	StreamBidirectionalTargetLegs StreamBidirectionalTargetLegs `json:"stream_bidirectional_target_legs,omitzero"`
	// Specifies the codec to be used for the streamed audio. When set to 'default' or
	// when transcoding is not possible, the codec from the call will be used.
	//
	// Any of "PCMU", "PCMA", "G722", "OPUS", "AMR-WB", "L16", "default".
	StreamCodec StreamCodec `json:"stream_codec,omitzero"`
	// Specifies which track should be streamed.
	//
	// Any of "inbound_track", "outbound_track", "both_tracks".
	StreamTrack CallActionStartStreamingParamsStreamTrack `json:"stream_track,omitzero"`
	paramObj
}

func (r CallActionStartStreamingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartStreamingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartStreamingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStartStreamingParamsCustomParameter struct {
	// The name of the custom parameter.
	Name param.Opt[string] `json:"name,omitzero"`
	// The value of the custom parameter.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r CallActionStartStreamingParamsCustomParameter) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStartStreamingParamsCustomParameter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStartStreamingParamsCustomParameter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Specifies which track should be streamed.
type CallActionStartStreamingParamsStreamTrack string

const (
	CallActionStartStreamingParamsStreamTrackInboundTrack  CallActionStartStreamingParamsStreamTrack = "inbound_track"
	CallActionStartStreamingParamsStreamTrackOutboundTrack CallActionStartStreamingParamsStreamTrack = "outbound_track"
	CallActionStartStreamingParamsStreamTrackBothTracks    CallActionStartStreamingParamsStreamTrack = "both_tracks"
)

type CallActionStartTranscriptionParams struct {
	TranscriptionStartRequest TranscriptionStartRequestParam
	paramObj
}

func (r CallActionStartTranscriptionParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.TranscriptionStartRequest)
}
func (r *CallActionStartTranscriptionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopAIAssistantParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionStopAIAssistantParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopAIAssistantParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopAIAssistantParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopConversationRelayParams struct {
	// Use this field to add state to subsequent webhooks. It must be a valid Base-64
	// encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionStopConversationRelayParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopConversationRelayParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopConversationRelayParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopForkingParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Optionally specify a `stream_type`. This should match the `stream_type` that was
	// used in `fork_start` command to properly stop the fork.
	//
	// Any of "raw", "decrypted".
	StreamType CallActionStopForkingParamsStreamType `json:"stream_type,omitzero"`
	paramObj
}

func (r CallActionStopForkingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopForkingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopForkingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optionally specify a `stream_type`. This should match the `stream_type` that was
// used in `fork_start` command to properly stop the fork.
type CallActionStopForkingParamsStreamType string

const (
	CallActionStopForkingParamsStreamTypeRaw       CallActionStopForkingParamsStreamType = "raw"
	CallActionStopForkingParamsStreamTypeDecrypted CallActionStopForkingParamsStreamType = "decrypted"
)

type CallActionStopGatherParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionStopGatherParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopGatherParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopGatherParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopNoiseSuppressionParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionStopNoiseSuppressionParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopNoiseSuppressionParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopNoiseSuppressionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopPlaybackParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// When enabled, it stops the audio being played in the overlay queue.
	Overlay param.Opt[bool] `json:"overlay,omitzero"`
	// Use `current` to stop the current audio being played. Use `all` to stop the
	// current audio file being played and clear all audio files from the queue.
	Stop param.Opt[string] `json:"stop,omitzero"`
	paramObj
}

func (r CallActionStopPlaybackParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopPlaybackParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopPlaybackParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopRecordingParams struct {
	StopRecordingRequest StopRecordingRequestParam
	paramObj
}

func (r CallActionStopRecordingParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.StopRecordingRequest)
}
func (r *CallActionStopRecordingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopSiprecParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionStopSiprecParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopSiprecParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopSiprecParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopStreamingParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// Identifies the stream. If the `stream_id` is not provided the command stops all
	// streams associated with a given `call_control_id`.
	StreamID param.Opt[string] `json:"stream_id,omitzero" format:"uuid"`
	paramObj
}

func (r CallActionStopStreamingParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopStreamingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopStreamingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionStopTranscriptionParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	paramObj
}

func (r CallActionStopTranscriptionParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionStopTranscriptionParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionStopTranscriptionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallActionSwitchSupervisorRoleParams struct {
	// The supervisor role to switch to. 'barge' allows speaking to both parties,
	// 'whisper' allows speaking to caller only, 'monitor' allows listening only.
	//
	// Any of "barge", "whisper", "monitor".
	Role CallActionSwitchSupervisorRoleParamsRole `json:"role,omitzero" api:"required"`
	paramObj
}

func (r CallActionSwitchSupervisorRoleParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionSwitchSupervisorRoleParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionSwitchSupervisorRoleParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The supervisor role to switch to. 'barge' allows speaking to both parties,
// 'whisper' allows speaking to caller only, 'monitor' allows listening only.
type CallActionSwitchSupervisorRoleParamsRole string

const (
	CallActionSwitchSupervisorRoleParamsRoleBarge   CallActionSwitchSupervisorRoleParamsRole = "barge"
	CallActionSwitchSupervisorRoleParamsRoleWhisper CallActionSwitchSupervisorRoleParamsRole = "whisper"
	CallActionSwitchSupervisorRoleParamsRoleMonitor CallActionSwitchSupervisorRoleParamsRole = "monitor"
)

type CallActionTransferParams struct {
	// The DID or SIP URI to dial out to. For SIP URI destinations, append
	// `;secure=true` or `;secure=srtp` to enable SRTP media encryption for that
	// endpoint, or `;secure=dtls` to enable DTLS media encryption for that endpoint.
	// If `media_encryption` is set to `SRTP` or `DTLS`, it takes precedence over any
	// per-endpoint `secure` URI parameter. You may also append a comma followed by
	// DTMF digits (e.g. `+18004247767,200`) to play those digits as DTMF once the
	// transfer destination answers — equivalent to setting `send_digits_on_answer`
	// separately. If both are present, the explicit `send_digits_on_answer` parameter
	// takes precedence.
	To string `json:"to" api:"required"`
	// The URL of a file to be played back when the transfer destination answers before
	// bridging the call. The URL can point to either a WAV or MP3 file. media_name and
	// audio_url cannot be used together in one request.
	AudioURL param.Opt[string] `json:"audio_url,omitzero"`
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState param.Opt[string] `json:"client_state,omitzero"`
	// Use this field to avoid duplicate commands. Telnyx will ignore any command with
	// the same `command_id` for the same `call_control_id`.
	CommandID param.Opt[string] `json:"command_id,omitzero"`
	// The `to` number of an active inbound call, in +E164 format. Telnyx checks
	// whether there is currently an active inbound call where `to` matches this
	// `diversion` value and `from` matches the `from` number supplied for this
	// request. If such a call exists, the `from` number is treated as verified (since
	// it is already on an active inbound call to you) and can be used as the caller id
	// for this outbound call.
	Diversion param.Opt[string] `json:"diversion,omitzero"`
	// If set to false, early media will not be passed to the originating leg.
	EarlyMedia param.Opt[bool] `json:"early_media,omitzero"`
	// The `from` number to be used as the caller id presented to the destination (`to`
	// number). The number should be in +E164 format. This attribute will default to
	// the `to` number of the original call if omitted.
	From param.Opt[string] `json:"from,omitzero"`
	// The `from_display_name` string to be used as the caller id name (SIP From
	// Display Name) presented to the destination (`to` number). The string should have
	// a maximum of 128 characters, containing only letters, numbers, spaces, and
	// -\_~!.+ special characters. If ommited, the display name will be the same as the
	// number in the `from` field.
	FromDisplayName param.Opt[string] `json:"from_display_name,omitzero"`
	// The media_name of a file to be played back when the transfer destination answers
	// before bridging the call. The media_name must point to a file previously
	// uploaded to api.telnyx.com/v2/media by the same user/organization. The file must
	// either be a WAV or MP3 file.
	MediaName param.Opt[string] `json:"media_name,omitzero"`
	// The list of comma-separated codecs in order of preference to be used during the
	// call. The codecs supported are `G722`, `PCMU`, `PCMA`, `G729`, `OPUS`, `VP8`,
	// `H264`, `AMR-WB`.
	PreferredCodecs param.Opt[string] `json:"preferred_codecs,omitzero"`
	// The custom recording file name to be used instead of the default `call_leg_id`.
	// Telnyx will still add a Unix timestamp suffix.
	RecordCustomFileName param.Opt[string] `json:"record_custom_file_name,omitzero"`
	// Defines the maximum length for the recording in seconds when `record` is
	// specified. The minimum value is 0. The maximum value is 43200. The default value
	// is 0 (infinite).
	RecordMaxLength param.Opt[int64] `json:"record_max_length,omitzero"`
	// The number of seconds that Telnyx will wait for the recording to be stopped if
	// silence is detected when `record` is specified. The timer only starts when the
	// speech is detected. Please note that call transcription is used to detect
	// silence and the related charge will be applied. The minimum value is 0. The
	// default value is 0 (infinite).
	RecordTimeoutSecs param.Opt[int64] `json:"record_timeout_secs,omitzero"`
	// DTMF digits to send automatically after the transfer destination answers. Useful
	// for reaching an extension behind an IVR (e.g. `"200"` to dial extension 200 once
	// the called party picks up). Allowed characters: `0-9`, `A-D`, `w` (0.5s pause),
	// `W` (1s pause), `*`, `#`. Maximum 64 characters. When omitted, no automatic DTMF
	// is sent. May also be supplied inline by appending `,<digits>` to `to` (e.g.
	// `to=+18004247767,200`); if both forms are present, this explicit field takes
	// precedence.
	SendDigitsOnAnswer param.Opt[string] `json:"send_digits_on_answer,omitzero"`
	// SIP Authentication password used for SIP challenges.
	SipAuthPassword param.Opt[string] `json:"sip_auth_password,omitzero"`
	// SIP Authentication username used for SIP challenges.
	SipAuthUsername param.Opt[string] `json:"sip_auth_username,omitzero"`
	// Use this field to add state to every subsequent webhook for the new leg. It must
	// be a valid Base-64 encoded string.
	TargetLegClientState param.Opt[string] `json:"target_leg_client_state,omitzero"`
	// Sets the maximum duration of a Call Control Leg in seconds. If the time limit is
	// reached, the call will hangup and a `call.hangup` webhook with a `hangup_cause`
	// of `time_limit` will be sent. For example, by setting a time limit of 120
	// seconds, a Call Leg will be automatically terminated two minutes after being
	// answered. The default time limit is 14,400 seconds (4 hours). The maximum
	// allowed call length is 43,200 seconds (12 hours).
	TimeLimitSecs param.Opt[int64] `json:"time_limit_secs,omitzero"`
	// The number of seconds that Telnyx will wait for the call to be answered by the
	// destination to which it is being transferred. If the timeout is reached before
	// an answer is received, the call will hangup and a `call.hangup` webhook with a
	// `hangup_cause` of `timeout` will be sent. Minimum value is 5 seconds. Maximum
	// value is 600 seconds.
	TimeoutSecs param.Opt[int64] `json:"timeout_secs,omitzero"`
	// Use this field to override the URL for which Telnyx will send subsequent
	// webhooks to for this call.
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero"`
	// Enables Answering Machine Detection. When a call is answered, Telnyx runs
	// real-time detection to determine if it was picked up by a human or a machine and
	// sends an `call.machine.detection.ended` webhook with the analysis result. If
	// 'greeting_end' or 'detect_words' is used and a 'machine' is detected, you will
	// receive another 'call.machine.greeting.ended' webhook when the answering machine
	// greeting ends with a beep or silence. If `detect_beep` is used, you will only
	// receive 'call.machine.greeting.ended' if a beep is detected. If
	// `answering_machine_detection` is set to `premium_ios_call_screening_detection`,
	// Premium AMD runs with iOS Call Screening support: after an initial `machine`
	// result, Telnyx listens for the iOS call-screening prompt to end or for an Apple
	// Call Screening tone, sends `call.machine.premium.greeting.ended` with
	// `result=prompt_ended` or `call.machine.premium.call_screening.detected` with
	// `result=screening` respectively. When the Apple Call Screening tone is detected,
	// Premium AMD is restarted on the screened call and a
	// `call.machine.premium.detection.ended` webhook with the post-screening
	// classification follows.
	//
	// Any of "premium", "premium_ios_call_screening_detection", "detect",
	// "detect_beep", "detect_words", "greeting_end", "disabled".
	AnsweringMachineDetection CallActionTransferParamsAnsweringMachineDetection `json:"answering_machine_detection,omitzero"`
	// Optional configuration parameters to modify 'answering_machine_detection'
	// performance. Only `total_analysis_time_millis` and `greeting_duration_millis`
	// parameters are applicable when `premium` is selected as
	// answering_machine_detection. `prompt_end_timeout_millis` is additionally
	// applicable when `premium_ios_call_screening_detection` is selected.
	AnsweringMachineDetectionConfig CallActionTransferParamsAnsweringMachineDetectionConfig `json:"answering_machine_detection_config,omitzero"`
	// Custom headers to be added to the SIP INVITE.
	CustomHeaders []CustomSipHeaderParam `json:"custom_headers,omitzero"`
	// Defines whether media should be encrypted on the new call leg. For SIP URI
	// destinations, media encryption can also be requested per endpoint with the
	// `secure` URI parameter: `;secure=true` or `;secure=srtp` enables SRTP, and
	// `;secure=dtls` enables DTLS. This parameter, when set to `SRTP` or `DTLS`, takes
	// precedence over the per-endpoint `secure` value.
	//
	// Any of "disabled", "SRTP", "DTLS".
	MediaEncryption CallActionTransferParamsMediaEncryption `json:"media_encryption,omitzero"`
	// When enabled, DTMF tones are not passed to the call participant. The webhooks
	// containing the DTMF information will be sent.
	//
	// Any of "none", "both", "self", "opposite".
	MuteDtmf CallActionTransferParamsMuteDtmf `json:"mute_dtmf,omitzero"`
	// Specifies behavior after the bridge ends (i.e. the opposite leg either hangs up
	// or is transferred). If supplied with the value `self`, the current leg will be
	// parked after unbridge. If not set, the default behavior is to hang up the leg.
	//
	// Any of "self".
	ParkAfterUnbridge CallActionTransferParamsParkAfterUnbridge `json:"park_after_unbridge,omitzero"`
	// Indicates the privacy level to be used for the call. When set to `id`, caller ID
	// information (name and number) will be hidden from the called party. When set to
	// `none` or omitted, caller ID will be shown normally.
	//
	// Any of "id", "none".
	Privacy CallActionTransferParamsPrivacy `json:"privacy,omitzero"`
	// Start recording automatically after an event. Disabled by default.
	//
	// Any of "record-from-answer".
	Record CallActionTransferParamsRecord `json:"record,omitzero"`
	// Defines which channel should be recorded ('single' or 'dual') when `record` is
	// specified.
	//
	// Any of "single", "dual".
	RecordChannels CallActionTransferParamsRecordChannels `json:"record_channels,omitzero"`
	// Defines the format of the recording ('wav' or 'mp3') when `record` is specified.
	//
	// Any of "wav", "mp3".
	RecordFormat CallActionTransferParamsRecordFormat `json:"record_format,omitzero"`
	// Applies to the recording started with `record`. Silences spoken details of the
	// given kinds in the recording: `pci` (card number, expiry date, security code),
	// `pii` (personal details such as names, phone numbers, addresses and other
	// identifying numbers) and `phi` (health details such as medications, doses and
	// conditions). Redaction works on English speech only. Redacted recordings are
	// charged at the Deepgram speech-to-text rate.
	//
	// Any of "pci", "pii", "phi".
	RecordRedaction []string `json:"record_redaction,omitzero"`
	// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
	// If only single track is specified (`inbound`, `outbound`), `channels`
	// configuration is ignored and it will be recorded as mono (single channel).
	//
	// Any of "both", "inbound", "outbound".
	RecordTrack CallActionTransferParamsRecordTrack `json:"record_track,omitzero"`
	// When set to `trim-silence`, silence will be removed from the beginning and end
	// of the recording.
	//
	// Any of "trim-silence".
	RecordTrim CallActionTransferParamsRecordTrim `json:"record_trim,omitzero"`
	// SIP headers to be added to the SIP INVITE. Currently only User-to-User header is
	// supported.
	SipHeaders []SipHeaderParam `json:"sip_headers,omitzero"`
	// Defines the SIP region to be used for the call.
	//
	// Any of "US", "Europe", "Canada", "Australia", "Middle East".
	SipRegion CallActionTransferParamsSipRegion `json:"sip_region,omitzero"`
	// Defines SIP transport protocol to be used on the call.
	//
	// Any of "UDP", "TCP", "TLS".
	SipTransportProtocol CallActionTransferParamsSipTransportProtocol `json:"sip_transport_protocol,omitzero"`
	// Use this field to modify sound effects, for example adjust the pitch.
	SoundModifications SoundModificationsParam `json:"sound_modifications,omitzero"`
	// A map of event types to retry policies. Each retry policy contains an array of
	// `retries_ms` specifying the delays between retry attempts in milliseconds.
	// Maximum 5 retries, total delay cannot exceed 60 seconds.
	WebhookRetriesPolicies map[string]CallActionTransferParamsWebhookRetriesPolicies `json:"webhook_retries_policies,omitzero"`
	// HTTP request type used for `webhook_url`.
	//
	// Any of "POST", "GET".
	WebhookURLMethod CallActionTransferParamsWebhookURLMethod `json:"webhook_url_method,omitzero"`
	// A map of event types to arrays of webhook URLs. When an event of the specified
	// type occurs, the webhook URLs associated with that event type will be called
	// instead of `webhook_url`. Events not mapped here will use the default
	// `webhook_url`.
	WebhookURLs map[string][]string `json:"webhook_urls,omitzero" format:"uri"`
	// HTTP request method to invoke `webhook_urls`.
	//
	// Any of "POST", "GET".
	WebhookURLsMethod CallActionTransferParamsWebhookURLsMethod `json:"webhook_urls_method,omitzero"`
	paramObj
}

func (r CallActionTransferParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionTransferParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionTransferParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Enables Answering Machine Detection. When a call is answered, Telnyx runs
// real-time detection to determine if it was picked up by a human or a machine and
// sends an `call.machine.detection.ended` webhook with the analysis result. If
// 'greeting_end' or 'detect_words' is used and a 'machine' is detected, you will
// receive another 'call.machine.greeting.ended' webhook when the answering machine
// greeting ends with a beep or silence. If `detect_beep` is used, you will only
// receive 'call.machine.greeting.ended' if a beep is detected. If
// `answering_machine_detection` is set to `premium_ios_call_screening_detection`,
// Premium AMD runs with iOS Call Screening support: after an initial `machine`
// result, Telnyx listens for the iOS call-screening prompt to end or for an Apple
// Call Screening tone, sends `call.machine.premium.greeting.ended` with
// `result=prompt_ended` or `call.machine.premium.call_screening.detected` with
// `result=screening` respectively. When the Apple Call Screening tone is detected,
// Premium AMD is restarted on the screened call and a
// `call.machine.premium.detection.ended` webhook with the post-screening
// classification follows.
type CallActionTransferParamsAnsweringMachineDetection string

const (
	CallActionTransferParamsAnsweringMachineDetectionPremium                          CallActionTransferParamsAnsweringMachineDetection = "premium"
	CallActionTransferParamsAnsweringMachineDetectionPremiumIosCallScreeningDetection CallActionTransferParamsAnsweringMachineDetection = "premium_ios_call_screening_detection"
	CallActionTransferParamsAnsweringMachineDetectionDetect                           CallActionTransferParamsAnsweringMachineDetection = "detect"
	CallActionTransferParamsAnsweringMachineDetectionDetectBeep                       CallActionTransferParamsAnsweringMachineDetection = "detect_beep"
	CallActionTransferParamsAnsweringMachineDetectionDetectWords                      CallActionTransferParamsAnsweringMachineDetection = "detect_words"
	CallActionTransferParamsAnsweringMachineDetectionGreetingEnd                      CallActionTransferParamsAnsweringMachineDetection = "greeting_end"
	CallActionTransferParamsAnsweringMachineDetectionDisabled                         CallActionTransferParamsAnsweringMachineDetection = "disabled"
)

// Optional configuration parameters to modify 'answering_machine_detection'
// performance. Only `total_analysis_time_millis` and `greeting_duration_millis`
// parameters are applicable when `premium` is selected as
// answering_machine_detection. `prompt_end_timeout_millis` is additionally
// applicable when `premium_ios_call_screening_detection` is selected.
type CallActionTransferParamsAnsweringMachineDetectionConfig struct {
	// Silence duration threshold after a greeting message or voice for it be
	// considered human.
	AfterGreetingSilenceMillis param.Opt[int64] `json:"after_greeting_silence_millis,omitzero"`
	// Highest frequency, in Hz, that a tone can reach and still be treated as a beep.
	// Only used when beep detection is active.
	BeepMaxFrequencyHz param.Opt[int64] `json:"beep_max_frequency_hz,omitzero"`
	// Lowest frequency, in Hz, that a tone must reach to be treated as a beep. Raising
	// it above 480 excludes North American ringback (440 + 480 Hz), which can
	// otherwise be reported as a beep when the `freq_only` profile is in use. Only
	// used when beep detection is active.
	BeepMinFrequencyHz param.Opt[int64] `json:"beep_min_frequency_hz,omitzero"`
	// Shortest tone, in milliseconds, that can be treated as a beep. Raising it
	// rejects brief tones such as call-progress blips. Only used when beep detection
	// is active.
	BeepMinToneDurationMillis param.Opt[int64] `json:"beep_min_tone_duration_millis,omitzero"`
	// When enabled, a candidate beep must pass an additional spectral check before it
	// is reported. Only used when beep detection is active.
	BeepSpectralConfirmation param.Opt[bool] `json:"beep_spectral_confirmation,omitzero"`
	// Minimum spectral purity, from 0 to 1, for a tone to be treated as a beep.
	// Raising it rejects mixed tones such as ringback, which combines two frequencies.
	// Only used when beep detection is active.
	BeepSpectralMinPurity param.Opt[float64] `json:"beep_spectral_min_purity,omitzero"`
	// When enabled, the fax CNG tone is rejected rather than reported as a beep. Only
	// used when beep detection is active.
	BeepSpectralRejectFaxCng param.Opt[bool] `json:"beep_spectral_reject_fax_cng,omitzero"`
	// Length of the spectral confirmation window, in milliseconds. Only used when beep
	// detection is active.
	BeepSpectralWindowMillis param.Opt[int64] `json:"beep_spectral_window_millis,omitzero"`
	// Maximum threshold for silence between words.
	BetweenWordsSilenceMillis param.Opt[int64] `json:"between_words_silence_millis,omitzero"`
	// Maximum threshold of a human greeting. If greeting longer than this value,
	// considered machine.
	GreetingDurationMillis param.Opt[int64] `json:"greeting_duration_millis,omitzero"`
	// If machine already detected, maximum threshold for silence between words. If
	// exceeded, the greeting is considered ended.
	GreetingSilenceDurationMillis param.Opt[int64] `json:"greeting_silence_duration_millis,omitzero"`
	// If machine already detected, maximum timeout threshold to determine the end of
	// the machine greeting.
	GreetingTotalAnalysisTimeMillis param.Opt[int64] `json:"greeting_total_analysis_time_millis,omitzero"`
	// If initial silence duration is greater than this value, consider it a machine.
	InitialSilenceMillis param.Opt[int64] `json:"initial_silence_millis,omitzero"`
	// If number of detected words is greater than this value, consder it a machine.
	MaximumNumberOfWords param.Opt[int64] `json:"maximum_number_of_words,omitzero"`
	// If a single word lasts longer than this threshold, consider it a machine.
	MaximumWordLengthMillis param.Opt[int64] `json:"maximum_word_length_millis,omitzero"`
	// Maximum time Telnyx waits, in milliseconds, for the iOS call-screening prompt to
	// end after Premium AMD initially detects a `machine`. Used when
	// `answering_machine_detection` is `premium_ios_call_screening_detection`.
	// Defaults to 30000 milliseconds.
	PromptEndTimeoutMillis param.Opt[int64] `json:"prompt_end_timeout_millis,omitzero"`
	// Minimum noise threshold for any analysis.
	SilenceThreshold param.Opt[int64] `json:"silence_threshold,omitzero"`
	// Maximum timeout threshold for overall detection.
	TotalAnalysisTimeMillis param.Opt[int64] `json:"total_analysis_time_millis,omitzero"`
	// Selects which detectors must validate a beep. `both` requires the amplitude and
	// frequency detectors to agree. `freq_only` uses the frequency detector alone, for
	// beeps whose volume is too unsteady for the default profile.
	//
	// Any of "both", "freq_only".
	BeepDetectionProfile string `json:"beep_detection_profile,omitzero"`
	paramObj
}

func (r CallActionTransferParamsAnsweringMachineDetectionConfig) MarshalJSON() (data []byte, err error) {
	type shadow CallActionTransferParamsAnsweringMachineDetectionConfig
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionTransferParamsAnsweringMachineDetectionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[CallActionTransferParamsAnsweringMachineDetectionConfig](
		"beep_detection_profile", "both", "freq_only",
	)
}

// Defines whether media should be encrypted on the new call leg. For SIP URI
// destinations, media encryption can also be requested per endpoint with the
// `secure` URI parameter: `;secure=true` or `;secure=srtp` enables SRTP, and
// `;secure=dtls` enables DTLS. This parameter, when set to `SRTP` or `DTLS`, takes
// precedence over the per-endpoint `secure` value.
type CallActionTransferParamsMediaEncryption string

const (
	CallActionTransferParamsMediaEncryptionDisabled CallActionTransferParamsMediaEncryption = "disabled"
	CallActionTransferParamsMediaEncryptionSrtp     CallActionTransferParamsMediaEncryption = "SRTP"
	CallActionTransferParamsMediaEncryptionDtls     CallActionTransferParamsMediaEncryption = "DTLS"
)

// When enabled, DTMF tones are not passed to the call participant. The webhooks
// containing the DTMF information will be sent.
type CallActionTransferParamsMuteDtmf string

const (
	CallActionTransferParamsMuteDtmfNone     CallActionTransferParamsMuteDtmf = "none"
	CallActionTransferParamsMuteDtmfBoth     CallActionTransferParamsMuteDtmf = "both"
	CallActionTransferParamsMuteDtmfSelf     CallActionTransferParamsMuteDtmf = "self"
	CallActionTransferParamsMuteDtmfOpposite CallActionTransferParamsMuteDtmf = "opposite"
)

// Specifies behavior after the bridge ends (i.e. the opposite leg either hangs up
// or is transferred). If supplied with the value `self`, the current leg will be
// parked after unbridge. If not set, the default behavior is to hang up the leg.
type CallActionTransferParamsParkAfterUnbridge string

const (
	CallActionTransferParamsParkAfterUnbridgeSelf CallActionTransferParamsParkAfterUnbridge = "self"
)

// Indicates the privacy level to be used for the call. When set to `id`, caller ID
// information (name and number) will be hidden from the called party. When set to
// `none` or omitted, caller ID will be shown normally.
type CallActionTransferParamsPrivacy string

const (
	CallActionTransferParamsPrivacyID   CallActionTransferParamsPrivacy = "id"
	CallActionTransferParamsPrivacyNone CallActionTransferParamsPrivacy = "none"
)

// Start recording automatically after an event. Disabled by default.
type CallActionTransferParamsRecord string

const (
	CallActionTransferParamsRecordRecordFromAnswer CallActionTransferParamsRecord = "record-from-answer"
)

// Defines which channel should be recorded ('single' or 'dual') when `record` is
// specified.
type CallActionTransferParamsRecordChannels string

const (
	CallActionTransferParamsRecordChannelsSingle CallActionTransferParamsRecordChannels = "single"
	CallActionTransferParamsRecordChannelsDual   CallActionTransferParamsRecordChannels = "dual"
)

// Defines the format of the recording ('wav' or 'mp3') when `record` is specified.
type CallActionTransferParamsRecordFormat string

const (
	CallActionTransferParamsRecordFormatWav CallActionTransferParamsRecordFormat = "wav"
	CallActionTransferParamsRecordFormatMP3 CallActionTransferParamsRecordFormat = "mp3"
)

// The audio track to be recorded. Can be either `both`, `inbound` or `outbound`.
// If only single track is specified (`inbound`, `outbound`), `channels`
// configuration is ignored and it will be recorded as mono (single channel).
type CallActionTransferParamsRecordTrack string

const (
	CallActionTransferParamsRecordTrackBoth     CallActionTransferParamsRecordTrack = "both"
	CallActionTransferParamsRecordTrackInbound  CallActionTransferParamsRecordTrack = "inbound"
	CallActionTransferParamsRecordTrackOutbound CallActionTransferParamsRecordTrack = "outbound"
)

// When set to `trim-silence`, silence will be removed from the beginning and end
// of the recording.
type CallActionTransferParamsRecordTrim string

const (
	CallActionTransferParamsRecordTrimTrimSilence CallActionTransferParamsRecordTrim = "trim-silence"
)

// Defines the SIP region to be used for the call.
type CallActionTransferParamsSipRegion string

const (
	CallActionTransferParamsSipRegionUs         CallActionTransferParamsSipRegion = "US"
	CallActionTransferParamsSipRegionEurope     CallActionTransferParamsSipRegion = "Europe"
	CallActionTransferParamsSipRegionCanada     CallActionTransferParamsSipRegion = "Canada"
	CallActionTransferParamsSipRegionAustralia  CallActionTransferParamsSipRegion = "Australia"
	CallActionTransferParamsSipRegionMiddleEast CallActionTransferParamsSipRegion = "Middle East"
)

// Defines SIP transport protocol to be used on the call.
type CallActionTransferParamsSipTransportProtocol string

const (
	CallActionTransferParamsSipTransportProtocolUdp CallActionTransferParamsSipTransportProtocol = "UDP"
	CallActionTransferParamsSipTransportProtocolTcp CallActionTransferParamsSipTransportProtocol = "TCP"
	CallActionTransferParamsSipTransportProtocolTls CallActionTransferParamsSipTransportProtocol = "TLS"
)

type CallActionTransferParamsWebhookRetriesPolicies struct {
	// Array of delays in milliseconds between retry attempts. Total sum cannot exceed
	// 60000ms.
	RetriesMs []int64 `json:"retries_ms,omitzero"`
	paramObj
}

func (r CallActionTransferParamsWebhookRetriesPolicies) MarshalJSON() (data []byte, err error) {
	type shadow CallActionTransferParamsWebhookRetriesPolicies
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionTransferParamsWebhookRetriesPolicies) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HTTP request type used for `webhook_url`.
type CallActionTransferParamsWebhookURLMethod string

const (
	CallActionTransferParamsWebhookURLMethodPost CallActionTransferParamsWebhookURLMethod = "POST"
	CallActionTransferParamsWebhookURLMethodGet  CallActionTransferParamsWebhookURLMethod = "GET"
)

// HTTP request method to invoke `webhook_urls`.
type CallActionTransferParamsWebhookURLsMethod string

const (
	CallActionTransferParamsWebhookURLsMethodPost CallActionTransferParamsWebhookURLsMethod = "POST"
	CallActionTransferParamsWebhookURLsMethodGet  CallActionTransferParamsWebhookURLsMethod = "GET"
)

type CallActionUpdateClientStateParams struct {
	// Use this field to add state to every subsequent webhook. It must be a valid
	// Base-64 encoded string.
	ClientState string `json:"client_state" api:"required"`
	paramObj
}

func (r CallActionUpdateClientStateParams) MarshalJSON() (data []byte, err error) {
	type shadow CallActionUpdateClientStateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CallActionUpdateClientStateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
