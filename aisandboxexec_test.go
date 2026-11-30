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

func TestAISandboxExecNewWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Execs.New(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxExecNewParams{
			Command: []string{"python", "evaluate.py", "--split", "test"},
			Env: map[string]string{
				"LOG_LEVEL": "info",
			},
			Timeout:        telnyx.Int(3600),
			Workdir:        telnyx.String("/app"),
			IdempotencyKey: telnyx.String("x"),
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

func TestAISandboxExecGetWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Execs.Get(
		context.TODO(),
		"exec-0192f1c9-3e2a-7b1d-8c4f-5a6b7c8d9e0f",
		telnyx.AISandboxExecGetParams{
			SandboxID: "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			Wait:      telnyx.Int(0),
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

func TestAISandboxExecListWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Execs.List(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxExecListParams{
			PageNumber: telnyx.Int(1),
			PageSize:   telnyx.Int(1),
			Status:     []telnyx.ExecStatus{telnyx.ExecStatusStarting},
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

func TestAISandboxExecKillWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Execs.Kill(
		context.TODO(),
		"exec-0192f1c9-3e2a-7b1d-8c4f-5a6b7c8d9e0f",
		telnyx.AISandboxExecKillParams{
			SandboxID:      "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
			Signal:         telnyx.AISandboxExecKillParamsSignalSigterm,
			IdempotencyKey: telnyx.String("x"),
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
