// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package records

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/schema"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewListCmd returns a new "records list" command instance.
func NewListCmd(s *state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all records in a zone",
		Long:  `List all DNS records in a zone by name or ID.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s := state.FromContext(cmd.Context())

			zoneName, _ := cmd.Flags().GetString("zone-name")
			zoneIDStr, _ := cmd.Flags().GetString("zone-id")

			if zoneName == "" && zoneIDStr == "" {
				return fmt.Errorf("either --zone-name or --zone-id is required")
			}

			client, err := s.Client()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}

			zoneID, err := base.ResolveZoneID(cmd, client)
			if err != nil {
				return err
			}

			typeFilter, _ := cmd.Flags().GetString("type")
			opts := poweradmin.RecordListOptions{ListOptions: base.ListOptions(cmd), Type: strings.ToUpper(typeFilter)}
			opts.Name, _ = cmd.Flags().GetString("name-filter")
			opts.Content, _ = cmd.Flags().GetString("content-filter")
			opts.Comment, _ = cmd.Flags().GetString("comment-filter")
			sortBy, _ := cmd.Flags().GetString("sort")
			localSort := sortBy == "name" || sortBy == "content"
			requested := opts.ListOptions
			if localSort {
				opts.Page, opts.PerPage = 0, 0
			}
			var records []*poweradmin.RecordWithComment
			if opts.Page == 0 {
				records, err = client.Record.AllWithComments(cmd.Context(), zoneID, opts)
				if errors.Is(err, poweradmin.ErrFilterMismatch) && typeFilter != "" {
					// Before server-side filters, --type was a local filter.
					opts.Type = ""
					records, err = client.Record.AllWithComments(cmd.Context(), zoneID, opts)
				}
			} else {
				var resp *poweradmin.Response
				records, resp, err = client.Record.ListWithComments(cmd.Context(), zoneID, opts)
				if err == nil {
					err = base.CheckedPage(opts.ListOptions, resp, len(records))
				}
			}
			if err != nil {
				return fmt.Errorf("failed to list records: %w", err)
			}

			records, err = base.FilterQuery(records, opts.ListOptions, func(v *poweradmin.RecordWithComment) []string { return []string{v.Name, v.Content} })
			if err != nil {
				return err
			}
			if typeFilter != "" {
				filtered := records[:0]
				for _, r := range records {
					if strings.EqualFold(r.Type, typeFilter) {
						filtered = append(filtered, r)
					}
				}
				records = filtered
			}

			if opts.Page == 0 && sortBy != "" {
				base.SortList(records, requested, func(a, b *poweradmin.RecordWithComment) int {
					switch sortBy {
					case "type":
						return cmp.Compare(a.Type, b.Type)
					case "ttl":
						return cmp.Compare(a.TTL, b.TTL)
					case "prio", "priority":
						return cmp.Compare(a.Priority, b.Priority)
					case "content":
						return cmp.Compare(a.Content, b.Content)
					default:
						return cmp.Compare(a.Name, b.Name)
					}
				})
			}
			if opts.Page == 0 {
				records = base.LocalPage(records, requested)
			}
			outputStr, _ := cmd.Flags().GetString("output")
			outputFmt := output.ParseFormat(outputStr)

			if outputFmt.IsStructured() {
				return base.PrintFormatted(cmd, outputFmt, schema.RecordListWithCommentsFromSDK(records))
			}

			// CONTENT is the last column: tabwriter does not pad the final
			// column, so a long TXT record cannot widen every other row.
			t := base.NewTable(cmd)
			showComments := outputFmt == output.FormatFull && slices.ContainsFunc(records, func(r *poweradmin.RecordWithComment) bool {
				return r.Comment != nil && *r.Comment != ""
			})
			if showComments {
				t.AddHeader("NAME", "TYPE", "TTL", "PRIO", "COMMENT", "CONTENT")
			} else {
				t.AddHeader("NAME", "TYPE", "TTL", "PRIO", "CONTENT")
			}
			for _, r := range records {
				content := r.Content
				if outputFmt == output.FormatTable {
					content = output.Truncate(content, 80)
				}
				prio := ""
				if schema.HasPriority(r.Type) {
					prio = strconv.Itoa(r.Priority)
				}
				name, typ := output.PlainCell(r.Name), output.Cell(r.Type, output.CyanCode())
				ttl, priority := output.PlainCell(strconv.Itoa(r.TTL)), output.PlainCell(prio)
				if showComments {
					t.AddColoredRow(name, typ, ttl, priority, output.PlainCell(displayComment(r.Comment)), output.PlainCell(content))
				} else {
					t.AddColoredRow(name, typ, ttl, priority, output.PlainCell(content))
				}
			}
			t.Flush()
			return nil
		},
	}

	cmd.Flags().String("zone-name", "", "Zone name (e.g. example.com)")
	cmd.Flags().String("zone-id", "", "Zone ID")
	cmd.Flags().String("type", "", "Filter by record type (e.g. A, AAAA, MX, TXT)")
	cmd.Flags().StringP("output", "o", "table", "Output format. One of: table|full|json|yaml")
	cmd.Flags().Bool("no-header", false, "Suppress table header row")
	cmd.RegisterFlagCompletionFunc("zone-name", base.ZoneNameCompletion(s))
	cmd.Flags().String("name-filter", "", "Filter by record name substring")
	cmd.Flags().String("content-filter", "", "Filter by record content substring")
	cmd.Flags().String("comment-filter", "", "Filter by stored record comment substring")
	base.AddListFlags(cmd, "name", "type", "ttl", "prio", "priority", "content")
	return cmd
}
