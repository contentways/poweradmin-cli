// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package zones_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/zones"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func TestZonesList(t *testing.T) {
	// Arrange — set up a mock Zone client that returns two zones.
	mockZone := &testutil.MockZoneClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Zone, error) {
			return []*poweradmin.Zone{
				{ID: 1, Name: "example.com", Type: "NATIVE"},
				{ID: 2, Name: "example.org", Type: "NATIVE"},
			}, nil
		},
	}

	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)

	// Act — run the list command.
	err := fx.Run(zones.NewListCmd(nil), []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Assert — both zone names appear in the output.
	out := fx.Stdout.String()
	if !strings.Contains(out, "example.com") {
		t.Errorf("expected output to contain example.com, got:\n%s", out)
	}
	if !strings.Contains(out, "example.org") {
		t.Errorf("expected output to contain example.org, got:\n%s", out)
	}
}

func TestZonesListJSON(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Zone, error) {
			return []*poweradmin.Zone{
				{ID: 1, Name: "example.com", Type: "NATIVE"},
			}, nil
		},
	}

	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)

	err := fx.Run(zones.NewListCmd(nil), []string{"--output", "json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, `"name": "example.com"`) {
		t.Errorf("expected JSON output to contain example.com, got:\n%s", out)
	}
}

func TestZonesListError(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Zone, error) {
			return nil, fmt.Errorf("api error")
		},
	}
	fx := testutil.NewFixtureWithMocks(t, mockZone, nil)
	err := fx.Run(zones.NewListCmd(nil), []string{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestZonesListFilterByType(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Zone, error) {
			return []*poweradmin.Zone{
				{ID: 1, Name: "example.com", Type: "NATIVE"},
				{ID: 2, Name: "example.org", Type: "MASTER"},
			}, nil
		},
	}

	fx := testutil.NewFixtureWithAllMocks(t, mockZone, nil, nil, nil, nil)

	err := fx.Run(zones.NewListCmd(nil), []string{"--type", "NATIVE"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "example.com") {
		t.Errorf("expected output to contain example.com, got:\n%s", out)
	}
	if strings.Contains(out, "example.org") {
		t.Errorf("expected output to NOT contain example.org, got:\n%s", out)
	}
}

func TestZonesListFilterByName(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Zone, error) {
			return []*poweradmin.Zone{
				{ID: 1, Name: "example.com", Type: "NATIVE"},
				{ID: 2, Name: "contentways.org", Type: "NATIVE"},
			}, nil
		},
	}

	fx := testutil.NewFixtureWithAllMocks(t, mockZone, nil, nil, nil, nil)

	err := fx.Run(zones.NewListCmd(nil), []string{"--name-filter", "contentways"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "contentways.org") {
		t.Errorf("expected output to contain contentways.org, got:\n%s", out)
	}
	if strings.Contains(out, "example.com") {
		t.Errorf("expected output to NOT contain example.com, got:\n%s", out)
	}
}

func TestZonesListLegacyFiltersBeforePaging(t *testing.T) {
	mock := &testutil.MockZoneClient{
		AllWithOptionsFn: func(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Zone, error) {
			if opts != (poweradmin.ListOptions{Query: "example"}) {
				t.Fatalf("options %+v", opts)
			}
			return []*poweradmin.Zone{
				{Name: "Example.com", Type: "NATIVE"},
				{Name: "example.net", Type: "MASTER"},
				{Name: "example.org", Type: "NATIVE"},
				{Name: "example.io", Type: "NATIVE"},
			}, nil
		},
	}
	fx := testutil.NewFixtureWithMocks(t, mock, nil)
	err := fx.Run(zones.NewListCmd(nil), []string{"--type=native", "--name-filter=example", "--page=2", "--per-page=1"})
	if err != nil || !strings.Contains(fx.Stdout.String(), "example.io") || strings.Count(fx.Stdout.String(), "example.") != 1 {
		t.Fatalf("error %v, output %q", err, fx.Stdout.String())
	}
}

func TestZoneSortOrderConsistentAcrossPages(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		first string
	}{
		{nil, "10.test"},
		{[]string{"--order=asc"}, "10.test"},
		{[]string{"--page=1", "--per-page=1"}, "10.test"},
		{[]string{"--order=desc", "--page=1", "--per-page=1"}, "2.test"},
	} {
		mock := &testutil.MockZoneClient{AllWithOptionsFn: func(_ context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Zone, error) {
			if opts.Page != 0 {
				t.Fatal("expected all results before lexical sort")
			}
			return []*poweradmin.Zone{{Name: "2.test"}, {Name: "10.test"}}, nil
		}}
		fx := testutil.NewFixtureWithMocks(t, mock, nil)
		err := fx.Run(zones.NewListCmd(nil), append([]string{"--sort=name", "--no-header"}, tc.args...))
		if err != nil || !strings.Contains(strings.Split(fx.Stdout.String(), "\n")[0], tc.first) {
			t.Fatalf("args %v: %q, %v", tc.args, fx.Stdout, err)
		}
	}
}
