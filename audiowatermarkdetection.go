// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apiform"
	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Detect the Telnyx text-to-speech watermark in audio.
//
// AudioWatermarkDetectionService contains methods and other services that help
// with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudioWatermarkDetectionService] method instead.
type AudioWatermarkDetectionService struct {
	Options []option.RequestOption
}

// NewAudioWatermarkDetectionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAudioWatermarkDetectionService(opts ...option.RequestOption) (r AudioWatermarkDetectionService) {
	r = AudioWatermarkDetectionService{}
	r.Options = opts
	return
}

// Upload an audio file and check whether it contains the watermark that Telnyx
// text-to-speech embeds in synthesized speech. The request is synchronous: the
// response carries the result. Every channel is read on its own, so in a call
// recorded with one channel per leg, the result shows which leg carries Telnyx TTS
// audio.
//
// Supported formats: WAV (PCM, µ-law, A-law, float), MP3, FLAC, OGG (Vorbis or
// Opus) and AIFF, with up to 8 channels. Audio from 8 kHz to 48 kHz is read at its
// own rate; other rates are resampled to 24 kHz first. The file can be up to 100
// MB and 60 minutes per channel. AAC/M4A and video containers are not supported;
// convert them first.
//
// The audio is held in memory for the read only and is not stored. The response
// never contains the watermark payload or the organization the audio was
// synthesized for.
//
// For audio that is still coming in, use the WebSocket endpoint
// `wss://api.telnyx.com/v2/audio_watermark_detections/stream`.
func (r *AudioWatermarkDetectionService) New(ctx context.Context, body AudioWatermarkDetectionNewParams, opts ...option.RequestOption) (res *AudioWatermarkDetectionNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "audio_watermark_detections"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type AudioWatermarkDetectionNewResponse struct {
	// The result of one watermark detection.
	Data AudioWatermarkDetectionNewResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudioWatermarkDetectionNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AudioWatermarkDetectionNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The result of one watermark detection.
type AudioWatermarkDetectionNewResponseData struct {
	// Unique identifier of this detection. Detections are not stored, so it cannot be
	// retrieved later; quote it when you contact support.
	ID string `json:"id" api:"required" format:"uuid"`
	// What was read.
	Audio AudioWatermarkDetectionNewResponseDataAudio `json:"audio" api:"required"`
	// The result for each channel of the audio, in channel order.
	Channels []AudioWatermarkDetectionNewResponseDataChannel `json:"channels" api:"required"`
	// How much to rely on `watermark_detected`. When a watermark was detected, the
	// confidence of the best channel; otherwise the confidence of the least certain
	// channel.
	//
	//   - `high`: the watermark read directly; or no watermark and no sign of one in at
	//     least 20 seconds of audio, or in a channel of digital silence.
	//   - `medium`: the watermark read only after a wider search, for example after
	//     skipping unmarked stretches; or no watermark and no sign of one in less than
	//     20 seconds of audio.
	//   - `low`: no watermark could be read, but the audio shows signs of one (for
	//     example, marked audio too damaged by compression to read); or less than 2
	//     seconds of audio.
	//
	// Any of "high", "medium", "low".
	Confidence string `json:"confidence" api:"required"`
	// ISO 8601 timestamp of the detection, in UTC with millisecond precision.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Identifies the type of the resource.
	//
	// Any of "audio_watermark_detection".
	RecordType string `json:"record_type" api:"required"`
	// `true` when the Telnyx TTS watermark was read on at least one channel. A `true`
	// result is very unlikely to be wrong: the watermark carries a checksum that must
	// match. `false` means no watermark was read; it does not prove the audio is not
	// synthetic.
	WatermarkDetected bool `json:"watermark_detected" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Audio             respjson.Field
		Channels          respjson.Field
		Confidence        respjson.Field
		CreatedAt         respjson.Field
		RecordType        respjson.Field
		WatermarkDetected respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudioWatermarkDetectionNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AudioWatermarkDetectionNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What was read.
type AudioWatermarkDetectionNewResponseDataAudio struct {
	// Number of channels read.
	Channels int64 `json:"channels" api:"required"`
	// Duration of the audio, in milliseconds.
	DurationMillis int64 `json:"duration_millis" api:"required"`
	// Container format of the file as detected, in lower case: for example `wav`,
	// `mp3`, `flac`, `ogg` or `aiff`. On the WebSocket stream, the `format` query
	// parameter.
	Format string `json:"format" api:"required"`
	// Sample rate the audio was read at, in Hz. It is the file's own rate from 8000 to
	// 48000, and 24000 for files resampled from a rate outside that range.
	SampleRate int64 `json:"sample_rate" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels       respjson.Field
		DurationMillis respjson.Field
		Format         respjson.Field
		SampleRate     respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudioWatermarkDetectionNewResponseDataAudio) RawJSON() string { return r.JSON.raw }
func (r *AudioWatermarkDetectionNewResponseDataAudio) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudioWatermarkDetectionNewResponseDataChannel struct {
	// Zero-based channel index.
	Channel int64 `json:"channel" api:"required"`
	// `true` when the watermark was read on this channel.
	WatermarkDetected bool `json:"watermark_detected" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel           respjson.Field
		WatermarkDetected respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudioWatermarkDetectionNewResponseDataChannel) RawJSON() string { return r.JSON.raw }
func (r *AudioWatermarkDetectionNewResponseDataChannel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudioWatermarkDetectionNewParams struct {
	// The audio file: WAV (PCM, µ-law, A-law, float), MP3, FLAC, OGG (Vorbis or Opus)
	// or AIFF, up to 8 channels, 100 MB and 60 minutes per channel. Send each call leg
	// on its own channel when you have them: a mono mix of both parties reads less
	// reliably.
	File io.Reader `json:"file,omitzero" api:"required" format:"binary"`
	paramObj
}

func (r AudioWatermarkDetectionNewParams) MarshalMultipart() (data []byte, contentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	err = apiform.MarshalRoot(r, writer)
	if err == nil {
		err = apiform.WriteExtras(writer, r.ExtraFields())
	}
	if err != nil {
		writer.Close()
		return nil, "", err
	}
	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}
