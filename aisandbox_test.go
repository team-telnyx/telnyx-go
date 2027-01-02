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

func TestAISandboxNewWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.New(context.TODO(), telnyx.AISandboxNewParams{
		GPU: telnyx.GPUSpecParam{
			Count: 8,
			Type:  "B300",
		},
		Image: telnyx.ImageSpecParam{
			Ref: "ghcr.io/acme/trainer:1.4",
		},
		BlockNetwork:  telnyx.Bool(true),
		CidrAllowlist: []string{"string"},
		Command:       []string{"python", "train.py"},
		Env: map[string]string{
			"EPOCHS": "3",
		},
		IdleTimeout:  telnyx.Int(1),
		LogBucket:    telnyx.String("36.9"),
		Name:         telnyx.String("train-run-42"),
		QueueTimeout: telnyx.Int(1800),
		ReadinessProbe: telnyx.ReadinessProbeUnionParam{
			OfTcpPortProbe: &telnyx.ReadinessProbeTcpPortProbeParam{
				TcpPort: 1,
				Exec:    nil,
			},
		},
		Secrets: []string{"_1k__0"},
		Tags: map[string]string{
			"project": "llm-ft",
		},
		Timeout:        telnyx.Int(36000),
		Workdir:        telnyx.String("/app"),
		IdempotencyKey: telnyx.String("x"),
	})
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAISandboxGet(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Get(context.TODO(), "sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e")
	if err != nil {
		var apierr *telnyx.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAISandboxUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Update(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxUpdateParams{
			Tags: map[string]string{
				"project": "llm-ft",
				"stage":   "eval",
			},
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

func TestAISandboxListWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.List(context.TODO(), telnyx.AISandboxListParams{
		Name:       telnyx.String("name"),
		PageNumber: telnyx.Int(1),
		PageSize:   telnyx.Int(1),
		State:      []telnyx.SandboxState{telnyx.SandboxStateQueued},
		Tag: map[string]string{
			"foo": "string",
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

func TestAISandboxGetLogsWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.GetLogs(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxGetLogsParams{
			Follow:      telnyx.Bool(true),
			PageAfter:   telnyx.String("page[after]"),
			PageSize:    telnyx.Int(1),
			Stream:      telnyx.LogStreamStdout,
			LastEventID: telnyx.String("Last-Event-ID"),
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

func TestAISandboxGetMetricsWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.GetMetrics(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxGetMetricsParams{
			From: telnyx.Time(time.Now()),
			To:   telnyx.Time(time.Now()),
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

func TestAISandboxGetWaitWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.GetWait(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxGetWaitParams{
			Timeout: telnyx.Int(0),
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

func TestAISandboxTerminateWithOptionalParams(t *testing.T) {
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
	_, err := client.AI.Sandboxes.Terminate(
		context.TODO(),
		"sb-0192f1c2-7a4b-7c3e-9d1e-2f3a4b5c6d7e",
		telnyx.AISandboxTerminateParams{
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
