// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package users

import (
	"cmp"
	"fmt"
	"strconv"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/schema"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewListCmd returns a new "users list" command instance.
func NewListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all users",
		Long:  `List all users in Poweradmin.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s := state.FromContext(cmd.Context())

			client, err := s.Client()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}

			opts := base.ListOptions(cmd)
			activeFilter, _ := cmd.Flags().GetBool("active")
			activeSet := cmd.Flags().Changed("active")
			sortBy, _ := cmd.Flags().GetString("sort")
			localSort := sortBy == "username" || sortBy == "email" || sortBy == "fullname"
			requested := opts
			if localSort || activeSet {
				// Apply local filters and lexical ordering before selecting a page.
				opts.Page, opts.PerPage = 0, 0
			}
			users, err := base.FetchList(cmd.Context(), opts, client.User.AllWithOptions, client.User.ListWithOptions)
			if err != nil {
				return fmt.Errorf("failed to list users: %w", err)
			}

			users, err = base.FilterQuery(users, opts, func(v *poweradmin.User) []string { return []string{v.Username, v.Fullname, v.Email, v.Description} })
			if err != nil {
				return err
			}
			if activeSet {
				filtered := users[:0]
				for _, u := range users {
					if u.Active == activeFilter {
						filtered = append(filtered, u)
					}
				}
				users = filtered
			}

			if opts.Page == 0 && sortBy != "" {
				base.SortList(users, requested, func(a, b *poweradmin.User) int {
					switch sortBy {
					case "username":
						return cmp.Compare(a.Username, b.Username)
					case "email":
						return cmp.Compare(a.Email, b.Email)
					case "fullname":
						return cmp.Compare(a.Fullname, b.Fullname)
					default:
						return cmp.Compare(a.ID, b.ID)
					}
				})
			}
			if opts.Page == 0 {
				users = base.LocalPage(users, requested)
			}
			outputStr, _ := cmd.Flags().GetString("output")
			outputFmt := output.ParseFormat(outputStr)

			if outputFmt.IsStructured() {
				return base.PrintFormatted(cmd, outputFmt, schema.UserListFromSDK(users))
			}

			t := base.NewTable(cmd)
			t.AddHeader("ID", "USERNAME", "EMAIL", "ACTIVE")
			for _, u := range users {
				active := "no"
				activeColor := output.RedCode()
				if u.Active {
					active = "yes"
					activeColor = output.GreenCode()
				}
				t.AddColoredRow(
					output.PlainCell(strconv.Itoa(u.ID)),
					output.PlainCell(u.Username),
					output.PlainCell(u.Email),
					output.Cell(active, activeColor),
				)
			}
			t.Flush()
			return nil
		},
	}

	cmd.Flags().Bool("active", false, "Filter by active status (--active or --active=false)")
	cmd.Flags().StringP("output", "o", "table", "Output format. One of: table|json|yaml")
	cmd.Flags().Bool("no-header", false, "Suppress table header row")
	base.AddListFlags(cmd, "id", "username", "email", "fullname")
	return cmd
}
