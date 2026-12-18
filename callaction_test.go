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
	"github.com/team-telnyx/telnyx-go/v4/shared"
)

func TestCallActionAddAIAssistantMessagesWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.AddAIAssistantMessages(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionAddAIAssistantMessagesParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Messages: []telnyx.CallActionAddAIAssistantMessagesParamsMessageUnion{{
				OfSystem: &telnyx.SystemMessageParam{
					Content: "Get the user's favorite color",
					Role:    telnyx.SystemMessageRoleSystem,
					Metadata: map[string]any{
						"foo": "bar",
					},
				},
			}},
			TriggerResponse: telnyx.Bool(false),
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

func TestCallActionAnswerWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Answer(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionAnswerParams{
			Assistant: telnyx.CallAssistantRequestParam{
				ID: "asst_123",
				DynamicVariables: map[string]telnyx.CallAssistantRequestDynamicVariablesUnionParam{
					"customer_name": {
						OfString: telnyx.String("John"),
					},
					"account_id": {
						OfString: telnyx.String("ACC-12345"),
					},
				},
				ExternalLlm: telnyx.CallAssistantRequestExternalLlmParam{
					AuthenticationMethod: "token",
					BaseURL:              telnyx.String("base_url"),
					CertificateRef:       telnyx.String("certificate_ref"),
					ForwardMetadata:      telnyx.Bool(true),
					LlmAPIKeyRef:         telnyx.String("llm_api_key_ref"),
					Model:                telnyx.String("model"),
					TokenRetrievalURL:    telnyx.String("token_retrieval_url"),
				},
				FallbackConfig: telnyx.CallAssistantRequestFallbackConfigParam{
					ExternalLlm: telnyx.CallAssistantRequestFallbackConfigExternalLlmParam{
						AuthenticationMethod: "token",
						BaseURL:              telnyx.String("base_url"),
						CertificateRef:       telnyx.String("certificate_ref"),
						ForwardMetadata:      telnyx.Bool(true),
						LlmAPIKeyRef:         telnyx.String("llm_api_key_ref"),
						Model:                telnyx.String("model"),
						TokenRetrievalURL:    telnyx.String("token_retrieval_url"),
					},
					LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
					Model:        telnyx.String("model"),
				},
				Greeting:     telnyx.String("greeting"),
				Instructions: telnyx.String("You are a friendly voice assistant."),
				LlmAPIKeyRef: telnyx.String("my_llm_api_key"),
				McpServers: []map[string]any{{
					"foo": "bar",
				}},
				Model: telnyx.String("gpt-4o"),
				Name:  telnyx.String("name"),
				ObservabilitySettings: map[string]any{
					"foo": "bar",
				},
				OpenAIAPIKeyRef: telnyx.String("my_openai_api_key"),
				Tools: []telnyx.CallAssistantRequestToolsUnionParam{{
					OfBookAppointment: &shared.BookAppointmentToolParam{
						BookAppointment: shared.BookAppointmentToolParams{
							APIKeyRef:        "my_calcom_api_key",
							EventTypeID:      0,
							AttendeeName:     telnyx.String("attendee_name"),
							AttendeeTimezone: telnyx.String("attendee_timezone"),
						},
						Type: shared.BookAppointmentToolTypeBookAppointment,
					},
				}},
				Transcription: telnyx.TranscriptionConfigParam{
					APIKeyRef: telnyx.String("api_key_ref"),
					Language:  telnyx.String("language"),
					Model:     telnyx.TranscriptionConfigModelDistilWhisperDistilLargeV2,
				},
				VoiceSettings: telnyx.VoiceSettingsParam{
					Voice:     "voice",
					APIKeyRef: telnyx.String("api_key_ref"),
					BackgroundAudio: telnyx.VoiceSettingsBackgroundAudioUnionParam{
						OfPredefinedMedia: &telnyx.VoiceSettingsBackgroundAudioPredefinedMediaParam{
							Value:  "silence",
							Volume: telnyx.Float(0.1),
						},
					},
					ExpressiveMode:  telnyx.Bool(true),
					LanguageBoost:   telnyx.VoiceSettingsLanguageBoostAuto,
					SimilarityBoost: telnyx.Float(0),
					Speed:           telnyx.Float(0),
					Style:           telnyx.Float(0),
					Temperature:     telnyx.Float(0),
					UseSpeakerBoost: telnyx.Bool(true),
					VoiceSpeed:      telnyx.Float(0),
				},
			},
			BillingGroupID: telnyx.String("f5586561-8ff0-4291-a0ac-84fe544797bd"),
			ClientState:    telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:      telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			ConversationRelayConfig: telnyx.ConversationRelayEmbeddedConfigParam{
				URL: "wss://example.com/conversation-relay",
				CustomParameters: map[string]any{
					"customer_id": "bar",
				},
				DtmfDetection:         telnyx.Bool(true),
				Events:                []string{"speaker-events", "tokens-played"},
				Greeting:              telnyx.String("Hi! Ask me anything!"),
				Interruptible:         telnyx.ConversationRelayInterruptibleSpeech,
				InterruptibleGreeting: telnyx.ConversationRelayInterruptibleDtmf,
				InterruptionSettings: telnyx.ConversationRelayInterruptionSettingsParam{
					Enable:                       telnyx.Bool(true),
					Interruptible:                telnyx.ConversationRelayInterruptibleSpeech,
					InterruptibleGreeting:        telnyx.ConversationRelayInterruptibleSpeech,
					WelcomeGreetingInterruptible: telnyx.ConversationRelayInterruptibleSpeech,
				},
				Language: telnyx.String("en-US"),
				Languages: []telnyx.ConversationRelayLanguageParam{{
					Language:            "en-US",
					SpeechModel:         telnyx.String("nova-3"),
					TranscriptionEngine: telnyx.ConversationRelayLanguageTranscriptionEngineDeepgram,
					TranscriptionEngineConfig: telnyx.ConversationRelayTranscriptionEngineConfigParam{
						EagerEotThreshold: telnyx.Float(0.5),
						EotThreshold:      telnyx.Float(0.5),
						InterimResults:    telnyx.Bool(true),
					},
					TranscriptionProvider: telnyx.String("Deepgram"),
					TtsProvider:           telnyx.String("telnyx"),
					Voice:                 telnyx.String("Telnyx.Ultra.alloy"),
					VoiceSettings: telnyx.ConversationRelayLanguageVoiceSettingsUnionParam{
						OfElevenLabsVoiceSettings: &telnyx.ConversationRelayLanguageVoiceSettingsElevenLabsVoiceSettingsParam{
							ElevenLabsVoiceSettingsParam: telnyx.ElevenLabsVoiceSettingsParam{
								Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
								APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
							},
							BackgroundAudio: telnyx.ConversationRelayBackgroundAudioUnionParam{
								OfPredefinedMedia: &telnyx.ConversationRelayBackgroundAudioPredefinedMediaParam{
									Type:   "predefined_media",
									Value:  "office",
									Volume: 0.5,
								},
							},
						},
					},
				}},
				Provider: telnyx.String("elevenlabs"),
				StructuredProvider: map[string]any{
					"voice_id": "bar",
					"model_id": "bar",
				},
				TranscriptionEngine: telnyx.ConversationRelayEmbeddedConfigTranscriptionEngineGoogle,
				TranscriptionEngineConfig: telnyx.ConversationRelayTranscriptionEngineConfigParam{
					EagerEotThreshold: telnyx.Float(0.5),
					EotThreshold:      telnyx.Float(0.5),
					InterimResults:    telnyx.Bool(true),
				},
				TtsProvider: telnyx.String("telnyx"),
				Voice:       telnyx.String("Telnyx.KokoroTTS.af"),
				VoiceSettings: telnyx.ConversationRelayEmbeddedConfigVoiceSettingsUnionParam{
					OfElevenLabsVoiceSettings: &telnyx.ConversationRelayEmbeddedConfigVoiceSettingsElevenLabsVoiceSettingsParam{
						ElevenLabsVoiceSettingsParam: telnyx.ElevenLabsVoiceSettingsParam{
							Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
							APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
						},
						BackgroundAudio: telnyx.ConversationRelayBackgroundAudioUnionParam{
							OfPredefinedMedia: &telnyx.ConversationRelayBackgroundAudioPredefinedMediaParam{
								Type:   "predefined_media",
								Value:  "office",
								Volume: 0.5,
							},
						},
					},
				},
			},
			CustomHeaders: []telnyx.CustomSipHeaderParam{{
				Name:  "head_1",
				Value: "val_1",
			}, {
				Name:  "head_2",
				Value: "val_2",
			}},
			DeepfakeDetection: telnyx.CallActionAnswerParamsDeepfakeDetection{
				Enabled:    true,
				RtpTimeout: telnyx.Int(30),
				Timeout:    telnyx.Int(15),
			},
			EnableReconnect:      telnyx.Bool(true),
			PreferredCodecs:      telnyx.CallActionAnswerParamsPreferredCodecsG722PcmuPcmaG729OpusVp8H264,
			Record:               telnyx.CallActionAnswerParamsRecordRecordFromAnswer,
			RecordChannels:       telnyx.CallActionAnswerParamsRecordChannelsSingle,
			RecordCustomFileName: telnyx.String("my_recording_file_name"),
			RecordFormat:         telnyx.CallActionAnswerParamsRecordFormatWav,
			RecordMaxLength:      telnyx.Int(1000),
			RecordRedaction:      []string{"pci", "pii"},
			RecordTimeoutSecs:    telnyx.Int(100),
			RecordTrack:          telnyx.CallActionAnswerParamsRecordTrackOutbound,
			RecordTrim:           telnyx.CallActionAnswerParamsRecordTrimTrimSilence,
			SendSilenceWhenIdle:  telnyx.Bool(true),
			SipHeaders: []telnyx.SipHeaderParam{{
				Name:  telnyx.SipHeaderNameUserToUser,
				Value: "value",
			}},
			SoundModifications: telnyx.SoundModificationsParam{
				Octaves:  telnyx.Float(0.1),
				Pitch:    telnyx.Float(0.8),
				Semitone: telnyx.Float(-2),
				Track:    telnyx.String("both"),
			},
			StreamBidirectionalCodec:      telnyx.StreamBidirectionalCodecG722,
			StreamBidirectionalMode:       telnyx.StreamBidirectionalModeRtp,
			StreamBidirectionalTargetLegs: telnyx.StreamBidirectionalTargetLegsBoth,
			StreamCodec:                   telnyx.StreamCodecPcma,
			StreamTrack:                   telnyx.CallActionAnswerParamsStreamTrackBothTracks,
			StreamURL:                     telnyx.String("wss://www.example.com/websocket"),
			Transcription:                 telnyx.Bool(true),
			TranscriptionConfig: telnyx.TranscriptionStartRequestParam{
				ClientState:         telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
				CommandID:           telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
				TranscriptionEngine: telnyx.TranscriptionStartRequestTranscriptionEngineGoogle,
				TranscriptionEngineConfig: telnyx.TranscriptionStartRequestTranscriptionEngineConfigUnionParam{
					OfTranscriptionEngineGoogleConfig: &telnyx.TranscriptionEngineGoogleConfigParam{
						EnableSpeakerDiarization: telnyx.Bool(true),
						Hints:                    []string{"string"},
						InterimResults:           telnyx.Bool(true),
						Language:                 telnyx.GoogleTranscriptionLanguageEn,
						MaxSpeakerCount:          telnyx.Int(4),
						MinSpeakerCount:          telnyx.Int(4),
						Model:                    telnyx.TranscriptionEngineGoogleConfigModelLatestLong,
						ProfanityFilter:          telnyx.Bool(true),
						SpeechContext: []telnyx.TranscriptionEngineGoogleConfigSpeechContextParam{{
							Boost:   telnyx.Float(1),
							Phrases: []string{"string"},
						}},
						TranscriptionEngine: telnyx.TranscriptionEngineGoogleConfigTranscriptionEngineGoogle,
						UseEnhanced:         telnyx.Bool(true),
					},
				},
				TranscriptionTracks: telnyx.String("both"),
			},
			WebhookRetriesPolicies: map[string]telnyx.CallActionAnswerParamsWebhookRetriesPolicies{
				"call.hangup": {
					RetriesMs: []int64{1000, 2000, 5000},
				},
			},
			WebhookURL:       telnyx.String("https://www.example.com/server-b/"),
			WebhookURLMethod: telnyx.CallActionAnswerParamsWebhookURLMethodPost,
			WebhookURLs: map[string][]string{
				"call.hangup": {"https://www.example.com/webhooks/hangup"},
				"call.bridge": {"https://www.example.com/webhooks/bridge"},
			},
			WebhookURLsMethod: telnyx.CallActionAnswerParamsWebhookURLsMethodPost,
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

func TestCallActionBridgeWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Bridge(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionBridgeParams{
			CallControlIDToBridgeWith: telnyx.String("v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg"),
			ClientState:               telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:                 telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			HoldAfterUnbridge:         telnyx.Bool(true),
			MuteDtmf:                  telnyx.CallActionBridgeParamsMuteDtmfOpposite,
			ParkAfterUnbridge:         telnyx.CallActionBridgeParamsParkAfterUnbridgeSelf,
			PlayRingtone:              telnyx.Bool(true),
			PreventDoubleBridge:       telnyx.Bool(true),
			Queue:                     telnyx.String("support"),
			Record:                    telnyx.CallActionBridgeParamsRecordRecordFromAnswer,
			RecordChannels:            telnyx.CallActionBridgeParamsRecordChannelsSingle,
			RecordCustomFileName:      telnyx.String("my_recording_file_name"),
			RecordFormat:              telnyx.CallActionBridgeParamsRecordFormatWav,
			RecordMaxLength:           telnyx.Int(1000),
			RecordRedaction:           []string{"pci", "pii"},
			RecordTimeoutSecs:         telnyx.Int(100),
			RecordTrack:               telnyx.CallActionBridgeParamsRecordTrackOutbound,
			RecordTrim:                telnyx.CallActionBridgeParamsRecordTrimTrimSilence,
			Ringtone:                  telnyx.CallActionBridgeParamsRingtonePl,
			VideoRoomContext:          telnyx.String("Alice"),
			VideoRoomID:               telnyx.String("0ccc7b54-4df3-4bca-a65a-3da1ecc777f0"),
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

func TestCallActionEnqueueWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Enqueue(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionEnqueueParams{
			QueueName:       "support",
			ClientState:     telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:       telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			KeepAfterHangup: telnyx.Bool(true),
			MaxSize:         telnyx.Int(20),
			MaxWaitTimeSecs: telnyx.Int(600),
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

func TestCallActionGatherWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Gather(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionGatherParams{
			ClientState:             telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:               telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			GatherID:                telnyx.String("my_gather_id"),
			InitialTimeoutMillis:    telnyx.Int(10000),
			InterDigitTimeoutMillis: telnyx.Int(10000),
			MaximumDigits:           telnyx.Int(10),
			MinimumDigits:           telnyx.Int(1),
			TerminatingDigit:        telnyx.String("#"),
			TimeoutMillis:           telnyx.Int(60000),
			ValidDigits:             telnyx.String("123"),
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

func TestCallActionGatherUsingAIWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.GatherUsingAI(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionGatherUsingAIParams{
			Parameters: map[string]any{
				"properties": "bar",
				"required":   "bar",
				"type":       "bar",
			},
			Assistant: telnyx.AssistantParam{
				Instructions:    telnyx.String("You are a friendly voice assistant."),
				Model:           telnyx.String("Qwen/Qwen3-235B-A22B"),
				OpenAIAPIKeyRef: telnyx.String("my_openai_api_key"),
				Tools: []telnyx.AssistantToolsUnionParam{{
					OfBookAppointment: &shared.BookAppointmentToolParam{
						BookAppointment: shared.BookAppointmentToolParams{
							APIKeyRef:        "my_calcom_api_key",
							EventTypeID:      0,
							AttendeeName:     telnyx.String("attendee_name"),
							AttendeeTimezone: telnyx.String("attendee_timezone"),
						},
						Type: shared.BookAppointmentToolTypeBookAppointment,
					},
				}},
			},
			ClientState:       telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:         telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			GatherEndedSpeech: telnyx.String("Thank you for providing the information."),
			Greeting:          telnyx.String("Hello, can you tell me your age and where you live?"),
			InterruptionSettings: telnyx.InterruptionSettingsParam{
				Enable: telnyx.Bool(true),
			},
			Language: telnyx.GoogleTranscriptionLanguageEn,
			MessageHistory: []telnyx.CallActionGatherUsingAIParamsMessageHistory{{
				Content: telnyx.String("Hello, what's your name?"),
				Role:    "assistant",
			}, {
				Content: telnyx.String("Hello, I'm John."),
				Role:    "user",
			}},
			PronunciationDictID:       telnyx.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			SendMessageHistoryUpdates: telnyx.Bool(true),
			SendPartialResults:        telnyx.Bool(true),
			TimeoutMillis:             telnyx.Int(10000),
			Transcription: telnyx.TranscriptionConfigParam{
				APIKeyRef: telnyx.String("api_key_ref"),
				Language:  telnyx.String("language"),
				Model:     telnyx.TranscriptionConfigModelDistilWhisperDistilLargeV2,
			},
			UserResponseTimeoutMs: telnyx.Int(5000),
			Voice:                 telnyx.String("Telnyx.KokoroTTS.af"),
			VoiceSettings: telnyx.CallActionGatherUsingAIParamsVoiceSettingsUnion{
				OfElevenlabs: &telnyx.ElevenLabsVoiceSettingsParam{
					Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
					APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
				},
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

func TestCallActionGatherUsingAudioWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.GatherUsingAudio(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionGatherUsingAudioParams{
			AudioURL:                telnyx.String("http://example.com/message.wav"),
			ClientState:             telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:               telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			InterDigitTimeoutMillis: telnyx.Int(10000),
			InvalidAudioURL:         telnyx.String("http://example.com/message.wav"),
			InvalidMediaName:        telnyx.String("my_media_uploaded_to_media_storage_api"),
			MaximumDigits:           telnyx.Int(10),
			MaximumTries:            telnyx.Int(3),
			MediaName:               telnyx.String("my_media_uploaded_to_media_storage_api"),
			MinimumDigits:           telnyx.Int(1),
			TerminatingDigit:        telnyx.String("#"),
			TimeoutMillis:           telnyx.Int(10000),
			ValidDigits:             telnyx.String("123"),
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

func TestCallActionGatherUsingSpeakWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.GatherUsingSpeak(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionGatherUsingSpeakParams{
			Payload:                 "say this on call",
			Voice:                   "male",
			ClientState:             telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:               telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			InterDigitTimeoutMillis: telnyx.Int(10000),
			InvalidPayload:          telnyx.String("say this on call"),
			Language:                telnyx.CallActionGatherUsingSpeakParamsLanguageArb,
			MaximumDigits:           telnyx.Int(10),
			MaximumTries:            telnyx.Int(3),
			MinimumDigits:           telnyx.Int(1),
			PayloadType:             telnyx.CallActionGatherUsingSpeakParamsPayloadTypeText,
			ServiceLevel:            telnyx.CallActionGatherUsingSpeakParamsServiceLevelPremium,
			TerminatingDigit:        telnyx.String("#"),
			TimeoutMillis:           telnyx.Int(60000),
			ValidDigits:             telnyx.String("123"),
			VoiceSettings: telnyx.CallActionGatherUsingSpeakParamsVoiceSettingsUnion{
				OfElevenlabs: &telnyx.ElevenLabsVoiceSettingsParam{
					Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
					APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
				},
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

func TestCallActionHangupWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Hangup(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionHangupParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			CustomHeaders: []telnyx.CustomSipHeaderParam{{
				Name:  "head_1",
				Value: "val_1",
			}, {
				Name:  "head_2",
				Value: "val_2",
			}},
			Reason: telnyx.String("Call completed elsewhere"),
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

func TestCallActionJoinAIAssistantWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.JoinAIAssistant(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionJoinAIAssistantParams{
			ConversationID: "v3:abc123",
			Participant: telnyx.AIAssistantJoinParticipantParam{
				ID:       "v3:abc123def456",
				Role:     telnyx.AIAssistantJoinParticipantRoleUser,
				Name:     telnyx.String("John Doe"),
				OnHangup: telnyx.AIAssistantJoinParticipantOnHangupContinueConversation,
			},
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionLeaveQueueWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.LeaveQueue(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionLeaveQueueParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionPauseRecordingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.PauseRecording(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionPauseRecordingParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			RecordingID: telnyx.String("6e00ab49-9487-4364-8ad6-23965965afb2"),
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

func TestCallActionPayWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Pay(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionPayParams{
			Amount:                  telnyx.Float(10.5),
			ClientState:             telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:               telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			ConnectorName:           telnyx.String("Default"),
			Currency:                telnyx.String("USD"),
			Description:             telnyx.String("Order 12345"),
			InterDigitTimeoutMillis: telnyx.Int(5000),
			Language:                telnyx.String("en-US"),
			MaxAttempts:             telnyx.Int(3),
			Metadata: map[string]any{
				"order_id": "bar",
			},
			MinPostalCodeLength: telnyx.Int(5),
			Parameters: map[string]any{
				"customer_id": "bar",
			},
			PaymentMethod: telnyx.CallActionPayParamsPaymentMethodCreditCard,
			PaymentToken:  telnyx.String("tok_abc123"),
			PostalCode: telnyx.CallActionPayParamsPostalCodeUnion{
				OfBool: telnyx.Bool(false),
			},
			Prompts: telnyx.CallActionPayParamsPrompts{
				BankAccountNumber: telnyx.PayPromptValueUnionParam{
					OfString: telnyx.String("x"),
				},
				BankRoutingNumber: telnyx.PayPromptValueUnionParam{
					OfString: telnyx.String("x"),
				},
				ExpirationDate: telnyx.PayPromptValueUnionParam{
					OfString: telnyx.String("x"),
				},
				PaymentCardNumber: telnyx.PayPromptValueUnionParam{
					OfPayPromptList: []telnyx.PayPromptValuePayPromptListItemParam{{
						Text:      "Please enter your card number.",
						Attempt:   telnyx.String("2 3"),
						CardType:  "amex",
						ErrorType: "invalid-card-number",
					}, {
						Text:      "That card number was not accepted. Please try again.",
						Attempt:   telnyx.String("2 3"),
						CardType:  "amex",
						ErrorType: "invalid-card-number",
					}},
				},
				PostalCode: telnyx.PayPromptValueUnionParam{
					OfString: telnyx.String("x"),
				},
				SecurityCode: telnyx.PayPromptValueUnionParam{
					OfString: telnyx.String("x"),
				},
			},
			ServiceLevel:    telnyx.String("service_level"),
			TimeoutMillis:   telnyx.Int(5000),
			TransactionType: telnyx.CallActionPayParamsTransactionTypeCharge,
			ValidCardTypes:  []string{"visa", "mastercard"},
			Voice:           telnyx.String("female"),
			VoiceSettings: telnyx.CallActionPayParamsVoiceSettings{
				APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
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

func TestCallActionReferWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Refer(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionReferParams{
			SipAddress:  "sip:username@sip.non-telnyx-address.com",
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			CustomHeaders: []telnyx.CustomSipHeaderParam{{
				Name:  "head_1",
				Value: "val_1",
			}, {
				Name:  "head_2",
				Value: "val_2",
			}},
			SipAuthPassword: telnyx.String("sip_auth_password"),
			SipAuthUsername: telnyx.String("sip_auth_username"),
			SipHeaders: []telnyx.SipHeaderParam{{
				Name:  telnyx.SipHeaderNameUserToUser,
				Value: "value",
			}},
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

func TestCallActionRejectWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Reject(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionRejectParams{
			Cause:       telnyx.CallActionRejectParamsCauseUserBusy,
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionResumeRecordingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.ResumeRecording(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionResumeRecordingParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			RecordingID: telnyx.String("6e00ab49-9487-4364-8ad6-23965965afb2"),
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

func TestCallActionSendDtmfWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.SendDtmf(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionSendDtmfParams{
			Digits:         "1www2WABCDw9",
			ClientState:    telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:      telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			DurationMillis: telnyx.Int(500),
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

func TestCallActionSendSipInfoWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.SendSipInfo(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionSendSipInfoParams{
			Body:        `{"key": "value", "numValue": 100}`,
			ContentType: "application/json",
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionSpeakWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Speak(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionSpeakParams{
			Payload:     "Say this on the call",
			Voice:       "female",
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Language:    telnyx.CallActionSpeakParamsLanguageArb,
			Loop: telnyx.LoopcountUnionParam{
				OfString: telnyx.String("string"),
			},
			PayloadType:  telnyx.CallActionSpeakParamsPayloadTypeText,
			ServiceLevel: telnyx.CallActionSpeakParamsServiceLevelBasic,
			Stop:         telnyx.String("current"),
			TargetLegs:   telnyx.CallActionSpeakParamsTargetLegsBoth,
			VoiceSettings: telnyx.CallActionSpeakParamsVoiceSettingsUnion{
				OfElevenlabs: &telnyx.ElevenLabsVoiceSettingsParam{
					Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
					APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
				},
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

func TestCallActionStartAIAssistantWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartAIAssistant(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartAIAssistantParams{
			Assistant: telnyx.CallAssistantRequestParam{
				ID: "id",
				DynamicVariables: map[string]telnyx.CallAssistantRequestDynamicVariablesUnionParam{
					"customer_name": {
						OfString: telnyx.String("John"),
					},
					"account_id": {
						OfString: telnyx.String("ACC-12345"),
					},
				},
				ExternalLlm: telnyx.CallAssistantRequestExternalLlmParam{
					AuthenticationMethod: "token",
					BaseURL:              telnyx.String("base_url"),
					CertificateRef:       telnyx.String("certificate_ref"),
					ForwardMetadata:      telnyx.Bool(true),
					LlmAPIKeyRef:         telnyx.String("llm_api_key_ref"),
					Model:                telnyx.String("model"),
					TokenRetrievalURL:    telnyx.String("token_retrieval_url"),
				},
				FallbackConfig: telnyx.CallAssistantRequestFallbackConfigParam{
					ExternalLlm: telnyx.CallAssistantRequestFallbackConfigExternalLlmParam{
						AuthenticationMethod: "token",
						BaseURL:              telnyx.String("base_url"),
						CertificateRef:       telnyx.String("certificate_ref"),
						ForwardMetadata:      telnyx.Bool(true),
						LlmAPIKeyRef:         telnyx.String("llm_api_key_ref"),
						Model:                telnyx.String("model"),
						TokenRetrievalURL:    telnyx.String("token_retrieval_url"),
					},
					LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
					Model:        telnyx.String("model"),
				},
				Greeting:     telnyx.String("greeting"),
				Instructions: telnyx.String("You are a friendly voice assistant."),
				LlmAPIKeyRef: telnyx.String("my_llm_api_key"),
				McpServers: []map[string]any{{
					"foo": "bar",
				}},
				Model: telnyx.String("gpt-4o"),
				Name:  telnyx.String("name"),
				ObservabilitySettings: map[string]any{
					"foo": "bar",
				},
				OpenAIAPIKeyRef: telnyx.String("my_openai_api_key"),
				Tools: []telnyx.CallAssistantRequestToolsUnionParam{{
					OfBookAppointment: &shared.BookAppointmentToolParam{
						BookAppointment: shared.BookAppointmentToolParams{
							APIKeyRef:        "my_calcom_api_key",
							EventTypeID:      0,
							AttendeeName:     telnyx.String("attendee_name"),
							AttendeeTimezone: telnyx.String("attendee_timezone"),
						},
						Type: shared.BookAppointmentToolTypeBookAppointment,
					},
				}},
				Transcription: telnyx.TranscriptionConfigParam{
					APIKeyRef: telnyx.String("api_key_ref"),
					Language:  telnyx.String("language"),
					Model:     telnyx.TranscriptionConfigModelDistilWhisperDistilLargeV2,
				},
				VoiceSettings: telnyx.VoiceSettingsParam{
					Voice:     "voice",
					APIKeyRef: telnyx.String("api_key_ref"),
					BackgroundAudio: telnyx.VoiceSettingsBackgroundAudioUnionParam{
						OfPredefinedMedia: &telnyx.VoiceSettingsBackgroundAudioPredefinedMediaParam{
							Value:  "silence",
							Volume: telnyx.Float(0.1),
						},
					},
					ExpressiveMode:  telnyx.Bool(true),
					LanguageBoost:   telnyx.VoiceSettingsLanguageBoostAuto,
					SimilarityBoost: telnyx.Float(0),
					Speed:           telnyx.Float(0),
					Style:           telnyx.Float(0),
					Temperature:     telnyx.Float(0),
					UseSpeakerBoost: telnyx.Bool(true),
					VoiceSpeed:      telnyx.Float(0),
				},
			},
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Greeting:    telnyx.String("Hello, can you tell me your age and where you live?"),
			InterruptionSettings: telnyx.InterruptionSettingsParam{
				Enable: telnyx.Bool(true),
			},
			MessageHistory: []telnyx.CallActionStartAIAssistantParamsMessageHistoryUnion{{
				OfUser: &telnyx.UserMessageParam{
					Content: "Hello, I would like some help.",
					Role:    telnyx.UserMessageRoleUser,
					Metadata: map[string]any{
						"foo": "bar",
					},
				},
			}},
			Participants: []telnyx.AIAssistantJoinParticipantParam{{
				ID:       "v3:abc123def456",
				Role:     telnyx.AIAssistantJoinParticipantRoleUser,
				Name:     telnyx.String("John Doe"),
				OnHangup: telnyx.AIAssistantJoinParticipantOnHangupContinueConversation,
			}},
			SendMessageHistoryUpdates: telnyx.Bool(true),
			Transcription: telnyx.TranscriptionConfigParam{
				APIKeyRef: telnyx.String("api_key_ref"),
				Language:  telnyx.String("language"),
				Model:     telnyx.TranscriptionConfigModelDistilWhisperDistilLargeV2,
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

func TestCallActionStartConversationRelayWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartConversationRelay(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartConversationRelayParams{
			Assistant: telnyx.CallActionStartConversationRelayParamsAssistant{
				DynamicVariables: map[string]string{
					"customer_id": "12345",
					"tier":        "premium",
				},
			},
			ClientState:                    telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:                      telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			ConversationRelayDtmfDetection: telnyx.Bool(true),
			ConversationRelaySettings: telnyx.CallActionStartConversationRelayParamsConversationRelaySettings{
				URL:                   "wss://example.com/conversation-relay",
				DtmfDetection:         telnyx.Bool(true),
				Events:                []string{"speaker-events", "tokens-played"},
				Interruptible:         telnyx.ConversationRelayInterruptibleSpeech,
				InterruptibleGreeting: telnyx.ConversationRelayInterruptibleDtmf,
				Languages: []telnyx.ConversationRelayLanguageParam{{
					Language:            "en-US",
					SpeechModel:         telnyx.String("nova-3"),
					TranscriptionEngine: telnyx.ConversationRelayLanguageTranscriptionEngineDeepgram,
					TranscriptionEngineConfig: telnyx.ConversationRelayTranscriptionEngineConfigParam{
						EagerEotThreshold: telnyx.Float(0.5),
						EotThreshold:      telnyx.Float(0.5),
						InterimResults:    telnyx.Bool(true),
					},
					TranscriptionProvider: telnyx.String("Deepgram"),
					TtsProvider:           telnyx.String("telnyx"),
					Voice:                 telnyx.String("Telnyx.KokoroTTS.af"),
					VoiceSettings: telnyx.ConversationRelayLanguageVoiceSettingsUnionParam{
						OfElevenLabsVoiceSettings: &telnyx.ConversationRelayLanguageVoiceSettingsElevenLabsVoiceSettingsParam{
							ElevenLabsVoiceSettingsParam: telnyx.ElevenLabsVoiceSettingsParam{
								Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
								APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
							},
							BackgroundAudio: telnyx.ConversationRelayBackgroundAudioUnionParam{
								OfPredefinedMedia: &telnyx.ConversationRelayBackgroundAudioPredefinedMediaParam{
									Type:   "predefined_media",
									Value:  "office",
									Volume: 0.5,
								},
							},
						},
					},
				}},
			},
			ConversationRelayURL: telnyx.String("wss://example.com/conversation-relay"),
			CustomParameters: map[string]any{
				"customer_id": "bar",
			},
			DtmfDetection:         telnyx.Bool(true),
			Events:                []string{"speaker-events", "tokens-played"},
			Greeting:              telnyx.String("Hi! Ask me anything!"),
			Interruptible:         telnyx.ConversationRelayInterruptibleSpeech,
			InterruptibleGreeting: telnyx.ConversationRelayInterruptibleDtmf,
			InterruptionSettings: telnyx.ConversationRelayInterruptionSettingsParam{
				Enable:                       telnyx.Bool(true),
				Interruptible:                telnyx.ConversationRelayInterruptibleSpeech,
				InterruptibleGreeting:        telnyx.ConversationRelayInterruptibleSpeech,
				WelcomeGreetingInterruptible: telnyx.ConversationRelayInterruptibleSpeech,
			},
			Language: telnyx.String("en-US"),
			Languages: []telnyx.ConversationRelayLanguageParam{{
				Language:            "en-US",
				SpeechModel:         telnyx.String("nova-3"),
				TranscriptionEngine: telnyx.ConversationRelayLanguageTranscriptionEngineDeepgram,
				TranscriptionEngineConfig: telnyx.ConversationRelayTranscriptionEngineConfigParam{
					EagerEotThreshold: telnyx.Float(0.5),
					EotThreshold:      telnyx.Float(0.5),
					InterimResults:    telnyx.Bool(true),
				},
				TranscriptionProvider: telnyx.String("Deepgram"),
				TtsProvider:           telnyx.String("telnyx"),
				Voice:                 telnyx.String("Telnyx.KokoroTTS.af"),
				VoiceSettings: telnyx.ConversationRelayLanguageVoiceSettingsUnionParam{
					OfElevenLabsVoiceSettings: &telnyx.ConversationRelayLanguageVoiceSettingsElevenLabsVoiceSettingsParam{
						ElevenLabsVoiceSettingsParam: telnyx.ElevenLabsVoiceSettingsParam{
							Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
							APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
						},
						BackgroundAudio: telnyx.ConversationRelayBackgroundAudioUnionParam{
							OfPredefinedMedia: &telnyx.ConversationRelayBackgroundAudioPredefinedMediaParam{
								Type:   "predefined_media",
								Value:  "office",
								Volume: 0.5,
							},
						},
					},
				},
			}},
			Provider: telnyx.String("elevenlabs"),
			StructuredProvider: map[string]any{
				"voice_id": "bar",
				"model_id": "bar",
			},
			Transcription: map[string]any{
				"foo": "bar",
			},
			TranscriptionEngine: telnyx.CallActionStartConversationRelayParamsTranscriptionEngineGoogle,
			TranscriptionEngineConfig: telnyx.ConversationRelayTranscriptionEngineConfigParam{
				EagerEotThreshold: telnyx.Float(0.5),
				EotThreshold:      telnyx.Float(0.5),
				InterimResults:    telnyx.Bool(true),
			},
			TtsProvider: telnyx.String("telnyx"),
			URL:         telnyx.String("wss://example.com/conversation-relay"),
			Voice:       telnyx.String("Telnyx.KokoroTTS.af"),
			VoiceSettings: telnyx.CallActionStartConversationRelayParamsVoiceSettingsUnion{
				OfElevenLabsVoiceSettings: &telnyx.CallActionStartConversationRelayParamsVoiceSettingsElevenLabsVoiceSettings{
					ElevenLabsVoiceSettingsParam: telnyx.ElevenLabsVoiceSettingsParam{
						Type:      telnyx.ElevenLabsVoiceSettingsTypeElevenlabs,
						APIKeyRef: telnyx.String("my_elevenlabs_api_key"),
					},
					BackgroundAudio: telnyx.ConversationRelayBackgroundAudioUnionParam{
						OfPredefinedMedia: &telnyx.ConversationRelayBackgroundAudioPredefinedMediaParam{
							Type:   "predefined_media",
							Value:  "office",
							Volume: 0.5,
						},
					},
				},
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

func TestCallActionStartForkingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartForking(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartForkingParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Rx:          telnyx.String("udp:192.0.2.1:9000"),
			StreamType:  telnyx.CallActionStartForkingParamsStreamTypeDecrypted,
			Tx:          telnyx.String("udp:192.0.2.1:9001"),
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

func TestCallActionStartNoiseSuppressionWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartNoiseSuppression(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartNoiseSuppressionParams{
			ClientState:            telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:              telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Direction:              telnyx.CallActionStartNoiseSuppressionParamsDirectionBoth,
			NoiseSuppressionEngine: telnyx.CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineDeepFilterNet,
			NoiseSuppressionEngineConfig: telnyx.CallActionStartNoiseSuppressionParamsNoiseSuppressionEngineConfig{
				AttenuationLimit: telnyx.Int(100),
				EnhancementLevel: telnyx.Float(0.5),
				Family:           "sparrow",
				Mode:             "standard",
				Model:            "krisp-viva-tel-v2.kef",
				Size:             "l",
				SuppressionLevel: telnyx.Float(50),
				VoiceGain:        telnyx.Float(1),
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

func TestCallActionStartPlaybackWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartPlayback(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartPlaybackParams{
			AudioType:   telnyx.CallActionStartPlaybackParamsAudioTypeWav,
			AudioURL:    telnyx.String("http://www.example.com/sounds/greeting.wav"),
			CacheAudio:  telnyx.Bool(true),
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Loop: telnyx.LoopcountUnionParam{
				OfString: telnyx.String("infinity"),
			},
			MediaName:       telnyx.String("my_media_uploaded_to_media_storage_api"),
			Overlay:         telnyx.Bool(true),
			PlaybackContent: telnyx.String("SUQzAwAAAAADf1..."),
			Stop:            telnyx.String("current"),
			TargetLegs:      telnyx.String("self"),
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

func TestCallActionStartRecordingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartRecording(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartRecordingParams{
			Channels:                        telnyx.CallActionStartRecordingParamsChannelsSingle,
			Format:                          telnyx.CallActionStartRecordingParamsFormatWav,
			ClientState:                     telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:                       telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			CustomFileName:                  telnyx.String("my_recording_file_name"),
			MaxLength:                       telnyx.Int(0),
			PlayBeep:                        telnyx.Bool(true),
			RecordingTrack:                  telnyx.CallActionStartRecordingParamsRecordingTrackOutbound,
			Redaction:                       []string{"pci", "pii"},
			TimeoutSecs:                     telnyx.Int(0),
			Transcription:                   telnyx.Bool(true),
			TranscriptionEngine:             telnyx.CallActionStartRecordingParamsTranscriptionEngineB,
			TranscriptionLanguage:           telnyx.CallActionStartRecordingParamsTranscriptionLanguageEnUs,
			TranscriptionMaxSpeakerCount:    telnyx.Int(4),
			TranscriptionMinSpeakerCount:    telnyx.Int(4),
			TranscriptionProfanityFilter:    telnyx.Bool(true),
			TranscriptionSpeakerDiarization: telnyx.Bool(true),
			Trim:                            telnyx.CallActionStartRecordingParamsTrimTrimSilence,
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

func TestCallActionStartSiprecWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartSiprec(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartSiprecParams{
			ClientState:                  telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			ConnectorName:                telnyx.String("my-siprec-connector"),
			IncludeMetadataCustomHeaders: true,
			Secure:                       true,
			SessionTimeoutSecs:           telnyx.Int(900),
			SipTransport:                 telnyx.CallActionStartSiprecParamsSipTransportTcp,
			SiprecTrack:                  telnyx.CallActionStartSiprecParamsSiprecTrackBothTracks,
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

func TestCallActionStartStreamingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartStreaming(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartStreamingParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			CustomParameters: []telnyx.CallActionStartStreamingParamsCustomParameter{{
				Name:  telnyx.String("param1"),
				Value: telnyx.String("value1"),
			}, {
				Name:  telnyx.String("param2"),
				Value: telnyx.String("value2"),
			}},
			DialogflowConfig: telnyx.DialogflowConfigParam{
				AnalyzeSentiment:           telnyx.Bool(false),
				PartialAutomatedAgentReply: telnyx.Bool(false),
			},
			EnableDialogflow:                telnyx.Bool(false),
			EnableReconnect:                 telnyx.Bool(true),
			StreamAuthToken:                 telnyx.String("your-auth-token"),
			StreamBidirectionalCodec:        telnyx.StreamBidirectionalCodecG722,
			StreamBidirectionalMode:         telnyx.StreamBidirectionalModeRtp,
			StreamBidirectionalSamplingRate: 16000,
			StreamBidirectionalTargetLegs:   telnyx.StreamBidirectionalTargetLegsBoth,
			StreamCodec:                     telnyx.StreamCodecPcma,
			StreamTrack:                     telnyx.CallActionStartStreamingParamsStreamTrackBothTracks,
			StreamURL:                       telnyx.String("wss://www.example.com/websocket"),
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

func TestCallActionStartTranscriptionWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StartTranscription(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStartTranscriptionParams{
			TranscriptionStartRequest: telnyx.TranscriptionStartRequestParam{
				ClientState:         telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
				CommandID:           telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
				TranscriptionEngine: telnyx.TranscriptionStartRequestTranscriptionEngineGoogle,
				TranscriptionEngineConfig: telnyx.TranscriptionStartRequestTranscriptionEngineConfigUnionParam{
					OfTranscriptionEngineGoogleConfig: &telnyx.TranscriptionEngineGoogleConfigParam{
						EnableSpeakerDiarization: telnyx.Bool(true),
						Hints:                    []string{"string"},
						InterimResults:           telnyx.Bool(true),
						Language:                 telnyx.GoogleTranscriptionLanguageEn,
						MaxSpeakerCount:          telnyx.Int(4),
						MinSpeakerCount:          telnyx.Int(4),
						Model:                    telnyx.TranscriptionEngineGoogleConfigModelLatestLong,
						ProfanityFilter:          telnyx.Bool(true),
						SpeechContext: []telnyx.TranscriptionEngineGoogleConfigSpeechContextParam{{
							Boost:   telnyx.Float(1),
							Phrases: []string{"string"},
						}},
						TranscriptionEngine: telnyx.TranscriptionEngineGoogleConfigTranscriptionEngineGoogle,
						UseEnhanced:         telnyx.Bool(true),
					},
				},
				TranscriptionTracks: telnyx.String("both"),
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

func TestCallActionStopAIAssistantWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopAIAssistant(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopAIAssistantParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionStopConversationRelayWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopConversationRelay(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopConversationRelayParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionStopForkingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopForking(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopForkingParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			StreamType:  telnyx.CallActionStopForkingParamsStreamTypeDecrypted,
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

func TestCallActionStopGatherWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopGather(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopGatherParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionStopNoiseSuppressionWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopNoiseSuppression(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopNoiseSuppressionParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionStopPlaybackWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopPlayback(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopPlaybackParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			Overlay:     telnyx.Bool(false),
			Stop:        telnyx.String("all"),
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

func TestCallActionStopRecordingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopRecording(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopRecordingParams{
			StopRecordingRequest: telnyx.StopRecordingRequestParam{
				ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
				CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
				RecordingID: telnyx.String("6e00ab49-9487-4364-8ad6-23965965afb2"),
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

func TestCallActionStopSiprecWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopSiprec(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopSiprecParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionStopStreamingWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopStreaming(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopStreamingParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			StreamID:    telnyx.String("1edb94f9-7ef0-4150-b502-e0ebadfd9491"),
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

func TestCallActionStopTranscriptionWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.StopTranscription(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionStopTranscriptionParams{
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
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

func TestCallActionSwitchSupervisorRole(t *testing.T) {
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
	_, err := client.Calls.Actions.SwitchSupervisorRole(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionSwitchSupervisorRoleParams{
			Role: telnyx.CallActionSwitchSupervisorRoleParamsRoleBarge,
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

func TestCallActionTransferWithOptionalParams(t *testing.T) {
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
	_, err := client.Calls.Actions.Transfer(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionTransferParams{
			To:                        "+18005550100 or sip:username@sip.telnyx.com;secure=srtp",
			AnsweringMachineDetection: telnyx.CallActionTransferParamsAnsweringMachineDetectionDetect,
			AnsweringMachineDetectionConfig: telnyx.CallActionTransferParamsAnsweringMachineDetectionConfig{
				AfterGreetingSilenceMillis:      telnyx.Int(1000),
				BeepDetectionProfile:            "freq_only",
				BeepMaxFrequencyHz:              telnyx.Int(2000),
				BeepMinFrequencyHz:              telnyx.Int(550),
				BeepMinToneDurationMillis:       telnyx.Int(300),
				BeepSpectralConfirmation:        telnyx.Bool(true),
				BeepSpectralMinPurity:           telnyx.Float(0.8),
				BeepSpectralRejectFaxCng:        telnyx.Bool(true),
				BeepSpectralWindowMillis:        telnyx.Int(100),
				BetweenWordsSilenceMillis:       telnyx.Int(1000),
				GreetingDurationMillis:          telnyx.Int(1000),
				GreetingSilenceDurationMillis:   telnyx.Int(2000),
				GreetingTotalAnalysisTimeMillis: telnyx.Int(50000),
				InitialSilenceMillis:            telnyx.Int(1000),
				MaximumNumberOfWords:            telnyx.Int(1000),
				MaximumWordLengthMillis:         telnyx.Int(2000),
				PromptEndTimeoutMillis:          telnyx.Int(30000),
				SilenceThreshold:                telnyx.Int(512),
				TotalAnalysisTimeMillis:         telnyx.Int(5000),
			},
			AudioURL:    telnyx.String("http://www.example.com/sounds/greeting.wav"),
			ClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			CommandID:   telnyx.String("891510ac-f3e4-11e8-af5b-de00688a4901"),
			CustomHeaders: []telnyx.CustomSipHeaderParam{{
				Name:  "head_1",
				Value: "val_1",
			}, {
				Name:  "head_2",
				Value: "val_2",
			}},
			Diversion:            telnyx.String("+18005550101"),
			EarlyMedia:           telnyx.Bool(true),
			From:                 telnyx.String("+18005550101"),
			FromDisplayName:      telnyx.String("Company Name"),
			MediaEncryption:      telnyx.CallActionTransferParamsMediaEncryptionSrtp,
			MediaName:            telnyx.String("my_media_uploaded_to_media_storage_api"),
			MuteDtmf:             telnyx.CallActionTransferParamsMuteDtmfOpposite,
			ParkAfterUnbridge:    telnyx.CallActionTransferParamsParkAfterUnbridgeSelf,
			PreferredCodecs:      telnyx.String("G722,PCMU,PCMA,G729,OPUS,VP8,H264"),
			Privacy:              telnyx.CallActionTransferParamsPrivacyID,
			Record:               telnyx.CallActionTransferParamsRecordRecordFromAnswer,
			RecordChannels:       telnyx.CallActionTransferParamsRecordChannelsSingle,
			RecordCustomFileName: telnyx.String("my_recording_file_name"),
			RecordFormat:         telnyx.CallActionTransferParamsRecordFormatWav,
			RecordMaxLength:      telnyx.Int(1000),
			RecordRedaction:      []string{"pci", "pii"},
			RecordTimeoutSecs:    telnyx.Int(100),
			RecordTrack:          telnyx.CallActionTransferParamsRecordTrackOutbound,
			RecordTrim:           telnyx.CallActionTransferParamsRecordTrimTrimSilence,
			SendDigitsOnAnswer:   telnyx.String("wwww200"),
			SipAuthPassword:      telnyx.String("password"),
			SipAuthUsername:      telnyx.String("username"),
			SipHeaders: []telnyx.SipHeaderParam{{
				Name:  telnyx.SipHeaderNameUserToUser,
				Value: "value",
			}},
			SipRegion:            telnyx.CallActionTransferParamsSipRegionCanada,
			SipTransportProtocol: telnyx.CallActionTransferParamsSipTransportProtocolTls,
			SoundModifications: telnyx.SoundModificationsParam{
				Octaves:  telnyx.Float(0.1),
				Pitch:    telnyx.Float(0.8),
				Semitone: telnyx.Float(-2),
				Track:    telnyx.String("both"),
			},
			TargetLegClientState: telnyx.String("aGF2ZSBhIG5pY2UgZGF5ID1d"),
			TimeLimitSecs:        telnyx.Int(60),
			TimeoutSecs:          telnyx.Int(60),
			WebhookRetriesPolicies: map[string]telnyx.CallActionTransferParamsWebhookRetriesPolicies{
				"call.answered": {
					RetriesMs: []int64{1000, 2000, 5000},
				},
			},
			WebhookURL:       telnyx.String("https://www.example.com/server-b/"),
			WebhookURLMethod: telnyx.CallActionTransferParamsWebhookURLMethodPost,
			WebhookURLs: map[string][]string{
				"call.answered": {"https://www.example.com/webhooks/answered"},
				"call.hangup":   {"https://www.example.com/webhooks/hangup"},
			},
			WebhookURLsMethod: telnyx.CallActionTransferParamsWebhookURLsMethodPost,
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

func TestCallActionUpdateClientState(t *testing.T) {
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
	_, err := client.Calls.Actions.UpdateClientState(
		context.TODO(),
		"call_control_id",
		telnyx.CallActionUpdateClientStateParams{
			ClientState: "aGF2ZSBhIG5pY2UgZGF5ID1d",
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
