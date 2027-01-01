// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package permission_templates_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/permission_templates"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func TestPermissionTemplatesGet(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return &poweradmin.PermissionTemplate{ID: 1, Name: name, Descr: "Full rights", TemplateType: "user"}, nil, nil
		},
		GetByIDFn: func(ctx context.Context, id int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return &poweradmin.PermissionTemplate{ID: id, Name: "Administrator", Descr: "Full rights", TemplateType: "user"}, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--name", "Administrator"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(fx.Stdout.String(), "Administrator") {
		t.Errorf("expected Administrator in output, got:\n%s", fx.Stdout.String())
	}
}

func TestPermissionTemplatesGetJSON(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return &poweradmin.PermissionTemplate{ID: 1, Name: name, TemplateType: "user"}, nil, nil
		},
		GetByIDFn: func(ctx context.Context, id int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return &poweradmin.PermissionTemplate{ID: id, Name: "Administrator", TemplateType: "user"}, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--name", "Administrator", "-o", "json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(fx.Stdout.String(), "Administrator") {
		t.Errorf("expected JSON output")
	}
}

func TestPermissionTemplatesGetMissingFlags(t *testing.T) {
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, &testutil.MockPermissionTemplateClient{})
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{})
	if err == nil {
		t.Fatal("expected error when no flags provided")
	}
}

func TestPermissionTemplatesGetError(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return nil, nil, fmt.Errorf("api error")
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--name", "Administrator"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestPermissionTemplatesGetByID(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByIDFn: func(ctx context.Context, id int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return &poweradmin.PermissionTemplate{ID: id, Name: "Administrator"}, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--id", "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestPermissionTemplatesGetNilWithoutError covers the --name path: the
// initial GetByName call returns (nil, nil, nil).
func TestPermissionTemplatesGetNilWithoutError(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return nil, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--name", "Ghost"})
	if err == nil {
		t.Fatal("expected error for nil template with nil error, got nil")
	}
}

// TestPermissionTemplatesGetByIDNilWithoutError covers the --id path: the
// direct GetByID call returns (nil, nil, nil).
func TestPermissionTemplatesGetByIDNilWithoutError(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByIDFn: func(ctx context.Context, id int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return nil, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--id", "99"})
	if err == nil {
		t.Fatal("expected error for nil template with nil error, got nil")
	}
}

// TestPermissionTemplatesGetByNameSecondCallNilWithoutError covers the
// --name path's second GetByID call (after successfully resolving the name)
// returning (nil, nil, nil).
func TestPermissionTemplatesGetByNameSecondCallNilWithoutError(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		GetByNameFn: func(ctx context.Context, name string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return &poweradmin.PermissionTemplate{ID: 1, Name: name}, nil, nil
		},
		GetByIDFn: func(ctx context.Context, id int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return nil, nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	err := fx.Run(permission_templates.NewGetCmd(nil), []string{"--name", "Administrator"})
	if err == nil {
		t.Fatal("expected error for nil template with nil error, got nil")
	}
}
