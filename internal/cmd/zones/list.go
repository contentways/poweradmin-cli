// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package zones

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/schema"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewListCmd returns a new "zones list" command instance.
func NewListCmd(s *state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all DNS zones",
		Long:  `List all DNS zones in Poweradmin.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s := state.FromContext(cmd.Context())

			client, err := s.Client()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}

			opts := base.ListOptions(cmd)
			typeFilter, _ := cmd.Flags().GetString("type")
			nameFilter, _ := cmd.Flags().GetString("name-filter")
			if opts.Query == "" {
				// Narrow the server response, but preserve case-sensitive matching locally.
				opts.Query = nameFilter
			}
			sortBy, _ := cmd.Flags().GetString("sort")
			localSort := sortBy == "name"
			requested := opts
			if localSort || typeFilter != "" || nameFilter != "" {
				// Apply local filters and lexical ordering before selecting a page.
				opts.Page, opts.PerPage = 0, 0
			}
			zones, err := base.FetchList(cmd.Context(), opts, client.Zone.AllWithOptions, client.Zone.ListWithOptions)
			if err != nil {
				return fmt.Errorf("failed to list zones: %w", err)
			}

			zones, err = base.FilterQuery(zones, opts, func(v *poweradmin.Zone) []string { return []string{v.Name} })
			if err != nil {
				return err
			}
			if typeFilter != "" || nameFilter != "" {
				filtered := zones[:0]
				for _, z := range zones {
					if typeFilter != "" && !strings.EqualFold(string(z.Type), typeFilter) {
						continue
					}
					if nameFilter != "" && !strings.Contains(z.Name, nameFilter) {
						continue
					}
					filtered = append(filtered, z)
				}
				zones = filtered
			}

			if opts.Page == 0 && sortBy != "" {
				base.SortList(zones, requested, func(a, b *poweradmin.Zone) int {
					switch sortBy {
					case "name":
						return cmp.Compare(a.Name, b.Name)
					case "type":
						return cmp.Compare(a.Type, b.Type)
					default:
						return cmp.Compare(a.ID, b.ID)
					}
				})
			}
			if opts.Page == 0 {
				zones = base.LocalPage(zones, requested)
			}
			outputStr, _ := cmd.Flags().GetString("output")
			outputFmt := output.ParseFormat(outputStr)

			if outputFmt.IsStructured() {
				return base.PrintFormatted(cmd, outputFmt, schema.ZoneListFromSDK(zones))
			}

			t := base.NewTable(cmd)
			t.AddHeader("ID", "NAME", "TYPE")
			for _, z := range zones {
				t.AddColoredRow(
					output.PlainCell(strconv.Itoa(z.ID)),
					output.PlainCell(z.Name),
					output.Cell(string(z.Type), output.CyanCode()),
				)
			}
			t.Flush()
			return nil
		},
	}

	cmd.Flags().StringP("output", "o", "table", "Output format. One of: table|json|yaml|full")
	cmd.Flags().Bool("no-header", false, "Suppress table header row")
	cmd.Flags().String("type", "", "Filter by zone type. One of: NATIVE|MASTER|SLAVE")
	cmd.Flags().String("name-filter", "", "Filter by zone name (substring match)")
	// Register shell completion for --name flag.
	cmd.RegisterFlagCompletionFunc("name", base.ZoneNameCompletion(s))
	base.AddListFlags(cmd, "id", "name", "type")
	return cmd
}
