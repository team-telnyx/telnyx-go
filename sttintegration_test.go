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

func TestSttIntegrationNewWithOptionalParams(t *testing.T) {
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
	_, err := client.SttIntegrations.New(context.TODO(), telnyx.SttIntegrationNewParams{
		Models: []telnyx.CommunitySttEngineModelParam{{
			Name:               "v1",
			SupportedLanguages: []string{"en"},
		}},
		Name:                   "my-transcription-engine",
		WebsocketURL:           "wss://stt.example.com/stream",
		ConnectTimeoutMs:       telnyx.Int(0),
		ContactEmail:           telnyx.String("contact_email"),
		DataRetentionPolicyURL: telnyx.String("data_retention_policy_url"),
		DefaultModel:           telnyx.String("v2"),
		DocumentationURL:       telnyx.String("https://stt.example.com/docs"),
		FallbackEngine:         telnyx.String("fallback_engine"),
		SupportedEncodings:     []string{"linear16", "linear32"},
		SupportedSampleRates:   []int64{8000, 16000},
		Visibility:             telnyx.CommunitySttEngineVisibilityPrivate,
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSttIntegrationGet(t *testing.T) {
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
	_, err := client.SttIntegrations.Get(context.TODO(), "id")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSttIntegrationUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.SttIntegrations.Update(
		context.TODO(),
		"id",
		telnyx.SttIntegrationUpdateParams{
			UpdateCommunitySttEngineRequest: telnyx.UpdateCommunitySttEngineRequestParam{
				ConnectTimeoutMs:       telnyx.Int(0),
				ContactEmail:           telnyx.String("stt-oncall@example.com"),
				DataRetentionPolicyURL: telnyx.String("data_retention_policy_url"),
				DefaultModel:           telnyx.String("v2"),
				DocumentationURL:       telnyx.String("https://example.com"),
				FallbackEngine:         telnyx.String("fallback_engine"),
				Models: []telnyx.CommunitySttEngineModelParam{{
					Name:               "v1",
					SupportedLanguages: []string{"en"},
				}, {
					Name:               "v2",
					SupportedLanguages: []string{"en", "es"},
				}},
				Name:                 telnyx.String("name"),
				SupportedEncodings:   []string{},
				SupportedSampleRates: []int64{},
				Visibility:           telnyx.CommunitySttEngineVisibilityPrivate,
				WebsocketURL:         telnyx.String("wss://stt.example.com/stream"),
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

func TestSttIntegrationListWithOptionalParams(t *testing.T) {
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
	_, err := client.SttIntegrations.List(context.TODO(), telnyx.SttIntegrationListParams{
		Page: telnyx.SttIntegrationListParamsPage{
			Number: telnyx.Int(1),
			Size:   telnyx.Int(20),
		},
		Status:     telnyx.CommunitySttEngineStatusDraft,
		Visibility: telnyx.CommunitySttEngineVisibilityPrivate,
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSttIntegrationDelete(t *testing.T) {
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
	err := client.SttIntegrations.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSttIntegrationDisable(t *testing.T) {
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
	_, err := client.SttIntegrations.Disable(context.TODO(), "id")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSttIntegrationEnable(t *testing.T) {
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
	_, err := client.SttIntegrations.Enable(context.TODO(), "id")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSttIntegrationReplaceWithOptionalParams(t *testing.T) {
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
	_, err := client.SttIntegrations.Replace(
		context.TODO(),
		"id",
		telnyx.SttIntegrationReplaceParams{
			UpdateCommunitySttEngineRequest: telnyx.UpdateCommunitySttEngineRequestParam{
				ConnectTimeoutMs:       telnyx.Int(0),
				ContactEmail:           telnyx.String("stt-oncall@example.com"),
				DataRetentionPolicyURL: telnyx.String("data_retention_policy_url"),
				DefaultModel:           telnyx.String("v2"),
				DocumentationURL:       telnyx.String("https://example.com"),
				FallbackEngine:         telnyx.String("fallback_engine"),
				Models: []telnyx.CommunitySttEngineModelParam{{
					Name:               "v1",
					SupportedLanguages: []string{"en"},
				}, {
					Name:               "v2",
					SupportedLanguages: []string{"en", "es"},
				}},
				Name:                 telnyx.String("name"),
				SupportedEncodings:   []string{},
				SupportedSampleRates: []int64{},
				Visibility:           telnyx.CommunitySttEngineVisibilityPrivate,
				WebsocketURL:         telnyx.String("wss://stt.example.com/stream"),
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

func TestSttIntegrationGetDiscoverableWithOptionalParams(t *testing.T) {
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
	_, err := client.SttIntegrations.GetDiscoverable(context.TODO(), telnyx.SttIntegrationGetDiscoverableParams{
		Page: telnyx.SttIntegrationGetDiscoverableParamsPage{
			Number: telnyx.Int(1),
			Size:   telnyx.Int(20),
		},
		Status:     telnyx.CommunitySttEngineStatusDraft,
		Visibility: telnyx.CommunitySttEngineVisibilityPrivate,
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
