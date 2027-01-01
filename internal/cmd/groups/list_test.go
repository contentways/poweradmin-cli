// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package groups_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/groups"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func TestGroupsList(t *testing.T) {
	mockGroup := &testutil.MockGroupClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Group, error) {
			return []*poweradmin.Group{
				{ID: 1, Name: "Administrators", Description: "Full access", MemberCount: 1},
				{ID: 2, Name: "Editors", Description: "Edit access"},
			}, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, mockGroup, nil)
	err := fx.Run(groups.NewListCmd(nil), []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := fx.Stdout.String()
	if !strings.Contains(out, "Administrators") {
		t.Errorf("expected output to contain Administrators, got:\n%s", out)
	}
}

func TestGroupsListJSON(t *testing.T) {
	mockGroup := &testutil.MockGroupClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Group, error) {
			return []*poweradmin.Group{
				{ID: 1, Name: "Administrators"},
			}, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, mockGroup, nil)
	err := fx.Run(groups.NewListCmd(nil), []string{"-o", "json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := fx.Stdout.String()
	if !strings.Contains(out, `"name": "Administrators"`) {
		t.Errorf("expected JSON to contain Administrators, got:\n%s", out)
	}
}

func TestGroupsListError(t *testing.T) {
	mockGroup := &testutil.MockGroupClient{
		AllFn: func(ctx context.Context) ([]*poweradmin.Group, error) {
			return nil, fmt.Errorf("api error")
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, mockGroup, nil)
	err := fx.Run(groups.NewListCmd(nil), []string{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGroupsListPage(t *testing.T) {
	mock := &testutil.MockGroupClient{
		ListWithOptionsFn: func(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Group, *poweradmin.Response, error) {
			if opts != (poweradmin.ListOptions{Query: "admin", Sort: "member_count:desc", Page: 1, PerPage: 2}) {
				t.Fatalf("options %+v", opts)
			}
			resp := &poweradmin.Response{}
			resp.Meta.Pagination = &poweradmin.Pagination{Page: 1, PerPage: 2, Total: 1, LastPage: 1}
			return []*poweradmin.Group{{Name: "Administrators"}}, resp, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, mock, nil)
	err := fx.Run(groups.NewListCmd(nil), []string{"--per-page=2", "--sort=member_count", "--order=desc", "--query=admin"})
	if err != nil || !strings.Contains(fx.Stdout.String(), "Administrators") {
		t.Fatalf("error %v, output %q", err, fx.Stdout.String())
	}
}
