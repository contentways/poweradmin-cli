// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package records

import (
	"errors"
	"fmt"
	"strings"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

type operation struct {
	Action, ID, Name, Type, Content string
	TTL, Priority                   *int
	Disabled                        *bool
	Comment                         *string
	CreatePTR                       *bool `yaml:"create_ptr"`
}

func (row operation) convert(action string) (poweradmin.BulkRecordOperationWithOptions, error) {
	var op poweradmin.BulkRecordOperationWithOptions
	if action == "apply" {
		action = row.Action
	} else if row.Action != "" && row.Action != action {
		return op, errors.New("action conflicts with command")
	}
	row.Type = strings.ToUpper(row.Type)
	fields := row.Name != "" || row.Type != "" || row.Content != "" || row.TTL != nil || row.Priority != nil || row.Disabled != nil || row.Comment != nil
	switch action {
	case "create":
		if row.ID != "" || strings.TrimSpace(row.Name) == "" || row.Type == "" || strings.TrimSpace(row.Content) == "" {
			return op, errors.New("create requires name, type and content without id")
		}
	case "update", "delete":
		if strings.TrimSpace(row.ID) == "" {
			return op, errors.New("missing record id")
		}
		if action == "update" && !fields {
			return op, errors.New("update requires at least one change")
		}
		if action == "delete" && fields {
			return op, errors.New("delete accepts only id")
		}
	default:
		return op, errors.New("expected action create, update or delete")
	}
	if row.CreatePTR != nil && (action != "create" || !isAddressType(row.Type)) {
		return op, errors.New("create_ptr requires creation of an A or AAAA record")
	}
	op.Action, op.RecordID, op.Name, op.Type, op.Content = action, row.ID, row.Name, row.Type, row.Content
	op.Comment = row.Comment
	op.CreatePTR = row.CreatePTR != nil && *row.CreatePTR
	if row.TTL != nil {
		op.TTL, op.SetTTL = *row.TTL, true
	}
	if row.Priority != nil {
		op.Priority, op.SetPriority = *row.Priority, true
	}
	if row.Disabled != nil {
		op.Disabled, op.SetDisabled = *row.Disabled, true
	}
	if op.TTL < 0 || op.TTL > 2147483647 || op.Priority < 0 || op.Priority > 65535 {
		return op, errors.New("TTL or priority out of range")
	}
	return op, nil
}

// NewBulkCmd groups homogeneous batches and mixed operation documents.
func NewBulkCmd(s *state.State) *cobra.Command {
	group := &cobra.Command{Use: "bulk", Short: "Manage records in one batch"}
	for _, action := range []string{"create", "update", "delete", "apply"} {
		cmd := base.ZoneCommand(s, action, "Submit a bulk "+action+" document", runBulk)
		base.ChangeFlags(cmd, true)
		cmd.Example = "  poweradmin records bulk " + action + " --zone-name example.com --file records.yaml --dry-run"
		cmd.Flags().String("reason", "", "Change log reason for the entire batch")
		group.AddCommand(cmd)
	}
	return group
}

func runBulk(cmd *cobra.Command, client *state.Client, zone int) error {
	var doc struct{ Operations []operation }
	if err := base.ReadChange(cmd, &doc); err != nil {
		return err
	}
	if len(doc.Operations) == 0 {
		return errors.New("operations must be a non-empty list")
	}
	ops := make([]poweradmin.BulkRecordOperationWithOptions, len(doc.Operations))
	for i, row := range doc.Operations {
		op, err := row.convert(cmd.Name())
		if err != nil {
			return fmt.Errorf("operation %d: %w", i+1, err)
		}
		ops[i] = op
	}
	if err := base.CheckApproval(cmd); err != nil {
		return err
	}
	dry, _ := cmd.Flags().GetBool("dry-run")
	reason, _ := cmd.Flags().GetString("reason")
	submit := client.RecordWrites.BulkWithResult
	if dry {
		submit = client.RecordWrites.BulkDryRun
	}
	report, _, err := submit(cmd.Context(), zone, ops, poweradmin.BulkRecordsOpts{Comment: reason})
	if err != nil {
		var api *poweradmin.APIError
		if errors.As(err, &api) {
			details, decodeErr := api.BulkReport()
			if decodeErr != nil {
				return errors.Join(err, decodeErr)
			}
			if details != nil {
				if printErr := printReport(cmd, details, dry, false); printErr != nil {
					return errors.Join(err, printErr)
				}
			}
		}
		return err
	}
	return printReport(cmd, report, dry, true)
}

func printReport(cmd *cobra.Command, report *poweradmin.BulkRecordsReport, dry, success bool) error {
	if !success && !dry && report.Created+report.Updated+report.Deleted > 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "warning: some changes may already be stored. Check the zone before retrying.")
	}
	for _, message := range report.Errors {
		fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", displayComment(&message))
	}
	for _, message := range report.Warnings {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", displayComment(&message))
	}
	if success && !dry && base.IsQuiet(cmd) {
		return nil
	}
	format, _ := cmd.Flags().GetString("output")
	if f := output.ParseFormat(format); f.IsStructured() {
		return base.PrintFormatted(cmd, f, map[string]any{
			"success": success, "dry_run": dry, "total_operations": report.TotalOperations,
			"created": report.Created, "updated": report.Updated, "deleted": report.Deleted,
			"failed": report.Failed, "errors": report.Errors, "warnings": report.Warnings,
		})
	}
	label := "Applied"
	if dry {
		label = "Dry run"
	}
	if !success {
		label = "Failed batch (server counts)"
		if dry {
			label = "Failed dry run"
		}
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s: %d created, %d updated, %d deleted, %d failed\n", label, report.Created, report.Updated, report.Deleted, report.Failed)
	return nil
}
