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

func TestIamRoleStatementNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Iam.Roles.Statements.New(
		context.TODO(),
		"8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		telnyx.IamRoleStatementNewParams{
			Actions: []string{"phone_numbers.list", "number_order.create", "number.update"},
			Conditions: telnyx.IamRoleStatementConditionsParam{
				IP: []string{"string"},
			},
			Effect: telnyx.IamRoleStatementNewParamsEffectAllow,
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

func TestIamRoleStatementUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Iam.Roles.Statements.Update(
		context.TODO(),
		"f319340f-b0f0-4c3e-a0e5-d5f65bc1bc4a",
		telnyx.IamRoleStatementUpdateParams{
			RoleID:  "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
			Actions: []string{"number.*", "number_order.*", "phone_numbers.list"},
			Effect:  telnyx.IamRoleStatementUpdateParamsEffectAllow,
			Conditions: telnyx.IamRoleStatementConditionsParam{
				IP: []string{"string"},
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

func TestIamRoleStatementListWithOptionalParams(t *testing.T) {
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
	_, err := client.Iam.Roles.Statements.List(
		context.TODO(),
		"8c4a9715-0246-4c6f-9eca-390e13bd8af0",
		telnyx.IamRoleStatementListParams{
			PageNumber: telnyx.Int(1),
			PageSize:   telnyx.Int(1),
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

func TestIamRoleStatementDelete(t *testing.T) {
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
	_, err := client.Iam.Roles.Statements.Delete(
		context.TODO(),
		"a52c8e71-3d94-4f0b-b6e2-9c17d4f8a023",
		telnyx.IamRoleStatementDeleteParams{
			RoleID: "8c4a9715-0246-4c6f-9eca-390e13bd8af0",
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
