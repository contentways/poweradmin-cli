// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package base_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

func TestListFlagValidation(t *testing.T) {
	for _, args := range [][]string{
		{"--order=desc"}, {"--sort=name", "--order=down"}, {"--sort=unknown"},
		{"--query=  "}, {"--page=0"}, {"--page=-1"}, {"--per-page=0"}, {"--per-page=-1"}, {"--per-page=10001"},
	} {
		cmd := &cobra.Command{SilenceErrors: true, SilenceUsage: true, Run: func(cmd *cobra.Command, args []string) { t.Fatalf("ran command for %v", args) }}
		base.AddListFlags(cmd, "name")
		cmd.SetArgs(args)
		if err := cmd.Execute(); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestCheckedPage(t *testing.T) {
	opts := poweradmin.ListOptions{Page: 2, PerPage: 3}
	for _, meta := range []*poweradmin.Pagination{
		nil,
		{Page: 1, PerPage: 3, Total: 4},
		{Page: 2, PerPage: 1, Total: 2},
		{Page: 2, PerPage: 3, Total: 5, LastPage: 2},
		{Page: 2, PerPage: 3, Total: 4, LastPage: 1},
		{Page: 2, PerPage: 3, Total: -1},
	} {
		resp := &poweradmin.Response{}
		resp.Meta.Pagination = meta
		if err := base.CheckedPage(opts, resp, 1); err == nil {
			t.Errorf("accepted inconsistent pagination %+v", meta)
		}
	}
	if got := base.LocalPage([]int{1, 2, 3}, poweradmin.ListOptions{Page: math.MaxInt, PerPage: 100}); len(got) != 0 {
		t.Errorf("expected empty page, got %v", got)
	}
}

func TestQueryOnLegacyServer(t *testing.T) {
	fields := func(v string) []string { return []string{"unused", v} }
	opts := poweradmin.ListOptions{Query: " TeAm "}
	got, err := base.FilterQuery([]string{"other", "team-a", "TEAM-b"}, opts, fields)
	if err != nil || !slices.Equal(got, []string{"team-a", "TEAM-b"}) {
		t.Fatalf("%v %v", got, err)
	}
	opts.Page = 1
	got, err = base.FilterQuery([]string{"team-a", "other"}, opts, fields)
	if !errors.Is(err, poweradmin.ErrFilterMismatch) || got != nil {
		t.Fatalf("%v %v", got, err)
	}
}
