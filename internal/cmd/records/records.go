// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0

// Package records provides CLI commands for managing DNS records in Poweradmin.
// Available subcommands: list, get, create, update, delete and bulk.
package records

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/spf13/cobra"
)

// NewRecordsCommand builds and returns the "records" subcommand group.
// All record-related commands are registered here and made available
// under the "poweradmin records" namespace.
func NewRecordsCommand(s *state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "records",
		Short: "Manage DNS records",
		Long:  `Manage DNS records in Poweradmin.`,
	}

	cmd.AddCommand(NewBulkCmd(s))
	cmd.AddCommand(NewListCmd(s))
	cmd.AddCommand(NewCreateCmd())
	cmd.AddCommand(NewDeleteCmd(s))
	cmd.AddCommand(NewUpdateCmd(s))
	cmd.AddCommand(NewGetCmd(s))

	return cmd
}

func isAddressType(recordType string) bool {
	return strings.EqualFold(recordType, "A") || strings.EqualFold(recordType, "AAAA")
}

// Older servers may ignore comments even when the record write succeeds.
func warnCommentMismatch(cmd *cobra.Command, requested string, stored *string) {
	requested = strings.TrimSpace(requested)
	if stored == nil && requested != "" || stored != nil && *stored != requested {
		fmt.Fprintln(cmd.ErrOrStderr(), "warning: the server did not return the requested record comment")
	}
}

// Keep multiline or control-bearing comments within a single terminal row.
func displayComment(comment *string) string {
	if comment == nil {
		return ""
	}
	if strings.IndexFunc(*comment, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return fmt.Sprintf("%q", *comment)
	}
	return *comment
}
