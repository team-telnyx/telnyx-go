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

func TestPhoneNumberGet(t *testing.T) {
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
	_, err := client.PhoneNumbers.Get(context.TODO(), "1293384261075731499")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPhoneNumberUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.PhoneNumbers.Update(
		context.TODO(),
		"1293384261075731499",
		telnyx.PhoneNumberUpdateParams{
			BillingGroupID:      telnyx.String("dc8e4d67-33a0-4cbb-af74-7b58f05bd494"),
			ConnectionID:        telnyx.String("dc8e4d67-33a0-4cbb-af74-7b58f05bd494"),
			CustomerReference:   telnyx.String("customer-reference"),
			DeletionLockEnabled: telnyx.Bool(true),
			ExternalPin:         telnyx.String("1234"),
			HDVoiceEnabled:      telnyx.Bool(true),
			NoiseSuppression:    telnyx.PhoneNumberUpdateParamsNoiseSuppressionInbound,
			Tags:                []string{"tag"},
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

func TestPhoneNumberListWithOptionalParams(t *testing.T) {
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
	_, err := client.PhoneNumbers.List(context.TODO(), telnyx.PhoneNumberListParams{
		Filter: telnyx.PhoneNumberListParamsFilter{
			AllNumbers:     "true",
			BillingGroupID: telnyx.String("62e4bf2e-c278-4282-b524-488d9c9c43b2"),
			BundleID:       telnyx.String("bundle_id"),
			ConnectionID:   telnyx.String("1521916448077776306"),
			CountryISOAlpha2: telnyx.PhoneNumberListParamsFilterCountryISOAlpha2Union{
				OfString: telnyx.String("US"),
			},
			CustomerReference:  telnyx.String("customer_reference"),
			EmergencyAddressID: telnyx.String("9102160989215728032"),
			EmergencyStatus: telnyx.PhoneNumberListParamsFilterEmergencyStatusUnion{
				OfOperators: &telnyx.PhoneNumberListParamsFilterEmergencyStatusOperators{
					Eq: "active",
				},
			},
			HasBundle:                      "true",
			InboundCallInterceptionEnabled: "true",
			InboundInterceptionAppID:       telnyx.String("inbound.interception_app_id"),
			InboundInterceptionAppName:     telnyx.String("inbound.interception_app_name"),
			MobileVoiceEnabled:             "true",
			NoConnectionOrForwardOnly:      "true",
			NumberType: telnyx.PhoneNumberListParamsFilterNumberType{
				Eq: "local",
			},
			OutboundCallInterceptionEnabled: "true",
			OutboundInterceptionAppID:       telnyx.String("outbound.interception_app_id"),
			OutboundInterceptionAppName:     telnyx.String("outbound.interception_app_name"),
			PhoneNumber:                     telnyx.String("phone_number"),
			Source:                          "ported",
			Status:                          "active",
			Tag:                             telnyx.String("tag"),
			TollFree:                        "true",
			VoiceConnectionName: telnyx.PhoneNumberListParamsFilterVoiceConnectionName{
				Contains:   telnyx.String("test"),
				EndsWith:   telnyx.String("test"),
				Eq:         telnyx.String("test"),
				StartsWith: telnyx.String("test"),
			},
			VoiceUsagePaymentMethod: "channel",
			WithoutTags:             "true",
		},
		HandleMessagingProfileError: telnyx.PhoneNumberListParamsHandleMessagingProfileErrorFalse,
		PageNumber:                  telnyx.Int(0),
		PageSize:                    telnyx.Int(0),
		Sort:                        telnyx.PhoneNumberListParamsSortConnectionName,
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPhoneNumberDelete(t *testing.T) {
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
	_, err := client.PhoneNumbers.Delete(context.TODO(), "1293384261075731499")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPhoneNumberSlimListWithOptionalParams(t *testing.T) {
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
	_, err := client.PhoneNumbers.SlimList(context.TODO(), telnyx.PhoneNumberSlimListParams{
		Filter: telnyx.PhoneNumberSlimListParamsFilter{
			AllNumbers:     "true",
			BillingGroupID: telnyx.String("62e4bf2e-c278-4282-b524-488d9c9c43b2"),
			BundleID:       telnyx.String("bundle_id"),
			ConnectionID:   telnyx.String("1521916448077776306"),
			CountryISOAlpha2: telnyx.PhoneNumberSlimListParamsFilterCountryISOAlpha2Union{
				OfString: telnyx.String("US"),
			},
			CustomerReference:  telnyx.String("customer_reference"),
			EmergencyAddressID: telnyx.String("9102160989215728032"),
			EmergencyStatus: telnyx.PhoneNumberSlimListParamsFilterEmergencyStatusUnion{
				OfOperators: &telnyx.PhoneNumberSlimListParamsFilterEmergencyStatusOperators{
					Eq: "active",
				},
			},
			HasBundle:                      "true",
			InboundCallInterceptionEnabled: "true",
			InboundInterceptionAppID:       telnyx.String("inbound.interception_app_id"),
			InboundInterceptionAppName:     telnyx.String("inbound.interception_app_name"),
			MobileVoiceEnabled:             "true",
			NoConnectionOrForwardOnly:      "true",
			NumberType: telnyx.PhoneNumberSlimListParamsFilterNumberType{
				Eq: "local",
			},
			OutboundCallInterceptionEnabled: "true",
			OutboundInterceptionAppID:       telnyx.String("outbound.interception_app_id"),
			OutboundInterceptionAppName:     telnyx.String("outbound.interception_app_name"),
			PhoneNumber:                     telnyx.String("phone_number"),
			Source:                          "ported",
			Status:                          "active",
			Tag:                             telnyx.String("tag"),
			VoiceConnectionName: telnyx.PhoneNumberSlimListParamsFilterVoiceConnectionName{
				Contains:   telnyx.String("test"),
				EndsWith:   telnyx.String("test"),
				Eq:         telnyx.String("test"),
				StartsWith: telnyx.String("test"),
			},
			VoiceUsagePaymentMethod: "channel",
			WithoutTags:             telnyx.String("without_tags"),
		},
		IncludeConnection: telnyx.Bool(true),
		IncludeTags:       telnyx.Bool(true),
		PageNumber:        telnyx.Int(0),
		PageSize:          telnyx.Int(0),
		Sort:              telnyx.PhoneNumberSlimListParamsSortConnectionName,
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
