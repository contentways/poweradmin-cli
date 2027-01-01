// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0

// Package permission_templates provides CLI commands for managing Poweradmin
// permission templates via the REST API.
package permission_templates

import (
	"errors"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/spf13/cobra"
)

// NewPermissionTemplatesCommand returns the "permission-templates" subcommand
// with all child commands registered.
func NewPermissionTemplatesCommand(s *state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "permission-templates",
		Aliases: []string{"pt"},
		Short:   "Manage Poweradmin permission templates",
		Long:    `Create, list, update and delete Poweradmin permission templates.`,
	}

	cmd.AddCommand(NewListCmd(s))
	cmd.AddCommand(NewGetCmd(s))
	cmd.AddCommand(NewCreateCmd(s))
	cmd.AddCommand(NewUpdateCmd(s))
	cmd.AddCommand(NewDeleteCmd(s))

	return cmd
}

// Keep API key mutations on the dedicated HTTPS-only, verified SDK path.
// Unknown template types must not be modified through the generic client.
func checkWritableType(kind string) error {
	switch kind {
	case "user", "group":
		return nil
	case "api_key":
		return errors.New("use api-keys templates over HTTPS with --yes to manage API key templates")
	default:
		return errors.New("cannot modify a template without a recognized user or group type")
	}
}
