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

func TestAvailablePhoneNumberListWithOptionalParams(t *testing.T) {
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
	_, err := client.AvailablePhoneNumbers.List(context.TODO(), telnyx.AvailablePhoneNumberListParams{
		Filter: telnyx.AvailablePhoneNumberListParamsFilter{
			AdministrativeArea:      telnyx.String("administrative_area"),
			AgedNumbers:             telnyx.Bool(true),
			BestEffort:              telnyx.Bool(true),
			Consecutive:             telnyx.Int(3),
			CountryCode:             telnyx.String("country_code"),
			ExcludeHeldNumbers:      telnyx.Bool(true),
			ExcludePrevOwnedNumbers: telnyx.Bool(true),
			Features:                []string{"sms"},
			InternationalSMSCapable: telnyx.Bool(true),
			Limit:                   telnyx.Int(0),
			Locality:                telnyx.String("locality"),
			NationalDestinationCode: []string{"string"},
			OnlyReservedNumbers:     telnyx.Bool(true),
			PhoneNumber: telnyx.AvailablePhoneNumberListParamsFilterPhoneNumber{
				Contains:   telnyx.String("contains"),
				EndsWith:   telnyx.String("ends_with"),
				StartsWith: telnyx.String("starts_with"),
			},
			PhoneNumberType: "local",
			Quickship:       telnyx.Bool(true),
			RateCenter:      telnyx.String("rate_center"),
			Reservable:      telnyx.Bool(true),
			TelnyxBundle:    telnyx.Bool(true),
		},
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
