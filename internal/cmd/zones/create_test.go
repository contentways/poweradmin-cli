// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package zones_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/zones"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func TestZonesCreate(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			return 42, nil, nil
		},
	}

	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)

	err := fx.Run(zones.NewCreateCmd(), []string{"example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "example.com") {
		t.Errorf("expected output to contain example.com, got:\n%s", out)
	}
	if !strings.Contains(out, "42") {
		t.Errorf("expected output to contain id 42, got:\n%s", out)
	}
}

func TestZonesCreateJSON(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			return 42, nil, nil
		},
	}

	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)

	err := fx.Run(zones.NewCreateCmd(), []string{"example.com", "--output", "json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, `"name": "example.com"`) {
		t.Errorf("expected JSON to contain example.com, got:\n%s", out)
	}
	if !strings.Contains(out, `"id": 42`) {
		t.Errorf("expected JSON to contain id 42, got:\n%s", out)
	}
}

func TestZonesCreateError(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			return 0, nil, fmt.Errorf("api error")
		},
	}
	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)
	err := fx.Run(zones.NewCreateCmd(), []string{"example.com"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// TestZonesCreateInteractiveSkipsPromptsWhenAllFlagsSet verifies that when
// --interactive is combined with all required values already supplied via
// args/flags (including --nameserver and --ttl, so neither the nameserver
// nor the TTL prompt fires), no huh prompt runs at all — only the final
// confirmation, which is answered via a piped stdin.
func TestZonesCreateInteractiveSkipsPromptsWhenAllFlagsSet(t *testing.T) {
	var createdName string
	var createdType poweradmin.ZoneType
	var createdNS string

	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			createdName = opts.Name
			createdType = opts.Type
			return 42, nil, nil
		},
	}
	mockRecord := &testutil.MockRecordClient{
		CreateFn: func(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error) {
			createdNS = opts.Content
			return "rec-1", nil, nil
		},
	}

	fx := testutil.NewFixtureWithMocks(t, mockZone, mockRecord)
	testutil.WithStdin(t, "y\n")

	err := fx.Run(zones.NewCreateCmd(), []string{
		"example.com",
		"--type", "NATIVE",
		"--nameserver", "ns1.example.com",
		"--ttl", "3600",
		"--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if createdName != "example.com" {
		t.Errorf("expected zone name example.com, got %q", createdName)
	}
	if createdType != poweradmin.ZoneType("NATIVE") {
		t.Errorf("expected zone type NATIVE, got %q", createdType)
	}
	if createdNS != "ns1.example.com" {
		t.Errorf("expected NS record content ns1.example.com, got %q", createdNS)
	}
}

// TestZonesCreateInteractiveDeclineAbortsWithoutCreating verifies that
// declining the final confirmation prevents both the zone and NS record API
// calls entirely. --nameserver and --ttl are set explicitly so the test
// only exercises base.Confirm, never a huh prompt.
func TestZonesCreateInteractiveDeclineAbortsWithoutCreating(t *testing.T) {
	zoneCreated := false
	recordCreated := false

	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			zoneCreated = true
			return 42, nil, nil
		},
	}
	mockRecord := &testutil.MockRecordClient{
		CreateFn: func(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error) {
			recordCreated = true
			return "rec-1", nil, nil
		},
	}

	fx := testutil.NewFixtureWithMocks(t, mockZone, mockRecord)
	testutil.WithStdin(t, "n\n")

	err := fx.Run(zones.NewCreateCmd(), []string{
		"example.com",
		"--type", "NATIVE",
		"--nameserver", "ns1.example.com",
		"--ttl", "3600",
		"--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if zoneCreated {
		t.Error("expected zone NOT to be created after declining confirmation")
	}
	if recordCreated {
		t.Error("expected NS record NOT to be created after declining confirmation")
	}
}

