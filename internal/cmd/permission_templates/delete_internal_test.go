// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package permission_templates

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

func TestDeleteSelectedTemplatesAllSucceed(t *testing.T) {
	var deletedIDs []int
	mock := &testutil.MockPermissionTemplateClient{
		DeleteFn: func(ctx context.Context, id int) (*poweradmin.Response, error) {
			deletedIDs = append(deletedIDs, id)
			return nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	testutil.WithStdin(t, "y\n")

	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(fx.Stdout)

	selected := []*poweradmin.PermissionTemplate{
		{TemplateType: "user", ID: 1, Name: "Editors"},
		{TemplateType: "user", ID: 2, Name: "Viewers"},
	}

	err := deleteSelectedTemplates(cmd, fx.State.MockClient, selected, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deletedIDs) != 2 || deletedIDs[0] != 1 || deletedIDs[1] != 2 {
		t.Errorf("expected both templates deleted in order, got %v", deletedIDs)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "deleted permission template Editors") || !strings.Contains(out, "deleted permission template Viewers") {
		t.Errorf("expected success lines for both templates, got:\n%s", out)
	}
}

func TestDeleteSelectedTemplatesPartialFailure(t *testing.T) {
	mock := &testutil.MockPermissionTemplateClient{
		DeleteFn: func(ctx context.Context, id int) (*poweradmin.Response, error) {
			if id == 2 {
				return nil, fmt.Errorf("permission denied")
			}
			return nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	testutil.WithStdin(t, "y\n")

	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(fx.Stdout)

	selected := []*poweradmin.PermissionTemplate{
		{TemplateType: "user", ID: 1, Name: "Editors"},
		{TemplateType: "user", ID: 2, Name: "Viewers"},
		{TemplateType: "user", ID: 3, Name: "Admins"},
	}

	err := deleteSelectedTemplates(cmd, fx.State.MockClient, selected, false)
	if err == nil {
		t.Fatal("expected error due to partial failure, got nil")
	}
	if !strings.Contains(err.Error(), "1 of 3") {
		t.Errorf("expected error to mention 1 of 3 failures, got: %v", err)
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "deleted permission template Editors") {
		t.Errorf("expected Editors to be deleted despite Viewers failing, got:\n%s", out)
	}
	if !strings.Contains(out, "deleted permission template Admins") {
		t.Errorf("expected Admins to be deleted despite Viewers failing, got:\n%s", out)
	}
	if !strings.Contains(out, "failed to delete permission template Viewers") {
		t.Errorf("expected failure line for Viewers, got:\n%s", out)
	}
}

func TestDeleteSelectedTemplatesEmptySelectionNoOp(t *testing.T) {
	called := false
	mock := &testutil.MockPermissionTemplateClient{
		DeleteFn: func(ctx context.Context, id int) (*poweradmin.Response, error) {
			called = true
			return nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)

	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(fx.Stdout)

	err := deleteSelectedTemplates(cmd, fx.State.MockClient, nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Error("expected Delete to never be called for an empty selection")
	}
	if !strings.Contains(fx.Stdout.String(), "nothing to do") {
		t.Errorf("expected 'nothing to do' message, got:\n%s", fx.Stdout.String())
	}
}

func TestDeleteSelectedTemplatesDeclineAbortsWithoutDeleting(t *testing.T) {
	called := false
	mock := &testutil.MockPermissionTemplateClient{
		DeleteFn: func(ctx context.Context, id int) (*poweradmin.Response, error) {
			called = true
			return nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	testutil.WithStdin(t, "n\n")

	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(fx.Stdout)

	selected := []*poweradmin.PermissionTemplate{{TemplateType: "user", ID: 1, Name: "Editors"}}

	err := deleteSelectedTemplates(cmd, fx.State.MockClient, selected, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Error("expected Delete to never be called after declining confirmation")
	}
}

// TestDeleteSelectedTemplatesDryRunMakesNoAPICalls verifies that dry-run
// mode prints what would be deleted without calling Delete or prompting
// for confirmation at all.
func TestDeleteSelectedTemplatesDryRunMakesNoAPICalls(t *testing.T) {
	called := false
	mock := &testutil.MockPermissionTemplateClient{
		DeleteFn: func(ctx context.Context, id int) (*poweradmin.Response, error) {
			called = true
			return nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	// No stdin provided — dry-run must never reach base.Confirm.

	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(fx.Stdout)

	selected := []*poweradmin.PermissionTemplate{
		{TemplateType: "user", ID: 1, Name: "Editors"},
		{TemplateType: "user", ID: 2, Name: "Viewers"},
	}

	err := deleteSelectedTemplates(cmd, fx.State.MockClient, selected, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Error("expected Delete to never be called in dry-run mode")
	}

	out := fx.Stdout.String()
	if !strings.Contains(out, "Would delete 2 permission template(s)") {
		t.Errorf("expected dry-run summary, got:\n%s", out)
	}
	if !strings.Contains(out, "Editors") || !strings.Contains(out, "Viewers") {
		t.Errorf("expected both template names listed, got:\n%s", out)
	}
	if !strings.Contains(out, "No changes made") {
		t.Errorf("expected 'No changes made' confirmation, got:\n%s", out)
	}
}

func TestRejectDedicatedTemplateMutations(t *testing.T) {
	key := &poweradmin.PermissionTemplate{ID: 9, Name: "key", TemplateType: poweradmin.PermissionTemplateAPIKey}
	mock := &testutil.MockPermissionTemplateClient{
		GetByIDFn: func(context.Context, int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return key, nil, nil
		},
		GetByNameFn: func(context.Context, string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			return key, nil, nil
		},
		CreateFn: func(context.Context, poweradmin.PermissionTemplateOpts) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			t.Fatal("unexpected create")
			return nil, nil, nil
		},
		UpdateFn: func(context.Context, int, poweradmin.PermissionTemplateOpts) (*poweradmin.PermissionTemplate, *poweradmin.Response, error) {
			t.Fatal("unexpected update")
			return nil, nil, nil
		},
		DeleteFn: func(context.Context, int) (*poweradmin.Response, error) {
			t.Fatal("unexpected delete")
			return nil, nil
		},
	}
	fx := testutil.NewFixtureWithAllMocks(t, nil, nil, nil, nil, mock)
	for _, args := range [][]string{
		{"create", "--type", "api_key", "--name", "test"},
		{"update", "--id", "9", "--new-name", "x"},
		{"update", "--id", "1", "--type", "api_key"},
		{"delete", "--id", "9", "--yes"},
		{"delete", "--name", "key", "--yes"},
	} {
		if err := fx.Run(NewPermissionTemplatesCommand(fx.State), args); err == nil || !strings.Contains(err.Error(), "api-keys templates") {
			t.Fatal(args, err)
		}
	}
	cmd := NewDeleteCmd(fx.State)
	cmd.Flags().Set("yes", "true")
	if err := deleteSelectedTemplates(cmd, fx.State.MockClient, []*poweradmin.PermissionTemplate{{ID: 1, Name: "user", TemplateType: "user"}, key}, false); err == nil {
		t.Error("accepted mixed deletion")
	}
}
