// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// SpeechToTextService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSpeechToTextService] method instead.
type SpeechToTextService struct {
	Options []option.RequestOption
}

// NewSpeechToTextService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSpeechToTextService(opts ...option.RequestOption) (r SpeechToTextService) {
	r = SpeechToTextService{}
	r.Options = opts
	return
}

// Retrieve the canonical list of supported speech-to-text providers, models,
// accepted language codes, and the service types each model supports.
//
// Service types:
//
//   - `streaming` — standalone WebSocket transcription via
//     `/speech-to-text/transcription`.
//   - `file_based` — file-based transcription via `/ai/audio/transcriptions`.
//   - `in_call` — live call transcription via Call Control `transcription_start`.
//   - `ai_assistant` — STT configured on a Call Control AI Assistant via
//     voice-assistant `TranscriptionConfig` (covers both live-streaming and
//     non-streaming/batch models).
//
// Use this endpoint to discover which (provider, model) combinations are available
// for the surface you need, and which language codes each accepts. `auto` in a
// `languages` array indicates the provider performs language detection.
//
// The list also includes the
// [community STT engines](/docs/voice/stt/community-engines) your organization can
// use: your own engines, including drafts, and every engine another organization
// has published. They are marked `community: true`, with one entry per model:
// `provider` is the engine's name and `model` is `<engine>/<model>`. Community
// engines are offered on `streaming`, `in_call` and `ai_assistant`, not
// `file_based`.
func (r *SpeechToTextService) ListProviders(ctx context.Context, query SpeechToTextListProvidersParams, opts ...option.RequestOption) (res *SpeechToTextListProvidersResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithBaseURL("https://api.telnyx.com/v2/")}, opts...)
	path := "speech-to-text/providers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Open a WebSocket connection to stream audio and receive transcriptions in
// real-time. Authentication is provided via the standard
// `Authorization: Bearer <API_KEY>` header.
//
// Supported engines: `Azure`, `Deepgram`, `Google`, `Telnyx`, `xAI`,
// `Speechmatics`, `Soniox`, `Parakeet`, `Humain`, `Reson8`, `Cohere`, `FishAudio`.
//
// **Connection flow:**
//
//  1. Open WebSocket with query parameters specifying engine, input format, and
//     language.
//  2. Send binary audio frames (mp3, wav, linear16, linear32, mulaw, or alaw
//     format, per `input_format`).
//  3. Receive JSON transcript frames with `transcript`, `is_final`, and
//     `confidence` fields.
//  4. Close connection when done.
func (r *SpeechToTextService) GetTranscription(ctx context.Context, query SpeechToTextGetTranscriptionParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	opts = append([]option.RequestOption{option.WithBaseURL("wss://api.telnyx.com/v2/")}, opts...)
	path := "speech-to-text/transcription"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, nil, opts...)
	return err
}

// Service surface a model is available on. `ai_assistant` is the STT surface
// configured via Call Control voice-assistant transcription; it covers both
// live-streaming and non-streaming/batch models (matching the
// `TranscriptionConfig.model` enum on `call-control` voice assistants).
type SttServiceType string

const (
	SttServiceTypeStreaming   SttServiceType = "streaming"
	SttServiceTypeFileBased   SttServiceType = "file_based"
	SttServiceTypeInCall      SttServiceType = "in_call"
	SttServiceTypeAIAssistant SttServiceType = "ai_assistant"
)

