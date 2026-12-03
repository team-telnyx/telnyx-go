// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// MessageService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessageService] method instead.
type MessageService struct {
	Options []option.RequestOption
	// Send RCS messages
	Rcs MessageRcService
}

// NewMessageService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMessageService(opts ...option.RequestOption) (r MessageService) {
	r = MessageService{}
	r.Options = opts
	r.Rcs = NewMessageRcService(opts...)
	return
}

// Note: This API endpoint can only retrieve messages that are no older than 10
// days since their creation. If you require messages older than this, please
// generate an
// [MDR report.](https://developers.telnyx.com/api-reference/mdr-usage-reports/create-mdr-usage-report)
func (r *MessageService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *MessageGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Cancel a scheduled message that has not yet been sent. Only messages with
// `status=scheduled` and `send_at` more than a minute from now can be cancelled.
func (r *MessageService) CancelScheduled(ctx context.Context, id string, opts ...option.RequestOption) (res *MessageCancelScheduledResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Retrieve all messages in a group MMS conversation by the group message ID.
func (r *MessageService) GetGroupMessages(ctx context.Context, messageID string, opts ...option.RequestOption) (res *MessageGetGroupMessagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/group/%s", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Send a message with a Phone Number, Alphanumeric Sender ID, Short Code or Number
// Pool.
//
// This endpoint allows you to send a message with any messaging resource. Current
// messaging resources include: long-code, short-code, number-pool, and
// alphanumeric-sender-id.
func (r *MessageService) Send(ctx context.Context, params MessageSendParams, opts ...option.RequestOption) (res *MessageSendResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Queues an MMS addressed to multiple recipients as a group conversation. Delivery
// events are reported asynchronously through messaging webhooks.
func (r *MessageService) SendGroupMms(ctx context.Context, params MessageSendGroupMmsParams, opts ...option.RequestOption) (res *MessageSendGroupMmsResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages/group_mms"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Queues an outbound SMS or MMS using a long-code sender. Delivery progress and
// final disposition are reported asynchronously through messaging webhooks.
func (r *MessageService) SendLongCode(ctx context.Context, params MessageSendLongCodeParams, opts ...option.RequestOption) (res *MessageSendLongCodeResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages/long_code"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Queues an outbound message using a number pool. Telnyx selects an eligible
// sender from the pool according to its messaging profile configuration.
func (r *MessageService) SendNumberPool(ctx context.Context, params MessageSendNumberPoolParams, opts ...option.RequestOption) (res *MessageSendNumberPoolResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages/number_pool"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Queues an outbound SMS or MMS using a short-code sender. Delivery progress and
// final disposition are reported asynchronously through messaging webhooks.
func (r *MessageService) SendShortCode(ctx context.Context, params MessageSendShortCodeParams, opts ...option.RequestOption) (res *MessageSendShortCodeResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages/short_code"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Send an SMS message using an alphanumeric sender ID. This is SMS only.
func (r *MessageService) SendWithAlphanumericSender(ctx context.Context, params MessageSendWithAlphanumericSenderParams, opts ...option.RequestOption) (res *MessageSendWithAlphanumericSenderResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages/alphanumeric_sender_id"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Sends a WhatsApp message using a Telnyx WhatsApp-enabled number. The message
// body, interactive elements, media, location, and reaction content are specified
// in the `whatsapp_message` field. Delivery progress and final disposition are
// reported asynchronously through messaging webhooks.
func (r *MessageService) Whatsapp(ctx context.Context, params MessageWhatsappParams, opts ...option.RequestOption) (res *MessageWhatsappResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "messages/whatsapp"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type MessagingError0b38e7044b struct {
	Code   string                         `json:"code" api:"required"`
	Title  string                         `json:"title" api:"required"`
	Detail string                         `json:"detail"`
	Meta   map[string]any                 `json:"meta"`
	Source MessagingError0b38e7044bSource `json:"source"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Title       respjson.Field
		Detail      respjson.Field
		Meta        respjson.Field
		Source      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingError0b38e7044b) RawJSON() string { return r.JSON.raw }
func (r *MessagingError0b38e7044b) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingError0b38e7044bSource struct {
	// Indicates which query parameter caused the error.
	Parameter string `json:"parameter"`
	// JSON pointer (RFC6901) to the offending entity.
	Pointer string `json:"pointer" format:"json-pointer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Parameter   respjson.Field
		Pointer     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingError0b38e7044bSource) RawJSON() string { return r.JSON.raw }
func (r *MessagingError0b38e7044bSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayload struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// Automatic response type triggered by an inbound opt-in, opt-out, or help
	// keyword. Examples include START, STOP, and HELP.
	AutoresponseType string `json:"autoresponse_type"`
	// Message body for RCS and WhatsApp. RCS messages contain text, user_file,
	// location, or suggestion_response. For WhatsApp edits and revocations, inspect
	// type and the corresponding edit or revoke object.
	Body MessagingInboundMessagePayloadBody `json:"body"`
	Cc   []MessagingInboundMessagePayloadCc `json:"cc"`
	// Not used for inbound messages.
	CompletedAt time.Time                          `json:"completed_at" api:"nullable" format:"date-time"`
	Cost        MessagingInboundMessagePayloadCost `json:"cost" api:"nullable"`
	// Detailed breakdown of the message cost components.
	CostBreakdown MessagingInboundMessagePayloadCostBreakdown `json:"cost_breakdown" api:"nullable"`
	// The direction of the message. Inbound messages are sent to you whereas outbound
	// messages are sent from you.
	//
	// Any of "inbound".
	Direction MessagingInboundMessagePayloadDirection `json:"direction"`
	// Encoding scheme used for the message body.
	Encoding string `json:"encoding"`
	// These errors may point at addressees when referring to unsuccessful/unconfirmed
	// delivery statuses.
	Errors []MessagingError0b38e7044b            `json:"errors"`
	From   MessagingInboundMessagePayloadFrom    `json:"from"`
	Media  []MessagingInboundMessagePayloadMedia `json:"media"`
	// Unique identifier for a messaging profile.
	MessagingProfileID string `json:"messaging_profile_id"`
	// The number of characters in the message text
	NumChars int64 `json:"num_chars"`
	// Unique identifier for a messaging profile.
	OrganizationID string `json:"organization_id"`
	// Number of parts into which the message's body must be split.
	Parts int64 `json:"parts"`
	// ISO 8601 formatted date indicating when the message request was received.
	ReceivedAt time.Time `json:"received_at" format:"date-time"`
	// Identifies the type of the resource.
	//
	// Any of "message".
	RecordType MessagingInboundMessagePayloadRecordType `json:"record_type"`
	// Not used for inbound messages.
	SentAt time.Time `json:"sent_at" api:"nullable" format:"date-time"`
	// Message subject.
	Subject string `json:"subject" api:"nullable"`
	// Tags associated with the resource.
	Tags []string `json:"tags"`
	// Indicates whether the TCR campaign is billable.
	TcrCampaignBillable bool `json:"tcr_campaign_billable"`
	// The Campaign Registry (TCR) campaign ID associated with the message.
	TcrCampaignID string `json:"tcr_campaign_id" api:"nullable"`
	// The registration status of the TCR campaign.
	TcrCampaignRegistered string `json:"tcr_campaign_registered" api:"nullable"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text string `json:"text"`
	// Receiving address. SMS, MMS and RCS webhooks use an array of recipients. RCS
	// recipients are identified by agent_id and agent_name. WhatsApp webhooks use one
	// E.164 phone number.
	To MessagingInboundMessagePayloadToUnion `json:"to"`
	// The messaging channel used for the message.
	//
	// Any of "SMS", "MMS", "WHATSAPP", "RCS".
	Type MessagingInboundMessagePayloadType `json:"type"`
	// Not used for inbound messages.
	ValidUntil time.Time `json:"valid_until" api:"nullable" format:"date-time"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL string `json:"webhook_failover_url" api:"nullable" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL string `json:"webhook_url" api:"nullable" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AutoresponseType      respjson.Field
		Body                  respjson.Field
		Cc                    respjson.Field
		CompletedAt           respjson.Field
		Cost                  respjson.Field
		CostBreakdown         respjson.Field
		Direction             respjson.Field
		Encoding              respjson.Field
		Errors                respjson.Field
		From                  respjson.Field
		Media                 respjson.Field
		MessagingProfileID    respjson.Field
		NumChars              respjson.Field
		OrganizationID        respjson.Field
		Parts                 respjson.Field
		ReceivedAt            respjson.Field
		RecordType            respjson.Field
		SentAt                respjson.Field
		Subject               respjson.Field
		Tags                  respjson.Field
		TcrCampaignBillable   respjson.Field
		TcrCampaignID         respjson.Field
		TcrCampaignRegistered respjson.Field
		Text                  respjson.Field
		To                    respjson.Field
		Type                  respjson.Field
		ValidUntil            respjson.Field
		WebhookFailoverURL    respjson.Field
		WebhookURL            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayload) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message body for RCS and WhatsApp. RCS messages contain text, user_file,
// location, or suggestion_response. For WhatsApp edits and revocations, inspect
// type and the corresponding edit or revoke object.
type MessagingInboundMessagePayloadBody struct {
	// Telnyx identifier for this webhook message.
	ID string `json:"id"`
	// Details for an edited WhatsApp message.
	Edit MessagingInboundMessagePayloadBodyEdit `json:"edit"`
	// Meta WhatsApp message identifier for this webhook event.
	ForeignID string `json:"foreign_id"`
	// WhatsApp sender in E.164 format. Empty when the user hides their phone number;
	// `from_user_id` then identifies the sender.
	From string `json:"from"`
	// Business-scoped user ID (BSUID) of the WhatsApp sender when Meta provides one,
	// for example `US.13491208655302741918`. When `from` is empty, pass this value as
	// `to` to reply.
	FromUserID string `json:"from_user_id"`
	// Location shared in an RCS message.
	Location MessagingInboundMessagePayloadBodyLocation `json:"location"`
	// Details for a revoked WhatsApp message.
	Revoke MessagingInboundMessagePayloadBodyRevoke `json:"revoke"`
	// Selected RCS suggestion.
	SuggestionResponse MessagingInboundMessagePayloadBodySuggestionResponse `json:"suggestion_response"`
	// RCS text string or WhatsApp text object.
	Text MessagingInboundMessagePayloadBodyTextUnion `json:"text"`
	// Unix timestamp supplied by Meta.
	Timestamp string `json:"timestamp"`
	// WhatsApp message body type. Edit and revoke events use `edit` and `revoke`,
	// respectively.
	Type string `json:"type"`
	// RCS file attachment and optional thumbnail.
	UserFile    MessagingInboundMessagePayloadBodyUserFile `json:"user_file"`
	ExtraFields map[string]any                             `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Edit               respjson.Field
		ForeignID          respjson.Field
		From               respjson.Field
		FromUserID         respjson.Field
		Location           respjson.Field
		Revoke             respjson.Field
		SuggestionResponse respjson.Field
		Text               respjson.Field
		Timestamp          respjson.Field
		Type               respjson.Field
		UserFile           respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBody) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details for an edited WhatsApp message.
type MessagingInboundMessagePayloadBodyEdit struct {
	// Replacement WhatsApp message content. Its shape depends on the message type.
	Message map[string]any `json:"message" api:"required"`
	// Telnyx message ID when a mapping exists, otherwise the original Meta WhatsApp
	// message ID. Treat this value as opaque.
	OriginalMessageID string `json:"original_message_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message           respjson.Field
		OriginalMessageID respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyEdit) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Location shared in an RCS message.
type MessagingInboundMessagePayloadBodyLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyLocation) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details for a revoked WhatsApp message.
type MessagingInboundMessagePayloadBodyRevoke struct {
	// Telnyx message ID when a mapping exists, otherwise the original Meta WhatsApp
	// message ID. Treat this value as opaque.
	OriginalMessageID string `json:"original_message_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OriginalMessageID respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyRevoke) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyRevoke) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Selected RCS suggestion.
type MessagingInboundMessagePayloadBodySuggestionResponse struct {
	PostbackData string `json:"postback_data"`
	Text         string `json:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PostbackData respjson.Field
		Text         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodySuggestionResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodySuggestionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessagingInboundMessagePayloadBodyTextUnion contains all possible properties and
// values from [string], [MessagingInboundMessagePayloadBodyTextBody].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type MessagingInboundMessagePayloadBodyTextUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [MessagingInboundMessagePayloadBodyTextBody].
	Body string `json:"body"`
	JSON struct {
		OfString respjson.Field
		Body     respjson.Field
		raw      string
	} `json:"-"`
}

func (u MessagingInboundMessagePayloadBodyTextUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessagingInboundMessagePayloadBodyTextUnion) AsMessagingInboundMessagePayloadBodyTextBody() (v MessagingInboundMessagePayloadBodyTextBody) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MessagingInboundMessagePayloadBodyTextUnion) RawJSON() string { return u.JSON.raw }

func (r *MessagingInboundMessagePayloadBodyTextUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadBodyTextBody struct {
	Body        string         `json:"body"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyTextBody) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyTextBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// RCS file attachment and optional thumbnail.
type MessagingInboundMessagePayloadBodyUserFile struct {
	Payload   MessagingInboundMessagePayloadBodyUserFilePayload   `json:"payload"`
	Thumbnail MessagingInboundMessagePayloadBodyUserFileThumbnail `json:"thumbnail"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Payload     respjson.Field
		Thumbnail   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyUserFile) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyUserFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadBodyUserFilePayload struct {
	FileName      string `json:"file_name"`
	FileSizeBytes int64  `json:"file_size_bytes"`
	FileUri       string `json:"file_uri"`
	MimeType      string `json:"mime_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileName      respjson.Field
		FileSizeBytes respjson.Field
		FileUri       respjson.Field
		MimeType      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyUserFilePayload) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyUserFilePayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadBodyUserFileThumbnail struct {
	FileName      string `json:"file_name"`
	FileSizeBytes int64  `json:"file_size_bytes"`
	FileUri       string `json:"file_uri"`
	MimeType      string `json:"mime_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileName      respjson.Field
		FileSizeBytes respjson.Field
		FileUri       respjson.Field
		MimeType      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadBodyUserFileThumbnail) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadBodyUserFileThumbnail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadCc struct {
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Receiving address (+E.164 formatted phone number or short code).
	PhoneNumber string `json:"phone_number"`
	// Any of "queued", "sending", "sent", "delivered", "sending_failed",
	// "delivery_failed", "delivery_unconfirmed".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadCc) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadCc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadCost struct {
	// The amount deducted from your account.
	Amount string `json:"amount" api:"nullable"`
	// The ISO 4217 currency identifier.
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
func (r MessagingInboundMessagePayloadCost) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Detailed breakdown of the message cost components.
type MessagingInboundMessagePayloadCostBreakdown struct {
	CarrierFee MessagingInboundMessagePayloadCostBreakdownCarrierFee `json:"carrier_fee"`
	Rate       MessagingInboundMessagePayloadCostBreakdownRate       `json:"rate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CarrierFee  respjson.Field
		Rate        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadCostBreakdown) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadCostBreakdownCarrierFee struct {
	// The carrier fee amount.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadCostBreakdownCarrierFee) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadCostBreakdownCarrierFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadCostBreakdownRate struct {
	// The rate amount applied.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadCostBreakdownRate) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadCostBreakdownRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The direction of the message. Inbound messages are sent to you whereas outbound
// messages are sent from you.
type MessagingInboundMessagePayloadDirection string

const (
	MessagingInboundMessagePayloadDirectionInbound MessagingInboundMessagePayloadDirection = "inbound"
)

type MessagingInboundMessagePayloadFrom struct {
	// The carrier of the sender.
	Carrier string `json:"carrier"`
	// The line-type of the sender.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "",
	// "long_code".
	LineType string `json:"line_type"`
	// Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short
	// code).
	PhoneNumber string `json:"phone_number"`
	// Any of "received", "delivered", "webhook_delivered".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadFrom) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadMedia struct {
	// The MIME type of the requested media.
	ContentType string `json:"content_type"`
	// The SHA256 hash of the requested media.
	HashSha256 string `json:"hash_sha256"`
	// The size of the requested media.
	Size int64 `json:"size"`
	// The url of the media requested to be sent.
	URL string `json:"url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentType respjson.Field
		HashSha256  respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadMedia) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type MessagingInboundMessagePayloadRecordType string

const (
	MessagingInboundMessagePayloadRecordTypeMessage MessagingInboundMessagePayloadRecordType = "message"
)

// MessagingInboundMessagePayloadToUnion contains all possible properties and
// values from [[]MessagingInboundMessagePayloadToRecipientListItem], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfRecipientList OfString]
type MessagingInboundMessagePayloadToUnion struct {
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadToRecipientListItem] instead of an object.
	OfRecipientList []MessagingInboundMessagePayloadToRecipientListItem `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfRecipientList respjson.Field
		OfString        respjson.Field
		raw             string
	} `json:"-"`
}

func (u MessagingInboundMessagePayloadToUnion) AsRecipientList() (v []MessagingInboundMessagePayloadToRecipientListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessagingInboundMessagePayloadToUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MessagingInboundMessagePayloadToUnion) RawJSON() string { return u.JSON.raw }

func (r *MessagingInboundMessagePayloadToUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessagingInboundMessagePayloadToRecipientListItem struct {
	// RCS agent identifier.
	AgentID string `json:"agent_id"`
	// RCS agent name.
	AgentName string `json:"agent_name"`
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Receiving address (+E.164 formatted phone number or short code).
	PhoneNumber string `json:"phone_number"`
	// Any of "queued", "sending", "sent", "delivered", "sending_failed",
	// "delivery_failed", "delivery_unconfirmed", "webhook_delivered".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AgentID     respjson.Field
		AgentName   respjson.Field
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagingInboundMessagePayloadToRecipientListItem) RawJSON() string { return r.JSON.raw }
func (r *MessagingInboundMessagePayloadToRecipientListItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The messaging channel used for the message.
type MessagingInboundMessagePayloadType string

const (
	MessagingInboundMessagePayloadTypeSMS      MessagingInboundMessagePayloadType = "SMS"
	MessagingInboundMessagePayloadTypeMms      MessagingInboundMessagePayloadType = "MMS"
	MessagingInboundMessagePayloadTypeWhatsapp MessagingInboundMessagePayloadType = "WHATSAPP"
	MessagingInboundMessagePayloadTypeRcs      MessagingInboundMessagePayloadType = "RCS"
)

type OutboundMessagePayload struct {
	// Identifies the type of resource.
	ID string `json:"id" format:"uuid"`
	// Message body for RCS and WhatsApp. RCS text messages use the text property.
	// WhatsApp messages contain the `whatsapp_message` object from the send request.
	Body OutboundMessagePayloadBody `json:"body"`
	Cc   []OutboundMessagePayloadCc `json:"cc"`
	// Identifies the next chunk when server-side SMS chunking
	// (`auto_chunk_long_messages` on the messaging profile) split this message. Always
	// present; null on non-chunked messages and on the final chunk.
	ChildMessageID string `json:"child_message_id" api:"nullable" format:"uuid"`
	// ISO 8601 formatted date indicating when the message was finalized.
	CompletedAt time.Time                  `json:"completed_at" api:"nullable" format:"date-time"`
	Cost        OutboundMessagePayloadCost `json:"cost" api:"nullable"`
	// Detailed breakdown of the message cost components.
	CostBreakdown OutboundMessagePayloadCostBreakdown `json:"cost_breakdown" api:"nullable"`
	// The direction of the message. Inbound messages are sent to you whereas outbound
	// messages are sent from you.
	//
	// Any of "outbound".
	Direction OutboundMessagePayloadDirection `json:"direction"`
	// Encoding scheme used for the message body.
	Encoding string `json:"encoding"`
	// These errors may point at addressees when referring to unsuccessful/unconfirmed
	// delivery statuses.
	Errors []MessagingError0b38e7044b    `json:"errors"`
	From   OutboundMessagePayloadFrom    `json:"from"`
	Media  []OutboundMessagePayloadMedia `json:"media"`
	// Unique identifier for a messaging profile.
	MessagingProfileID string `json:"messaging_profile_id"`
	// The number of characters in the message text
	NumChars int64 `json:"num_chars"`
	// The id of the organization the messaging profile belongs to.
	OrganizationID string `json:"organization_id" format:"uuid"`
	// Identifies the original request's message when server-side SMS chunking
	// (`auto_chunk_long_messages` on the messaging profile) split it into chunks. The
	// first chunk's ID is the original request's message ID. Always present; null when
	// this message is not part of a chunked send.
	ParentMessageID string `json:"parent_message_id" api:"nullable" format:"uuid"`
	// Number of parts into which the message's body must be split.
	Parts int64 `json:"parts"`
	// ISO 8601 formatted date indicating when the message request was received.
	ReceivedAt time.Time `json:"received_at" format:"date-time"`
	// Identifies the type of the resource.
	//
	// Any of "message".
	RecordType OutboundMessagePayloadRecordType `json:"record_type"`
	// ISO 8601 formatted date indicating when the message was sent.
	SentAt time.Time `json:"sent_at" api:"nullable" format:"date-time"`
	// Indicates whether smart encoding was applied to this message. When `true`, one
	// or more Unicode characters were automatically replaced with GSM-7 equivalents to
	// reduce segment count and cost. The original message text is preserved in
	// webhooks.
	SmartEncodingApplied bool `json:"smart_encoding_applied"`
	// Subject of multimedia message
	Subject string `json:"subject" api:"nullable"`
	// Tags associated with the resource.
	Tags []string `json:"tags"`
	// Indicates whether the TCR campaign is billable.
	TcrCampaignBillable bool `json:"tcr_campaign_billable"`
	// The Campaign Registry (TCR) campaign ID associated with the message.
	TcrCampaignID string `json:"tcr_campaign_id" api:"nullable"`
	// The registration status of the TCR campaign.
	TcrCampaignRegistered string `json:"tcr_campaign_registered" api:"nullable"`
	// Telnyx ID of the WhatsApp template used by the message, when known.
	TemplateID string `json:"template_id"`
	// Name of the WhatsApp template used by the message. Present for WhatsApp template
	// messages.
	TemplateName string `json:"template_name"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text string                     `json:"text"`
	To   []OutboundMessagePayloadTo `json:"to"`
	// The type of message.
	//
	// Any of "SMS", "MMS", "RCS", "WHATSAPP".
	Type OutboundMessagePayloadType `json:"type"`
	// Message must be out of the queue by this time or else it will be discarded and
	// marked as 'sending_failed'. Once the message moves out of the queue, this field
	// will be nulled
	ValidUntil time.Time `json:"valid_until" api:"nullable" format:"date-time"`
	// Seconds the message is queued due to rate limiting before being sent to the
	// carrier. Represents the maximum wait across all applicable rate limits (account,
	// carrier, campaign). 0.0 = no queuing delay.
	WaitSeconds float64 `json:"wait_seconds" api:"nullable"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL string `json:"webhook_failover_url" api:"nullable" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL string `json:"webhook_url" api:"nullable" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		Body                  respjson.Field
		Cc                    respjson.Field
		ChildMessageID        respjson.Field
		CompletedAt           respjson.Field
		Cost                  respjson.Field
		CostBreakdown         respjson.Field
		Direction             respjson.Field
		Encoding              respjson.Field
		Errors                respjson.Field
		From                  respjson.Field
		Media                 respjson.Field
		MessagingProfileID    respjson.Field
		NumChars              respjson.Field
		OrganizationID        respjson.Field
		ParentMessageID       respjson.Field
		Parts                 respjson.Field
		ReceivedAt            respjson.Field
		RecordType            respjson.Field
		SentAt                respjson.Field
		SmartEncodingApplied  respjson.Field
		Subject               respjson.Field
		Tags                  respjson.Field
		TcrCampaignBillable   respjson.Field
		TcrCampaignID         respjson.Field
		TcrCampaignRegistered respjson.Field
		TemplateID            respjson.Field
		TemplateName          respjson.Field
		Text                  respjson.Field
		To                    respjson.Field
		Type                  respjson.Field
		ValidUntil            respjson.Field
		WaitSeconds           respjson.Field
		WebhookFailoverURL    respjson.Field
		WebhookURL            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayload) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message body for RCS and WhatsApp. RCS text messages use the text property.
// WhatsApp messages contain the `whatsapp_message` object from the send request.
type OutboundMessagePayloadBody struct {
	// RCS text message.
	Text        string         `json:"text"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadBody) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutboundMessagePayloadCc struct {
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Receiving address (+E.164 formatted phone number or short code).
	PhoneNumber string `json:"phone_number"`
	// Any of "queued", "sending", "sent", "delivered", "sending_failed",
	// "delivery_failed", "delivery_unconfirmed".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadCc) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadCc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutboundMessagePayloadCost struct {
	// The amount deducted from your account.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadCost) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Detailed breakdown of the message cost components.
type OutboundMessagePayloadCostBreakdown struct {
	CarrierFee OutboundMessagePayloadCostBreakdownCarrierFee `json:"carrier_fee"`
	Rate       OutboundMessagePayloadCostBreakdownRate       `json:"rate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CarrierFee  respjson.Field
		Rate        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadCostBreakdown) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutboundMessagePayloadCostBreakdownCarrierFee struct {
	// The carrier fee amount.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadCostBreakdownCarrierFee) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadCostBreakdownCarrierFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutboundMessagePayloadCostBreakdownRate struct {
	// The rate amount applied.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadCostBreakdownRate) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadCostBreakdownRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The direction of the message. Inbound messages are sent to you whereas outbound
// messages are sent from you.
type OutboundMessagePayloadDirection string

const (
	OutboundMessagePayloadDirectionOutbound OutboundMessagePayloadDirection = "outbound"
)

type OutboundMessagePayloadFrom struct {
	// RCS agent identifier.
	AgentID string `json:"agent_id"`
	// RCS agent name.
	AgentName string `json:"agent_name"`
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short
	// code).
	PhoneNumber string `json:"phone_number"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AgentID     respjson.Field
		AgentName   respjson.Field
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadFrom) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutboundMessagePayloadMedia struct {
	// The MIME type of the requested media.
	ContentType string `json:"content_type" api:"nullable"`
	// The SHA256 hash of the requested media.
	Sha256 string `json:"sha256" api:"nullable"`
	// The size of the requested media.
	Size int64 `json:"size" api:"nullable"`
	// The url of the media requested to be sent.
	URL string `json:"url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentType respjson.Field
		Sha256      respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadMedia) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type OutboundMessagePayloadRecordType string

const (
	OutboundMessagePayloadRecordTypeMessage OutboundMessagePayloadRecordType = "message"
)

type OutboundMessagePayloadTo struct {
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Receiving address (+E.164 formatted phone number or short code).
	PhoneNumber string `json:"phone_number"`
	// The delivery status of the message.
	//
	// Any of "queued", "sending", "sent", "expired", "sending_failed",
	// "delivery_unconfirmed", "delivered", "delivery_failed", "read".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutboundMessagePayloadTo) RawJSON() string { return r.JSON.raw }
func (r *OutboundMessagePayloadTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of message.
type OutboundMessagePayloadType string

const (
	OutboundMessagePayloadTypeSMS      OutboundMessagePayloadType = "SMS"
	OutboundMessagePayloadTypeMms      OutboundMessagePayloadType = "MMS"
	OutboundMessagePayloadTypeRcs      OutboundMessagePayloadType = "RCS"
	OutboundMessagePayloadTypeWhatsapp OutboundMessagePayloadType = "WHATSAPP"
)

type RcsAgentMessage struct {
	ContentMessage RcsAgentMessageContentMessage `json:"content_message"`
	// RCS Event to send to the recipient
	Event RcsAgentMessageEvent `json:"event"`
	// Timestamp in UTC of when this message is considered expired
	ExpireTime time.Time `json:"expire_time" format:"date-time"`
	// Duration in seconds ending with 's'
	Ttl string `json:"ttl"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentMessage respjson.Field
		Event          respjson.Field
		ExpireTime     respjson.Field
		Ttl            respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsAgentMessage) RawJSON() string { return r.JSON.raw }
func (r *RcsAgentMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RcsAgentMessage to a RcsAgentMessageParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RcsAgentMessageParam.Overrides()
func (r RcsAgentMessage) ToParam() RcsAgentMessageParam {
	return param.Override[RcsAgentMessageParam](json.RawMessage(r.RawJSON()))
}

type RcsAgentMessageContentMessage struct {
	ContentInfo RcsContentInfo                        `json:"content_info"`
	RichCard    RcsAgentMessageContentMessageRichCard `json:"rich_card"`
	// List of suggested actions and replies
	Suggestions []RcsSuggestion `json:"suggestions"`
	// Text (maximum 3072 characters)
	Text string `json:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentInfo respjson.Field
		RichCard    respjson.Field
		Suggestions respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsAgentMessageContentMessage) RawJSON() string { return r.JSON.raw }
func (r *RcsAgentMessageContentMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsAgentMessageContentMessageRichCard struct {
	// Carousel of cards.
	CarouselCard RcsAgentMessageContentMessageRichCardCarouselCard `json:"carousel_card"`
	// Standalone card
	StandaloneCard RcsAgentMessageContentMessageRichCardStandaloneCard `json:"standalone_card"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CarouselCard   respjson.Field
		StandaloneCard respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsAgentMessageContentMessageRichCard) RawJSON() string { return r.JSON.raw }
func (r *RcsAgentMessageContentMessageRichCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Carousel of cards.
type RcsAgentMessageContentMessageRichCardCarouselCard struct {
	// The list of contents for each card in the carousel. A carousel can have a
	// minimum of 2 cards and a maximum 10 cards.
	CardContents []RcsCardContent `json:"card_contents" api:"required"`
	// The width of the cards in the carousel.
	//
	// Any of "CARD_WIDTH_UNSPECIFIED", "SMALL", "MEDIUM".
	CardWidth string `json:"card_width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CardContents respjson.Field
		CardWidth    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsAgentMessageContentMessageRichCardCarouselCard) RawJSON() string { return r.JSON.raw }
func (r *RcsAgentMessageContentMessageRichCardCarouselCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Standalone card
type RcsAgentMessageContentMessageRichCardStandaloneCard struct {
	CardContent RcsCardContent `json:"card_content" api:"required"`
	// Orientation of the card.
	//
	// Any of "CARD_ORIENTATION_UNSPECIFIED", "HORIZONTAL", "VERTICAL".
	CardOrientation string `json:"card_orientation" api:"required"`
	// Image preview alignment for standalone cards with horizontal layout.
	//
	// Any of "THUMBNAIL_IMAGE_ALIGNMENT_UNSPECIFIED", "LEFT", "RIGHT".
	ThumbnailImageAlignment string `json:"thumbnail_image_alignment" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CardContent             respjson.Field
		CardOrientation         respjson.Field
		ThumbnailImageAlignment respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsAgentMessageContentMessageRichCardStandaloneCard) RawJSON() string { return r.JSON.raw }
func (r *RcsAgentMessageContentMessageRichCardStandaloneCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// RCS Event to send to the recipient
type RcsAgentMessageEvent struct {
	// Any of "TYPE_UNSPECIFIED", "IS_TYPING", "READ".
	EventType string `json:"event_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsAgentMessageEvent) RawJSON() string { return r.JSON.raw }
func (r *RcsAgentMessageEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsAgentMessageParam struct {
	// Timestamp in UTC of when this message is considered expired
	ExpireTime param.Opt[time.Time] `json:"expire_time,omitzero" format:"date-time"`
	// Duration in seconds ending with 's'
	Ttl            param.Opt[string]                  `json:"ttl,omitzero"`
	ContentMessage RcsAgentMessageContentMessageParam `json:"content_message,omitzero"`
	// RCS Event to send to the recipient
	Event RcsAgentMessageEventParam `json:"event,omitzero"`
	paramObj
}

func (r RcsAgentMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsAgentMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsAgentMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsAgentMessageContentMessageParam struct {
	// Text (maximum 3072 characters)
	Text        param.Opt[string]                          `json:"text,omitzero"`
	ContentInfo RcsContentInfoParam                        `json:"content_info,omitzero"`
	RichCard    RcsAgentMessageContentMessageRichCardParam `json:"rich_card,omitzero"`
	// List of suggested actions and replies
	Suggestions []RcsSuggestionParam `json:"suggestions,omitzero"`
	paramObj
}

func (r RcsAgentMessageContentMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsAgentMessageContentMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsAgentMessageContentMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsAgentMessageContentMessageRichCardParam struct {
	// Carousel of cards.
	CarouselCard RcsAgentMessageContentMessageRichCardCarouselCardParam `json:"carousel_card,omitzero"`
	// Standalone card
	StandaloneCard RcsAgentMessageContentMessageRichCardStandaloneCardParam `json:"standalone_card,omitzero"`
	paramObj
}

func (r RcsAgentMessageContentMessageRichCardParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsAgentMessageContentMessageRichCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsAgentMessageContentMessageRichCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Carousel of cards.
//
// The properties CardContents, CardWidth are required.
type RcsAgentMessageContentMessageRichCardCarouselCardParam struct {
	// The list of contents for each card in the carousel. A carousel can have a
	// minimum of 2 cards and a maximum 10 cards.
	CardContents []RcsCardContentParam `json:"card_contents,omitzero" api:"required"`
	// The width of the cards in the carousel.
	//
	// Any of "CARD_WIDTH_UNSPECIFIED", "SMALL", "MEDIUM".
	CardWidth string `json:"card_width,omitzero" api:"required"`
	paramObj
}

func (r RcsAgentMessageContentMessageRichCardCarouselCardParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsAgentMessageContentMessageRichCardCarouselCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsAgentMessageContentMessageRichCardCarouselCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RcsAgentMessageContentMessageRichCardCarouselCardParam](
		"card_width", "CARD_WIDTH_UNSPECIFIED", "SMALL", "MEDIUM",
	)
}

// Standalone card
//
// The properties CardContent, CardOrientation, ThumbnailImageAlignment are
// required.
type RcsAgentMessageContentMessageRichCardStandaloneCardParam struct {
	CardContent RcsCardContentParam `json:"card_content,omitzero" api:"required"`
	// Orientation of the card.
	//
	// Any of "CARD_ORIENTATION_UNSPECIFIED", "HORIZONTAL", "VERTICAL".
	CardOrientation string `json:"card_orientation,omitzero" api:"required"`
	// Image preview alignment for standalone cards with horizontal layout.
	//
	// Any of "THUMBNAIL_IMAGE_ALIGNMENT_UNSPECIFIED", "LEFT", "RIGHT".
	ThumbnailImageAlignment string `json:"thumbnail_image_alignment,omitzero" api:"required"`
	paramObj
}

func (r RcsAgentMessageContentMessageRichCardStandaloneCardParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsAgentMessageContentMessageRichCardStandaloneCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsAgentMessageContentMessageRichCardStandaloneCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RcsAgentMessageContentMessageRichCardStandaloneCardParam](
		"card_orientation", "CARD_ORIENTATION_UNSPECIFIED", "HORIZONTAL", "VERTICAL",
	)
	apijson.RegisterFieldValidator[RcsAgentMessageContentMessageRichCardStandaloneCardParam](
		"thumbnail_image_alignment", "THUMBNAIL_IMAGE_ALIGNMENT_UNSPECIFIED", "LEFT", "RIGHT",
	)
}

// RCS Event to send to the recipient
type RcsAgentMessageEventParam struct {
	// Any of "TYPE_UNSPECIFIED", "IS_TYPING", "READ".
	EventType string `json:"event_type,omitzero"`
	paramObj
}

func (r RcsAgentMessageEventParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsAgentMessageEventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsAgentMessageEventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RcsAgentMessageEventParam](
		"event_type", "TYPE_UNSPECIFIED", "IS_TYPING", "READ",
	)
}

type RcsCardContent struct {
	// Description of the card (at most 2000 characters)
	Description string `json:"description"`
	// A media file within a rich card.
	Media RcsCardContentMedia `json:"media"`
	// List of suggestions to include in the card. Maximum 10 suggestions.
	Suggestions []RcsSuggestion `json:"suggestions"`
	// Title of the card (at most 200 characters)
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Media       respjson.Field
		Suggestions respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsCardContent) RawJSON() string { return r.JSON.raw }
func (r *RcsCardContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RcsCardContent to a RcsCardContentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RcsCardContentParam.Overrides()
func (r RcsCardContent) ToParam() RcsCardContentParam {
	return param.Override[RcsCardContentParam](json.RawMessage(r.RawJSON()))
}

// A media file within a rich card.
type RcsCardContentMedia struct {
	ContentInfo RcsContentInfo `json:"content_info"`
	// The height of the media within a rich card with a vertical layout. For a
	// standalone card with horizontal layout, height is not customizable, and this
	// field is ignored.
	//
	// Any of "HEIGHT_UNSPECIFIED", "SHORT", "MEDIUM", "TALL".
	Height string `json:"height"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentInfo respjson.Field
		Height      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsCardContentMedia) RawJSON() string { return r.JSON.raw }
func (r *RcsCardContentMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsCardContentParam struct {
	// Description of the card (at most 2000 characters)
	Description param.Opt[string] `json:"description,omitzero"`
	// Title of the card (at most 200 characters)
	Title param.Opt[string] `json:"title,omitzero"`
	// A media file within a rich card.
	Media RcsCardContentMediaParam `json:"media,omitzero"`
	// List of suggestions to include in the card. Maximum 10 suggestions.
	Suggestions []RcsSuggestionParam `json:"suggestions,omitzero"`
	paramObj
}

func (r RcsCardContentParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsCardContentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsCardContentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A media file within a rich card.
type RcsCardContentMediaParam struct {
	ContentInfo RcsContentInfoParam `json:"content_info,omitzero"`
	// The height of the media within a rich card with a vertical layout. For a
	// standalone card with horizontal layout, height is not customizable, and this
	// field is ignored.
	//
	// Any of "HEIGHT_UNSPECIFIED", "SHORT", "MEDIUM", "TALL".
	Height string `json:"height,omitzero"`
	paramObj
}

func (r RcsCardContentMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsCardContentMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsCardContentMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RcsCardContentMediaParam](
		"height", "HEIGHT_UNSPECIFIED", "SHORT", "MEDIUM", "TALL",
	)
}

type RcsContentInfo struct {
	// Publicly reachable URL of the file.
	FileURL string `json:"file_url" api:"required" format:"url"`
	// If set the URL content will not be cached.
	ForceRefresh bool `json:"force_refresh"`
	// Publicly reachable URL of the thumbnail. Maximum size of 100 kB.
	ThumbnailURL string `json:"thumbnail_url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileURL      respjson.Field
		ForceRefresh respjson.Field
		ThumbnailURL respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsContentInfo) RawJSON() string { return r.JSON.raw }
func (r *RcsContentInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RcsContentInfo to a RcsContentInfoParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RcsContentInfoParam.Overrides()
func (r RcsContentInfo) ToParam() RcsContentInfoParam {
	return param.Override[RcsContentInfoParam](json.RawMessage(r.RawJSON()))
}

// The property FileURL is required.
type RcsContentInfoParam struct {
	// Publicly reachable URL of the file.
	FileURL string `json:"file_url" api:"required" format:"url"`
	// If set the URL content will not be cached.
	ForceRefresh param.Opt[bool] `json:"force_refresh,omitzero"`
	// Publicly reachable URL of the thumbnail. Maximum size of 100 kB.
	ThumbnailURL param.Opt[string] `json:"thumbnail_url,omitzero" format:"url"`
	paramObj
}

func (r RcsContentInfoParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsContentInfoParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsContentInfoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsSuggestion struct {
	// When tapped, initiates the corresponding native action on the device.
	Action RcsSuggestionAction `json:"action"`
	Reply  RcsSuggestionReply  `json:"reply"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Reply       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestion) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this RcsSuggestion to a RcsSuggestionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RcsSuggestionParam.Overrides()
func (r RcsSuggestion) ToParam() RcsSuggestionParam {
	return param.Override[RcsSuggestionParam](json.RawMessage(r.RawJSON()))
}

// When tapped, initiates the corresponding native action on the device.
type RcsSuggestionAction struct {
	// Opens the user's default calendar app and starts the new calendar event flow
	// with the agent-specified event data pre-filled.
	CreateCalendarEventAction RcsSuggestionActionCreateCalendarEventAction `json:"create_calendar_event_action"`
	// Opens the user's default dialer app with the agent-specified phone number filled
	// in.
	DialAction RcsSuggestionActionDialAction `json:"dial_action"`
	// Fallback URL to use if a client doesn't support a suggested action. Fallback
	// URLs open in new browser windows. Maximum 2048 characters.
	FallbackURL string `json:"fallback_url" format:"url"`
	// Opens the user's default web browser app to the specified URL.
	OpenURLAction RcsSuggestionActionOpenURLAction `json:"open_url_action"`
	// Payload (base64 encoded) that will be sent to the agent in the user event that
	// results when the user taps the suggested action. Maximum 2048 characters.
	PostbackData string `json:"postback_data"`
	// Opens the RCS app's location chooser so the user can pick a location to send
	// back to the agent.
	ShareLocationAction map[string]any `json:"share_location_action"`
	// Text that is shown in the suggested action. Maximum 25 characters.
	Text string `json:"text"`
	// Opens the user's default map app and selects the agent-specified location.
	ViewLocationAction RcsSuggestionActionViewLocationAction `json:"view_location_action"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreateCalendarEventAction respjson.Field
		DialAction                respjson.Field
		FallbackURL               respjson.Field
		OpenURLAction             respjson.Field
		PostbackData              respjson.Field
		ShareLocationAction       respjson.Field
		Text                      respjson.Field
		ViewLocationAction        respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionAction) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default calendar app and starts the new calendar event flow
// with the agent-specified event data pre-filled.
type RcsSuggestionActionCreateCalendarEventAction struct {
	// Event description. Maximum 500 characters.
	Description string    `json:"description"`
	EndTime     time.Time `json:"end_time" format:"date-time"`
	StartTime   time.Time `json:"start_time" format:"date-time"`
	// Event title. Maximum 100 characters.
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		EndTime     respjson.Field
		StartTime   respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionActionCreateCalendarEventAction) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionActionCreateCalendarEventAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default dialer app with the agent-specified phone number filled
// in.
type RcsSuggestionActionDialAction struct {
	// Phone number in +E.164 format
	PhoneNumber string `json:"phone_number" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PhoneNumber respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionActionDialAction) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionActionDialAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default web browser app to the specified URL.
type RcsSuggestionActionOpenURLAction struct {
	// URL open application, browser or webview.
	//
	// Any of "OPEN_URL_APPLICATION_UNSPECIFIED", "BROWSER", "WEBVIEW".
	Application string `json:"application" api:"required"`
	URL         string `json:"url" api:"required" format:"url"`
	// Any of "WEBVIEW_VIEW_MODE_UNSPECIFIED", "FULL", "HALF", "TALL".
	WebviewViewMode string `json:"webview_view_mode" api:"required"`
	// Accessbility description for webview.
	Description string `json:"description"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Application     respjson.Field
		URL             respjson.Field
		WebviewViewMode respjson.Field
		Description     respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionActionOpenURLAction) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionActionOpenURLAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default map app and selects the agent-specified location.
type RcsSuggestionActionViewLocationAction struct {
	// The label of the pin dropped
	Label   string                                       `json:"label"`
	LatLong RcsSuggestionActionViewLocationActionLatLong `json:"lat_long"`
	// query string (Android only)
	Query string `json:"query"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		LatLong     respjson.Field
		Query       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionActionViewLocationAction) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionActionViewLocationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsSuggestionActionViewLocationActionLatLong struct {
	// The latitude in degrees. It must be in the range [-90.0, +90.0].
	Latitude float64 `json:"latitude" api:"required"`
	// The longitude in degrees. It must be in the range [-180.0, +180.0].
	Longitude float64 `json:"longitude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionActionViewLocationActionLatLong) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionActionViewLocationActionLatLong) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsSuggestionReply struct {
	// Payload (base64 encoded) that will be sent to the agent in the user event that
	// results when the user taps the suggested action. Maximum 2048 characters.
	PostbackData string `json:"postback_data"`
	// Text that is shown in the suggested reply (maximum 25 characters)
	Text string `json:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PostbackData respjson.Field
		Text         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsSuggestionReply) RawJSON() string { return r.JSON.raw }
func (r *RcsSuggestionReply) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsSuggestionParam struct {
	// When tapped, initiates the corresponding native action on the device.
	Action RcsSuggestionActionParam `json:"action,omitzero"`
	Reply  RcsSuggestionReplyParam  `json:"reply,omitzero"`
	paramObj
}

func (r RcsSuggestionParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When tapped, initiates the corresponding native action on the device.
type RcsSuggestionActionParam struct {
	// Fallback URL to use if a client doesn't support a suggested action. Fallback
	// URLs open in new browser windows. Maximum 2048 characters.
	FallbackURL param.Opt[string] `json:"fallback_url,omitzero" format:"url"`
	// Payload (base64 encoded) that will be sent to the agent in the user event that
	// results when the user taps the suggested action. Maximum 2048 characters.
	PostbackData param.Opt[string] `json:"postback_data,omitzero"`
	// Text that is shown in the suggested action. Maximum 25 characters.
	Text param.Opt[string] `json:"text,omitzero"`
	// Opens the user's default calendar app and starts the new calendar event flow
	// with the agent-specified event data pre-filled.
	CreateCalendarEventAction RcsSuggestionActionCreateCalendarEventActionParam `json:"create_calendar_event_action,omitzero"`
	// Opens the user's default dialer app with the agent-specified phone number filled
	// in.
	DialAction RcsSuggestionActionDialActionParam `json:"dial_action,omitzero"`
	// Opens the user's default web browser app to the specified URL.
	OpenURLAction RcsSuggestionActionOpenURLActionParam `json:"open_url_action,omitzero"`
	// Opens the RCS app's location chooser so the user can pick a location to send
	// back to the agent.
	ShareLocationAction map[string]any `json:"share_location_action,omitzero"`
	// Opens the user's default map app and selects the agent-specified location.
	ViewLocationAction RcsSuggestionActionViewLocationActionParam `json:"view_location_action,omitzero"`
	paramObj
}

func (r RcsSuggestionActionParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default calendar app and starts the new calendar event flow
// with the agent-specified event data pre-filled.
type RcsSuggestionActionCreateCalendarEventActionParam struct {
	// Event description. Maximum 500 characters.
	Description param.Opt[string]    `json:"description,omitzero"`
	EndTime     param.Opt[time.Time] `json:"end_time,omitzero" format:"date-time"`
	StartTime   param.Opt[time.Time] `json:"start_time,omitzero" format:"date-time"`
	// Event title. Maximum 100 characters.
	Title param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r RcsSuggestionActionCreateCalendarEventActionParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionActionCreateCalendarEventActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionActionCreateCalendarEventActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default dialer app with the agent-specified phone number filled
// in.
//
// The property PhoneNumber is required.
type RcsSuggestionActionDialActionParam struct {
	// Phone number in +E.164 format
	PhoneNumber string `json:"phone_number" api:"required"`
	paramObj
}

func (r RcsSuggestionActionDialActionParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionActionDialActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionActionDialActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Opens the user's default web browser app to the specified URL.
//
// The properties Application, URL, WebviewViewMode are required.
type RcsSuggestionActionOpenURLActionParam struct {
	// URL open application, browser or webview.
	//
	// Any of "OPEN_URL_APPLICATION_UNSPECIFIED", "BROWSER", "WEBVIEW".
	Application string `json:"application,omitzero" api:"required"`
	URL         string `json:"url" api:"required" format:"url"`
	// Any of "WEBVIEW_VIEW_MODE_UNSPECIFIED", "FULL", "HALF", "TALL".
	WebviewViewMode string `json:"webview_view_mode,omitzero" api:"required"`
	// Accessbility description for webview.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r RcsSuggestionActionOpenURLActionParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionActionOpenURLActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionActionOpenURLActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RcsSuggestionActionOpenURLActionParam](
		"application", "OPEN_URL_APPLICATION_UNSPECIFIED", "BROWSER", "WEBVIEW",
	)
	apijson.RegisterFieldValidator[RcsSuggestionActionOpenURLActionParam](
		"webview_view_mode", "WEBVIEW_VIEW_MODE_UNSPECIFIED", "FULL", "HALF", "TALL",
	)
}

// Opens the user's default map app and selects the agent-specified location.
type RcsSuggestionActionViewLocationActionParam struct {
	// The label of the pin dropped
	Label param.Opt[string] `json:"label,omitzero"`
	// query string (Android only)
	Query   param.Opt[string]                                 `json:"query,omitzero"`
	LatLong RcsSuggestionActionViewLocationActionLatLongParam `json:"lat_long,omitzero"`
	paramObj
}

func (r RcsSuggestionActionViewLocationActionParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionActionViewLocationActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionActionViewLocationActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type RcsSuggestionActionViewLocationActionLatLongParam struct {
	// The latitude in degrees. It must be in the range [-90.0, +90.0].
	Latitude float64 `json:"latitude" api:"required"`
	// The longitude in degrees. It must be in the range [-180.0, +180.0].
	Longitude float64 `json:"longitude" api:"required"`
	paramObj
}

func (r RcsSuggestionActionViewLocationActionLatLongParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionActionViewLocationActionLatLongParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionActionViewLocationActionLatLongParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsSuggestionReplyParam struct {
	// Payload (base64 encoded) that will be sent to the agent in the user event that
	// results when the user taps the suggested action. Maximum 2048 characters.
	PostbackData param.Opt[string] `json:"postback_data,omitzero"`
	// Text that is shown in the suggested reply (maximum 25 characters)
	Text param.Opt[string] `json:"text,omitzero"`
	paramObj
}

func (r RcsSuggestionReplyParam) MarshalJSON() (data []byte, err error) {
	type shadow RcsSuggestionReplyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RcsSuggestionReplyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RcsToItem struct {
	Carrier     string `json:"carrier"`
	LineType    string `json:"line_type"`
	PhoneNumber string `json:"phone_number"`
	Status      string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RcsToItem) RawJSON() string { return r.JSON.raw }
func (r *RcsToItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContact struct {
	Addresses []WhatsappContactAddress `json:"addresses"`
	Birthday  string                   `json:"birthday"`
	Emails    []WhatsappContactEmail   `json:"emails"`
	Name      WhatsappContactName      `json:"name"`
	Org       WhatsappContactOrg       `json:"org"`
	Phones    []WhatsappContactPhone   `json:"phones"`
	URLs      []WhatsappContactURL     `json:"urls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Addresses   respjson.Field
		Birthday    respjson.Field
		Emails      respjson.Field
		Name        respjson.Field
		Org         respjson.Field
		Phones      respjson.Field
		URLs        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContact) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContact) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WhatsappContact to a WhatsappContactParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WhatsappContactParam.Overrides()
func (r WhatsappContact) ToParam() WhatsappContactParam {
	return param.Override[WhatsappContactParam](json.RawMessage(r.RawJSON()))
}

type WhatsappContactAddress struct {
	City        string `json:"city"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	State       string `json:"state"`
	Street      string `json:"street"`
	Type        string `json:"type"`
	Zip         string `json:"zip"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		CountryCode respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Type        respjson.Field
		Zip         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContactAddress) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContactAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactEmail struct {
	Email string `json:"email"`
	Type  string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContactEmail) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContactEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactName struct {
	// contact's full name as displayed in the message
	FormattedName string `json:"formatted_name" api:"required"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	MiddleName    string `json:"middle_name"`
	Prefix        string `json:"prefix"`
	Suffix        string `json:"suffix"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FormattedName respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		MiddleName    respjson.Field
		Prefix        respjson.Field
		Suffix        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContactName) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContactName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactOrg struct {
	Company    string `json:"company"`
	Department string `json:"department"`
	Title      string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Company     respjson.Field
		Department  respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContactOrg) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContactOrg) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactPhone struct {
	Phone string `json:"phone"`
	Type  string `json:"type"`
	WaID  string `json:"wa_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Phone       respjson.Field
		Type        respjson.Field
		WaID        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContactPhone) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContactPhone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactURL struct {
	Type string `json:"type"`
	URL  string `json:"url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappContactURL) RawJSON() string { return r.JSON.raw }
func (r *WhatsappContactURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactParam struct {
	Birthday  param.Opt[string]             `json:"birthday,omitzero"`
	Addresses []WhatsappContactAddressParam `json:"addresses,omitzero"`
	Emails    []WhatsappContactEmailParam   `json:"emails,omitzero"`
	Name      WhatsappContactNameParam      `json:"name,omitzero"`
	Org       WhatsappContactOrgParam       `json:"org,omitzero"`
	Phones    []WhatsappContactPhoneParam   `json:"phones,omitzero"`
	URLs      []WhatsappContactURLParam     `json:"urls,omitzero"`
	paramObj
}

func (r WhatsappContactParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactAddressParam struct {
	City        param.Opt[string] `json:"city,omitzero"`
	Country     param.Opt[string] `json:"country,omitzero"`
	CountryCode param.Opt[string] `json:"country_code,omitzero"`
	State       param.Opt[string] `json:"state,omitzero"`
	Street      param.Opt[string] `json:"street,omitzero"`
	Type        param.Opt[string] `json:"type,omitzero"`
	Zip         param.Opt[string] `json:"zip,omitzero"`
	paramObj
}

func (r WhatsappContactAddressParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactAddressParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactAddressParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactEmailParam struct {
	Email param.Opt[string] `json:"email,omitzero"`
	Type  param.Opt[string] `json:"type,omitzero"`
	paramObj
}

func (r WhatsappContactEmailParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactEmailParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactEmailParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property FormattedName is required.
type WhatsappContactNameParam struct {
	// contact's full name as displayed in the message
	FormattedName string            `json:"formatted_name" api:"required"`
	FirstName     param.Opt[string] `json:"first_name,omitzero"`
	LastName      param.Opt[string] `json:"last_name,omitzero"`
	MiddleName    param.Opt[string] `json:"middle_name,omitzero"`
	Prefix        param.Opt[string] `json:"prefix,omitzero"`
	Suffix        param.Opt[string] `json:"suffix,omitzero"`
	paramObj
}

func (r WhatsappContactNameParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactNameParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactNameParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactOrgParam struct {
	Company    param.Opt[string] `json:"company,omitzero"`
	Department param.Opt[string] `json:"department,omitzero"`
	Title      param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r WhatsappContactOrgParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactOrgParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactOrgParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactPhoneParam struct {
	Phone param.Opt[string] `json:"phone,omitzero"`
	Type  param.Opt[string] `json:"type,omitzero"`
	WaID  param.Opt[string] `json:"wa_id,omitzero"`
	paramObj
}

func (r WhatsappContactPhoneParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactPhoneParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactPhoneParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappContactURLParam struct {
	Type param.Opt[string] `json:"type,omitzero"`
	URL  param.Opt[string] `json:"url,omitzero" format:"url"`
	paramObj
}

func (r WhatsappContactURLParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappContactURLParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappContactURLParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractive struct {
	Action WhatsappInteractiveAction `json:"action"`
	Body   WhatsappInteractiveBody   `json:"body"`
	Footer WhatsappInteractiveFooter `json:"footer"`
	Header WhatsappInteractiveHeader `json:"header"`
	// Any of "cta_url", "list", "carousel", "button", "location_request_message",
	// "flow".
	Type WhatsappInteractiveType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Body        respjson.Field
		Footer      respjson.Field
		Header      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractive) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractive) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WhatsappInteractive to a WhatsappInteractiveParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WhatsappInteractiveParam.Overrides()
func (r WhatsappInteractive) ToParam() WhatsappInteractiveParam {
	return param.Override[WhatsappInteractiveParam](json.RawMessage(r.RawJSON()))
}

type WhatsappInteractiveAction struct {
	Button            string                              `json:"button"`
	Buttons           []WhatsappInteractiveActionButton   `json:"buttons"`
	Cards             []WhatsappInteractiveActionCard     `json:"cards"`
	CatalogID         string                              `json:"catalog_id"`
	Mode              string                              `json:"mode"`
	Name              string                              `json:"name"`
	Parameters        WhatsappInteractiveActionParameters `json:"parameters"`
	ProductRetailerID string                              `json:"product_retailer_id"`
	Sections          []WhatsappInteractiveActionSection  `json:"sections"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Button            respjson.Field
		Buttons           respjson.Field
		Cards             respjson.Field
		CatalogID         respjson.Field
		Mode              respjson.Field
		Name              respjson.Field
		Parameters        respjson.Field
		ProductRetailerID respjson.Field
		Sections          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveAction) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionButton struct {
	Reply WhatsappInteractiveActionButtonsReply `json:"reply"`
	// Any of "reply".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reply       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionButton) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionButton) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionButtonsReply struct {
	// unique identifier for each button, 256 character maximum
	ID string `json:"id"`
	// button label, 20 character maximum
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionButtonsReply) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionButtonsReply) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCard struct {
	Action WhatsappInteractiveActionCardsAction `json:"action"`
	Body   WhatsappInteractiveActionCardsBody   `json:"body"`
	// unique index for each card (0-9)
	CardIndex int64                                `json:"card_index"`
	Header    WhatsappInteractiveActionCardsHeader `json:"header"`
	// Any of "cta_url".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Body        respjson.Field
		CardIndex   respjson.Field
		Header      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionCard) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionCard) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCardsAction struct {
	// the unique ID of the catalog
	CatalogID string `json:"catalog_id"`
	// the unique retailer ID of the product
	ProductRetailerID string `json:"product_retailer_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CatalogID         respjson.Field
		ProductRetailerID respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionCardsAction) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionCardsAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCardsBody struct {
	// 160 character maximum, up to 2 line breaks
	Text string `json:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionCardsBody) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionCardsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCardsHeader struct {
	Image WhatsappMedia `json:"image"`
	// Any of "image", "video".
	Type  string        `json:"type"`
	Video WhatsappMedia `json:"video"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Image       respjson.Field
		Type        respjson.Field
		Video       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionCardsHeader) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionCardsHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionParameters struct {
	// button label text, 20 character maximum
	DisplayText string `json:"display_text"`
	// how the flow starts. navigate opens the screen in flow_action_payload;
	// data_exchange requests the first screen from the business's flow endpoint.
	// Defaults to navigate
	//
	// Any of "navigate", "data_exchange".
	FlowAction string `json:"flow_action"`
	// optional initial screen and data. When omitted, the flow opens on its first
	// entry screen. Must be omitted when flow_action is data_exchange
	FlowActionPayload WhatsappInteractiveActionParametersFlowActionPayload `json:"flow_action_payload"`
	// text of the button that opens the flow, 1-20 characters, no emoji. Required for
	// flow messages
	FlowCta string `json:"flow_cta"`
	// ID of the flow to open. Provide exactly one of flow_id or flow_name
	FlowID string `json:"flow_id"`
	// flow message version, must be 3. Required for flow messages
	FlowMessageVersion string `json:"flow_message_version"`
	// name of the flow to open. Provide exactly one of flow_id or flow_name
	FlowName string `json:"flow_name"`
	// business-generated identifier for the flow session. Returned in the flow
	// response for correlation
	FlowToken string `json:"flow_token"`
	// use draft to test an unpublished flow. Defaults to published
	//
	// Any of "draft", "published".
	Mode string `json:"mode"`
	// button URL to load when tapped by the user
	URL string `json:"url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DisplayText        respjson.Field
		FlowAction         respjson.Field
		FlowActionPayload  respjson.Field
		FlowCta            respjson.Field
		FlowID             respjson.Field
		FlowMessageVersion respjson.Field
		FlowName           respjson.Field
		FlowToken          respjson.Field
		Mode               respjson.Field
		URL                respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionParameters) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// optional initial screen and data. When omitted, the flow opens on its first
// entry screen. Must be omitted when flow_action is data_exchange
type WhatsappInteractiveActionParametersFlowActionPayload struct {
	// input data for the first screen. Must be a non-empty object when provided
	Data map[string]any `json:"data"`
	// ID of the first screen to show
	Screen string `json:"screen"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Screen      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionParametersFlowActionPayload) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionParametersFlowActionPayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionSection struct {
	ProductItems []WhatsappInteractiveActionSectionsProductItem `json:"product_items"`
	Rows         []WhatsappInteractiveActionSectionsRow         `json:"rows"`
	// section title, 24 character maximum
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProductItems respjson.Field
		Rows         respjson.Field
		Title        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionSection) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionSectionsProductItem struct {
	ProductRetailerID string `json:"product_retailer_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProductRetailerID respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionSectionsProductItem) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionSectionsProductItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionSectionsRow struct {
	// arbitrary string identifying the row, 200 character maximum
	ID string `json:"id"`
	// row description, 72 character maximum
	Description string `json:"description"`
	// row title, 24 character maximum
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Description respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveActionSectionsRow) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveActionSectionsRow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveBody struct {
	// body text, 1024 character maximum
	Text string `json:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveBody) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveFooter struct {
	// footer text, 60 character maximum
	Text string `json:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveFooter) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveFooter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveHeader struct {
	// header type. Required when a header is provided; the matching document, image,
	// text, or video field must be set
	//
	// Any of "document", "image", "text", "video".
	Type     string        `json:"type" api:"required"`
	Document WhatsappMedia `json:"document"`
	Image    WhatsappMedia `json:"image"`
	SubText  string        `json:"sub_text"`
	// header text, 60 character maximum
	Text  string        `json:"text"`
	Video WhatsappMedia `json:"video"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Document    respjson.Field
		Image       respjson.Field
		SubText     respjson.Field
		Text        respjson.Field
		Video       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappInteractiveHeader) RawJSON() string { return r.JSON.raw }
func (r *WhatsappInteractiveHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveType string

const (
	WhatsappInteractiveTypeCtaURL                 WhatsappInteractiveType = "cta_url"
	WhatsappInteractiveTypeList                   WhatsappInteractiveType = "list"
	WhatsappInteractiveTypeCarousel               WhatsappInteractiveType = "carousel"
	WhatsappInteractiveTypeButton                 WhatsappInteractiveType = "button"
	WhatsappInteractiveTypeLocationRequestMessage WhatsappInteractiveType = "location_request_message"
	WhatsappInteractiveTypeFlow                   WhatsappInteractiveType = "flow"
)

type WhatsappInteractiveParam struct {
	Action WhatsappInteractiveActionParam `json:"action,omitzero"`
	Body   WhatsappInteractiveBodyParam   `json:"body,omitzero"`
	Footer WhatsappInteractiveFooterParam `json:"footer,omitzero"`
	Header WhatsappInteractiveHeaderParam `json:"header,omitzero"`
	// Any of "cta_url", "list", "carousel", "button", "location_request_message",
	// "flow".
	Type WhatsappInteractiveType `json:"type,omitzero"`
	paramObj
}

func (r WhatsappInteractiveParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionParam struct {
	Button            param.Opt[string]                        `json:"button,omitzero"`
	CatalogID         param.Opt[string]                        `json:"catalog_id,omitzero"`
	Mode              param.Opt[string]                        `json:"mode,omitzero"`
	Name              param.Opt[string]                        `json:"name,omitzero"`
	ProductRetailerID param.Opt[string]                        `json:"product_retailer_id,omitzero"`
	Buttons           []WhatsappInteractiveActionButtonParam   `json:"buttons,omitzero"`
	Cards             []WhatsappInteractiveActionCardParam     `json:"cards,omitzero"`
	Parameters        WhatsappInteractiveActionParametersParam `json:"parameters,omitzero"`
	Sections          []WhatsappInteractiveActionSectionParam  `json:"sections,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionButtonParam struct {
	Reply WhatsappInteractiveActionButtonsReplyParam `json:"reply,omitzero"`
	// Any of "reply".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionButtonParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionButtonParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionButtonParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappInteractiveActionButtonParam](
		"type", "reply",
	)
}

type WhatsappInteractiveActionButtonsReplyParam struct {
	// unique identifier for each button, 256 character maximum
	ID param.Opt[string] `json:"id,omitzero"`
	// button label, 20 character maximum
	Title param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionButtonsReplyParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionButtonsReplyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionButtonsReplyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCardParam struct {
	// unique index for each card (0-9)
	CardIndex param.Opt[int64]                          `json:"card_index,omitzero"`
	Action    WhatsappInteractiveActionCardsActionParam `json:"action,omitzero"`
	Body      WhatsappInteractiveActionCardsBodyParam   `json:"body,omitzero"`
	Header    WhatsappInteractiveActionCardsHeaderParam `json:"header,omitzero"`
	// Any of "cta_url".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionCardParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionCardParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionCardParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappInteractiveActionCardParam](
		"type", "cta_url",
	)
}

type WhatsappInteractiveActionCardsActionParam struct {
	// the unique ID of the catalog
	CatalogID param.Opt[string] `json:"catalog_id,omitzero"`
	// the unique retailer ID of the product
	ProductRetailerID param.Opt[string] `json:"product_retailer_id,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionCardsActionParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionCardsActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionCardsActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCardsBodyParam struct {
	// 160 character maximum, up to 2 line breaks
	Text param.Opt[string] `json:"text,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionCardsBodyParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionCardsBodyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionCardsBodyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionCardsHeaderParam struct {
	Image WhatsappMediaParam `json:"image,omitzero"`
	// Any of "image", "video".
	Type  string             `json:"type,omitzero"`
	Video WhatsappMediaParam `json:"video,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionCardsHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionCardsHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionCardsHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappInteractiveActionCardsHeaderParam](
		"type", "image", "video",
	)
}

type WhatsappInteractiveActionParametersParam struct {
	// button label text, 20 character maximum
	DisplayText param.Opt[string] `json:"display_text,omitzero"`
	// text of the button that opens the flow, 1-20 characters, no emoji. Required for
	// flow messages
	FlowCta param.Opt[string] `json:"flow_cta,omitzero"`
	// ID of the flow to open. Provide exactly one of flow_id or flow_name
	FlowID param.Opt[string] `json:"flow_id,omitzero"`
	// flow message version, must be 3. Required for flow messages
	FlowMessageVersion param.Opt[string] `json:"flow_message_version,omitzero"`
	// name of the flow to open. Provide exactly one of flow_id or flow_name
	FlowName param.Opt[string] `json:"flow_name,omitzero"`
	// business-generated identifier for the flow session. Returned in the flow
	// response for correlation
	FlowToken param.Opt[string] `json:"flow_token,omitzero"`
	// button URL to load when tapped by the user
	URL param.Opt[string] `json:"url,omitzero" format:"url"`
	// how the flow starts. navigate opens the screen in flow_action_payload;
	// data_exchange requests the first screen from the business's flow endpoint.
	// Defaults to navigate
	//
	// Any of "navigate", "data_exchange".
	FlowAction string `json:"flow_action,omitzero"`
	// optional initial screen and data. When omitted, the flow opens on its first
	// entry screen. Must be omitted when flow_action is data_exchange
	FlowActionPayload WhatsappInteractiveActionParametersFlowActionPayloadParam `json:"flow_action_payload,omitzero"`
	// use draft to test an unpublished flow. Defaults to published
	//
	// Any of "draft", "published".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionParametersParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionParametersParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionParametersParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappInteractiveActionParametersParam](
		"flow_action", "navigate", "data_exchange",
	)
	apijson.RegisterFieldValidator[WhatsappInteractiveActionParametersParam](
		"mode", "draft", "published",
	)
}

// optional initial screen and data. When omitted, the flow opens on its first
// entry screen. Must be omitted when flow_action is data_exchange
type WhatsappInteractiveActionParametersFlowActionPayloadParam struct {
	// ID of the first screen to show
	Screen param.Opt[string] `json:"screen,omitzero"`
	// input data for the first screen. Must be a non-empty object when provided
	Data map[string]any `json:"data,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionParametersFlowActionPayloadParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionParametersFlowActionPayloadParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionParametersFlowActionPayloadParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionSectionParam struct {
	// section title, 24 character maximum
	Title        param.Opt[string]                                   `json:"title,omitzero"`
	ProductItems []WhatsappInteractiveActionSectionsProductItemParam `json:"product_items,omitzero"`
	Rows         []WhatsappInteractiveActionSectionsRowParam         `json:"rows,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionSectionParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionSectionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionSectionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionSectionsProductItemParam struct {
	ProductRetailerID param.Opt[string] `json:"product_retailer_id,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionSectionsProductItemParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionSectionsProductItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionSectionsProductItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveActionSectionsRowParam struct {
	// arbitrary string identifying the row, 200 character maximum
	ID param.Opt[string] `json:"id,omitzero"`
	// row description, 72 character maximum
	Description param.Opt[string] `json:"description,omitzero"`
	// row title, 24 character maximum
	Title param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r WhatsappInteractiveActionSectionsRowParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveActionSectionsRowParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveActionSectionsRowParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveBodyParam struct {
	// body text, 1024 character maximum
	Text param.Opt[string] `json:"text,omitzero"`
	paramObj
}

func (r WhatsappInteractiveBodyParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveBodyParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveBodyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappInteractiveFooterParam struct {
	// footer text, 60 character maximum
	Text param.Opt[string] `json:"text,omitzero"`
	paramObj
}

func (r WhatsappInteractiveFooterParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveFooterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveFooterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Type is required.
type WhatsappInteractiveHeaderParam struct {
	// header type. Required when a header is provided; the matching document, image,
	// text, or video field must be set
	//
	// Any of "document", "image", "text", "video".
	Type    string            `json:"type,omitzero" api:"required"`
	SubText param.Opt[string] `json:"sub_text,omitzero"`
	// header text, 60 character maximum
	Text     param.Opt[string]  `json:"text,omitzero"`
	Document WhatsappMediaParam `json:"document,omitzero"`
	Image    WhatsappMediaParam `json:"image,omitzero"`
	Video    WhatsappMediaParam `json:"video,omitzero"`
	paramObj
}

func (r WhatsappInteractiveHeaderParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappInteractiveHeaderParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappInteractiveHeaderParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappInteractiveHeaderParam](
		"type", "document", "image", "text", "video",
	)
}

type WhatsappLocation struct {
	Address   string `json:"address"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Name      string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappLocation) RawJSON() string { return r.JSON.raw }
func (r *WhatsappLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WhatsappLocation to a WhatsappLocationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WhatsappLocationParam.Overrides()
func (r WhatsappLocation) ToParam() WhatsappLocationParam {
	return param.Override[WhatsappLocationParam](json.RawMessage(r.RawJSON()))
}

type WhatsappLocationParam struct {
	Address   param.Opt[string] `json:"address,omitzero"`
	Latitude  param.Opt[string] `json:"latitude,omitzero"`
	Longitude param.Opt[string] `json:"longitude,omitzero"`
	Name      param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r WhatsappLocationParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappLocationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMedia struct {
	// media caption
	Caption string `json:"caption"`
	// file name with extension
	Filename string `json:"filename"`
	// media URL
	Link string `json:"link" format:"url"`
	// true if voice message
	Voice bool `json:"voice"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caption     respjson.Field
		Filename    respjson.Field
		Link        respjson.Field
		Voice       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMedia) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WhatsappMedia to a WhatsappMediaParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WhatsappMediaParam.Overrides()
func (r WhatsappMedia) ToParam() WhatsappMediaParam {
	return param.Override[WhatsappMediaParam](json.RawMessage(r.RawJSON()))
}

type WhatsappMediaParam struct {
	// media caption
	Caption param.Opt[string] `json:"caption,omitzero"`
	// file name with extension
	Filename param.Opt[string] `json:"filename,omitzero"`
	// media URL
	Link param.Opt[string] `json:"link,omitzero" format:"url"`
	// true if voice message
	Voice param.Opt[bool] `json:"voice,omitzero"`
	paramObj
}

func (r WhatsappMediaParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMediaParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMediaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageContent struct {
	Audio WhatsappMedia `json:"audio"`
	// custom data to return with status update
	BizOpaqueCallbackData string              `json:"biz_opaque_callback_data"`
	Contacts              []WhatsappContact   `json:"contacts"`
	Document              WhatsappMedia       `json:"document"`
	Image                 WhatsappMedia       `json:"image"`
	Interactive           WhatsappInteractive `json:"interactive"`
	Location              WhatsappLocation    `json:"location"`
	Reaction              WhatsappReaction    `json:"reaction"`
	Sticker               WhatsappMedia       `json:"sticker"`
	// Template message object. Provide either template_id or name + language to
	// identify the template.
	Template WhatsappMessageContentTemplate `json:"template"`
	// Text message content. Can only be sent within a 24-hour customer service window.
	Text WhatsappMessageContentText `json:"text"`
	// Any of "audio", "document", "image", "sticker", "video", "interactive",
	// "location", "template", "reaction", "contacts", "text".
	Type  WhatsappMessageContentType `json:"type"`
	Video WhatsappMedia              `json:"video"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Audio                 respjson.Field
		BizOpaqueCallbackData respjson.Field
		Contacts              respjson.Field
		Document              respjson.Field
		Image                 respjson.Field
		Interactive           respjson.Field
		Location              respjson.Field
		Reaction              respjson.Field
		Sticker               respjson.Field
		Template              respjson.Field
		Text                  respjson.Field
		Type                  respjson.Field
		Video                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContent) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WhatsappMessageContent to a WhatsappMessageContentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WhatsappMessageContentParam.Overrides()
func (r WhatsappMessageContent) ToParam() WhatsappMessageContentParam {
	return param.Override[WhatsappMessageContentParam](json.RawMessage(r.RawJSON()))
}

// Template message object. Provide either template_id or name + language to
// identify the template.
type WhatsappMessageContentTemplate struct {
	// Template parameter values for header, body, and button components.
	Components []WhatsappMessageContentTemplateComponent `json:"components"`
	// Template language. Required unless template_id is provided.
	Language WhatsappMessageContentTemplateLanguage `json:"language"`
	// Template name as registered with Meta. Required unless template_id is provided.
	Name string `json:"name"`
	// Telnyx template ID (the id field from template list/get responses). When
	// provided, name and language are resolved automatically.
	TemplateID string `json:"template_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Components  respjson.Field
		Language    respjson.Field
		Name        respjson.Field
		TemplateID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContentTemplate) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContentTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageContentTemplateComponent struct {
	// Button index (required for button components)
	Index      int64                                               `json:"index"`
	Parameters []WhatsappMessageContentTemplateComponentsParameter `json:"parameters"`
	// Any of "quick_reply", "url", "flow".
	SubType string `json:"sub_type"`
	// Any of "header", "body", "button".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		Parameters  respjson.Field
		SubType     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContentTemplateComponent) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContentTemplateComponent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageContentTemplateComponentsParameter struct {
	// Flow button parameters. Used with type action on a flow button component
	Action WhatsappMessageContentTemplateComponentsParametersAction `json:"action"`
	Text   string                                                   `json:"text"`
	// Any of "text", "image", "video", "document", "currency", "date_time", "action".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Text        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContentTemplateComponentsParameter) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContentTemplateComponentsParameter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Flow button parameters. Used with type action on a flow button component
type WhatsappMessageContentTemplateComponentsParametersAction struct {
	// input data for the first screen of the flow
	FlowActionData map[string]any `json:"flow_action_data"`
	// business-generated identifier for the flow session. Returned in the flow
	// response for correlation
	FlowToken string `json:"flow_token"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FlowActionData respjson.Field
		FlowToken      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContentTemplateComponentsParametersAction) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContentTemplateComponentsParametersAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template language. Required unless template_id is provided.
type WhatsappMessageContentTemplateLanguage struct {
	// Language code (e.g. en_US)
	Code   string `json:"code" api:"required"`
	Policy string `json:"policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Policy      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContentTemplateLanguage) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContentTemplateLanguage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text message content. Can only be sent within a 24-hour customer service window.
type WhatsappMessageContentText struct {
	// The text message body.
	Body string `json:"body" api:"required"`
	// Whether to show a URL preview in the message.
	PreviewURL bool `json:"preview_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		PreviewURL  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappMessageContentText) RawJSON() string { return r.JSON.raw }
func (r *WhatsappMessageContentText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageContentType string

const (
	WhatsappMessageContentTypeAudio       WhatsappMessageContentType = "audio"
	WhatsappMessageContentTypeDocument    WhatsappMessageContentType = "document"
	WhatsappMessageContentTypeImage       WhatsappMessageContentType = "image"
	WhatsappMessageContentTypeSticker     WhatsappMessageContentType = "sticker"
	WhatsappMessageContentTypeVideo       WhatsappMessageContentType = "video"
	WhatsappMessageContentTypeInteractive WhatsappMessageContentType = "interactive"
	WhatsappMessageContentTypeLocation    WhatsappMessageContentType = "location"
	WhatsappMessageContentTypeTemplate    WhatsappMessageContentType = "template"
	WhatsappMessageContentTypeReaction    WhatsappMessageContentType = "reaction"
	WhatsappMessageContentTypeContacts    WhatsappMessageContentType = "contacts"
	WhatsappMessageContentTypeText        WhatsappMessageContentType = "text"
)

type WhatsappMessageContentParam struct {
	// custom data to return with status update
	BizOpaqueCallbackData param.Opt[string]        `json:"biz_opaque_callback_data,omitzero"`
	Audio                 WhatsappMediaParam       `json:"audio,omitzero"`
	Contacts              []WhatsappContactParam   `json:"contacts,omitzero"`
	Document              WhatsappMediaParam       `json:"document,omitzero"`
	Image                 WhatsappMediaParam       `json:"image,omitzero"`
	Interactive           WhatsappInteractiveParam `json:"interactive,omitzero"`
	Location              WhatsappLocationParam    `json:"location,omitzero"`
	Reaction              WhatsappReactionParam    `json:"reaction,omitzero"`
	Sticker               WhatsappMediaParam       `json:"sticker,omitzero"`
	// Template message object. Provide either template_id or name + language to
	// identify the template.
	Template WhatsappMessageContentTemplateParam `json:"template,omitzero"`
	// Text message content. Can only be sent within a 24-hour customer service window.
	Text WhatsappMessageContentTextParam `json:"text,omitzero"`
	// Any of "audio", "document", "image", "sticker", "video", "interactive",
	// "location", "template", "reaction", "contacts", "text".
	Type  WhatsappMessageContentType `json:"type,omitzero"`
	Video WhatsappMediaParam         `json:"video,omitzero"`
	paramObj
}

func (r WhatsappMessageContentParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template message object. Provide either template_id or name + language to
// identify the template.
type WhatsappMessageContentTemplateParam struct {
	// Template name as registered with Meta. Required unless template_id is provided.
	Name param.Opt[string] `json:"name,omitzero"`
	// Telnyx template ID (the id field from template list/get responses). When
	// provided, name and language are resolved automatically.
	TemplateID param.Opt[string] `json:"template_id,omitzero"`
	// Template parameter values for header, body, and button components.
	Components []WhatsappMessageContentTemplateComponentParam `json:"components,omitzero"`
	// Template language. Required unless template_id is provided.
	Language WhatsappMessageContentTemplateLanguageParam `json:"language,omitzero"`
	paramObj
}

func (r WhatsappMessageContentTemplateParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentTemplateParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentTemplateParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappMessageContentTemplateComponentParam struct {
	// Button index (required for button components)
	Index      param.Opt[int64]                                         `json:"index,omitzero"`
	Parameters []WhatsappMessageContentTemplateComponentsParameterParam `json:"parameters,omitzero"`
	// Any of "quick_reply", "url", "flow".
	SubType string `json:"sub_type,omitzero"`
	// Any of "header", "body", "button".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WhatsappMessageContentTemplateComponentParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentTemplateComponentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentTemplateComponentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappMessageContentTemplateComponentParam](
		"sub_type", "quick_reply", "url", "flow",
	)
	apijson.RegisterFieldValidator[WhatsappMessageContentTemplateComponentParam](
		"type", "header", "body", "button",
	)
}

type WhatsappMessageContentTemplateComponentsParameterParam struct {
	Text param.Opt[string] `json:"text,omitzero"`
	// Flow button parameters. Used with type action on a flow button component
	Action WhatsappMessageContentTemplateComponentsParametersActionParam `json:"action,omitzero"`
	// Any of "text", "image", "video", "document", "currency", "date_time", "action".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WhatsappMessageContentTemplateComponentsParameterParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentTemplateComponentsParameterParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentTemplateComponentsParameterParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WhatsappMessageContentTemplateComponentsParameterParam](
		"type", "text", "image", "video", "document", "currency", "date_time", "action",
	)
}

// Flow button parameters. Used with type action on a flow button component
type WhatsappMessageContentTemplateComponentsParametersActionParam struct {
	// business-generated identifier for the flow session. Returned in the flow
	// response for correlation
	FlowToken param.Opt[string] `json:"flow_token,omitzero"`
	// input data for the first screen of the flow
	FlowActionData map[string]any `json:"flow_action_data,omitzero"`
	paramObj
}

func (r WhatsappMessageContentTemplateComponentsParametersActionParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentTemplateComponentsParametersActionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentTemplateComponentsParametersActionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template language. Required unless template_id is provided.
//
// The property Code is required.
type WhatsappMessageContentTemplateLanguageParam struct {
	// Language code (e.g. en_US)
	Code   string            `json:"code" api:"required"`
	Policy param.Opt[string] `json:"policy,omitzero"`
	paramObj
}

func (r WhatsappMessageContentTemplateLanguageParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentTemplateLanguageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentTemplateLanguageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text message content. Can only be sent within a 24-hour customer service window.
//
// The property Body is required.
type WhatsappMessageContentTextParam struct {
	// The text message body.
	Body string `json:"body" api:"required"`
	// Whether to show a URL preview in the message.
	PreviewURL param.Opt[bool] `json:"preview_url,omitzero"`
	paramObj
}

func (r WhatsappMessageContentTextParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappMessageContentTextParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappMessageContentTextParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WhatsappReaction struct {
	Emoji     string `json:"emoji"`
	MessageID string `json:"message_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Emoji       respjson.Field
		MessageID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WhatsappReaction) RawJSON() string { return r.JSON.raw }
func (r *WhatsappReaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WhatsappReaction to a WhatsappReactionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WhatsappReactionParam.Overrides()
func (r WhatsappReaction) ToParam() WhatsappReactionParam {
	return param.Override[WhatsappReactionParam](json.RawMessage(r.RawJSON()))
}

type WhatsappReactionParam struct {
	Emoji     param.Opt[string] `json:"emoji,omitzero"`
	MessageID param.Opt[string] `json:"message_id,omitzero"`
	paramObj
}

func (r WhatsappReactionParam) MarshalJSON() (data []byte, err error) {
	type shadow WhatsappReactionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WhatsappReactionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageGetResponse struct {
	Data MessageGetResponseDataUnion `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageGetResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnion contains all possible properties and values from
// [OutboundMessagePayload], [MessagingInboundMessagePayload].
//
// Use the [MessageGetResponseDataUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type MessageGetResponseDataUnion struct {
	ID string `json:"id"`
	// This field is a union of [OutboundMessagePayloadBody],
	// [MessagingInboundMessagePayloadBody]
	Body MessageGetResponseDataUnionBody `json:"body"`
	// This field is a union of [[]OutboundMessagePayloadCc],
	// [[]MessagingInboundMessagePayloadCc]
	Cc MessageGetResponseDataUnionCc `json:"cc"`
	// This field is from variant [OutboundMessagePayload].
	ChildMessageID string    `json:"child_message_id"`
	CompletedAt    time.Time `json:"completed_at"`
	// This field is a union of [OutboundMessagePayloadCost],
	// [MessagingInboundMessagePayloadCost]
	Cost MessageGetResponseDataUnionCost `json:"cost"`
	// This field is a union of [OutboundMessagePayloadCostBreakdown],
	// [MessagingInboundMessagePayloadCostBreakdown]
	CostBreakdown MessageGetResponseDataUnionCostBreakdown `json:"cost_breakdown"`
	// Any of "outbound", "inbound".
	Direction string                     `json:"direction"`
	Encoding  string                     `json:"encoding"`
	Errors    []MessagingError0b38e7044b `json:"errors"`
	// This field is a union of [OutboundMessagePayloadFrom],
	// [MessagingInboundMessagePayloadFrom]
	From MessageGetResponseDataUnionFrom `json:"from"`
	// This field is a union of [[]OutboundMessagePayloadMedia],
	// [[]MessagingInboundMessagePayloadMedia]
	Media              MessageGetResponseDataUnionMedia `json:"media"`
	MessagingProfileID string                           `json:"messaging_profile_id"`
	NumChars           int64                            `json:"num_chars"`
	OrganizationID     string                           `json:"organization_id"`
	// This field is from variant [OutboundMessagePayload].
	ParentMessageID string    `json:"parent_message_id"`
	Parts           int64     `json:"parts"`
	ReceivedAt      time.Time `json:"received_at"`
	RecordType      string    `json:"record_type"`
	SentAt          time.Time `json:"sent_at"`
	// This field is from variant [OutboundMessagePayload].
	SmartEncodingApplied  bool     `json:"smart_encoding_applied"`
	Subject               string   `json:"subject"`
	Tags                  []string `json:"tags"`
	TcrCampaignBillable   bool     `json:"tcr_campaign_billable"`
	TcrCampaignID         string   `json:"tcr_campaign_id"`
	TcrCampaignRegistered string   `json:"tcr_campaign_registered"`
	// This field is from variant [OutboundMessagePayload].
	TemplateID string `json:"template_id"`
	// This field is from variant [OutboundMessagePayload].
	TemplateName string `json:"template_name"`
	Text         string `json:"text"`
	// This field is a union of [[]OutboundMessagePayloadTo],
	// [MessagingInboundMessagePayloadToUnion]
	To         MessageGetResponseDataUnionTo `json:"to"`
	Type       string                        `json:"type"`
	ValidUntil time.Time                     `json:"valid_until"`
	// This field is from variant [OutboundMessagePayload].
	WaitSeconds        float64 `json:"wait_seconds"`
	WebhookFailoverURL string  `json:"webhook_failover_url"`
	WebhookURL         string  `json:"webhook_url"`
	// This field is from variant [MessagingInboundMessagePayload].
	AutoresponseType string `json:"autoresponse_type"`
	JSON             struct {
		ID                    respjson.Field
		Body                  respjson.Field
		Cc                    respjson.Field
		ChildMessageID        respjson.Field
		CompletedAt           respjson.Field
		Cost                  respjson.Field
		CostBreakdown         respjson.Field
		Direction             respjson.Field
		Encoding              respjson.Field
		Errors                respjson.Field
		From                  respjson.Field
		Media                 respjson.Field
		MessagingProfileID    respjson.Field
		NumChars              respjson.Field
		OrganizationID        respjson.Field
		ParentMessageID       respjson.Field
		Parts                 respjson.Field
		ReceivedAt            respjson.Field
		RecordType            respjson.Field
		SentAt                respjson.Field
		SmartEncodingApplied  respjson.Field
		Subject               respjson.Field
		Tags                  respjson.Field
		TcrCampaignBillable   respjson.Field
		TcrCampaignID         respjson.Field
		TcrCampaignRegistered respjson.Field
		TemplateID            respjson.Field
		TemplateName          respjson.Field
		Text                  respjson.Field
		To                    respjson.Field
		Type                  respjson.Field
		ValidUntil            respjson.Field
		WaitSeconds           respjson.Field
		WebhookFailoverURL    respjson.Field
		WebhookURL            respjson.Field
		AutoresponseType      respjson.Field
		raw                   string
	} `json:"-"`
}

// anyMessageGetResponseData is implemented by each variant of
// [MessageGetResponseDataUnion] to add type safety for the return type of
// [MessageGetResponseDataUnion.AsAny]
type anyMessageGetResponseData interface {
	implMessageGetResponseDataUnion()
}

func (OutboundMessagePayload) implMessageGetResponseDataUnion()         {}
func (MessagingInboundMessagePayload) implMessageGetResponseDataUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := MessageGetResponseDataUnion.AsAny().(type) {
//	case telnyx.OutboundMessagePayload:
//	case telnyx.MessagingInboundMessagePayload:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u MessageGetResponseDataUnion) AsAny() anyMessageGetResponseData {
	switch u.Direction {
	case "outbound":
		return u.AsOutbound()
	case "inbound":
		return u.AsInbound()
	}
	return nil
}

func (u MessageGetResponseDataUnion) AsOutbound() (v OutboundMessagePayload) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessageGetResponseDataUnion) AsInbound() (v MessagingInboundMessagePayload) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MessageGetResponseDataUnion) RawJSON() string { return u.JSON.raw }

func (r *MessageGetResponseDataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionBody is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionBody provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
type MessageGetResponseDataUnionBody struct {
	// This field is a union of [string], [MessagingInboundMessagePayloadBodyTextUnion]
	Text MessageGetResponseDataUnionBodyText `json:"text"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	ID string `json:"id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Edit MessagingInboundMessagePayloadBodyEdit `json:"edit"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	ForeignID string `json:"foreign_id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	From string `json:"from"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	FromUserID string `json:"from_user_id"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Location MessagingInboundMessagePayloadBodyLocation `json:"location"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Revoke MessagingInboundMessagePayloadBodyRevoke `json:"revoke"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	SuggestionResponse MessagingInboundMessagePayloadBodySuggestionResponse `json:"suggestion_response"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Timestamp string `json:"timestamp"`
	// This field is from variant [MessagingInboundMessagePayloadBody].
	Type string `json:"type"`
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

func (r *MessageGetResponseDataUnionBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionBodyText is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionBodyText provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type MessageGetResponseDataUnionBodyText struct {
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

func (r *MessageGetResponseDataUnionBodyText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionCc is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionCc provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadCcArray
// OfMessagingInboundMessagePayloadCcArray]
type MessageGetResponseDataUnionCc struct {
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

func (r *MessageGetResponseDataUnionCc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionCost is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionCost provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
type MessageGetResponseDataUnionCost struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *MessageGetResponseDataUnionCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionCostBreakdown is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionCostBreakdown provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
type MessageGetResponseDataUnionCostBreakdown struct {
	// This field is a union of [OutboundMessagePayloadCostBreakdownCarrierFee],
	// [MessagingInboundMessagePayloadCostBreakdownCarrierFee]
	CarrierFee MessageGetResponseDataUnionCostBreakdownCarrierFee `json:"carrier_fee"`
	// This field is a union of [OutboundMessagePayloadCostBreakdownRate],
	// [MessagingInboundMessagePayloadCostBreakdownRate]
	Rate MessageGetResponseDataUnionCostBreakdownRate `json:"rate"`
	JSON struct {
		CarrierFee respjson.Field
		Rate       respjson.Field
		raw        string
	} `json:"-"`
}

func (r *MessageGetResponseDataUnionCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionCostBreakdownCarrierFee is an implicit subunion of
// [MessageGetResponseDataUnion].
// MessageGetResponseDataUnionCostBreakdownCarrierFee provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
type MessageGetResponseDataUnionCostBreakdownCarrierFee struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *MessageGetResponseDataUnionCostBreakdownCarrierFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionCostBreakdownRate is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionCostBreakdownRate
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
type MessageGetResponseDataUnionCostBreakdownRate struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	JSON     struct {
		Amount   respjson.Field
		Currency respjson.Field
		raw      string
	} `json:"-"`
}

func (r *MessageGetResponseDataUnionCostBreakdownRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionFrom is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionFrom provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
type MessageGetResponseDataUnionFrom struct {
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
		AgentID     respjson.Field
		AgentName   respjson.Field
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		raw         string
	} `json:"-"`
}

func (r *MessageGetResponseDataUnionFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionMedia is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionMedia provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadMedia
// OfMessagingInboundMessagePayloadMedia]
type MessageGetResponseDataUnionMedia struct {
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

func (r *MessageGetResponseDataUnionMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MessageGetResponseDataUnionTo is an implicit subunion of
// [MessageGetResponseDataUnion]. MessageGetResponseDataUnionTo provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [MessageGetResponseDataUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfOutboundMessagePayloadToArray OfRecipientList OfString]
type MessageGetResponseDataUnionTo struct {
	// This field will be present if the value is a [[]OutboundMessagePayloadTo]
	// instead of an object.
	OfOutboundMessagePayloadToArray []OutboundMessagePayloadTo `json:",inline"`
	// This field will be present if the value is a
	// [[]MessagingInboundMessagePayloadToRecipientListItem] instead of an object.
	OfRecipientList []MessagingInboundMessagePayloadToRecipientListItem `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	JSON     struct {
		OfOutboundMessagePayloadToArray respjson.Field
		OfRecipientList                 respjson.Field
		OfString                        respjson.Field
		raw                             string
	} `json:"-"`
}

func (r *MessageGetResponseDataUnionTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelScheduledResponse struct {
	// Identifies the type of resource.
	ID string                             `json:"id" format:"uuid"`
	Cc []MessageCancelScheduledResponseCc `json:"cc"`
	// ISO 8601 formatted date indicating when the message was finalized.
	CompletedAt time.Time                          `json:"completed_at" api:"nullable" format:"date-time"`
	Cost        MessageCancelScheduledResponseCost `json:"cost" api:"nullable"`
	// Detailed breakdown of the message cost components.
	CostBreakdown MessageCancelScheduledResponseCostBreakdown `json:"cost_breakdown" api:"nullable"`
	// The direction of the message. Inbound messages are sent to you whereas outbound
	// messages are sent from you.
	//
	// Any of "outbound".
	Direction MessageCancelScheduledResponseDirection `json:"direction"`
	// Encoding scheme used for the message body.
	Encoding string `json:"encoding"`
	// These errors may point at addressees when referring to unsuccessful/unconfirmed
	// delivery statuses.
	Errors []MessagingError0b38e7044b            `json:"errors"`
	From   MessageCancelScheduledResponseFrom    `json:"from"`
	Media  []MessageCancelScheduledResponseMedia `json:"media"`
	// Unique identifier for a messaging profile.
	MessagingProfileID string `json:"messaging_profile_id"`
	// The number of characters in the message text
	NumChars int64 `json:"num_chars"`
	// The id of the organization the messaging profile belongs to.
	OrganizationID string `json:"organization_id" format:"uuid"`
	// Number of parts into which the message's body must be split.
	Parts int64 `json:"parts"`
	// ISO 8601 formatted date indicating when the message request was received.
	ReceivedAt time.Time `json:"received_at" format:"date-time"`
	// Identifies the type of the resource.
	//
	// Any of "message".
	RecordType MessageCancelScheduledResponseRecordType `json:"record_type"`
	// ISO 8601 formatted date indicating when the message was sent.
	SentAt time.Time `json:"sent_at" api:"nullable" format:"date-time"`
	// Indicates whether smart encoding was applied to this message. When `true`, one
	// or more Unicode characters were automatically replaced with GSM-7 equivalents to
	// reduce segment count and cost. The original message text is preserved in
	// webhooks.
	SmartEncodingApplied bool `json:"smart_encoding_applied"`
	// Subject of multimedia message
	Subject string `json:"subject" api:"nullable"`
	// Tags associated with the resource.
	Tags []string `json:"tags"`
	// Indicates whether the TCR campaign is billable.
	TcrCampaignBillable bool `json:"tcr_campaign_billable"`
	// The Campaign Registry (TCR) campaign ID associated with the message.
	TcrCampaignID string `json:"tcr_campaign_id" api:"nullable"`
	// The registration status of the TCR campaign.
	TcrCampaignRegistered string `json:"tcr_campaign_registered" api:"nullable"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text string                             `json:"text"`
	To   []MessageCancelScheduledResponseTo `json:"to"`
	// The type of message.
	//
	// Any of "SMS", "MMS".
	Type MessageCancelScheduledResponseType `json:"type"`
	// Message must be out of the queue by this time or else it will be discarded and
	// marked as 'sending_failed'. Once the message moves out of the queue, this field
	// will be nulled
	ValidUntil time.Time `json:"valid_until" api:"nullable" format:"date-time"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL string `json:"webhook_failover_url" api:"nullable" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL string `json:"webhook_url" api:"nullable" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		Cc                    respjson.Field
		CompletedAt           respjson.Field
		Cost                  respjson.Field
		CostBreakdown         respjson.Field
		Direction             respjson.Field
		Encoding              respjson.Field
		Errors                respjson.Field
		From                  respjson.Field
		Media                 respjson.Field
		MessagingProfileID    respjson.Field
		NumChars              respjson.Field
		OrganizationID        respjson.Field
		Parts                 respjson.Field
		ReceivedAt            respjson.Field
		RecordType            respjson.Field
		SentAt                respjson.Field
		SmartEncodingApplied  respjson.Field
		Subject               respjson.Field
		Tags                  respjson.Field
		TcrCampaignBillable   respjson.Field
		TcrCampaignID         respjson.Field
		TcrCampaignRegistered respjson.Field
		Text                  respjson.Field
		To                    respjson.Field
		Type                  respjson.Field
		ValidUntil            respjson.Field
		WebhookFailoverURL    respjson.Field
		WebhookURL            respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelScheduledResponseCc struct {
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Receiving address (+E.164 formatted phone number or short code).
	PhoneNumber string `json:"phone_number"`
	// The delivery status of the message.
	//
	// Any of "scheduled", "queued", "sending", "sent", "cancelled", "expired",
	// "sending_failed", "delivery_unconfirmed", "delivered", "delivery_failed".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseCc) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseCc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelScheduledResponseCost struct {
	// The amount deducted from your account.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseCost) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Detailed breakdown of the message cost components.
type MessageCancelScheduledResponseCostBreakdown struct {
	CarrierFee MessageCancelScheduledResponseCostBreakdownCarrierFee `json:"carrier_fee"`
	Rate       MessageCancelScheduledResponseCostBreakdownRate       `json:"rate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CarrierFee  respjson.Field
		Rate        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseCostBreakdown) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseCostBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelScheduledResponseCostBreakdownCarrierFee struct {
	// The carrier fee amount.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseCostBreakdownCarrierFee) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseCostBreakdownCarrierFee) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelScheduledResponseCostBreakdownRate struct {
	// The rate amount applied.
	Amount string `json:"amount"`
	// The ISO 4217 currency identifier.
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseCostBreakdownRate) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseCostBreakdownRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The direction of the message. Inbound messages are sent to you whereas outbound
// messages are sent from you.
type MessageCancelScheduledResponseDirection string

const (
	MessageCancelScheduledResponseDirectionOutbound MessageCancelScheduledResponseDirection = "outbound"
)

type MessageCancelScheduledResponseFrom struct {
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short
	// code).
	PhoneNumber string `json:"phone_number"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseFrom) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageCancelScheduledResponseMedia struct {
	// The MIME type of the requested media.
	ContentType string `json:"content_type" api:"nullable"`
	// The SHA256 hash of the requested media.
	Sha256 string `json:"sha256" api:"nullable"`
	// The size of the requested media.
	Size int64 `json:"size" api:"nullable"`
	// The url of the media requested to be sent.
	URL string `json:"url" format:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentType respjson.Field
		Sha256      respjson.Field
		Size        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseMedia) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type MessageCancelScheduledResponseRecordType string

const (
	MessageCancelScheduledResponseRecordTypeMessage MessageCancelScheduledResponseRecordType = "message"
)

type MessageCancelScheduledResponseTo struct {
	// The carrier of the receiver.
	Carrier string `json:"carrier"`
	// The line-type of the receiver.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Receiving address (+E.164 formatted phone number or short code).
	PhoneNumber string `json:"phone_number"`
	// The delivery status of the message.
	//
	// Any of "scheduled", "queued", "sending", "sent", "cancelled", "expired",
	// "sending_failed", "delivery_unconfirmed", "delivered", "delivery_failed".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageCancelScheduledResponseTo) RawJSON() string { return r.JSON.raw }
func (r *MessageCancelScheduledResponseTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of message.
type MessageCancelScheduledResponseType string

const (
	MessageCancelScheduledResponseTypeSMS MessageCancelScheduledResponseType = "SMS"
	MessageCancelScheduledResponseTypeMms MessageCancelScheduledResponseType = "MMS"
)

type MessageGetGroupMessagesResponse struct {
	Data []OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageGetGroupMessagesResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageGetGroupMessagesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendResponse struct {
	Data OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendGroupMmsResponse struct {
	Data OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendGroupMmsResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendGroupMmsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendLongCodeResponse struct {
	Data OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendLongCodeResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendLongCodeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendNumberPoolResponse struct {
	Data OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendNumberPoolResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendNumberPoolResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendShortCodeResponse struct {
	Data OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendShortCodeResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendShortCodeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendWithAlphanumericSenderResponse struct {
	Data OutboundMessagePayload `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageSendWithAlphanumericSenderResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageSendWithAlphanumericSenderResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageWhatsappResponse struct {
	Data MessageWhatsappResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageWhatsappResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageWhatsappResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageWhatsappResponseData struct {
	// message ID
	ID                 string                          `json:"id"`
	Body               WhatsappMessageContent          `json:"body"`
	Direction          string                          `json:"direction"`
	Encoding           string                          `json:"encoding"`
	From               MessageWhatsappResponseDataFrom `json:"from"`
	MessagingProfileID string                          `json:"messaging_profile_id"`
	OrganizationID     string                          `json:"organization_id"`
	ReceivedAt         time.Time                       `json:"received_at" format:"date-time"`
	RecordType         string                          `json:"record_type"`
	To                 []RcsToItem                     `json:"to"`
	Type               string                          `json:"type"`
	// Seconds the message is queued due to rate limiting before being sent to the
	// carrier. Represents the maximum wait across all applicable rate limits (account,
	// carrier, campaign). 0.0 = no queuing delay.
	WaitSeconds float64 `json:"wait_seconds" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Body               respjson.Field
		Direction          respjson.Field
		Encoding           respjson.Field
		From               respjson.Field
		MessagingProfileID respjson.Field
		OrganizationID     respjson.Field
		ReceivedAt         respjson.Field
		RecordType         respjson.Field
		To                 respjson.Field
		Type               respjson.Field
		WaitSeconds        respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageWhatsappResponseData) RawJSON() string { return r.JSON.raw }
func (r *MessageWhatsappResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageWhatsappResponseDataFrom struct {
	// The carrier of the sender.
	Carrier string `json:"carrier"`
	// The line-type of the sender.
	//
	// Any of "Wireline", "Wireless", "VoWiFi", "VoIP", "Pre-Paid Wireless", "".
	LineType string `json:"line_type"`
	// Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short
	// code).
	PhoneNumber string `json:"phone_number"`
	// Any of "received", "delivered".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Carrier     respjson.Field
		LineType    respjson.Field
		PhoneNumber respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageWhatsappResponseDataFrom) RawJSON() string { return r.JSON.raw }
func (r *MessageWhatsappResponseDataFrom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendParams struct {
	// Receiving address (+E.164 formatted phone number or short code).
	To string `json:"to" api:"required"`
	// ISO 8601 formatted date indicating when to send the message - accurate up till a
	// minute.
	//
	// The `send_at` timestamp must be in ISO 8601 format ending in `Z` (UTC), at least
	// 5 minutes and no more than 5 days in the future.
	SendAt param.Opt[time.Time] `json:"send_at,omitzero" format:"date-time"`
	// When `true`, rejects the request with error `40328` if `text` is longer than 765
	// characters and can be encoded as GSM-7, or longer than 670 characters otherwise.
	// This is a character limit on `text` as submitted, before `encoding` or smart
	// encoding is applied, not a count of the parts the message is sent in. Not
	// applied to MMS or to messages sent from an alphanumeric sender ID.
	AutoDetect param.Opt[bool] `json:"auto_detect,omitzero"`
	// Sending address (+E.164 formatted phone number, alphanumeric sender ID, or short
	// code).
	//
	// **Required if sending with a phone number, short code, or alphanumeric sender
	// ID.**
	From param.Opt[string] `json:"from,omitzero"`
	// Unique identifier for a messaging profile.
	//
	// **Required if sending via number pool or with an alphanumeric sender ID.**
	MessagingProfileID param.Opt[string] `json:"messaging_profile_id,omitzero"`
	// Subject of multimedia message
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text param.Opt[string] `json:"text,omitzero"`
	// If the profile this number is associated with has webhooks, use them for
	// delivery notifications. If webhooks are also specified on the message itself,
	// they will be attempted first, then those on the profile.
	UseProfileWebhooks param.Opt[bool] `json:"use_profile_webhooks,omitzero"`
	// The number of milliseconds for which the message is valid for delivery. Note:
	// despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1
	// hour).
	ValidityPeriodSecs param.Opt[float64] `json:"validity_period_secs,omitzero"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL     param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Encoding to use for the message. `auto` (default) uses smart encoding to
	// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
	// (returns 400 if message contains characters that cannot be encoded). `ucs2`
	// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
	// messaging profile's `smart_encoding` setting.
	//
	// Any of "auto", "gsm7", "ucs2".
	Encoding MessageSendParamsEncoding `json:"encoding,omitzero"`
	// A list of media URLs. The sum of the sizes of all `media_url`s must be no more
	// than 5 MiB.
	//
	// **Required for MMS**
	MediaURLs []string `json:"media_urls,omitzero" format:"url"`
	// A list of user-defined tags to help organize and report on messages.
	Tags []string `json:"tags,omitzero"`
	// The protocol for sending the message, either SMS or MMS.
	//
	// Any of "SMS", "MMS".
	Type MessageSendParamsType `json:"type,omitzero"`
	paramObj
}

func (r MessageSendParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Encoding to use for the message. `auto` (default) uses smart encoding to
// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
// (returns 400 if message contains characters that cannot be encoded). `ucs2`
// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
// messaging profile's `smart_encoding` setting.
type MessageSendParamsEncoding string

const (
	MessageSendParamsEncodingAuto MessageSendParamsEncoding = "auto"
	MessageSendParamsEncodingGsm7 MessageSendParamsEncoding = "gsm7"
	MessageSendParamsEncodingUcs2 MessageSendParamsEncoding = "ucs2"
)

// The protocol for sending the message, either SMS or MMS.
type MessageSendParamsType string

const (
	MessageSendParamsTypeSMS MessageSendParamsType = "SMS"
	MessageSendParamsTypeMms MessageSendParamsType = "MMS"
)

type MessageSendGroupMmsParams struct {
	// Phone number, in +E.164 format, used to send the message.
	From string `json:"from" api:"required"`
	// A list of destinations. No more than 8 destinations are allowed.
	To []string `json:"to,omitzero" api:"required"`
	// Subject of multimedia message
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Message body (i.e., content) as a non-empty string.
	Text param.Opt[string] `json:"text,omitzero"`
	// If the profile this number is associated with has webhooks, use them for
	// delivery notifications. If webhooks are also specified on the message itself,
	// they will be attempted first, then those on the profile.
	UseProfileWebhooks param.Opt[bool] `json:"use_profile_webhooks,omitzero"`
	// The number of milliseconds for which the message is valid for delivery. Note:
	// despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1
	// hour).
	ValidityPeriodSecs param.Opt[float64] `json:"validity_period_secs,omitzero"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL     param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// A list of media URLs. The sum of the sizes of all `media_url`s must be no more
	// than 5 MiB.
	MediaURLs []string `json:"media_urls,omitzero" format:"url"`
	// A list of user-defined tags to help organize and report on messages.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r MessageSendGroupMmsParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendGroupMmsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendGroupMmsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageSendLongCodeParams struct {
	// Phone number, in +E.164 format, used to send the message.
	From string `json:"from" api:"required"`
	// Receiving address (+E.164 formatted phone number or short code).
	To string `json:"to" api:"required"`
	// When `true`, rejects the request with error `40328` if `text` is longer than 765
	// characters and can be encoded as GSM-7, or longer than 670 characters otherwise.
	// This is a character limit on `text` as submitted, before `encoding` or smart
	// encoding is applied, not a count of the parts the message is sent in. Not
	// applied to MMS.
	AutoDetect param.Opt[bool] `json:"auto_detect,omitzero"`
	// Subject of multimedia message
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text param.Opt[string] `json:"text,omitzero"`
	// If the profile this number is associated with has webhooks, use them for
	// delivery notifications. If webhooks are also specified on the message itself,
	// they will be attempted first, then those on the profile.
	UseProfileWebhooks param.Opt[bool] `json:"use_profile_webhooks,omitzero"`
	// The number of milliseconds for which the message is valid for delivery. Note:
	// despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1
	// hour).
	ValidityPeriodSecs param.Opt[float64] `json:"validity_period_secs,omitzero"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL     param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Encoding to use for the message. `auto` (default) uses smart encoding to
	// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
	// (returns 400 if message contains characters that cannot be encoded). `ucs2`
	// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
	// messaging profile's `smart_encoding` setting.
	//
	// Any of "auto", "gsm7", "ucs2".
	Encoding MessageSendLongCodeParamsEncoding `json:"encoding,omitzero"`
	// A list of media URLs. The sum of the sizes of all `media_url`s must be no more
	// than 5 MiB.
	//
	// **Required for MMS**
	MediaURLs []string `json:"media_urls,omitzero" format:"url"`
	// A list of user-defined tags to help organize and report on messages.
	Tags []string `json:"tags,omitzero"`
	// The protocol for sending the message, either SMS or MMS.
	//
	// Any of "SMS", "MMS".
	Type MessageSendLongCodeParamsType `json:"type,omitzero"`
	paramObj
}

func (r MessageSendLongCodeParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendLongCodeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendLongCodeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Encoding to use for the message. `auto` (default) uses smart encoding to
// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
// (returns 400 if message contains characters that cannot be encoded). `ucs2`
// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
// messaging profile's `smart_encoding` setting.
type MessageSendLongCodeParamsEncoding string

const (
	MessageSendLongCodeParamsEncodingAuto MessageSendLongCodeParamsEncoding = "auto"
	MessageSendLongCodeParamsEncodingGsm7 MessageSendLongCodeParamsEncoding = "gsm7"
	MessageSendLongCodeParamsEncodingUcs2 MessageSendLongCodeParamsEncoding = "ucs2"
)

// The protocol for sending the message, either SMS or MMS.
type MessageSendLongCodeParamsType string

const (
	MessageSendLongCodeParamsTypeSMS MessageSendLongCodeParamsType = "SMS"
	MessageSendLongCodeParamsTypeMms MessageSendLongCodeParamsType = "MMS"
)

type MessageSendNumberPoolParams struct {
	// Unique identifier for a messaging profile.
	MessagingProfileID string `json:"messaging_profile_id" api:"required"`
	// Receiving address (+E.164 formatted phone number or short code).
	To string `json:"to" api:"required"`
	// When `true`, rejects the request with error `40328` if `text` is longer than 765
	// characters and can be encoded as GSM-7, or longer than 670 characters otherwise.
	// This is a character limit on `text` as submitted, before `encoding` or smart
	// encoding is applied, not a count of the parts the message is sent in. Not
	// applied to MMS.
	AutoDetect param.Opt[bool] `json:"auto_detect,omitzero"`
	// Subject of multimedia message
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text param.Opt[string] `json:"text,omitzero"`
	// If the profile this number is associated with has webhooks, use them for
	// delivery notifications. If webhooks are also specified on the message itself,
	// they will be attempted first, then those on the profile.
	UseProfileWebhooks param.Opt[bool] `json:"use_profile_webhooks,omitzero"`
	// The number of milliseconds for which the message is valid for delivery. Note:
	// despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1
	// hour).
	ValidityPeriodSecs param.Opt[float64] `json:"validity_period_secs,omitzero"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL     param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Encoding to use for the message. `auto` (default) uses smart encoding to
	// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
	// (returns 400 if message contains characters that cannot be encoded). `ucs2`
	// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
	// messaging profile's `smart_encoding` setting.
	//
	// Any of "auto", "gsm7", "ucs2".
	Encoding MessageSendNumberPoolParamsEncoding `json:"encoding,omitzero"`
	// A list of media URLs. The sum of the sizes of all `media_url`s must be no more
	// than 5 MiB.
	//
	// **Required for MMS**
	MediaURLs []string `json:"media_urls,omitzero" format:"url"`
	// A list of user-defined tags to help organize and report on messages.
	Tags []string `json:"tags,omitzero"`
	// The protocol for sending the message, either SMS or MMS.
	//
	// Any of "SMS", "MMS".
	Type MessageSendNumberPoolParamsType `json:"type,omitzero"`
	paramObj
}

func (r MessageSendNumberPoolParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendNumberPoolParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendNumberPoolParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Encoding to use for the message. `auto` (default) uses smart encoding to
// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
// (returns 400 if message contains characters that cannot be encoded). `ucs2`
// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
// messaging profile's `smart_encoding` setting.
type MessageSendNumberPoolParamsEncoding string

const (
	MessageSendNumberPoolParamsEncodingAuto MessageSendNumberPoolParamsEncoding = "auto"
	MessageSendNumberPoolParamsEncodingGsm7 MessageSendNumberPoolParamsEncoding = "gsm7"
	MessageSendNumberPoolParamsEncodingUcs2 MessageSendNumberPoolParamsEncoding = "ucs2"
)

// The protocol for sending the message, either SMS or MMS.
type MessageSendNumberPoolParamsType string

const (
	MessageSendNumberPoolParamsTypeSMS MessageSendNumberPoolParamsType = "SMS"
	MessageSendNumberPoolParamsTypeMms MessageSendNumberPoolParamsType = "MMS"
)

type MessageSendShortCodeParams struct {
	// Phone number, in +E.164 format, used to send the message.
	From string `json:"from" api:"required"`
	// Receiving address (+E.164 formatted phone number or short code).
	To string `json:"to" api:"required"`
	// When `true`, rejects the request with error `40328` if `text` is longer than 765
	// characters and can be encoded as GSM-7, or longer than 670 characters otherwise.
	// This is a character limit on `text` as submitted, before `encoding` or smart
	// encoding is applied, not a count of the parts the message is sent in. Not
	// applied to MMS.
	AutoDetect param.Opt[bool] `json:"auto_detect,omitzero"`
	// Subject of multimedia message
	Subject param.Opt[string] `json:"subject,omitzero"`
	// Message body (i.e., content) as a non-empty string.
	//
	// **Required for SMS**
	Text param.Opt[string] `json:"text,omitzero"`
	// If the profile this number is associated with has webhooks, use them for
	// delivery notifications. If webhooks are also specified on the message itself,
	// they will be attempted first, then those on the profile.
	UseProfileWebhooks param.Opt[bool] `json:"use_profile_webhooks,omitzero"`
	// The number of milliseconds for which the message is valid for delivery. Note:
	// despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1
	// hour).
	ValidityPeriodSecs param.Opt[float64] `json:"validity_period_secs,omitzero"`
	// The failover URL where webhooks related to this message will be sent if sending
	// to the primary URL fails.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL     param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Encoding to use for the message. `auto` (default) uses smart encoding to
	// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
	// (returns 400 if message contains characters that cannot be encoded). `ucs2`
	// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
	// messaging profile's `smart_encoding` setting.
	//
	// Any of "auto", "gsm7", "ucs2".
	Encoding MessageSendShortCodeParamsEncoding `json:"encoding,omitzero"`
	// A list of media URLs. The sum of the sizes of all `media_url`s must be no more
	// than 5 MiB.
	//
	// **Required for MMS**
	MediaURLs []string `json:"media_urls,omitzero" format:"url"`
	// A list of user-defined tags to help organize and report on messages.
	Tags []string `json:"tags,omitzero"`
	// The protocol for sending the message, either SMS or MMS.
	//
	// Any of "SMS", "MMS".
	Type MessageSendShortCodeParamsType `json:"type,omitzero"`
	paramObj
}

func (r MessageSendShortCodeParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendShortCodeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendShortCodeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Encoding to use for the message. `auto` (default) uses smart encoding to
// automatically select the most efficient encoding. `gsm7` forces GSM-7 encoding
// (returns 400 if message contains characters that cannot be encoded). `ucs2`
// forces UCS-2 encoding and disables smart encoding. When set, this overrides the
// messaging profile's `smart_encoding` setting.
type MessageSendShortCodeParamsEncoding string

const (
	MessageSendShortCodeParamsEncodingAuto MessageSendShortCodeParamsEncoding = "auto"
	MessageSendShortCodeParamsEncodingGsm7 MessageSendShortCodeParamsEncoding = "gsm7"
	MessageSendShortCodeParamsEncodingUcs2 MessageSendShortCodeParamsEncoding = "ucs2"
)

// The protocol for sending the message, either SMS or MMS.
type MessageSendShortCodeParamsType string

const (
	MessageSendShortCodeParamsTypeSMS MessageSendShortCodeParamsType = "SMS"
	MessageSendShortCodeParamsTypeMms MessageSendShortCodeParamsType = "MMS"
)

type MessageSendWithAlphanumericSenderParams struct {
	// A valid alphanumeric sender ID on the user's account.
	From string `json:"from" api:"required"`
	// The messaging profile ID to use.
	MessagingProfileID string `json:"messaging_profile_id" api:"required" format:"uuid"`
	// The message body.
	Text string `json:"text" api:"required"`
	// Receiving address (+E.164 formatted phone number).
	To string `json:"to" api:"required"`
	// Failover callback URL for delivery status updates.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// Callback URL for delivery status updates.
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	// If true, use the messaging profile's webhook settings.
	UseProfileWebhooks param.Opt[bool] `json:"use_profile_webhooks,omitzero"`
	// The number of milliseconds for which the message is valid for delivery. Note:
	// despite the field name, the value is in **milliseconds**. Defaults to 3600000 (1
	// hour).
	ValidityPeriodSecs param.Opt[float64] `json:"validity_period_secs,omitzero"`
	IdempotencyKey     param.Opt[string]  `header:"Idempotency-Key,omitzero" json:"-"`
	// A list of user-defined tags to help organize and report on messages.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r MessageSendWithAlphanumericSenderParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageSendWithAlphanumericSenderParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageSendWithAlphanumericSenderParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageWhatsappParams struct {
	// Phone number in +E.164 format associated with Whatsapp account
	From string `json:"from" api:"required"`
	// Recipient phone number in +E.164 format, or the business-scoped user ID (BSUID)
	// of a WhatsApp user who hides their phone number, for example
	// `US.13491208655302741918`. Authentication templates cannot be sent to a BSUID.
	To              string                      `json:"to" api:"required"`
	WhatsappMessage WhatsappMessageContentParam `json:"whatsapp_message,omitzero" api:"required"`
	// Messaging profile ID - required if the 'from' number is not SMS-enabled
	MessagingProfileID param.Opt[string] `json:"messaging_profile_id,omitzero" format:"uuid"`
	// The failover URL where webhooks related to this message will be sent if the
	// primary `webhook_url` is unreachable.
	WebhookFailoverURL param.Opt[string] `json:"webhook_failover_url,omitzero" format:"url"`
	// The URL where webhooks related to this message will be sent.
	WebhookURL     param.Opt[string] `json:"webhook_url,omitzero" format:"url"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Message type - must be set to "WHATSAPP"
	//
	// Any of "WHATSAPP".
	Type MessageWhatsappParamsType `json:"type,omitzero"`
	paramObj
}

func (r MessageWhatsappParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageWhatsappParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageWhatsappParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message type - must be set to "WHATSAPP"
type MessageWhatsappParamsType string

const (
	MessageWhatsappParamsTypeWhatsapp MessageWhatsappParamsType = "WHATSAPP"
)
