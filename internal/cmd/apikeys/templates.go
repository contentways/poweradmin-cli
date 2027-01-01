// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package apikeys

import (
	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

func templates() *cobra.Command {
	group := &cobra.Command{Use: "templates", Short: "Manage dedicated API key permission templates"}
	list := command("list", "List API key templates", false, runTemplates)
	base.AddListFlags(list, "id", "name", "template_type")
	get := command("get", "Read an API key template and its permissions", false, runTemplates)
	idFlag(get, "id", "Template ID")
	get.Flags().String("name", "", "Exact template name")
	get.MarkFlagsOneRequired("name", "id")
	get.MarkFlagsMutuallyExclusive("name", "id")
	create := command("create", "Create an API key template", false, runTemplates)
	update := command("update", "Edit an API key template", true, runTemplates)
	remove := command("delete", "Delete an unassigned API key template", true, runTemplates)
	for _, cmd := range []*cobra.Command{create, update, remove} {
		approval(cmd)
	}
	for _, cmd := range []*cobra.Command{create, update} {
		cmd.Flags().String("name", "", "Template name")
		cmd.Flags().String("description", "", "Template description")
		cmd.Flags().StringSlice("permissions", nil, "Permission IDs to assign, replacing any existing grants")
	}
	create.MarkFlagRequired("name")
	create.MarkFlagRequired("description")
	update.Flags().Bool("clear-permissions", false, "Explicitly remove every permission")
	update.MarkFlagsMutuallyExclusive("permissions", "clear-permissions")
	group.AddCommand(list, get, create, update, remove)
	return group
}

func runTemplates(cmd *cobra.Command, c *state.Client, id int) error {
	client := c.APIKeyTemplate
	ctx := cmd.Context()
	f := cmd.Flags()
	var t *poweradmin.PermissionTemplate
	var err error
	name, _ := f.GetString("name")
	switch cmd.Name() {
	case "list":
		rows, err := base.FetchList(ctx, base.ListOptions(cmd), client.All, client.List)
		if err != nil {
			return err
		}
		return printTemplates(cmd, rows, true)
	case "get":
		if f.Changed("name") {
			t, _, err = client.GetByName(ctx, name)
		} else {
			t, _, err = client.GetByID(ctx, id)
		}
	case "delete":
		if _, err = client.Delete(ctx, id); err != nil {
			return err
		}
		return deleted(cmd, id)
	default:
		descr, _ := f.GetString("description")
		var grants []int
		if f.Changed("permissions") {
			grants, err = idList(cmd, "permissions")
			if err != nil {
				return err
			}
		}
		if cmd.Name() == "create" {
			t, _, err = client.Create(ctx, poweradmin.PermissionTemplateOpts{Name: name, Descr: descr, TemplateType: poweradmin.PermissionTemplateAPIKey, Permissions: grants})
		} else {
			patch := poweradmin.APIKeyTemplatePatch{Permissions: grants}
			if clear, _ := f.GetBool("clear-permissions"); clear {
				patch.Permissions = []int{}
			}
			if f.Changed("name") {
				patch.Name = &name
			}
			if f.Changed("description") {
				patch.Descr = &descr
			}
			t, _, err = client.Patch(ctx, id, patch)
		}
	}
	if err != nil {
		return err
	}
	return printTemplates(cmd, []*poweradmin.PermissionTemplate{t}, false)
}
