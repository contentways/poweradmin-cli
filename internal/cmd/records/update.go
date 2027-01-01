// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package records

import (
	"fmt"
	"strconv"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/schema"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewUpdateCmd returns a new "records update" command instance.
// A new instance is returned on each call to prevent flag state from leaking
// between successive command executions.
// The zone can be identified by name (--zone-name) or numeric ID (--zone-id).
// The record is identified by its opaque string ID (--id).
// Only flags that are explicitly set are sent to the API — unset flags are omitted.
// Output can be a human-readable confirmation (default) or JSON.
func NewUpdateCmd(s *state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a DNS record",
		Long:  `Update an existing DNS record in a zone.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s := state.FromContext(cmd.Context())

			zoneName, _ := cmd.Flags().GetString("zone-name")
			zoneIDStr, _ := cmd.Flags().GetString("zone-id")
			recordID, _ := cmd.Flags().GetString("id")

			if zoneName == "" && zoneIDStr == "" {
				return fmt.Errorf("either --zone-name or --zone-id is required")
			}
			if recordID == "" {
				return fmt.Errorf("--id is required")
			}

			client, err := s.Client()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}

			// Resolve zone ID — either parse the numeric flag directly,
			// or look up the zone by name to obtain its ID.
			var zoneID int
			if zoneIDStr != "" {
				zoneID, err = strconv.Atoi(zoneIDStr)
				if err != nil {
					return fmt.Errorf("invalid zone-id: %w", err)
				}
			} else {
				zone, _, err := client.Zone.GetByName(cmd.Context(), zoneName)
				if err != nil {
					return fmt.Errorf("failed to resolve zone: %w", err)
				}
				if zone == nil {
					return fmt.Errorf("zone %q not found", zoneName)
				}
				zoneID = zone.ID
			}

			// Build update opts — only include fields that were explicitly set.
			opts := poweradmin.RecordUpdateOpts{}
			if cmd.Flags().Changed("name") {
				name, _ := cmd.Flags().GetString("name")
				opts.Name = &name
			}
			if cmd.Flags().Changed("type") {
				recordType, _ := cmd.Flags().GetString("type")
				opts.Type = &recordType
			}
			if cmd.Flags().Changed("content") {
				content, _ := cmd.Flags().GetString("content")
				opts.Content = &content
			}
			if cmd.Flags().Changed("ttl") {
				ttl, _ := cmd.Flags().GetInt("ttl")
				opts.TTL = &ttl
			}
			if cmd.Flags().Changed("priority") {
				priority, _ := cmd.Flags().GetInt("priority")
				opts.Priority = &priority
			}
			if cmd.Flags().Changed("disabled") {
				disabled, _ := cmd.Flags().GetBool("disabled")
				opts.Disabled = &disabled
			}

			opts.UpdatePTR, _ = cmd.Flags().GetBool("update-ptr")
			if opts.UpdatePTR && opts.Type != nil && !isAddressType(*opts.Type) {
				return fmt.Errorf("--update-ptr requires an A or AAAA record")
			}
			var comment *string
			if cmd.Flags().Changed("comment") {
				value, _ := cmd.Flags().GetString("comment")
				comment = &value
			}

			write := client.Record.UpdateWithComment
			if cmd.Flags().Changed("if-match") {
				tag, _ := cmd.Flags().GetString("if-match")
				write = client.RecordWrites.IfMatch(tag).UpdateWithComment
			}

			record, _, err := write(cmd.Context(), zoneID, recordID, opts, comment)
			if err != nil {
				return fmt.Errorf("failed to update record: %w", base.WriteError(err))
			}

			if comment != nil {
				if !record.CommentPresent && record.Comment == nil && *comment == "" {
					fmt.Fprintln(cmd.ErrOrStderr(), "warning: the server did not confirm record comment removal")
				} else {
					warnCommentMismatch(cmd, *comment, record.Comment)
				}
			}
			if opts.UpdatePTR && !record.PTRUpdated {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning: record updated, but the server did not confirm a PTR update")
			}

			outputStr, _ := cmd.Flags().GetString("output")
			outputFmt := output.ParseFormat(outputStr)

			// Structured output — return the updated record.
			if outputFmt.IsStructured() {
				result := schema.RecordWithCommentFromSDK(record)
				if opts.UpdatePTR {
					result.PTRUpdated = &record.PTRUpdated
				}
				return base.PrintFormatted(cmd, outputFmt, result)
			}

			// Default output — human-readable confirmation.
			fmt.Fprintf(cmd.OutOrStdout(), "updated record %s %s %s (id %s)\n", record.Name, record.Type, record.Content, record.ID)
			if opts.UpdatePTR && record.PTRUpdated {
				fmt.Fprintln(cmd.OutOrStdout(), "updated matching PTR record")
			}
			return nil
		},
	}

	cmd.Flags().String("zone-name", "", "Zone name (e.g. example.com)")
	cmd.Flags().String("zone-id", "", "Zone ID")
	cmd.Flags().String("id", "", "Record ID (required)")
	cmd.Flags().String("name", "", "New record name")
	cmd.Flags().String("type", "", "New record type. One of: A|AAAA|CNAME|MX|TXT|NS|SRV|...")
	cmd.Flags().String("content", "", "New record content")
	cmd.Flags().Int("ttl", 0, "New TTL in seconds")
	cmd.Flags().Int("priority", 0, "New priority (for MX records)")
	cmd.Flags().String("comment", "", "Set the record comment (shared by the RRSet on API backends). Use --comment='' to clear it")
	cmd.Flags().Bool("update-ptr", false, "Update the matching PTR for an A or AAAA record")
	cmd.Flags().Bool("disabled", false, "Disable the record")
	cmd.Flags().StringP("output", "o", "table", "Output format. One of: table|json|yaml")
	// Register shell completion for --name flag.
	cmd.RegisterFlagCompletionFunc("name", base.ZoneNameCompletion(s))
	cmd.Flags().String("if-match", "", "Require the quoted RRSet ETag from rrsets get")
	return cmd
}
