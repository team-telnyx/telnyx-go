// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/internal/testutil"
	"github.com/team-telnyx/telnyx-go/v4/option"
)

func TestTexmlAccountCallGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := telnyx.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Texml.Accounts.Calls.Get(
		context.TODO(),
		"call_sid",
		telnyx.TexmlAccountCallGetParams{
			AccountSid: "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
		},
	)
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTexmlAccountCallUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := telnyx.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Texml.Accounts.Calls.Update(
		context.TODO(),
		"call_sid",
		telnyx.TexmlAccountCallUpdateParams{
			AccountSid: "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			UpdateCall: telnyx.UpdateCallParam{
				FallbackMethod:       telnyx.UpdateCallFallbackMethodGet,
				FallbackURL:          telnyx.String("https://www.example.com/intruction-c.xml"),
				Method:               telnyx.UpdateCallMethodGet,
				Status:               telnyx.String("completed"),
				StatusCallback:       telnyx.String("https://www.example.com/callback"),
				StatusCallbackMethod: telnyx.UpdateCallStatusCallbackMethodGet,
				Texml:                telnyx.String(`<?xml version="1.0" encoding="UTF-8"?><Response><Say>Hello</Say></Response>`),
				URL:                  telnyx.String("https://www.example.com/intruction-b.xml"),
			},
		},
	)
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTexmlAccountCallCallsWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := telnyx.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Texml.Accounts.Calls.Calls(
		context.TODO(),
		"f5586561-8ff0-4291-a51b-c7dfe4139ff9",
		telnyx.TexmlAccountCallCallsParams{
			OfWithURL: &telnyx.TexmlAccountCallCallsParamsBodyWithURL{
				URL:                              "https://www.example.com/texml.xml",
				ApplicationSid:                   telnyx.String("1293384261075731499"),
				AsyncAmd:                         telnyx.Bool(true),
				AsyncAmdStatusCallback:           telnyx.String("https://www.example.com/callback"),
				AsyncAmdStatusCallbackMethod:     "GET",
				CallerID:                         telnyx.String("Info"),
				CancelPlaybackOnDetectMessageEnd: telnyx.Bool(false),
				CancelPlaybackOnMachineDetection: telnyx.Bool(false),
				CustomHeaders: []telnyx.TexmlAccountCallCallsParamsBodyWithURLCustomHeader{{
					Name:  "X-Custom-Header",
					Value: "custom-value",
				}},
				DeepfakeDetection:                        "Enable",
				DeepfakeDetectionCallbackMethod:          "GET",
				DeepfakeDetectionCallbackURL:             telnyx.String("https://www.example.com/deepfake-callback"),
				DetectionMode:                            "Premium",
				FallbackURL:                              telnyx.String("https://www.example.com/instructions-fallback.xml"),
				From:                                     telnyx.String("+13120001234"),
				MachineDetection:                         "Enable",
				MachineDetectionBeepMaxFrequency:         telnyx.Int(2000),
				MachineDetectionBeepMinFrequency:         telnyx.Int(550),
				MachineDetectionBeepMinToneDuration:      telnyx.Int(300),
				MachineDetectionBeepProfile:              "freq_only",
				MachineDetectionBeepSpectralConfirmation: telnyx.Bool(true),
				MachineDetectionBeepSpectralMinPurity:    telnyx.Float(0.8),
				MachineDetectionBeepSpectralRejectFaxCng: telnyx.Bool(true),
				MachineDetectionBeepSpectralWindow:       telnyx.Int(100),
				MachineDetectionPromptEndTimeout:         telnyx.Int(30000),
				MachineDetectionSilenceTimeout:           telnyx.Int(2000),
				MachineDetectionSpeechEndThreshold:       telnyx.Int(2000),
				MachineDetectionSpeechThreshold:          telnyx.Int(2000),
				MachineDetectionTimeout:                  telnyx.Int(5000),
				MediaEncryption:                          "disabled",
				PreferredCodecs:                          telnyx.String("PCMA,PCMU"),
				Record:                                   telnyx.Bool(false),
				RecordingChannels:                        "dual",
				RecordingRedaction:                       telnyx.String("pci,pii"),
				RecordingStatusCallback:                  telnyx.String("https://example.com/recording_status_callback"),
				RecordingStatusCallbackEvent:             telnyx.String("in-progress completed absent"),
				RecordingStatusCallbackMethod:            "GET",
				RecordingTimeout:                         telnyx.Int(5),
				RecordingTrack:                           "inbound",
				SendDigits:                               telnyx.String("wwww1234#"),
				SendRecordingURL:                         telnyx.Bool(false),
				SipAuthPassword:                          telnyx.String("1234"),
				SipAuthUsername:                          telnyx.String("user"),
				SipRegion:                                "Canada",
				StatusCallback:                           telnyx.String("https://www.example.com/statuscallback-listener"),
				StatusCallbackEvent:                      telnyx.String("initiated answered"),
				StatusCallbackMethod:                     "GET",
				StreamAuthToken:                          telnyx.String("your-auth-token"),
				StreamBidirectionalCodec:                 "G722",
				StreamBidirectionalMode:                  "rtp",
				StreamBidirectionalSamplingRate:          16000,
				StreamCodec:                              "PCMA",
				StreamEstablishBeforeCallOriginate:       telnyx.Bool(true),
				StreamTrack:                              "both_tracks",
				StreamURL:                                telnyx.String("wss://www.example.com/websocket"),
				SuperviseCallSid:                         telnyx.String("v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg"),
				SupervisingRole:                          "monitor",
				Texml:                                    telnyx.String("Texml"),
				TimeLimit:                                telnyx.Int(3600),
				Timeout:                                  telnyx.Int(60),
				To:                                       telnyx.String("+13121230000"),
				Trim:                                     "trim-silence",
				URLMethod:                                "GET",
			},
		},
	)
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTexmlAccountCallGetCallsWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := telnyx.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Texml.Accounts.Calls.GetCalls(
		context.TODO(),
		"f5586561-8ff0-4291-a51b-c7dfe4139ff9",
		telnyx.TexmlAccountCallGetCallsParams{
			EndTime:     telnyx.String("EndTime"),
			EndTimeLt:   telnyx.String("EndTime<"),
			EndTimeGt:   telnyx.String("EndTime>"),
			From:        telnyx.String("From"),
			Page:        telnyx.Int(0),
			PageSize:    telnyx.Int(0),
			PageToken:   telnyx.String("PageToken"),
			StartTime:   telnyx.String("StartTime"),
			StartTimeLt: telnyx.String("StartTime<"),
			StartTimeGt: telnyx.String("StartTime>"),
			Status:      telnyx.TexmlAccountCallGetCallsParamsStatusCanceled,
			To:          telnyx.String("To"),
		},
	)
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTexmlAccountCallSiprecJsonWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := telnyx.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Texml.Accounts.Calls.SiprecJson(
		context.TODO(),
		"call_sid",
		telnyx.TexmlAccountCallSiprecJsonParams{
			AccountSid:                   "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			ConnectorName:                telnyx.String("my_connector"),
			IncludeMetadataCustomHeaders: true,
			Name:                         telnyx.String("my_siprec_session"),
			Secure:                       true,
			SessionTimeoutSecs:           telnyx.Int(900),
			SipTransport:                 telnyx.TexmlAccountCallSiprecJsonParamsSipTransportTcp,
			StatusCallback:               telnyx.String("https://www.example.com/callback"),
			StatusCallbackMethod:         telnyx.TexmlAccountCallSiprecJsonParamsStatusCallbackMethodGet,
			Track:                        telnyx.TexmlAccountCallSiprecJsonParamsTrackBothTracks,
		},
	)
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTexmlAccountCallStreamsJsonWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := telnyx.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Texml.Accounts.Calls.StreamsJson(
		context.TODO(),
		"call_sid",
		telnyx.TexmlAccountCallStreamsJsonParams{
			AccountSid:           "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			BidirectionalCodec:   telnyx.TexmlAccountCallStreamsJsonParamsBidirectionalCodecG722,
			BidirectionalMode:    telnyx.TexmlAccountCallStreamsJsonParamsBidirectionalModeRtp,
			Name:                 telnyx.String("My stream"),
			StatusCallback:       telnyx.String("http://webhook.com/callback"),
			StatusCallbackMethod: telnyx.TexmlAccountCallStreamsJsonParamsStatusCallbackMethodGet,
			Track:                telnyx.TexmlAccountCallStreamsJsonParamsTrackBothTracks,
			URL:                  telnyx.String("wss://www.example.com/websocket"),
		},
	)
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