// List of supported STT providers and models.
type SpeechToTextListProvidersResponse struct {
	Data []SpeechToTextListProvidersResponseData `json:"data" api:"required"`
	Meta SpeechToTextListProvidersResponseMeta   `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpeechToTextListProvidersResponse) RawJSON() string { return r.JSON.raw }
func (r *SpeechToTextListProvidersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A (provider, model) tuple along with the service surfaces it supports. Each
// entry in `service_types` describes one surface and the languages accepted on it.
type SpeechToTextListProvidersResponseData struct {
	// Whether this entry is a community STT engine (`true`), registered by a Telnyx
	// customer, rather than a built-in provider (`false`). Your organization's own
	// engines are listed in every status they can be used in, drafts included.
	Community bool `json:"community" api:"required"`
	// Whether this model runs on Telnyx-hosted infrastructure (`true`) or is provided
	// by a third-party vendor or a community engine (`false`).
	Hosted bool `json:"hosted" api:"required"`
	// Provider-scoped model name, `<provider>/<model>`. For a community engine,
	// `<engine>/<model>`.
	Model string `json:"model" api:"required"`
	// STT provider name: a built-in provider, or a community engine's registered name.
	Provider string `json:"provider" api:"required"`
	// Service surfaces this (provider, model) supports. When the request filters by
	// `service_type`, only the matching nested entry is returned for each matching
	// model.
	ServiceTypes []SpeechToTextListProvidersResponseDataServiceType `json:"service_types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Community    respjson.Field
		Hosted       respjson.Field
		Model        respjson.Field
		Provider     respjson.Field
		ServiceTypes respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpeechToTextListProvidersResponseData) RawJSON() string { return r.JSON.raw }
func (r *SpeechToTextListProvidersResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A supported service surface for a given (provider, model), along with the
// language codes accepted on that surface. Language support can differ per surface
// — for example, a model may accept a narrower language set for streaming than for
// file transcription.
type SpeechToTextListProvidersResponseDataServiceType struct {
	// Languages accepted on this service surface, in the provider's native code
	// format. `auto` indicates the provider performs language detection. For a
	// community engine's model that lists no languages, the array is empty: the engine
	// accepts any language code.
	Languages []string `json:"languages" api:"required"`
	// Service surface a model is available on. `ai_assistant` is the STT surface
	// configured via Call Control voice-assistant transcription; it covers both
	// live-streaming and non-streaming/batch models (matching the
	// `TranscriptionConfig.model` enum on `call-control` voice assistants).
	//
	// Any of "streaming", "file_based", "in_call", "ai_assistant".
	Type SttServiceType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Languages   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpeechToTextListProvidersResponseDataServiceType) RawJSON() string { return r.JSON.raw }
func (r *SpeechToTextListProvidersResponseDataServiceType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpeechToTextListProvidersResponseMeta struct {
	// Total number of entries returned.
	Total int64 `json:"total" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Total       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpeechToTextListProvidersResponseMeta) RawJSON() string { return r.JSON.raw }
func (r *SpeechToTextListProvidersResponseMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpeechToTextListProvidersParams struct {
	// Filter to entries for a specific STT provider: a built-in provider, or the name
	// of a community STT engine your organization can use. The built-in values mirror
	// the providers advertised across the speech-to-text spec (including `google` and
	// `telnyx`, which are accepted as WebSocket transcription engines). A provider
	// that has no models currently registered for any service type, or a name that
	// matches no engine you can use, returns an empty `data` array rather than an
	// error.
	Provider SpeechToTextListProvidersParamsProvider `query:"provider,omitzero" json:"-"`
	// Filter to entries that support the given service type. For backward
	// compatibility with the values that briefly shipped before the product-aligned
	// rename, the legacy aliases `file_transcription`, `in_call_transcription`, and
	// `ai_assistant_transcription` are silently accepted and normalized to
	// `file_based`, `in_call`, and `ai_assistant` respectively. The response always
	// emits the canonical (post-rename) values.
	//
	// Any of "streaming", "file_based", "in_call", "ai_assistant".
	ServiceType SttServiceType `query:"service_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SpeechToTextListProvidersParams]'s query parameters as
// `url.Values`.
func (r SpeechToTextListProvidersParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter to entries for a specific STT provider: a built-in provider, or the name
// of a community STT engine your organization can use. The built-in values mirror
// the providers advertised across the speech-to-text spec (including `google` and
// `telnyx`, which are accepted as WebSocket transcription engines). A provider
// that has no models currently registered for any service type, or a name that
// matches no engine you can use, returns an empty `data` array rather than an
// error.
type SpeechToTextListProvidersParamsProvider string

const (
	SpeechToTextListProvidersParamsProviderDeepgram     SpeechToTextListProvidersParamsProvider = "deepgram"
	SpeechToTextListProvidersParamsProviderSpeechmatics SpeechToTextListProvidersParamsProvider = "speechmatics"
	SpeechToTextListProvidersParamsProviderAssemblyai   SpeechToTextListProvidersParamsProvider = "assemblyai"
	SpeechToTextListProvidersParamsProviderXai          SpeechToTextListProvidersParamsProvider = "xai"
	SpeechToTextListProvidersParamsProviderSoniox       SpeechToTextListProvidersParamsProvider = "soniox"
	SpeechToTextListProvidersParamsProviderParakeet     SpeechToTextListProvidersParamsProvider = "parakeet"
	SpeechToTextListProvidersParamsProviderHumain       SpeechToTextListProvidersParamsProvider = "humain"
	SpeechToTextListProvidersParamsProviderReson8       SpeechToTextListProvidersParamsProvider = "reson8"
	SpeechToTextListProvidersParamsProviderFish         SpeechToTextListProvidersParamsProvider = "fish"
	SpeechToTextListProvidersParamsProviderCohere       SpeechToTextListProvidersParamsProvider = "cohere"
	SpeechToTextListProvidersParamsProviderAzure        SpeechToTextListProvidersParamsProvider = "azure"
	SpeechToTextListProvidersParamsProviderOpenAI       SpeechToTextListProvidersParamsProvider = "openai"
	SpeechToTextListProvidersParamsProviderGoogle       SpeechToTextListProvidersParamsProvider = "google"
	SpeechToTextListProvidersParamsProviderTelnyx       SpeechToTextListProvidersParamsProvider = "telnyx"
)

type SpeechToTextGetTranscriptionParams struct {
	// The format of input audio stream. Supported formats vary by engine and model;
	// `mulaw` and `alaw` are raw telephony encodings and need `sample_rate`. See
	// [Audio formats](https://developers.telnyx.com/docs/voice/stt/websocket-streaming/parameters/audio-formats).
	//
	// Any of "mp3", "wav", "linear16", "linear32", "mulaw", "alaw".
	InputFormat SpeechToTextGetTranscriptionParamsInputFormat `query:"input_format,omitzero" api:"required" json:"-"`
	// The transcription engine to use for processing the audio stream.
	//
	// Any of "Azure", "Deepgram", "Google", "Telnyx", "xAI", "Speechmatics", "Soniox",
	// "Parakeet", "Humain", "Reson8", "Cohere", "FishAudio".
	TranscriptionEngine SpeechToTextGetTranscriptionParamsTranscriptionEngine `query:"transcription_engine,omitzero" api:"required" json:"-"`
	// Silence duration (in milliseconds) that triggers end-of-speech detection. When
	// set, the engine uses this value to determine when a speaker has stopped talking.
	// Supported by `xAI`, `Deepgram`, `Google`, `Speechmatics`
	// (`speechmatics/standard` only; `speechmatics/linden-1` uses fixed service-side
	// voice activity detection and ignores it), and `Soniox`. `Soniox` accepts values
	// between 500 and 3000. Other engines may not support this parameter.
	Endpointing param.Opt[int64] `query:"endpointing,omitzero" json:"-"`
	// Whether to receive interim transcription results.
	InterimResults param.Opt[bool] `query:"interim_results,omitzero" json:"-"`
	// A key term to boost in the transcription. The engine will be more likely to
	// recognize this term. Can be specified multiple times for multiple terms.
	Keyterm param.Opt[string] `query:"keyterm,omitzero" json:"-"`
	// Comma-separated list of keywords to boost in the transcription. The engine will
	// prioritize recognition of these words.
	Keywords param.Opt[string] `query:"keywords,omitzero" json:"-"`
	// The language spoken in the audio stream. For `cohere/ar-stt`, this must be `ar`
	// or `en` — unlike other engines, Cohere does not auto-detect the language, and
	// rejects unsupported values including `auto`; omitting it defaults to `ar`. For
	// `speechmatics/linden-1`, omitting it defaults to `en`; `auto`, `auto_beta`,
	// `multi`, or a language outside its supported list is rejected when the
	// connection is established. `speechmatics/linden-1` also accepts `en-US`,
	// `en-GB`, `en-AU`, `cmn-Hans`, and `cmn-Hant`, which select the spelling or
	// script variant (`en` alone uses the default spelling).
	Language param.Opt[string] `query:"language,omitzero" json:"-"`
	// Enable redaction of sensitive information (e.g., PCI data, SSN) from
	// transcription results. Supported values depend on the transcription engine.
	Redact param.Opt[string] `query:"redact,omitzero" json:"-"`
	// Audio sample rate in Hz. Required when `input_format` is a raw encoding
	// (`linear16`, `linear32`) — those formats carry no header metadata. Ignored for
	// container formats (`mp3`, `wav`), which self-describe their rate.
	// `speechmatics/linden-1` accepts only `16000`.
	SampleRate param.Opt[int64] `query:"sample_rate,omitzero" json:"-"`
	// The specific model to use within the selected transcription engine.
	//
	// Any of "fast", "deepgram/nova-2", "deepgram/nova-3", "latest_long",
	// "latest_short", "command_and_search", "phone_call", "video", "default",
	// "medical_conversation", "medical_dictation", "openai/whisper-tiny",
	// "openai/whisper-large-v3-turbo", "xai/grok-stt", "speechmatics/standard",
	// "speechmatics/linden-1", "soniox/stt-rt-v4", "soniox/stt-rt-v6",
	// "nvidia/parakeet-v3", "omi-health/omi-med-stt-v1", "humain/realtime",
	// "reson8/turns", "fish/transcribe-stream-2", "cohere/ar-stt".
	Model SpeechToTextGetTranscriptionParamsModel `query:"model,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SpeechToTextGetTranscriptionParams]'s query parameters as
// `url.Values`.
func (r SpeechToTextGetTranscriptionParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The format of input audio stream. Supported formats vary by engine and model;
// `mulaw` and `alaw` are raw telephony encodings and need `sample_rate`. See
// [Audio formats](https://developers.telnyx.com/docs/voice/stt/websocket-streaming/parameters/audio-formats).
type SpeechToTextGetTranscriptionParamsInputFormat string

const (
	SpeechToTextGetTranscriptionParamsInputFormatMP3      SpeechToTextGetTranscriptionParamsInputFormat = "mp3"
	SpeechToTextGetTranscriptionParamsInputFormatWav      SpeechToTextGetTranscriptionParamsInputFormat = "wav"
	SpeechToTextGetTranscriptionParamsInputFormatLinear16 SpeechToTextGetTranscriptionParamsInputFormat = "linear16"
	SpeechToTextGetTranscriptionParamsInputFormatLinear32 SpeechToTextGetTranscriptionParamsInputFormat = "linear32"
	SpeechToTextGetTranscriptionParamsInputFormatMulaw    SpeechToTextGetTranscriptionParamsInputFormat = "mulaw"
	SpeechToTextGetTranscriptionParamsInputFormatAlaw     SpeechToTextGetTranscriptionParamsInputFormat = "alaw"
)

// The transcription engine to use for processing the audio stream.
type SpeechToTextGetTranscriptionParamsTranscriptionEngine string

const (
	SpeechToTextGetTranscriptionParamsTranscriptionEngineAzure        SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Azure"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineDeepgram     SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Deepgram"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineGoogle       SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Google"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineTelnyx       SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Telnyx"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineXAI          SpeechToTextGetTranscriptionParamsTranscriptionEngine = "xAI"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineSpeechmatics SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Speechmatics"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineSoniox       SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Soniox"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineParakeet     SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Parakeet"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineHumain       SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Humain"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineReson8       SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Reson8"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineCohere       SpeechToTextGetTranscriptionParamsTranscriptionEngine = "Cohere"
	SpeechToTextGetTranscriptionParamsTranscriptionEngineFishAudio    SpeechToTextGetTranscriptionParamsTranscriptionEngine = "FishAudio"
)

// The specific model to use within the selected transcription engine.
type SpeechToTextGetTranscriptionParamsModel string

const (
	SpeechToTextGetTranscriptionParamsModelFast                      SpeechToTextGetTranscriptionParamsModel = "fast"
	SpeechToTextGetTranscriptionParamsModelDeepgramNova2             SpeechToTextGetTranscriptionParamsModel = "deepgram/nova-2"
	SpeechToTextGetTranscriptionParamsModelDeepgramNova3             SpeechToTextGetTranscriptionParamsModel = "deepgram/nova-3"
	SpeechToTextGetTranscriptionParamsModelLatestLong                SpeechToTextGetTranscriptionParamsModel = "latest_long"
	SpeechToTextGetTranscriptionParamsModelLatestShort               SpeechToTextGetTranscriptionParamsModel = "latest_short"
	SpeechToTextGetTranscriptionParamsModelCommandAndSearch          SpeechToTextGetTranscriptionParamsModel = "command_and_search"
	SpeechToTextGetTranscriptionParamsModelPhoneCall                 SpeechToTextGetTranscriptionParamsModel = "phone_call"
	SpeechToTextGetTranscriptionParamsModelVideo                     SpeechToTextGetTranscriptionParamsModel = "video"
	SpeechToTextGetTranscriptionParamsModelDefault                   SpeechToTextGetTranscriptionParamsModel = "default"
	SpeechToTextGetTranscriptionParamsModelMedicalConversation       SpeechToTextGetTranscriptionParamsModel = "medical_conversation"
	SpeechToTextGetTranscriptionParamsModelMedicalDictation          SpeechToTextGetTranscriptionParamsModel = "medical_dictation"
	SpeechToTextGetTranscriptionParamsModelOpenAIWhisperTiny         SpeechToTextGetTranscriptionParamsModel = "openai/whisper-tiny"
	SpeechToTextGetTranscriptionParamsModelOpenAIWhisperLargeV3Turbo SpeechToTextGetTranscriptionParamsModel = "openai/whisper-large-v3-turbo"
	SpeechToTextGetTranscriptionParamsModelXaiGrokStt                SpeechToTextGetTranscriptionParamsModel = "xai/grok-stt"
	SpeechToTextGetTranscriptionParamsModelSpeechmaticsStandard      SpeechToTextGetTranscriptionParamsModel = "speechmatics/standard"
	SpeechToTextGetTranscriptionParamsModelSpeechmaticsLinden1       SpeechToTextGetTranscriptionParamsModel = "speechmatics/linden-1"
	SpeechToTextGetTranscriptionParamsModelSonioxSttRtV4             SpeechToTextGetTranscriptionParamsModel = "soniox/stt-rt-v4"
	SpeechToTextGetTranscriptionParamsModelSonioxSttRtV6             SpeechToTextGetTranscriptionParamsModel = "soniox/stt-rt-v6"
	SpeechToTextGetTranscriptionParamsModelNvidiaParakeetV3          SpeechToTextGetTranscriptionParamsModel = "nvidia/parakeet-v3"
	SpeechToTextGetTranscriptionParamsModelOmiHealthOmiMedSttV1      SpeechToTextGetTranscriptionParamsModel = "omi-health/omi-med-stt-v1"
	SpeechToTextGetTranscriptionParamsModelHumainRealtime            SpeechToTextGetTranscriptionParamsModel = "humain/realtime"
	SpeechToTextGetTranscriptionParamsModelReson8Turns               SpeechToTextGetTranscriptionParamsModel = "reson8/turns"
	SpeechToTextGetTranscriptionParamsModelFishTranscribeStream2     SpeechToTextGetTranscriptionParamsModel = "fish/transcribe-stream-2"
	SpeechToTextGetTranscriptionParamsModelCohereArStt               SpeechToTextGetTranscriptionParamsModel = "cohere/ar-stt"
)
