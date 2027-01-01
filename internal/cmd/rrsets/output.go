// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package rrsets

import (
	"fmt"
	"strconv"
	"unicode"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

func format(cmd *cobra.Command) output.Format {
	value, _ := cmd.Flags().GetString("output")
	return output.ParseFormat(value)
}

func printWrite(cmd *cobra.Command, action, name, typ string) error {
	if base.IsQuiet(cmd) {
		return nil
	}
	if f := format(cmd); f.IsStructured() {
		return base.PrintFormatted(cmd, f, map[string]any{"action": action, "name": name, "type": typ})
	}
	fmt.Fprintln(cmd.OutOrStdout(), action, name, typ)
	return nil
}

func printSets(cmd *cobra.Command, sets []*poweradmin.RRSet, tag string) error {
	if f := format(cmd); f.IsStructured() {
		rows := make([]map[string]any, 0, len(sets))
		for _, set := range sets {
			records := make([]entry, 0, len(set.Records))
			for _, r := range set.Records {
				records = append(records, entry(r))
			}
			rows = append(rows, map[string]any{"name": set.Name, "type": set.Type, "ttl": set.TTL, "records": records})
		}
		if cmd.Name() == "get" {
			if tag != "" {
				rows[0]["etag"] = tag
			}
			return base.PrintFormatted(cmd, f, rows[0])
		}
		return base.PrintFormatted(cmd, f, map[string]any{"count": len(rows), "rrsets": rows})
	}
	t := base.NewTable(cmd)
	t.AddHeader("NAME", "TYPE", "TTL", "PRIO", "DISABLED", "CONTENT")
	for _, set := range sets {
		for _, r := range set.Records {
			t.AddRow(cell(set.Name), cell(set.Type), strconv.Itoa(set.TTL), strconv.Itoa(r.Priority), strconv.FormatBool(r.Disabled), contentCell(cmd, r.Content))
		}
	}
	t.Flush()
	if tag != "" {
		fmt.Fprintln(cmd.OutOrStdout(), "ETag:", tag)
	}
	return nil
}

func printDiff(cmd *cobra.Command, doc document, diff *poweradmin.RRSetDryRunResult) error {
	result := map[string]any{"dry_run": true, "name": doc.Name, "type": doc.Type}
	t := base.NewTable(cmd)
	t.AddHeader("CHANGE", "TTL", "PRIO", "DISABLED", "CONTENT")
	for _, group := range []struct {
		name    string
		records []poweradmin.RRSetChangeRecord
	}{
		{"added", diff.Added}, {"removed", diff.Removed}, {"unchanged", diff.Unchanged},
	} {
		rows := make([]map[string]any, 0, len(group.records))
		for _, r := range group.records {
			rows = append(rows, map[string]any{"content": r.Content, "ttl": r.TTL, "priority": r.Priority, "disabled": r.Disabled})
			t.AddRow(group.name, strconv.Itoa(r.TTL), strconv.Itoa(r.Priority), strconv.FormatBool(r.Disabled), contentCell(cmd, r.Content))
		}
		result[group.name] = rows
	}
	if f := format(cmd); f.IsStructured() {
		return base.PrintFormatted(cmd, f, result)
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Dry run:", doc.Name, doc.Type)
	t.Flush()
	return nil
}

// Keep control characters out of terminal tables. Structured output is lossless.
func cell(value string) string {
	for _, r := range value {
		if !unicode.IsPrint(r) {
			return strconv.Quote(value)
		}
	}
	return value
}

func contentCell(cmd *cobra.Command, value string) string {
	value = cell(value)
	if format(cmd) == output.FormatTable && len(value) > 80 {
		runes := []rune(value)
		if len(runes) > 80 {
			return string(runes[:77]) + "..."
		}
	}
	return value
}
