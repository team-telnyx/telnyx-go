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

func TestAIAssistantNewWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.New(context.TODO(), telnyx.AIAssistantNewParams{
		Instructions: "instructions",
		Name:         "name",
		A2aAgents: []telnyx.AssistantA2AAgentParam{{
			Name:  "billing_agent",
			URL:   "https://agents.example.com",
			Async: telnyx.Bool(true),
			Headers: []telnyx.AssistantA2AAgentHeaderParam{{
				Name:  "X-Api-Key",
				Value: "{{#integration_secret}}my_agent_api_key{{/integration_secret}}",
			}},
			Messages: []telnyx.AssistantA2AAgentMessagesUnionParam{{
				OfA2AAgentRequestStartMessage: &telnyx.AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam{
					Content:  "x",
					TimingMs: telnyx.Int(100),
				},
			}},
			PollIntervalMs: telnyx.Int(500),
			TimeoutMs:      telnyx.Int(30000),
		}},
		AvatarSettings: telnyx.AvatarSettingsRequestParam{
			AvatarID:        "elena",
			Model:           telnyx.AvatarSettingsRequestModelFoxtrot1,
			BackgroundColor: telnyx.String("#1F1F1F"),
			BackgroundID:    telnyx.AvatarSettingsRequestBackgroundIDOffice,
		},
		ConversationFlow: telnyx.ConversationFlowReqParam{
			Nodes: []telnyx.ConversationFlowReqNodesUnionParam{{
				OfPrompt: &telnyx.FlowNodeReqParam{
					ID:           "n_intake",
					Instructions: "Greet the caller and ask what they're calling about.",
					ExternalLlm: telnyx.ExternalLlmReqParam{
						BaseURL:              "base_url",
						Model:                "model",
						AuthenticationMethod: telnyx.AuthenticationMethodToken,
						CertificateRef:       telnyx.String("certificate_ref"),
						ExtraHeaders: map[string]string{
							"foo": ">Q0]",
						},
						ForwardMetadata:   telnyx.Bool(true),
						LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
						TokenRetrievalURL: telnyx.String("token_retrieval_url"),
					},
					InstructionsMode: telnyx.FlowNodeReqInstructionsModeReplace,
					LlmAPIKeyRef:     telnyx.String("my-key-ref"),
					Model:            telnyx.String("moonshotai/Kimi-K2.6"),
					Name:             telnyx.String("Intake"),
					Position: telnyx.NodePositionParam{
						X: 120,
						Y: 80,
					},
					SharedToolIDs: []string{"tool-faq-kb"},
					ToolsMode:     telnyx.FlowNodeReqToolsModeReplace,
					Transcription: telnyx.TranscriptionSettingsParam{
						APIKeyRef: telnyx.String("api_key_ref"),
						Challenger: telnyx.TranscriptionChallengerParam{
							Model:    telnyx.TranscriptionChallengerModelDeepgramNova3,
							Language: telnyx.String("en"),
							Rule:     telnyx.TranscriptionChallengerRuleBestTurn,
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("context"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("keyterm"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						},
						FallbackModels: []telnyx.TranscriptionFallbackModelParam{{
							Model:    telnyx.TranscriptionFallbackModelModelDeepgramNova3,
							Language: telnyx.String("en"),
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("context"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("Telnyx,VoIP,SIP"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						}, {
							Model:    telnyx.TranscriptionFallbackModelModelSonioxSttRtV5,
							Language: telnyx.String("en"),
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("Telnyx,VoIP,SIP"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("keyterm"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						}},
						Language: telnyx.String("language"),
						Model:    telnyx.TranscriptionSettingsModelDeepgramFlux,
						Region:   telnyx.String("region"),
						Settings: telnyx.TranscriptionSettingsConfigParam{
							Context:                      telnyx.String("context"),
							EagerEotThreshold:            telnyx.Float(0.3),
							EnableEndpointDetection:      telnyx.Bool(true),
							EndOfTurnConfidenceThreshold: telnyx.Float(0),
							EotThreshold:                 telnyx.Float(0.5),
							EotTimeoutMs:                 telnyx.Int(500),
							InterimResults:               telnyx.Bool(true),
							Keyterm:                      telnyx.String("keyterm"),
							LanguageHints:                []string{"string"},
							MaxEndpointDelayMs:           telnyx.Int(500),
							MaxTurnSilence:               telnyx.Int(100),
							MinTurnSilence:               telnyx.Int(100),
							Numerals:                     telnyx.Bool(true),
							Prompt:                       telnyx.String("prompt"),
							RemoveDisfluencies:           telnyx.Bool(true),
							SmartFormat:                  telnyx.Bool(true),
						},
					},
					Type: telnyx.FlowNodeReqTypePrompt,
					VoiceSettings: telnyx.FlowNodeReqVoiceSettingsParam{
						InferenceEmbeddingVoiceSettingsParam: telnyx.InferenceEmbeddingVoiceSettingsParam{
							Voice:     "voice",
							APIKeyRef: telnyx.String("api_key_ref"),
							BackgroundAudio: telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam{
								OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam{
									Type:   "predefined_media",
									Value:  "silence",
									Volume: telnyx.Float(0.1),
								},
							},
							ExpressiveMode: telnyx.Bool(true),
							Language:       telnyx.String("language"),
							LanguageBoost:  telnyx.InferenceEmbeddingVoiceSettingsLanguageBoostAuto,
							LanguageVoices: []telnyx.InferenceEmbeddingVoiceSettingsLanguageVoiceParam{{
								Language:          "se",
								Voice:             "voice",
								APIKeyRef:         telnyx.String("api_key_ref"),
								ExpressiveMode:    telnyx.Bool(true),
								LanguageBoost:     "auto",
								Region:            "global",
								RepetitionPenalty: telnyx.Float(1),
								SimilarityBoost:   telnyx.Float(0),
								Style:             telnyx.Float(0),
								Temperature:       telnyx.Float(0),
								TopP:              telnyx.Float(1),
								UseSpeakerBoost:   telnyx.Bool(true),
								VoiceSpeed:        telnyx.Float(1),
							}},
							SimilarityBoost: telnyx.Float(0),
							Style:           telnyx.Float(0),
							Temperature:     telnyx.Float(0),
							ToolCallAudio: telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam{
								OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam{
									Type:   "predefined_media",
									Value:  "typing",
									Volume: telnyx.Float(0.5),
								},
							},
							UseSpeakerBoost: telnyx.Bool(true),
							VoiceSpeed:      telnyx.Float(0),
						},
					},
				},
			}, {
				OfPrompt: &telnyx.FlowNodeReqParam{
					ID:           "n_billing",
					Instructions: "Focus on billing questions. Look up the caller's latest invoice with the billing tool before answering.",
					ExternalLlm: telnyx.ExternalLlmReqParam{
						BaseURL:              "base_url",
						Model:                "model",
						AuthenticationMethod: telnyx.AuthenticationMethodToken,
						CertificateRef:       telnyx.String("certificate_ref"),
						ExtraHeaders: map[string]string{
							"foo": ">Q0]",
						},
						ForwardMetadata:   telnyx.Bool(true),
						LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
						TokenRetrievalURL: telnyx.String("token_retrieval_url"),
					},
					InstructionsMode: telnyx.FlowNodeReqInstructionsModeAppend,
					LlmAPIKeyRef:     telnyx.String("my-key-ref"),
					Model:            telnyx.String("moonshotai/Kimi-K2.6"),
					Name:             telnyx.String("Billing"),
					Position: telnyx.NodePositionParam{
						X: 420,
						Y: 80,
					},
					SharedToolIDs: []string{"tool-billing-lookup"},
					ToolsMode:     telnyx.FlowNodeReqToolsModeAppend,
					Transcription: telnyx.TranscriptionSettingsParam{
						APIKeyRef: telnyx.String("api_key_ref"),
						Challenger: telnyx.TranscriptionChallengerParam{
							Model:    telnyx.TranscriptionChallengerModelDeepgramNova3,
							Language: telnyx.String("en"),
							Rule:     telnyx.TranscriptionChallengerRuleBestTurn,
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("context"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("keyterm"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						},
						FallbackModels: []telnyx.TranscriptionFallbackModelParam{{
							Model:    telnyx.TranscriptionFallbackModelModelDeepgramNova3,
							Language: telnyx.String("en"),
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("context"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("Telnyx,VoIP,SIP"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						}, {
							Model:    telnyx.TranscriptionFallbackModelModelSonioxSttRtV5,
							Language: telnyx.String("en"),
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("Telnyx,VoIP,SIP"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("keyterm"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						}},
						Language: telnyx.String("language"),
						Model:    telnyx.TranscriptionSettingsModelDeepgramFlux,
						Region:   telnyx.String("region"),
						Settings: telnyx.TranscriptionSettingsConfigParam{
							Context:                      telnyx.String("context"),
							EagerEotThreshold:            telnyx.Float(0.3),
							EnableEndpointDetection:      telnyx.Bool(true),
							EndOfTurnConfidenceThreshold: telnyx.Float(0),
							EotThreshold:                 telnyx.Float(0.5),
							EotTimeoutMs:                 telnyx.Int(500),
							InterimResults:               telnyx.Bool(true),
							Keyterm:                      telnyx.String("keyterm"),
							LanguageHints:                []string{"string"},
							MaxEndpointDelayMs:           telnyx.Int(500),
							MaxTurnSilence:               telnyx.Int(100),
							MinTurnSilence:               telnyx.Int(100),
							Numerals:                     telnyx.Bool(true),
							Prompt:                       telnyx.String("prompt"),
							RemoveDisfluencies:           telnyx.Bool(true),
							SmartFormat:                  telnyx.Bool(true),
						},
					},
					Type: telnyx.FlowNodeReqTypePrompt,
					VoiceSettings: telnyx.FlowNodeReqVoiceSettingsParam{
						InferenceEmbeddingVoiceSettingsParam: telnyx.InferenceEmbeddingVoiceSettingsParam{
							Voice:     "voice",
							APIKeyRef: telnyx.String("api_key_ref"),
							BackgroundAudio: telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam{
								OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam{
									Type:   "predefined_media",
									Value:  "silence",
									Volume: telnyx.Float(0.1),
								},
							},
							ExpressiveMode: telnyx.Bool(true),
							Language:       telnyx.String("language"),
							LanguageBoost:  telnyx.InferenceEmbeddingVoiceSettingsLanguageBoostAuto,
							LanguageVoices: []telnyx.InferenceEmbeddingVoiceSettingsLanguageVoiceParam{{
								Language:          "se",
								Voice:             "voice",
								APIKeyRef:         telnyx.String("api_key_ref"),
								ExpressiveMode:    telnyx.Bool(true),
								LanguageBoost:     "auto",
								Region:            "global",
								RepetitionPenalty: telnyx.Float(1),
								SimilarityBoost:   telnyx.Float(0),
								Style:             telnyx.Float(0),
								Temperature:       telnyx.Float(0),
								TopP:              telnyx.Float(1),
								UseSpeakerBoost:   telnyx.Bool(true),
								VoiceSpeed:        telnyx.Float(1),
							}},
							SimilarityBoost: telnyx.Float(0),
							Style:           telnyx.Float(0),
							Temperature:     telnyx.Float(0),
							ToolCallAudio: telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam{
								OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam{
									Type:   "predefined_media",
									Value:  "typing",
									Volume: telnyx.Float(0.5),
								},
							},
							UseSpeakerBoost: telnyx.Bool(true),
							VoiceSpeed:      telnyx.Float(0),
						},
					},
				},
			}},
			StartNodeID: "n_intake",
			Edges: []telnyx.FlowEdgeParam{{
				ID: "e_intake_to_billing",
				Condition: telnyx.FlowEdgeConditionUnionParam{
					OfLlm: &telnyx.FlowEdgeConditionLlmParam{
						Prompt: "The caller is asking about a bill or charge.",
					},
				},
				StartNodeID: "n_intake",
				Target: telnyx.FlowEdgeTargetUnionParam{
					OfNode: &telnyx.FlowEdgeTargetNodeParam{
						NodeID: "n_billing",
					},
				},
			}, {
				ID: "e_intake_to_escalation_assistant",
				Condition: telnyx.FlowEdgeConditionUnionParam{
					OfLlm: &telnyx.FlowEdgeConditionLlmParam{
						Prompt: "The caller has explicitly asked for a human.",
					},
				},
				StartNodeID: "n_intake",
				Target: telnyx.FlowEdgeTargetUnionParam{
					OfAssistant: &telnyx.FlowEdgeTargetAssistantParam{
						AssistantID: "assistant-human-handoff",
						Position: telnyx.NodePositionParam{
							X: 600,
							Y: 80,
						},
						VoiceMode: "distinct",
					},
				},
			}},
		},
		DelegationSettings: telnyx.DelegationSettingsParam{
			Enabled: telnyx.Bool(true),
			ExternalLlm: telnyx.ExternalLlmParam{
				BaseURL:              "base_url",
				Model:                "model",
				AuthenticationMethod: telnyx.AuthenticationMethodToken,
				CertificateRef:       telnyx.String("certificate_ref"),
				ExtraHeaders: map[string]string{
					"foo": ">Q0]",
				},
				ForwardMetadata:   telnyx.Bool(true),
				LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
				TokenRetrievalURL: telnyx.String("token_retrieval_url"),
			},
			Instructions: telnyx.String("instructions"),
			LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
			Mode:         telnyx.DelegationSettingsModeTelnyx,
			Model:        telnyx.String("model"),
			SpeakResults: telnyx.Bool(true),
		},
		Description: telnyx.String("description"),
		DynamicVariables: map[string]any{
			"foo": "bar",
		},
		DynamicVariablesWebhookTimeoutMs: telnyx.Int(1),
		DynamicVariablesWebhookURL:       telnyx.String("dynamic_variables_webhook_url"),
		EnabledFeatures:                  []telnyx.EnabledFeatures{telnyx.EnabledFeaturesTelephony},
		ExternalLlm: telnyx.ExternalLlmReqParam{
			BaseURL:              "base_url",
			Model:                "model",
			AuthenticationMethod: telnyx.AuthenticationMethodToken,
			CertificateRef:       telnyx.String("certificate_ref"),
			ExtraHeaders: map[string]string{
				"foo": ">Q0]",
			},
			ForwardMetadata:   telnyx.Bool(true),
			LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
			TokenRetrievalURL: telnyx.String("token_retrieval_url"),
		},
		FallbackConfig: telnyx.FallbackConfigReqParam{
			ExternalLlm: telnyx.ExternalLlmReqParam{
				BaseURL:              "base_url",
				Model:                "model",
				AuthenticationMethod: telnyx.AuthenticationMethodToken,
				CertificateRef:       telnyx.String("certificate_ref"),
				ExtraHeaders: map[string]string{
					"foo": ">Q0]",
				},
				ForwardMetadata:   telnyx.Bool(true),
				LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
				TokenRetrievalURL: telnyx.String("token_retrieval_url"),
			},
			LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
			Model:        telnyx.String("model"),
		},
		Greeting: telnyx.String("greeting"),
		InsightSettings: telnyx.InsightSettingsParam{
			InsightGroupID: telnyx.String("insight_group_id"),
			Model:          telnyx.String("zai-org/GLM-5.3-Flash"),
		},
		Integrations: []telnyx.AssistantIntegrationParam{{
			IntegrationID: "integration_id",
			AllowedList:   []string{"string"},
		}},
		InterruptionSettings: telnyx.InferenceEmbeddingInterruptionSettingsParam{
			DisableGreetingInterruption:  telnyx.Bool(true),
			Enable:                       telnyx.Bool(true),
			InterruptPredictionThreshold: telnyx.Float(0),
			StartSpeakingPlan: telnyx.StartSpeakingPlanParam{
				TranscriptionEndpointingPlan: telnyx.TranscriptionEndpointingPlanParam{
					OnNoPunctuationSeconds: telnyx.Float(0),
					OnNumberSeconds:        telnyx.Float(0),
					OnPunctuationSeconds:   telnyx.Float(0),
				},
				WaitSeconds: telnyx.Float(0),
			},
		},
		LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
		McpServers: []telnyx.AssistantMcpServerParam{{
			ID:           "id",
			AllowedTools: []string{"string"},
		}},
		MessagingSettings: telnyx.MessagingSettingsParam{
			ConversationInactivityMinutes: telnyx.Int(1),
			DefaultMessagingProfileID:     telnyx.String("default_messaging_profile_id"),
			DeliveryStatusWebhookURL:      telnyx.String("delivery_status_webhook_url"),
		},
		Model: telnyx.String("model"),
		ObservabilitySettings: telnyx.ObservabilityReqParam{
			Host:          telnyx.String("host"),
			PromptLabel:   telnyx.String("prompt_label"),
			PromptName:    telnyx.String("prompt_name"),
			PromptSync:    telnyx.PromptSyncStatusEnabled,
			PromptVersion: telnyx.Int(1),
			PublicKeyRef:  telnyx.String("public_key_ref"),
			SecretKeyRef:  telnyx.String("secret_key_ref"),
			Status:        telnyx.ObservabilityStatusEnabled,
		},
		PostConversationSettings: telnyx.PostConversationSettingsReqParam{
			Enabled: telnyx.Bool(true),
		},
		PrivacySettings: telnyx.PrivacySettingsParam{
			DataRetention:         telnyx.Bool(true),
			InTransitDataLocality: telnyx.Bool(true),
			PiiRedaction:          telnyx.PrivacySettingsPiiRedactionDisabled,
		},
		Tags: []string{"string"},
		TelephonySettings: telnyx.TelephonySettingsParam{
			ConversationEndedFullHistory: telnyx.Bool(true),
			DefaultTexmlAppID:            telnyx.String("default_texml_app_id"),
			DisableDtmf:                  telnyx.Bool(true),
			FallbackDestination:          telnyx.String("fallback_destination"),
			GreetingDelayMs:              telnyx.Int(0),
			NoiseSuppression:             telnyx.TelephonySettingsNoiseSuppressionAicoustics,
			NoiseSuppressionConfig: telnyx.TelephonySettingsNoiseSuppressionConfigParam{
				AttenuationLimit: telnyx.Int(0),
				EnhancementLevel: telnyx.Float(0),
				Family:           "quail",
				Mode:             "advanced",
				Size:             "vf",
			},
			RecordingSettings: telnyx.TelephonySettingsRecordingSettingsParam{
				Channels:              "single",
				Enabled:               telnyx.Bool(true),
				Format:                "wav",
				Redaction:             []string{"pci", "pii"},
				StopOnConversationEnd: telnyx.Bool(true),
			},
			SendConversationMessageEvents:   telnyx.Bool(true),
			SendMessageHistoryUpdates:       telnyx.Bool(true),
			SupportsUnauthenticatedWebCalls: telnyx.Bool(true),
			TimeLimitSecs:                   telnyx.Int(30),
			UserIdleReplySecs:               telnyx.Int(0),
			UserIdleTimeoutSecs:             telnyx.Int(10),
			VoicemailDetection: telnyx.TelephonySettingsVoicemailDetectionParam{
				OnVoicemailDetected: telnyx.TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam{
					Action: "stop_assistant",
					VoicemailMessage: telnyx.TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam{
						Message: telnyx.String("message"),
						Prompt:  telnyx.String("prompt"),
						Type:    "prompt",
					},
				},
			},
		},
		ToolIDs: []string{"string"},
		Tools: []telnyx.AssistantToolUnionParam{{
			OfFunction: &telnyx.AssistantToolFunctionParam{
				Function: telnyx.FunctionDefinitionParam{
					Name:        "name",
					Description: telnyx.String("description"),
					Parameters: map[string]any{
						"foo": "bar",
					},
				},
			},
		}},
		Transcription: telnyx.TranscriptionSettingsParam{
			APIKeyRef: telnyx.String("api_key_ref"),
			Challenger: telnyx.TranscriptionChallengerParam{
				Model:    telnyx.TranscriptionChallengerModelDeepgramNova3,
				Language: telnyx.String("en"),
				Rule:     telnyx.TranscriptionChallengerRuleBestTurn,
				Settings: telnyx.TranscriptionSettingsConfigParam{
					Context:                      telnyx.String("context"),
					EagerEotThreshold:            telnyx.Float(0.3),
					EnableEndpointDetection:      telnyx.Bool(true),
					EndOfTurnConfidenceThreshold: telnyx.Float(0),
					EotThreshold:                 telnyx.Float(0.5),
					EotTimeoutMs:                 telnyx.Int(500),
					InterimResults:               telnyx.Bool(true),
					Keyterm:                      telnyx.String("keyterm"),
					LanguageHints:                []string{"string"},
					MaxEndpointDelayMs:           telnyx.Int(500),
					MaxTurnSilence:               telnyx.Int(100),
					MinTurnSilence:               telnyx.Int(100),
					Numerals:                     telnyx.Bool(true),
					Prompt:                       telnyx.String("prompt"),
					RemoveDisfluencies:           telnyx.Bool(true),
					SmartFormat:                  telnyx.Bool(true),
				},
			},
			FallbackModels: []telnyx.TranscriptionFallbackModelParam{{
				Model:    telnyx.TranscriptionFallbackModelModelDeepgramNova3,
				Language: telnyx.String("en"),
				Settings: telnyx.TranscriptionSettingsConfigParam{
					Context:                      telnyx.String("context"),
					EagerEotThreshold:            telnyx.Float(0.3),
					EnableEndpointDetection:      telnyx.Bool(true),
					EndOfTurnConfidenceThreshold: telnyx.Float(0),
					EotThreshold:                 telnyx.Float(0.5),
					EotTimeoutMs:                 telnyx.Int(500),
					InterimResults:               telnyx.Bool(true),
					Keyterm:                      telnyx.String("Telnyx,VoIP,SIP"),
					LanguageHints:                []string{"string"},
					MaxEndpointDelayMs:           telnyx.Int(500),
					MaxTurnSilence:               telnyx.Int(100),
					MinTurnSilence:               telnyx.Int(100),
					Numerals:                     telnyx.Bool(true),
					Prompt:                       telnyx.String("prompt"),
					RemoveDisfluencies:           telnyx.Bool(true),
					SmartFormat:                  telnyx.Bool(true),
				},
			}, {
				Model:    telnyx.TranscriptionFallbackModelModelSonioxSttRtV5,
				Language: telnyx.String("en"),
				Settings: telnyx.TranscriptionSettingsConfigParam{
					Context:                      telnyx.String("Telnyx,VoIP,SIP"),
					EagerEotThreshold:            telnyx.Float(0.3),
					EnableEndpointDetection:      telnyx.Bool(true),
					EndOfTurnConfidenceThreshold: telnyx.Float(0),
					EotThreshold:                 telnyx.Float(0.5),
					EotTimeoutMs:                 telnyx.Int(500),
					InterimResults:               telnyx.Bool(true),
					Keyterm:                      telnyx.String("keyterm"),
					LanguageHints:                []string{"string"},
					MaxEndpointDelayMs:           telnyx.Int(500),
					MaxTurnSilence:               telnyx.Int(100),
					MinTurnSilence:               telnyx.Int(100),
					Numerals:                     telnyx.Bool(true),
					Prompt:                       telnyx.String("prompt"),
					RemoveDisfluencies:           telnyx.Bool(true),
					SmartFormat:                  telnyx.Bool(true),
				},
			}},
			Language: telnyx.String("language"),
			Model:    telnyx.TranscriptionSettingsModelDeepgramFlux,
			Region:   telnyx.String("region"),
			Settings: telnyx.TranscriptionSettingsConfigParam{
				Context:                      telnyx.String("context"),
				EagerEotThreshold:            telnyx.Float(0.3),
				EnableEndpointDetection:      telnyx.Bool(true),
				EndOfTurnConfidenceThreshold: telnyx.Float(0),
				EotThreshold:                 telnyx.Float(0.5),
				EotTimeoutMs:                 telnyx.Int(500),
				InterimResults:               telnyx.Bool(true),
				Keyterm:                      telnyx.String("keyterm"),
				LanguageHints:                []string{"string"},
				MaxEndpointDelayMs:           telnyx.Int(500),
				MaxTurnSilence:               telnyx.Int(100),
				MinTurnSilence:               telnyx.Int(100),
				Numerals:                     telnyx.Bool(true),
				Prompt:                       telnyx.String("prompt"),
				RemoveDisfluencies:           telnyx.Bool(true),
				SmartFormat:                  telnyx.Bool(true),
			},
		},
		VoiceSettings: telnyx.InferenceEmbeddingVoiceSettingsParam{
			Voice:     "voice",
			APIKeyRef: telnyx.String("api_key_ref"),
			BackgroundAudio: telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam{
				OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam{
					Type:   "predefined_media",
					Value:  "silence",
					Volume: telnyx.Float(0.1),
				},
			},
			ExpressiveMode: telnyx.Bool(true),
			Language:       telnyx.String("language"),
			LanguageBoost:  telnyx.InferenceEmbeddingVoiceSettingsLanguageBoostAuto,
			LanguageVoices: []telnyx.InferenceEmbeddingVoiceSettingsLanguageVoiceParam{{
				Language:          "se",
				Voice:             "voice",
				APIKeyRef:         telnyx.String("api_key_ref"),
				ExpressiveMode:    telnyx.Bool(true),
				LanguageBoost:     "auto",
				Region:            "global",
				RepetitionPenalty: telnyx.Float(1),
				SimilarityBoost:   telnyx.Float(0),
				Style:             telnyx.Float(0),
				Temperature:       telnyx.Float(0),
				TopP:              telnyx.Float(1),
				UseSpeakerBoost:   telnyx.Bool(true),
				VoiceSpeed:        telnyx.Float(1),
			}},
			SimilarityBoost: telnyx.Float(0),
			Style:           telnyx.Float(0),
			Temperature:     telnyx.Float(0),
			ToolCallAudio: telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam{
				OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam{
					Type:   "predefined_media",
					Value:  "typing",
					Volume: telnyx.Float(0.5),
				},
			},
			UseSpeakerBoost: telnyx.Bool(true),
			VoiceSpeed:      telnyx.Float(0),
		},
		WebsocketSettings: telnyx.WebsocketSettingsParam{
			AuthRef: telnyx.String("auth_ref"),
			Enabled: telnyx.Bool(true),
			URL:     telnyx.String("url"),
		},
		WidgetSettings: telnyx.WidgetSettingsParam{
			AgentThinkingText: telnyx.String("agent_thinking_text"),
			AudioVisualizerConfig: telnyx.AudioVisualizerConfigParam{
				Color:  telnyx.AudioVisualizerConfigColorVerdant,
				Preset: telnyx.String("preset"),
			},
			DefaultState:         telnyx.WidgetSettingsDefaultStateExpanded,
			GiveFeedbackURL:      telnyx.String("give_feedback_url"),
			LogoIconURL:          telnyx.String("logo_icon_url"),
			Position:             telnyx.WidgetSettingsPositionFixed,
			ReportIssueURL:       telnyx.String("report_issue_url"),
			SpeakToInterruptText: telnyx.String("speak_to_interrupt_text"),
			StartCallText:        telnyx.String("start_call_text"),
			Theme:                telnyx.WidgetSettingsThemeLight,
			ViewHistoryURL:       telnyx.String("view_history_url"),
		},
		IdempotencyKey: telnyx.String("8e03978e-40d5-43e8-bc93-6894a57f9326"),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAIAssistantGetWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Get(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantGetParams{
			CallControlID:                    telnyx.String("call_control_id"),
			FetchDynamicVariablesFromWebhook: telnyx.Bool(true),
			From:                             telnyx.String("from"),
			To:                               telnyx.String("to"),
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

func TestAIAssistantUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Update(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantUpdateParams{
			A2aAgents: []telnyx.AssistantA2AAgentParam{{
				Name:  "billing_agent",
				URL:   "https://agents.example.com",
				Async: telnyx.Bool(true),
				Headers: []telnyx.AssistantA2AAgentHeaderParam{{
					Name:  "X-Api-Key",
					Value: "{{#integration_secret}}my_agent_api_key{{/integration_secret}}",
				}},
				Messages: []telnyx.AssistantA2AAgentMessagesUnionParam{{
					OfA2AAgentRequestStartMessage: &telnyx.AssistantA2AAgentMessagesA2AAgentRequestStartMessageParam{
						Content:  "x",
						TimingMs: telnyx.Int(100),
					},
				}},
				PollIntervalMs: telnyx.Int(500),
				TimeoutMs:      telnyx.Int(30000),
			}},
			AvatarSettings: telnyx.AvatarSettingsRequestParam{
				AvatarID:        "elena",
				Model:           telnyx.AvatarSettingsRequestModelFoxtrot1,
				BackgroundColor: telnyx.String("#1F1F1F"),
				BackgroundID:    telnyx.AvatarSettingsRequestBackgroundIDOffice,
			},
			ConversationFlow: telnyx.ConversationFlowReqParam{
				Nodes: []telnyx.ConversationFlowReqNodesUnionParam{{
					OfPrompt: &telnyx.FlowNodeReqParam{
						ID:           "n_intake",
						Instructions: "Greet the caller and ask what they're calling about.",
						ExternalLlm: telnyx.ExternalLlmReqParam{
							BaseURL:              "base_url",
							Model:                "model",
							AuthenticationMethod: telnyx.AuthenticationMethodToken,
							CertificateRef:       telnyx.String("certificate_ref"),
							ExtraHeaders: map[string]string{
								"foo": ">Q0]",
							},
							ForwardMetadata:   telnyx.Bool(true),
							LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
							TokenRetrievalURL: telnyx.String("token_retrieval_url"),
						},
						InstructionsMode: telnyx.FlowNodeReqInstructionsModeReplace,
						LlmAPIKeyRef:     telnyx.String("my-key-ref"),
						Model:            telnyx.String("moonshotai/Kimi-K2.6"),
						Name:             telnyx.String("Intake"),
						Position: telnyx.NodePositionParam{
							X: 120,
							Y: 80,
						},
						SharedToolIDs: []string{"tool-faq-kb"},
						ToolsMode:     telnyx.FlowNodeReqToolsModeReplace,
						Transcription: telnyx.TranscriptionSettingsParam{
							APIKeyRef: telnyx.String("api_key_ref"),
							Challenger: telnyx.TranscriptionChallengerParam{
								Model:    telnyx.TranscriptionChallengerModelDeepgramNova3,
								Language: telnyx.String("en"),
								Rule:     telnyx.TranscriptionChallengerRuleBestTurn,
								Settings: telnyx.TranscriptionSettingsConfigParam{
									Context:                      telnyx.String("context"),
									EagerEotThreshold:            telnyx.Float(0.3),
									EnableEndpointDetection:      telnyx.Bool(true),
									EndOfTurnConfidenceThreshold: telnyx.Float(0),
									EotThreshold:                 telnyx.Float(0.5),
									EotTimeoutMs:                 telnyx.Int(500),
									InterimResults:               telnyx.Bool(true),
									Keyterm:                      telnyx.String("keyterm"),
									LanguageHints:                []string{"string"},
									MaxEndpointDelayMs:           telnyx.Int(500),
									MaxTurnSilence:               telnyx.Int(100),
									MinTurnSilence:               telnyx.Int(100),
									Numerals:                     telnyx.Bool(true),
									Prompt:                       telnyx.String("prompt"),
									RemoveDisfluencies:           telnyx.Bool(true),
									SmartFormat:                  telnyx.Bool(true),
								},
							},
							FallbackModels: []telnyx.TranscriptionFallbackModelParam{{
								Model:    telnyx.TranscriptionFallbackModelModelDeepgramNova3,
								Language: telnyx.String("en"),
								Settings: telnyx.TranscriptionSettingsConfigParam{
									Context:                      telnyx.String("context"),
									EagerEotThreshold:            telnyx.Float(0.3),
									EnableEndpointDetection:      telnyx.Bool(true),
									EndOfTurnConfidenceThreshold: telnyx.Float(0),
									EotThreshold:                 telnyx.Float(0.5),
									EotTimeoutMs:                 telnyx.Int(500),
									InterimResults:               telnyx.Bool(true),
									Keyterm:                      telnyx.String("Telnyx,VoIP,SIP"),
									LanguageHints:                []string{"string"},
									MaxEndpointDelayMs:           telnyx.Int(500),
									MaxTurnSilence:               telnyx.Int(100),
									MinTurnSilence:               telnyx.Int(100),
									Numerals:                     telnyx.Bool(true),
									Prompt:                       telnyx.String("prompt"),
									RemoveDisfluencies:           telnyx.Bool(true),
									SmartFormat:                  telnyx.Bool(true),
								},
							}, {
								Model:    telnyx.TranscriptionFallbackModelModelSonioxSttRtV5,
								Language: telnyx.String("en"),
								Settings: telnyx.TranscriptionSettingsConfigParam{
									Context:                      telnyx.String("Telnyx,VoIP,SIP"),
									EagerEotThreshold:            telnyx.Float(0.3),
									EnableEndpointDetection:      telnyx.Bool(true),
									EndOfTurnConfidenceThreshold: telnyx.Float(0),
									EotThreshold:                 telnyx.Float(0.5),
									EotTimeoutMs:                 telnyx.Int(500),
									InterimResults:               telnyx.Bool(true),
									Keyterm:                      telnyx.String("keyterm"),
									LanguageHints:                []string{"string"},
									MaxEndpointDelayMs:           telnyx.Int(500),
									MaxTurnSilence:               telnyx.Int(100),
									MinTurnSilence:               telnyx.Int(100),
									Numerals:                     telnyx.Bool(true),
									Prompt:                       telnyx.String("prompt"),
									RemoveDisfluencies:           telnyx.Bool(true),
									SmartFormat:                  telnyx.Bool(true),
								},
							}},
							Language: telnyx.String("language"),
							Model:    telnyx.TranscriptionSettingsModelDeepgramFlux,
							Region:   telnyx.String("region"),
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("context"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("keyterm"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						},
						Type: telnyx.FlowNodeReqTypePrompt,
						VoiceSettings: telnyx.FlowNodeReqVoiceSettingsParam{
							InferenceEmbeddingVoiceSettingsParam: telnyx.InferenceEmbeddingVoiceSettingsParam{
								Voice:     "voice",
								APIKeyRef: telnyx.String("api_key_ref"),
								BackgroundAudio: telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam{
									OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam{
										Type:   "predefined_media",
										Value:  "silence",
										Volume: telnyx.Float(0.1),
									},
								},
								ExpressiveMode: telnyx.Bool(true),
								Language:       telnyx.String("language"),
								LanguageBoost:  telnyx.InferenceEmbeddingVoiceSettingsLanguageBoostAuto,
								LanguageVoices: []telnyx.InferenceEmbeddingVoiceSettingsLanguageVoiceParam{{
									Language:          "se",
									Voice:             "voice",
									APIKeyRef:         telnyx.String("api_key_ref"),
									ExpressiveMode:    telnyx.Bool(true),
									LanguageBoost:     "auto",
									Region:            "global",
									RepetitionPenalty: telnyx.Float(1),
									SimilarityBoost:   telnyx.Float(0),
									Style:             telnyx.Float(0),
									Temperature:       telnyx.Float(0),
									TopP:              telnyx.Float(1),
									UseSpeakerBoost:   telnyx.Bool(true),
									VoiceSpeed:        telnyx.Float(1),
								}},
								SimilarityBoost: telnyx.Float(0),
								Style:           telnyx.Float(0),
								Temperature:     telnyx.Float(0),
								ToolCallAudio: telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam{
									OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam{
										Type:   "predefined_media",
										Value:  "typing",
										Volume: telnyx.Float(0.5),
									},
								},
								UseSpeakerBoost: telnyx.Bool(true),
								VoiceSpeed:      telnyx.Float(0),
							},
						},
					},
				}, {
					OfPrompt: &telnyx.FlowNodeReqParam{
						ID:           "n_billing",
						Instructions: "Focus on billing questions. Look up the caller's latest invoice with the billing tool before answering.",
						ExternalLlm: telnyx.ExternalLlmReqParam{
							BaseURL:              "base_url",
							Model:                "model",
							AuthenticationMethod: telnyx.AuthenticationMethodToken,
							CertificateRef:       telnyx.String("certificate_ref"),
							ExtraHeaders: map[string]string{
								"foo": ">Q0]",
							},
							ForwardMetadata:   telnyx.Bool(true),
							LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
							TokenRetrievalURL: telnyx.String("token_retrieval_url"),
						},
						InstructionsMode: telnyx.FlowNodeReqInstructionsModeAppend,
						LlmAPIKeyRef:     telnyx.String("my-key-ref"),
						Model:            telnyx.String("moonshotai/Kimi-K2.6"),
						Name:             telnyx.String("Billing"),
						Position: telnyx.NodePositionParam{
							X: 420,
							Y: 80,
						},
						SharedToolIDs: []string{"tool-billing-lookup"},
						ToolsMode:     telnyx.FlowNodeReqToolsModeAppend,
						Transcription: telnyx.TranscriptionSettingsParam{
							APIKeyRef: telnyx.String("api_key_ref"),
							Challenger: telnyx.TranscriptionChallengerParam{
								Model:    telnyx.TranscriptionChallengerModelDeepgramNova3,
								Language: telnyx.String("en"),
								Rule:     telnyx.TranscriptionChallengerRuleBestTurn,
								Settings: telnyx.TranscriptionSettingsConfigParam{
									Context:                      telnyx.String("context"),
									EagerEotThreshold:            telnyx.Float(0.3),
									EnableEndpointDetection:      telnyx.Bool(true),
									EndOfTurnConfidenceThreshold: telnyx.Float(0),
									EotThreshold:                 telnyx.Float(0.5),
									EotTimeoutMs:                 telnyx.Int(500),
									InterimResults:               telnyx.Bool(true),
									Keyterm:                      telnyx.String("keyterm"),
									LanguageHints:                []string{"string"},
									MaxEndpointDelayMs:           telnyx.Int(500),
									MaxTurnSilence:               telnyx.Int(100),
									MinTurnSilence:               telnyx.Int(100),
									Numerals:                     telnyx.Bool(true),
									Prompt:                       telnyx.String("prompt"),
									RemoveDisfluencies:           telnyx.Bool(true),
									SmartFormat:                  telnyx.Bool(true),
								},
							},
							FallbackModels: []telnyx.TranscriptionFallbackModelParam{{
								Model:    telnyx.TranscriptionFallbackModelModelDeepgramNova3,
								Language: telnyx.String("en"),
								Settings: telnyx.TranscriptionSettingsConfigParam{
									Context:                      telnyx.String("context"),
									EagerEotThreshold:            telnyx.Float(0.3),
									EnableEndpointDetection:      telnyx.Bool(true),
									EndOfTurnConfidenceThreshold: telnyx.Float(0),
									EotThreshold:                 telnyx.Float(0.5),
									EotTimeoutMs:                 telnyx.Int(500),
									InterimResults:               telnyx.Bool(true),
									Keyterm:                      telnyx.String("Telnyx,VoIP,SIP"),
									LanguageHints:                []string{"string"},
									MaxEndpointDelayMs:           telnyx.Int(500),
									MaxTurnSilence:               telnyx.Int(100),
									MinTurnSilence:               telnyx.Int(100),
									Numerals:                     telnyx.Bool(true),
									Prompt:                       telnyx.String("prompt"),
									RemoveDisfluencies:           telnyx.Bool(true),
									SmartFormat:                  telnyx.Bool(true),
								},
							}, {
								Model:    telnyx.TranscriptionFallbackModelModelSonioxSttRtV5,
								Language: telnyx.String("en"),
								Settings: telnyx.TranscriptionSettingsConfigParam{
									Context:                      telnyx.String("Telnyx,VoIP,SIP"),
									EagerEotThreshold:            telnyx.Float(0.3),
									EnableEndpointDetection:      telnyx.Bool(true),
									EndOfTurnConfidenceThreshold: telnyx.Float(0),
									EotThreshold:                 telnyx.Float(0.5),
									EotTimeoutMs:                 telnyx.Int(500),
									InterimResults:               telnyx.Bool(true),
									Keyterm:                      telnyx.String("keyterm"),
									LanguageHints:                []string{"string"},
									MaxEndpointDelayMs:           telnyx.Int(500),
									MaxTurnSilence:               telnyx.Int(100),
									MinTurnSilence:               telnyx.Int(100),
									Numerals:                     telnyx.Bool(true),
									Prompt:                       telnyx.String("prompt"),
									RemoveDisfluencies:           telnyx.Bool(true),
									SmartFormat:                  telnyx.Bool(true),
								},
							}},
							Language: telnyx.String("language"),
							Model:    telnyx.TranscriptionSettingsModelDeepgramFlux,
							Region:   telnyx.String("region"),
							Settings: telnyx.TranscriptionSettingsConfigParam{
								Context:                      telnyx.String("context"),
								EagerEotThreshold:            telnyx.Float(0.3),
								EnableEndpointDetection:      telnyx.Bool(true),
								EndOfTurnConfidenceThreshold: telnyx.Float(0),
								EotThreshold:                 telnyx.Float(0.5),
								EotTimeoutMs:                 telnyx.Int(500),
								InterimResults:               telnyx.Bool(true),
								Keyterm:                      telnyx.String("keyterm"),
								LanguageHints:                []string{"string"},
								MaxEndpointDelayMs:           telnyx.Int(500),
								MaxTurnSilence:               telnyx.Int(100),
								MinTurnSilence:               telnyx.Int(100),
								Numerals:                     telnyx.Bool(true),
								Prompt:                       telnyx.String("prompt"),
								RemoveDisfluencies:           telnyx.Bool(true),
								SmartFormat:                  telnyx.Bool(true),
							},
						},
						Type: telnyx.FlowNodeReqTypePrompt,
						VoiceSettings: telnyx.FlowNodeReqVoiceSettingsParam{
							InferenceEmbeddingVoiceSettingsParam: telnyx.InferenceEmbeddingVoiceSettingsParam{
								Voice:     "voice",
								APIKeyRef: telnyx.String("api_key_ref"),
								BackgroundAudio: telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam{
									OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam{
										Type:   "predefined_media",
										Value:  "silence",
										Volume: telnyx.Float(0.1),
									},
								},
								ExpressiveMode: telnyx.Bool(true),
								Language:       telnyx.String("language"),
								LanguageBoost:  telnyx.InferenceEmbeddingVoiceSettingsLanguageBoostAuto,
								LanguageVoices: []telnyx.InferenceEmbeddingVoiceSettingsLanguageVoiceParam{{
									Language:          "se",
									Voice:             "voice",
									APIKeyRef:         telnyx.String("api_key_ref"),
									ExpressiveMode:    telnyx.Bool(true),
									LanguageBoost:     "auto",
									Region:            "global",
									RepetitionPenalty: telnyx.Float(1),
									SimilarityBoost:   telnyx.Float(0),
									Style:             telnyx.Float(0),
									Temperature:       telnyx.Float(0),
									TopP:              telnyx.Float(1),
									UseSpeakerBoost:   telnyx.Bool(true),
									VoiceSpeed:        telnyx.Float(1),
								}},
								SimilarityBoost: telnyx.Float(0),
								Style:           telnyx.Float(0),
								Temperature:     telnyx.Float(0),
								ToolCallAudio: telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam{
									OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam{
										Type:   "predefined_media",
										Value:  "typing",
										Volume: telnyx.Float(0.5),
									},
								},
								UseSpeakerBoost: telnyx.Bool(true),
								VoiceSpeed:      telnyx.Float(0),
							},
						},
					},
				}},
				StartNodeID: "n_intake",
				Edges: []telnyx.FlowEdgeParam{{
					ID: "e_intake_to_billing",
					Condition: telnyx.FlowEdgeConditionUnionParam{
						OfLlm: &telnyx.FlowEdgeConditionLlmParam{
							Prompt: "The caller is asking about a bill or charge.",
						},
					},
					StartNodeID: "n_intake",
					Target: telnyx.FlowEdgeTargetUnionParam{
						OfNode: &telnyx.FlowEdgeTargetNodeParam{
							NodeID: "n_billing",
						},
					},
				}, {
					ID: "e_intake_to_escalation_assistant",
					Condition: telnyx.FlowEdgeConditionUnionParam{
						OfLlm: &telnyx.FlowEdgeConditionLlmParam{
							Prompt: "The caller has explicitly asked for a human.",
						},
					},
					StartNodeID: "n_intake",
					Target: telnyx.FlowEdgeTargetUnionParam{
						OfAssistant: &telnyx.FlowEdgeTargetAssistantParam{
							AssistantID: "assistant-human-handoff",
							Position: telnyx.NodePositionParam{
								X: 600,
								Y: 80,
							},
							VoiceMode: "distinct",
						},
					},
				}},
			},
			DelegationSettings: telnyx.DelegationSettingsParam{
				Enabled: telnyx.Bool(true),
				ExternalLlm: telnyx.ExternalLlmParam{
					BaseURL:              "base_url",
					Model:                "model",
					AuthenticationMethod: telnyx.AuthenticationMethodToken,
					CertificateRef:       telnyx.String("certificate_ref"),
					ExtraHeaders: map[string]string{
						"foo": ">Q0]",
					},
					ForwardMetadata:   telnyx.Bool(true),
					LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
					TokenRetrievalURL: telnyx.String("token_retrieval_url"),
				},
				Instructions: telnyx.String("instructions"),
				LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
				Mode:         telnyx.DelegationSettingsModeTelnyx,
				Model:        telnyx.String("model"),
				SpeakResults: telnyx.Bool(true),
			},
			Description: telnyx.String("description"),
			DynamicVariables: map[string]any{
				"foo": "bar",
			},
			DynamicVariablesWebhookTimeoutMs: telnyx.Int(1),
			DynamicVariablesWebhookURL:       telnyx.String("dynamic_variables_webhook_url"),
			EnabledFeatures:                  []telnyx.EnabledFeatures{telnyx.EnabledFeaturesTelephony},
			ExternalLlm: telnyx.ExternalLlmReqParam{
				BaseURL:              "base_url",
				Model:                "model",
				AuthenticationMethod: telnyx.AuthenticationMethodToken,
				CertificateRef:       telnyx.String("certificate_ref"),
				ExtraHeaders: map[string]string{
					"foo": ">Q0]",
				},
				ForwardMetadata:   telnyx.Bool(true),
				LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
				TokenRetrievalURL: telnyx.String("token_retrieval_url"),
			},
			FallbackConfig: telnyx.FallbackConfigReqParam{
				ExternalLlm: telnyx.ExternalLlmReqParam{
					BaseURL:              "base_url",
					Model:                "model",
					AuthenticationMethod: telnyx.AuthenticationMethodToken,
					CertificateRef:       telnyx.String("certificate_ref"),
					ExtraHeaders: map[string]string{
						"foo": ">Q0]",
					},
					ForwardMetadata:   telnyx.Bool(true),
					LlmAPIKeyRef:      telnyx.String("llm_api_key_ref"),
					TokenRetrievalURL: telnyx.String("token_retrieval_url"),
				},
				LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
				Model:        telnyx.String("model"),
			},
			Greeting: telnyx.String("greeting"),
			InsightSettings: telnyx.InsightSettingsParam{
				InsightGroupID: telnyx.String("insight_group_id"),
				Model:          telnyx.String("zai-org/GLM-5.3-Flash"),
			},
			Instructions: telnyx.String("instructions"),
			Integrations: []telnyx.AssistantIntegrationParam{{
				IntegrationID: "integration_id",
				AllowedList:   []string{"string"},
			}},
			InterruptionSettings: telnyx.InferenceEmbeddingInterruptionSettingsParam{
				DisableGreetingInterruption:  telnyx.Bool(true),
				Enable:                       telnyx.Bool(true),
				InterruptPredictionThreshold: telnyx.Float(0),
				StartSpeakingPlan: telnyx.StartSpeakingPlanParam{
					TranscriptionEndpointingPlan: telnyx.TranscriptionEndpointingPlanParam{
						OnNoPunctuationSeconds: telnyx.Float(0),
						OnNumberSeconds:        telnyx.Float(0),
						OnPunctuationSeconds:   telnyx.Float(0),
					},
					WaitSeconds: telnyx.Float(0),
				},
			},
			LlmAPIKeyRef: telnyx.String("llm_api_key_ref"),
			McpServers: []telnyx.AssistantMcpServerParam{{
				ID:           "id",
				AllowedTools: []string{"string"},
			}},
			MessagingSettings: telnyx.MessagingSettingsParam{
				ConversationInactivityMinutes: telnyx.Int(1),
				DefaultMessagingProfileID:     telnyx.String("default_messaging_profile_id"),
				DeliveryStatusWebhookURL:      telnyx.String("delivery_status_webhook_url"),
			},
			Model: telnyx.String("model"),
			Name:  telnyx.String("name"),
			ObservabilitySettings: telnyx.ObservabilityReqParam{
				Host:          telnyx.String("host"),
				PromptLabel:   telnyx.String("prompt_label"),
				PromptName:    telnyx.String("prompt_name"),
				PromptSync:    telnyx.PromptSyncStatusEnabled,
				PromptVersion: telnyx.Int(1),
				PublicKeyRef:  telnyx.String("public_key_ref"),
				SecretKeyRef:  telnyx.String("secret_key_ref"),
				Status:        telnyx.ObservabilityStatusEnabled,
			},
			PostConversationSettings: telnyx.PostConversationSettingsReqParam{
				Enabled: telnyx.Bool(true),
			},
			PrivacySettings: telnyx.PrivacySettingsParam{
				DataRetention:         telnyx.Bool(true),
				InTransitDataLocality: telnyx.Bool(true),
				PiiRedaction:          telnyx.PrivacySettingsPiiRedactionDisabled,
			},
			PromoteToMain: telnyx.Bool(true),
			Tags:          []string{"string"},
			TelephonySettings: telnyx.TelephonySettingsParam{
				ConversationEndedFullHistory: telnyx.Bool(true),
				DefaultTexmlAppID:            telnyx.String("default_texml_app_id"),
				DisableDtmf:                  telnyx.Bool(true),
				FallbackDestination:          telnyx.String("fallback_destination"),
				GreetingDelayMs:              telnyx.Int(0),
				NoiseSuppression:             telnyx.TelephonySettingsNoiseSuppressionAicoustics,
				NoiseSuppressionConfig: telnyx.TelephonySettingsNoiseSuppressionConfigParam{
					AttenuationLimit: telnyx.Int(0),
					EnhancementLevel: telnyx.Float(0),
					Family:           "quail",
					Mode:             "advanced",
					Size:             "vf",
				},
				RecordingSettings: telnyx.TelephonySettingsRecordingSettingsParam{
					Channels:              "single",
					Enabled:               telnyx.Bool(true),
					Format:                "wav",
					Redaction:             []string{"pci", "pii"},
					StopOnConversationEnd: telnyx.Bool(true),
				},
				SendConversationMessageEvents:   telnyx.Bool(true),
				SendMessageHistoryUpdates:       telnyx.Bool(true),
				SupportsUnauthenticatedWebCalls: telnyx.Bool(true),
				TimeLimitSecs:                   telnyx.Int(30),
				UserIdleReplySecs:               telnyx.Int(0),
				UserIdleTimeoutSecs:             telnyx.Int(10),
				VoicemailDetection: telnyx.TelephonySettingsVoicemailDetectionParam{
					OnVoicemailDetected: telnyx.TelephonySettingsVoicemailDetectionOnVoicemailDetectedParam{
						Action: "stop_assistant",
						VoicemailMessage: telnyx.TelephonySettingsVoicemailDetectionOnVoicemailDetectedVoicemailMessageParam{
							Message: telnyx.String("message"),
							Prompt:  telnyx.String("prompt"),
							Type:    "prompt",
						},
					},
				},
			},
			ToolIDs: []string{"string"},
			Tools: []telnyx.AssistantToolUnionParam{{
				OfFunction: &telnyx.AssistantToolFunctionParam{
					Function: telnyx.FunctionDefinitionParam{
						Name:        "name",
						Description: telnyx.String("description"),
						Parameters: map[string]any{
							"foo": "bar",
						},
					},
				},
			}},
			Transcription: telnyx.TranscriptionSettingsParam{
				APIKeyRef: telnyx.String("api_key_ref"),
				Challenger: telnyx.TranscriptionChallengerParam{
					Model:    telnyx.TranscriptionChallengerModelDeepgramNova3,
					Language: telnyx.String("en"),
					Rule:     telnyx.TranscriptionChallengerRuleBestTurn,
					Settings: telnyx.TranscriptionSettingsConfigParam{
						Context:                      telnyx.String("context"),
						EagerEotThreshold:            telnyx.Float(0.3),
						EnableEndpointDetection:      telnyx.Bool(true),
						EndOfTurnConfidenceThreshold: telnyx.Float(0),
						EotThreshold:                 telnyx.Float(0.5),
						EotTimeoutMs:                 telnyx.Int(500),
						InterimResults:               telnyx.Bool(true),
						Keyterm:                      telnyx.String("keyterm"),
						LanguageHints:                []string{"string"},
						MaxEndpointDelayMs:           telnyx.Int(500),
						MaxTurnSilence:               telnyx.Int(100),
						MinTurnSilence:               telnyx.Int(100),
						Numerals:                     telnyx.Bool(true),
						Prompt:                       telnyx.String("prompt"),
						RemoveDisfluencies:           telnyx.Bool(true),
						SmartFormat:                  telnyx.Bool(true),
					},
				},
				FallbackModels: []telnyx.TranscriptionFallbackModelParam{{
					Model:    telnyx.TranscriptionFallbackModelModelDeepgramNova3,
					Language: telnyx.String("en"),
					Settings: telnyx.TranscriptionSettingsConfigParam{
						Context:                      telnyx.String("context"),
						EagerEotThreshold:            telnyx.Float(0.3),
						EnableEndpointDetection:      telnyx.Bool(true),
						EndOfTurnConfidenceThreshold: telnyx.Float(0),
						EotThreshold:                 telnyx.Float(0.5),
						EotTimeoutMs:                 telnyx.Int(500),
						InterimResults:               telnyx.Bool(true),
						Keyterm:                      telnyx.String("Telnyx,VoIP,SIP"),
						LanguageHints:                []string{"string"},
						MaxEndpointDelayMs:           telnyx.Int(500),
						MaxTurnSilence:               telnyx.Int(100),
						MinTurnSilence:               telnyx.Int(100),
						Numerals:                     telnyx.Bool(true),
						Prompt:                       telnyx.String("prompt"),
						RemoveDisfluencies:           telnyx.Bool(true),
						SmartFormat:                  telnyx.Bool(true),
					},
				}, {
					Model:    telnyx.TranscriptionFallbackModelModelSonioxSttRtV5,
					Language: telnyx.String("en"),
					Settings: telnyx.TranscriptionSettingsConfigParam{
						Context:                      telnyx.String("Telnyx,VoIP,SIP"),
						EagerEotThreshold:            telnyx.Float(0.3),
						EnableEndpointDetection:      telnyx.Bool(true),
						EndOfTurnConfidenceThreshold: telnyx.Float(0),
						EotThreshold:                 telnyx.Float(0.5),
						EotTimeoutMs:                 telnyx.Int(500),
						InterimResults:               telnyx.Bool(true),
						Keyterm:                      telnyx.String("keyterm"),
						LanguageHints:                []string{"string"},
						MaxEndpointDelayMs:           telnyx.Int(500),
						MaxTurnSilence:               telnyx.Int(100),
						MinTurnSilence:               telnyx.Int(100),
						Numerals:                     telnyx.Bool(true),
						Prompt:                       telnyx.String("prompt"),
						RemoveDisfluencies:           telnyx.Bool(true),
						SmartFormat:                  telnyx.Bool(true),
					},
				}},
				Language: telnyx.String("language"),
				Model:    telnyx.TranscriptionSettingsModelDeepgramFlux,
				Region:   telnyx.String("region"),
				Settings: telnyx.TranscriptionSettingsConfigParam{
					Context:                      telnyx.String("context"),
					EagerEotThreshold:            telnyx.Float(0.3),
					EnableEndpointDetection:      telnyx.Bool(true),
					EndOfTurnConfidenceThreshold: telnyx.Float(0),
					EotThreshold:                 telnyx.Float(0.5),
					EotTimeoutMs:                 telnyx.Int(500),
					InterimResults:               telnyx.Bool(true),
					Keyterm:                      telnyx.String("keyterm"),
					LanguageHints:                []string{"string"},
					MaxEndpointDelayMs:           telnyx.Int(500),
					MaxTurnSilence:               telnyx.Int(100),
					MinTurnSilence:               telnyx.Int(100),
					Numerals:                     telnyx.Bool(true),
					Prompt:                       telnyx.String("prompt"),
					RemoveDisfluencies:           telnyx.Bool(true),
					SmartFormat:                  telnyx.Bool(true),
				},
			},
			VersionName: telnyx.String("version_name"),
			VoiceSettings: telnyx.InferenceEmbeddingVoiceSettingsParam{
				Voice:     "voice",
				APIKeyRef: telnyx.String("api_key_ref"),
				BackgroundAudio: telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioUnionParam{
					OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsBackgroundAudioPredefinedMediaParam{
						Type:   "predefined_media",
						Value:  "silence",
						Volume: telnyx.Float(0.1),
					},
				},
				ExpressiveMode: telnyx.Bool(true),
				Language:       telnyx.String("language"),
				LanguageBoost:  telnyx.InferenceEmbeddingVoiceSettingsLanguageBoostAuto,
				LanguageVoices: []telnyx.InferenceEmbeddingVoiceSettingsLanguageVoiceParam{{
					Language:          "se",
					Voice:             "voice",
					APIKeyRef:         telnyx.String("api_key_ref"),
					ExpressiveMode:    telnyx.Bool(true),
					LanguageBoost:     "auto",
					Region:            "global",
					RepetitionPenalty: telnyx.Float(1),
					SimilarityBoost:   telnyx.Float(0),
					Style:             telnyx.Float(0),
					Temperature:       telnyx.Float(0),
					TopP:              telnyx.Float(1),
					UseSpeakerBoost:   telnyx.Bool(true),
					VoiceSpeed:        telnyx.Float(1),
				}},
				SimilarityBoost: telnyx.Float(0),
				Style:           telnyx.Float(0),
				Temperature:     telnyx.Float(0),
				ToolCallAudio: telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioUnionParam{
					OfPredefinedMedia: &telnyx.InferenceEmbeddingVoiceSettingsToolCallAudioPredefinedMediaParam{
						Type:   "predefined_media",
						Value:  "typing",
						Volume: telnyx.Float(0.5),
					},
				},
				UseSpeakerBoost: telnyx.Bool(true),
				VoiceSpeed:      telnyx.Float(0),
			},
			WebsocketSettings: telnyx.WebsocketSettingsParam{
				AuthRef: telnyx.String("auth_ref"),
				Enabled: telnyx.Bool(true),
				URL:     telnyx.String("url"),
			},
			WidgetSettings: telnyx.WidgetSettingsParam{
				AgentThinkingText: telnyx.String("agent_thinking_text"),
				AudioVisualizerConfig: telnyx.AudioVisualizerConfigParam{
					Color:  telnyx.AudioVisualizerConfigColorVerdant,
					Preset: telnyx.String("preset"),
				},
				DefaultState:         telnyx.WidgetSettingsDefaultStateExpanded,
				GiveFeedbackURL:      telnyx.String("give_feedback_url"),
				LogoIconURL:          telnyx.String("logo_icon_url"),
				Position:             telnyx.WidgetSettingsPositionFixed,
				ReportIssueURL:       telnyx.String("report_issue_url"),
				SpeakToInterruptText: telnyx.String("speak_to_interrupt_text"),
				StartCallText:        telnyx.String("start_call_text"),
				Theme:                telnyx.WidgetSettingsThemeLight,
				ViewHistoryURL:       telnyx.String("view_history_url"),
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

func TestAIAssistantList(t *testing.T) {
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
	_, err := client.AI.Assistants.List(context.TODO())
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAIAssistantDeleteWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Delete(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantDeleteParams{
			HardDelete: telnyx.Bool(true),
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

func TestAIAssistantChatWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Chat(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantChatParams{
			Content:        "Tell me a joke about cats",
			ConversationID: "42b20469-1215-4a9a-8964-c36f66b406f4",
			Name:           telnyx.String("Charlie"),
			Stream:         telnyx.Bool(true),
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

func TestAIAssistantCloneWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Clone(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantCloneParams{
			IdempotencyKey: telnyx.String("8e03978e-40d5-43e8-bc93-6894a57f9326"),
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

func TestAIAssistantGetTexml(t *testing.T) {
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
	_, err := client.AI.Assistants.GetTexml(context.TODO(), "assistant_id")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAIAssistantImportsWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Imports(context.TODO(), telnyx.AIAssistantImportsParams{
		APIKeyRef:      "string",
		Provider:       telnyx.AIAssistantImportsParamsProviderElevenlabs,
		ImportIDs:      []string{"string"},
		IdempotencyKey: telnyx.String("8e03978e-40d5-43e8-bc93-6894a57f9326"),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAIAssistantRestore(t *testing.T) {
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
	_, err := client.AI.Assistants.Restore(context.TODO(), "assistant_id")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAIAssistantSendSMSWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.SendSMS(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantSendSMSParams{
			From: "From",
			To:   "To",
			ConversationMetadata: map[string]telnyx.AIAssistantSendSMSParamsConversationMetadataUnion{
				"foo": {
					OfString: telnyx.String("string"),
				},
			},
			ShouldCreateConversation: telnyx.Bool(false),
			Text:                     telnyx.String("Text"),
			IdempotencyKey:           telnyx.String("8e03978e-40d5-43e8-bc93-6894a57f9326"),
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

func TestAIAssistantWhatsappWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Assistants.Whatsapp(
		context.TODO(),
		"assistant_id",
		telnyx.AIAssistantWhatsappParams{
			Content: "Send the login verification code 482913 to the customer.",
			From:    "+13125550001",
			To:      "+13125550002",
			ConversationMetadata: map[string]telnyx.AIAssistantWhatsappParamsConversationMetadataUnion{
				"order_id": {
					OfString: telnyx.String("A1"),
				},
			},
			IdempotencyKey: telnyx.String("8e03978e-40d5-43e8-bc93-6894a57f9326"),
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