// TestZonesCreateInteractiveFullFlow drives every prompt in
// "zones create --interactive" via huh's accessible mode: name, type,
// nameservers, ttl, then the final confirmation.
func TestZonesCreateInteractiveFullFlow(t *testing.T) {
	testutil.WithAccessiblePrompts(t)

	var createdName string
	var createdType poweradmin.ZoneType
	var createdNS string
	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			createdName = opts.Name
			createdType = opts.Type
			return 42, nil, nil
		},
	}
	mockRecord := &testutil.MockRecordClient{
		CreateFn: func(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error) {
			createdNS = opts.Content
			return "rec-1", nil, nil
		},
	}
	fx := testutil.NewFixtureWithMocks(t, mockZone, mockRecord)

	// name, type (1 = NATIVE), nameservers, ttl, then the final confirmation.
	testutil.WithDelayedStdin(t, "example.com\n", "1\n", "ns1.example.com\n", "3600\n", "y\n")

	err := fx.Run(zones.NewCreateCmd(), []string{"--interactive"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if createdName != "example.com" {
		t.Errorf("expected name example.com, got %q", createdName)
	}
	if createdType != poweradmin.ZoneType("NATIVE") {
		t.Errorf("expected type NATIVE, got %q", createdType)
	}
	if createdNS != "ns1.example.com" {
		t.Errorf("expected NS content ns1.example.com, got %q", createdNS)
	}
}

// TestZonesCreateInteractiveNoNameserversSkipsTTLPrompt verifies that
// leaving the nameservers prompt empty skips the TTL prompt entirely
// (TTL is only asked when at least one nameserver is set), then proceeds
// straight to the confirmation.
func TestZonesCreateInteractiveNoNameserversSkipsTTLPrompt(t *testing.T) {
	testutil.WithAccessiblePrompts(t)

	var createdName string
	mockZone := &testutil.MockZoneClient{
		CreateFn: func(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			createdName = opts.Name
			return 42, nil, nil
		},
	}
	fx := testutil.NewFixtureWithMocks(t, mockZone, &testutil.MockRecordClient{})

	// name, type (1 = NATIVE), empty nameservers, then straight to confirmation.
	testutil.WithDelayedStdin(t, "example.com\n", "1\n", "\n", "y\n")

	err := fx.Run(zones.NewCreateCmd(), []string{"--interactive"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if createdName != "example.com" {
		t.Errorf("expected name example.com, got %q", createdName)
	}
}

func TestZonesCreateSigningAndShadowedRecords(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		CreateWithResultFn: func(_ context.Context, opts poweradmin.ZoneCreateOpts) (*poweradmin.ZoneCreateResult, *poweradmin.Response, error) {
			if !opts.EnableDNSSEC || opts.TemplateID != 7 || opts.Name != "sub.example.com" {
				t.Fatalf("unexpected options: %+v", opts)
			}
			return &poweradmin.ZoneCreateResult{
				ZoneID: 42, DNSSEC: new(poweradmin.ZoneSigningInvalidZone),
				ShadowedRecords: &poweradmin.ShadowedRecords{
					ParentZone: "example.com",
					Records:    []poweradmin.ShadowedRecord{{Name: "www.sub.example.com", Type: "A"}},
				},
			}, nil, nil
		},
	}
	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)
	if err := fx.Run(zones.NewCreateCmd(), []string{"sub.example.com", "--enable-dnssec", "--template-id", "7", "-o", "json"}); err != nil {
		t.Fatal(err)
	}
	var result struct {
		ID     int
		DNSSEC string
		Hidden struct {
			Parent  string `json:"parent_zone"`
			Records []struct{ Name, Type string }
		} `json:"shadowed_records"`
	}
	if err := json.Unmarshal(fx.Stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.ID != 42 || result.DNSSEC != "invalid_zone" || result.Hidden.Parent != "example.com" || len(result.Hidden.Records) != 1 ||
		result.Hidden.Records[0].Name != "www.sub.example.com" || result.Hidden.Records[0].Type != "A" {
		t.Errorf("unexpected output: %s", fx.Stdout)
	}
	for _, want := range []string{"invalid_zone", "www.sub.example.com"} {
		if !strings.Contains(fx.Stderr.String(), want) {
			t.Errorf("missing warning for %q: %s", want, fx.Stderr)
		}
	}
}

func TestZonesCreateSigningOutput(t *testing.T) {
	for _, tt := range []struct {
		name            string
		outcome         *poweradmin.ZoneSigningOutcome
		args            []string
		stdout, warning string
	}{
		{"signed", new(poweradmin.ZoneSigningSigned), nil, "created zone example.com (id 42)\nDNSSEC: signed\n", ""},
		{"signed quiet", new(poweradmin.ZoneSigningSigned), []string{"-q"}, "42\n", ""},
		{"unconfirmed quiet", nil, []string{"-q"}, "42\n", "did not report"},
		{"unknown outcome", new(poweradmin.ZoneSigningOutcome("pending")), []string{"-q"}, "42\n", "pending"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fx := testutil.NewFixtureWithMocks(t, &testutil.MockZoneClient{
				CreateWithResultFn: func(_ context.Context, _ poweradmin.ZoneCreateOpts) (*poweradmin.ZoneCreateResult, *poweradmin.Response, error) {
					return &poweradmin.ZoneCreateResult{ZoneID: 42, DNSSEC: tt.outcome}, nil, nil
				},
			}, nil)
			if err := fx.Run(zones.NewCreateCmd(), append([]string{"example.com", "--enable-dnssec"}, tt.args...)); err != nil {
				t.Fatal(err)
			}
			if fx.Stdout.String() != tt.stdout || !strings.Contains(fx.Stderr.String(), tt.warning) || tt.warning == "" && fx.Stderr.Len() != 0 {
				t.Errorf("stdout %q, stderr %q", fx.Stdout, fx.Stderr)
			}
		})
	}
}

func TestZonesCreateInvalidTemplate(t *testing.T) {
	fx := testutil.NewFixtureWithMocks(t, nil, nil)
	if err := fx.Run(zones.NewCreateCmd(), []string{"example.com", "--template-id=0"}); err == nil || !strings.Contains(err.Error(), "--template-id") {
		t.Fatalf("expected template validation error, got %v", err)
	}
}

func TestZonesCreatePartialFailure(t *testing.T) {
	cause := errors.New("record rejected")
	calls := 0
	fx := testutil.NewFixtureWithMocks(t, &testutil.MockZoneClient{
		CreateFn: func(context.Context, poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error) {
			return 42, nil, nil
		},
	}, &testutil.MockRecordClient{
		CreateFn: func(_ context.Context, _ int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error) {
			calls++
			if opts.Content == "ns2.example.com" {
				return "", nil, cause
			}
			return "rec-1", nil, nil
		},
	})
	err := fx.Run(zones.NewCreateCmd(), []string{"example.com", "--nameserver", "ns1.example.com,ns2.example.com,ns3.example.com"})
	if calls != 2 || !errors.Is(err, cause) || !strings.Contains(err.Error(), "created zone example.com (id 42) and 1 of 3 NS records") || !strings.Contains(err.Error(), "ns2.example.com") {
		t.Fatalf("unexpected partial failure: %v (%d calls)", err, calls)
	}
}

func TestZonesCreateAmbiguousResult(t *testing.T) {
	fx := testutil.NewFixtureWithMocks(t, &testutil.MockZoneClient{
		CreateWithResultFn: func(context.Context, poweradmin.ZoneCreateOpts) (*poweradmin.ZoneCreateResult, *poweradmin.Response, error) {
			return nil, &poweradmin.Response{Response: &http.Response{StatusCode: http.StatusCreated}}, errors.New("malformed result")
		},
	}, nil)
	err := fx.Run(zones.NewCreateCmd(), []string{"example.com", "--nameserver", "ns.example.com"})
	if err == nil || !strings.Contains(err.Error(), "before retrying") {
		t.Fatalf("expected ambiguous response error, got %v", err)
	}
}
