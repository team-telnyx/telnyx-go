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

func TestMessagingProfileNewWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.New(context.TODO(), telnyx.MessagingProfileNewParams{
		Name:                    "My name",
		WhitelistedDestinations: []string{"US"},
		AIAssistantID:           telnyx.String("ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000"),
		AlphaSender:             telnyx.String("sqF"),
		DailySpendLimit:         telnyx.String("269125115713"),
		DailySpendLimitEnabled:  telnyx.Bool(true),
		Enabled:                 telnyx.Bool(true),
		Features: telnyx.MessagingProfileFeaturesParam{
			AIOptOutDetectionEnabled: telnyx.Bool(true),
			AutoChunkLongMessages:    telnyx.Bool(true),
		},
		HealthWebhookURL: telnyx.String("health_webhook_url"),
		Mm7Metadata: telnyx.Mm7MetadataParam{
			Mm7FailoverWebhookURL: telnyx.String("https://backup.example.com/hooks"),
			Mm7WebhookURL:         telnyx.String("https://www.example.com/hooks"),
		},
		MmsFallBackToSMS: telnyx.Bool(true),
		MmsTranscoding:   telnyx.Bool(true),
		MobileOnly:       telnyx.Bool(true),
		NumberPoolSettings: telnyx.NumberPoolSettingsParam{
			LongCodeWeight: 1,
			SkipUnhealthy:  true,
			TollFreeWeight: 10,
			Geomatch:       telnyx.Bool(false),
			StickySender:   telnyx.Bool(false),
		},
		RedactionEnabled: telnyx.Bool(true),
		RedactionLevel:   telnyx.Int(0),
		ResourceGroupID:  telnyx.String("resource_group_id"),
		SmartEncoding:    telnyx.Bool(true),
		URLShortenerSettings: telnyx.URLShortenerSettingsParam{
			Domain:                    "example.ex",
			Prefix:                    telnyx.String(""),
			PreventAdditionalSegments: telnyx.Bool(true),
			ReplaceBlacklistOnly:      telnyx.Bool(true),
			SendWebhooks:              telnyx.Bool(false),
		},
		WebhookAPIVersion:  telnyx.MessagingProfileNewParamsWebhookAPIVersionV2,
		WebhookFailoverURL: telnyx.String("https://backup.example.com/hooks"),
		WebhookURL:         telnyx.String("https://www.example.com/hooks"),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestMessagingProfileGet(t *testing.T) {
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
	_, err := client.MessagingProfiles.Get(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestMessagingProfileUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		telnyx.MessagingProfileUpdateParams{
			AIAssistantID:          telnyx.String("ai_assistant-a80a9d4a-728c-4593-852c-2e93ad890000"),
			AlphaSender:            telnyx.String("sqF"),
			DailySpendLimit:        telnyx.String("269125115713"),
			DailySpendLimitEnabled: telnyx.Bool(true),
			Enabled:                telnyx.Bool(true),
			Features: telnyx.MessagingProfileFeaturesParam{
				AIOptOutDetectionEnabled: telnyx.Bool(true),
				AutoChunkLongMessages:    telnyx.Bool(true),
			},
			Mm7Metadata: telnyx.Mm7MetadataParam{
				Mm7FailoverWebhookURL: telnyx.String("https://backup.example.com/hooks"),
				Mm7WebhookURL:         telnyx.String("https://www.example.com/hooks"),
			},
			MmsFallBackToSMS: telnyx.Bool(true),
			MmsTranscoding:   telnyx.Bool(true),
			MobileOnly:       telnyx.Bool(true),
			Name:             telnyx.String("Updated Profile for Messages"),
			NumberPoolSettings: telnyx.NumberPoolSettingsParam{
				LongCodeWeight: 2,
				SkipUnhealthy:  false,
				TollFreeWeight: 10,
				Geomatch:       telnyx.Bool(false),
				StickySender:   telnyx.Bool(true),
			},
			RedactionEnabled: telnyx.Bool(true),
			RedactionLevel:   telnyx.Int(0),
			SmartEncoding:    telnyx.Bool(true),
			URLShortenerSettings: telnyx.URLShortenerSettingsParam{
				Domain:                    "example.ex",
				Prefix:                    telnyx.String("cmpny"),
				PreventAdditionalSegments: telnyx.Bool(true),
				ReplaceBlacklistOnly:      telnyx.Bool(true),
				SendWebhooks:              telnyx.Bool(false),
			},
			V1Secret:                telnyx.String("rP1VamejkU2v0qIUxntqLW2c"),
			WebhookAPIVersion:       telnyx.MessagingProfileUpdateParamsWebhookAPIVersionV2,
			WebhookFailoverURL:      telnyx.String("https://backup.example.com/hooks"),
			WebhookURL:              telnyx.String("https://www.example.com/hooks"),
			WhitelistedDestinations: []string{"US"},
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

func TestMessagingProfileListWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.List(context.TODO(), telnyx.MessagingProfileListParams{
		Filter: telnyx.MessagingProfileListParamsFilter{
			Name: telnyx.String("name"),
		},
		FilterNameContains: telnyx.String("filter[name][contains]"),
		FilterNameEq:       telnyx.String("filter[name][eq]"),
		PageNumber:         telnyx.Int(0),
		PageSize:           telnyx.Int(0),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestMessagingProfileDelete(t *testing.T) {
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
	_, err := client.MessagingProfiles.Delete(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestMessagingProfileListAlphanumericSenderIDsWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.ListAlphanumericSenderIDs(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		telnyx.MessagingProfileListAlphanumericSenderIDsParams{
			PageNumber: telnyx.Int(0),
			PageSize:   telnyx.Int(0),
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

func TestMessagingProfileListPhoneNumbersWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.ListPhoneNumbers(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		telnyx.MessagingProfileListPhoneNumbersParams{
			PageNumber: telnyx.Int(0),
			PageSize:   telnyx.Int(0),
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

func TestMessagingProfileListShortCodesWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.ListShortCodes(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		telnyx.MessagingProfileListShortCodesParams{
			PageNumber: telnyx.Int(0),
			PageSize:   telnyx.Int(0),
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

func TestMessagingProfileGetMetricsWithOptionalParams(t *testing.T) {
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
	_, err := client.MessagingProfiles.GetMetrics(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		telnyx.MessagingProfileGetMetricsParams{
			TimeFrame: telnyx.MessagingMetricsTimeFrameTimeFrame1H,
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
