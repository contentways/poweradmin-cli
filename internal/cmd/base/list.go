// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package base

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// AddListFlags registers the shared list flags. Pagination is opt-in so existing
// scripts continue to receive the full collection.
func AddListFlags(cmd *cobra.Command, fields ...string) {
	flags := cmd.Flags()
	flags.String("query", "", "Case-insensitive server-side substring search")
	flags.String("sort", "", "Sort by field. One of: "+strings.Join(fields, "|"))
	flags.String("order", "asc", "Sort direction for --sort: asc|desc")
	flags.Int("page", 0, "Return one page, numbered from 1 (omit both paging flags for all results)")
	flags.Int("per-page", 100, "Return one page with this many items (1-10000)")
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		opts := ListOptions(cmd)
		field, _ := flags.GetString("sort")
		order, _ := flags.GetString("order")
		switch {
		case flags.Changed("query") && strings.TrimSpace(opts.Query) == "":
			return fmt.Errorf("--query must not be empty")
		case field != "" && !slices.Contains(fields, field):
			return fmt.Errorf("invalid --sort field %q (choose %s)", field, strings.Join(fields, ", "))
		case flags.Changed("order") && field == "":
			return fmt.Errorf("--order requires --sort")
		case order != "asc" && order != "desc":
			return fmt.Errorf("--order must be asc or desc")
		case flags.Changed("page") && opts.Page < 1:
			return fmt.Errorf("--page must be positive")
		case flags.Changed("per-page") && (opts.PerPage < 1 || opts.PerPage > 10000):
			return fmt.Errorf("--per-page must be between 1 and 10000")
		}
		return nil
	}
}

// ListOptions converts validated CLI flags to API query options.
func ListOptions(cmd *cobra.Command) poweradmin.ListOptions {
	flags := cmd.Flags()
	var opts poweradmin.ListOptions
	opts.Query, _ = flags.GetString("query")
	if flags.Changed("page") || flags.Changed("per-page") {
		opts.Page, _ = flags.GetInt("page")
		if !flags.Changed("page") {
			opts.Page = 1
		}
		opts.PerPage, _ = flags.GetInt("per-page")
	}
	if field, _ := flags.GetString("sort"); field != "" {
		if field == "prio" {
			field = "priority"
		}
		order, _ := flags.GetString("order")
		opts.Sort = field + ":" + order
	}
	return opts
}

// FetchList requests only the selected page, or all matches if pagination
// was omitted. The SDK handles pagination of complete collections.
func FetchList[T any](ctx context.Context, opts poweradmin.ListOptions,
	all func(context.Context, poweradmin.ListOptions) ([]T, error),
	page func(context.Context, poweradmin.ListOptions) ([]T, *poweradmin.Response, error),
) ([]T, error) {
	if opts.Page == 0 {
		return all(ctx, opts)
	}
	items, resp, err := page(ctx, opts)
	if err != nil {
		return nil, err
	}
	if err := CheckedPage(opts, resp, len(items)); err != nil {
		return nil, err
	}
	return items, nil
}

// CheckedPage rejects servers that silently ignore or change pagination.
func CheckedPage(opts poweradmin.ListOptions, resp *poweradmin.Response, count int) error {
	if resp == nil || resp.Meta.Pagination == nil {
		return fmt.Errorf("server did not confirm pagination, retry without --page and --per-page")
	}
	p := resp.Meta.Pagination
	if opts.Page <= 0 || opts.PerPage <= 0 || p.Page != opts.Page || p.PerPage != opts.PerPage || p.Total < 0 ||
		(p.LastPage != 1+(max(1, p.Total)-1)/p.PerPage && (p.Total != 0 || p.LastPage != 0)) ||
		count != pageSize(opts, p.Total) {
		return fmt.Errorf("server returned inconsistent pagination for page %d", opts.Page)
	}
	return nil
}

// LocalPage applies pagination after a filter that has no API equivalent.
// Check the bounds before multiplying to avoid overflow on large page numbers.
func LocalPage[T any](items []T, opts poweradmin.ListOptions) []T {
	if opts.Page == 0 {
		return items
	}
	size := pageSize(opts, len(items))
	if size == 0 {
		return items[:0]
	}
	start := (opts.Page - 1) * opts.PerPage
	return items[start : start+size]
}

func pageSize(opts poweradmin.ListOptions, total int) int {
	if total == 0 || opts.Page <= 0 || opts.PerPage <= 0 || opts.Page-1 > (total-1)/opts.PerPage {
		return 0
	}
	return min(total-(opts.Page-1)*opts.PerPage, opts.PerPage)
}

// FilterQuery checks q against the fields searched by the endpoint. A full
// collection can be filtered locally on older servers. Never trim a single
// page in place: its offset and total would refer to the unfiltered data.
func FilterQuery[T any](items []T, opts poweradmin.ListOptions, fields func(T) []string) ([]T, error) {
	q := strings.ToLower(strings.TrimSpace(opts.Query))
	if q == "" {
		return items, nil
	}
	matches := items[:0]
	for _, item := range items {
		if slices.ContainsFunc(fields(item), func(value string) bool { return strings.Contains(strings.ToLower(value), q) }) {
			matches = append(matches, item)
		} else if opts.Page > 0 {
			return nil, fmt.Errorf("%w: server did not honor --query, retry without paging", poweradmin.ErrFilterMismatch)
		}
	}
	return matches, nil
}

// SortList preserves the CLI's lexical ordering for legacy fields even when
// the server uses natural or case-insensitive ordering.
func SortList[T any](items []T, opts poweradmin.ListOptions, compare func(a, b T) int) {
	descending := strings.HasSuffix(opts.Sort, ":desc")
	slices.SortStableFunc(items, func(a, b T) int {
		if descending {
			return compare(b, a)
		}
		return compare(a, b)
	})
}
