// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/internal/testutil"
	"github.com/team-telnyx/telnyx-go/v4/option"
)

func TestIamExplainWithOptionalParams(t *testing.T) {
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
	_, err := client.Iam.Explain(context.TODO(), telnyx.IamExplainParams{
		Action:        "number_order.create",
		AuthMethod:    telnyx.IamExplainParamsAuthMethodOauth2,
		PrincipalID:   "e6cd1ff6-6e3a-4ff3-88d5-2234142c1df2",
		PrincipalType: telnyx.IamExplainParamsPrincipalTypeServiceAccount,
		IP:            telnyx.String("ip"),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIamGetAccessLogsWithOptionalParams(t *testing.T) {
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
	_, err := client.Iam.GetAccessLogs(context.TODO(), telnyx.IamGetAccessLogsParams{
		EndTime:                telnyx.Time(time.Now()),
		FilterAction:           []string{"string"},
		FilterCredID:           []string{"string"},
		FilterDecisionReason:   []string{"string"},
		FilterDecision:         telnyx.IamGetAccessLogsParamsFilterDecisionAllow,
		FilterRequestID:        []string{"string"},
		FilterRoleID:           []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
		FilterServiceAccountID: []string{"string"},
		FilterUserID:           []string{"string"},
		PageAfter:              telnyx.String("page[after]"),
		PageSize:               telnyx.Int(1),
		StartTime:              telnyx.Time(time.Now()),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestIamSimulate(t *testing.T) {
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
	_, err := client.Iam.Simulate(context.TODO(), telnyx.IamSimulateParams{
		PrincipalID:   "b1d7e2c4-9a3f-4e58-8c61-0f2a7d5e9b13",
		PrincipalType: telnyx.IamSimulateParamsPrincipalTypeUser,
		Requests: []telnyx.IamSimulateParamsRequest{{
			Action:     "number_order.create",
			AuthMethod: "oauth2",
			IP:         telnyx.String("ip"),
		}, {
			Action:     "number.delete",
			AuthMethod: "oauth2",
			IP:         telnyx.String("ip"),
		}},
		WithRoleIDs: []string{"8c4a9715-0246-4c6f-9eca-390e13bd8af0"},
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
