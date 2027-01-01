// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package records_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/records"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func TestRecordsUpdate(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.Zone, *poweradmin.Response, error) {
			return &poweradmin.Zone{ID: 1, Name: name}, nil, nil
		},
	}
	mockRecord := &testutil.MockRecordClient{
		UpdateFn: func(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts) (*poweradmin.Record, *poweradmin.Response, error) {
			return &poweradmin.Record{ID: recordID, Name: "www.example.com", Type: "A", Content: "1.2.3.4"}, nil, nil
		},
	}

	fx := testutil.NewFixtureWithAllMocks(t, mockZone, mockRecord, nil, nil, nil)

	err := fx.Run(records.NewUpdateCmd(nil), []string{
		"--zone-name", "example.com",
		"--id", "rec-1",
		"--content", "1.2.3.4",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "www.example.com") {
		t.Errorf("expected output to contain www.example.com, got:\n%s", out)
	}
}

func TestRecordsUpdateJSON(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.Zone, *poweradmin.Response, error) {
			return &poweradmin.Zone{ID: 1, Name: name}, nil, nil
		},
	}
	mockRecord := &testutil.MockRecordClient{
		UpdateFn: func(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts) (*poweradmin.Record, *poweradmin.Response, error) {
			return &poweradmin.Record{ID: recordID, Name: "www.example.com", Type: "A", Content: "1.2.3.4", TTL: 3600}, nil, nil
		},
	}

	fx := testutil.NewFixtureWithAllMocks(t, mockZone, mockRecord, nil, nil, nil)

	err := fx.Run(records.NewUpdateCmd(nil), []string{
		"--zone-name", "example.com",
		"--id", "rec-1",
		"--content", "1.2.3.4",
		"-o", "json",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, `"name": "www.example.com"`) {
		t.Errorf("expected JSON to contain www.example.com, got:\n%s", out)
	}
}

func TestRecordsUpdateMissingFlags(t *testing.T) {
	fx := testutil.NewFixtureWithAllMocks(t, &testutil.MockZoneClient{}, &testutil.MockRecordClient{}, nil, nil, nil)
	err := fx.Run(records.NewUpdateCmd(nil), []string{})
	if err == nil {
		t.Fatal("expected error when no flags provided")
	}
}

func TestRecordsUpdateError(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.Zone, *poweradmin.Response, error) {
			return &poweradmin.Zone{ID: 1, Name: name}, nil, nil
		},
	}
	mockRecord := &testutil.MockRecordClient{
		UpdateFn: func(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts) (*poweradmin.Record, *poweradmin.Response, error) {
			return nil, nil, fmt.Errorf("api error")
		},
	}

	fx := testutil.NewFixtureWithAllMocks(t, mockZone, mockRecord, nil, nil, nil)

	err := fx.Run(records.NewUpdateCmd(nil), []string{
		"--zone-name", "example.com",
		"--id", "rec-1",
		"--content", "1.2.3.4",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRecordsUpdateByZoneID(t *testing.T) {
	mockRecord := &testutil.MockRecordClient{
		UpdateFn: func(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts) (*poweradmin.Record, *poweradmin.Response, error) {
			if zoneID != 9 {
				t.Errorf("expected zoneID 9, got %d", zoneID)
			}
			return &poweradmin.Record{ID: recordID, Name: "www.example.com", Type: "A", Content: *opts.Content}, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, &testutil.MockZoneClient{}, mockRecord, nil, nil, nil)

	err := fx.Run(records.NewUpdateCmd(nil), []string{
		"--zone-id", "9",
		"--id", "rec-1",
		"--content", "5.6.7.8",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecordsUpdateNilWithoutError(t *testing.T) {
	mockZone := &testutil.MockZoneClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.Zone, *poweradmin.Response, error) {
			return nil, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, mockZone, &testutil.MockRecordClient{}, nil, nil, nil)
	err := fx.Run(records.NewUpdateCmd(nil), []string{
		"--zone-name", "ghost.com",
		"--id", "rec-1",
		"--content", "1.2.3.4",
	})
	if err == nil {
		t.Fatal("expected error for nil zone with nil error, got nil")
	}
}
