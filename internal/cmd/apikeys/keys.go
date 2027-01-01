// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0

// Package apikeys manages scoped credentials over HTTPS.
package apikeys

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewCommand builds the API key command tree.
func NewCommand() *cobra.Command {
	root := &cobra.Command{Use: "api-keys", Short: "Manage API keys and their permission templates over HTTPS"}
	list := command("list", "List manageable API keys", false, runKeys)
	get := command("get", "Show key metadata and scope", true, runKeys)
	create := command("create", "Issue a key and save its secret in a new private file", false, runKeys)
	update := command("update", "Rename a key or narrow its scope", true, runKeys)
	disable := command("disable", "Permanently disable a key", true, runKeys)
	revoke := command("revoke", "Permanently delete a key", true, runKeys)
	for _, cmd := range []*cobra.Command{create, update, disable, revoke} {
		approval(cmd)
	}
	for _, cmd := range []*cobra.Command{create, update} {
		f := cmd.Flags()
		f.String("name", "", "Key name")
		f.Bool("read-only", false, "Limit the key to read access")
		f.StringSlice("operations", nil, "Allowed operations: view,create,update,delete")
		f.StringSlice("zone-ids", nil, "Allowed zone IDs (comma-separated)")
		idFlag(cmd, "template-id", "Dedicated API key permission template ID")
		f.String("expires-at", "", "Expiry including timezone (RFC3339, whole seconds)")
		f.Bool("all-zones", false, "Explicitly request unrestricted zones")
		f.Bool("all-operations", false, "Explicitly request unrestricted operations")
		f.Bool("no-expiry", false, "Explicitly request no expiration")
		f.Bool("no-template", false, "Explicitly request no template")
		cmd.MarkFlagsMutuallyExclusive("zone-ids", "all-zones")
		cmd.MarkFlagsMutuallyExclusive("operations", "all-operations")
		cmd.MarkFlagsMutuallyExclusive("expires-at", "no-expiry")
		cmd.MarkFlagsMutuallyExclusive("template-id", "no-template")
	}
	idFlag(create, "owner-id", "Owner user ID (administrator only)")
	create.Flags().String("secret-file", "", "New file for the one-time credential (required)")
	create.MarkFlagRequired("secret-file")
	create.MarkFlagRequired("name")
	create.Example = "  poweradmin api-keys create --name reader --read-only --zone-ids 42 --secret-file ./reader.key --yes"
	root.AddCommand(list, get, create, update, disable, revoke, scopeCommand(), templates())
	return root
}

type handler func(*cobra.Command, *state.Client, int) error

func command(use, short string, byID bool, run handler) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		id, _ := cmd.Flags().GetInt("id")
		if byID && id <= 0 {
			return errors.New("--id must be positive")
		}
		if cmd.Flags().Lookup("yes") != nil {
			if ok, _ := cmd.Flags().GetBool("yes"); !ok {
				return errors.New("use --yes to approve this change")
			}
		}
		client, err := state.FromContext(cmd.Context()).Client()
		if err != nil {
			return err
		}
		return run(cmd, client, id)
	}}
	if byID {
		idFlag(cmd, "id", "Resource ID")
		cmd.MarkFlagRequired("id")
	}
	cmd.Flags().StringP("output", "o", "table", "Output format: table|json|yaml")
	cmd.Flags().Bool("no-header", false, "Suppress table headers")
	return cmd
}

func approval(cmd *cobra.Command) {
	cmd.Flags().BoolP("yes", "y", false, "Approve this change")
}

func format(cmd *cobra.Command) output.Format {
	value, _ := cmd.Flags().GetString("output")
	return output.ParseFormat(value)
}

func runKeys(cmd *cobra.Command, c *state.Client, id int) error {
	ctx := cmd.Context()
	var k *poweradmin.APIKey
	var err error
	switch cmd.Name() {
	case "list":
		keys, _, err := c.APIKey.List(ctx)
		if err != nil {
			return err
		}
		return printKeys(cmd, keys, true)
	case "get":
		k, _, err = c.APIKey.GetByID(ctx, id)
	case "revoke":
		if _, err = c.APIKey.Revoke(ctx, id); err != nil {
			return err
		}
		return deleted(cmd, id)
	case "disable":
		k, _, err = c.APIKey.Update(ctx, id, poweradmin.APIKeyUpdateOpts{Disabled: new(true)})
	default:
		opts, parseErr := restrictions(cmd)
		if parseErr != nil {
			return parseErr
		}
		if cmd.Name() == "create" {
			k, err = issue(cmd, c.APIKey, opts)
		} else {
			k, _, err = c.APIKey.Update(ctx, id, opts)
		}
	}
	if err != nil {
		return err
	}
	return printKeys(cmd, []*poweradmin.APIKey{k}, false)
}

func restrictions(cmd *cobra.Command) (poweradmin.APIKeyUpdateOpts, error) {
	var o poweradmin.APIKeyUpdateOpts
	f := cmd.Flags()
	if f.Changed("name") {
		v, _ := f.GetString("name")
		o.Name = &v
	}
	if f.Changed("read-only") {
		v, _ := f.GetBool("read-only")
		o.ReadOnly = &v
	}
	if f.Changed("operations") {
		o.AllowedOperations, _ = f.GetStringSlice("operations")
		if len(o.AllowedOperations) == 0 {
			return o, errors.New("empty --operations")
		}
	}
	if f.Changed("zone-ids") {
		var err error
		o.ZoneIDs, err = idList(cmd, "zone-ids")
		if err != nil {
			return o, err
		}
	}
	if f.Changed("template-id") {
		v, _ := f.GetInt("template-id")
		o.PermissionTemplateID = &v
	}
	if f.Changed("expires-at") {
		raw, _ := f.GetString("expires-at")
		expiry, err := time.Parse(time.RFC3339, raw)
		if err != nil || strings.ContainsAny(raw, ".,") {
			return o, errors.New("--expires-at requires an RFC3339 timestamp in whole seconds")
		}
		o.ExpiresAt = &expiry
	}
	o.AllZones, _ = f.GetBool("all-zones")
	o.AllOperations, _ = f.GetBool("all-operations")
	o.NoExpiry, _ = f.GetBool("no-expiry")
	o.NoPermissionTemplate, _ = f.GetBool("no-template")
	return o, nil
}

// Reserve the destination before provisioning. Never overwrite another key,
// follow a final symlink or send the credential through an output formatter.
func issue(cmd *cobra.Command, client poweradmin.IAPIKeyClient, o poweradmin.APIKeyUpdateOpts) (*poweradmin.APIKey, error) {
	path, _ := cmd.Flags().GetString("secret-file")
	if path == "" || path == "-" || o.Name == nil {
		return nil, errors.New("provide a name and a new --secret-file path")
	}
	opts := poweradmin.APIKeyCreateOpts{
		Name: *o.Name, ReadOnly: o.ReadOnly, AllowedOperations: o.AllowedOperations,
		ZoneIDs: o.ZoneIDs, ExpiresAt: o.ExpiresAt, PermissionTemplateID: o.PermissionTemplateID,
		AllZones: o.AllZones, AllOperations: o.AllOperations, NoExpiry: o.NoExpiry,
		NoPermissionTemplate: o.NoPermissionTemplate,
	}
	if cmd.Flags().Changed("owner-id") {
		id, _ := cmd.Flags().GetInt("owner-id")
		opts.OwnerID = &id
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	sameFile := func() bool {
		current, err := os.Lstat(path)
		return err == nil && os.SameFile(info, current)
	}
	saved := false
	defer func() {
		if !saved {
			file.Close()
			if !sameFile() || os.Remove(path) != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning: check and remove the incomplete secret file")
			}
		}
	}()
	result, _, err := client.Create(cmd.Context(), opts)
	if err != nil {
		return nil, fmt.Errorf("could not confirm creation, check api-keys list before retrying: %w", err)
	}
	if !sameFile() {
		return nil, fmt.Errorf("secret destination changed, revoke key %d", result.ID)
	}
	_, err = file.WriteString(result.SecretKey.Reveal())
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("key %d created but secret storage failed, revoke it before retrying: %w", result.ID, err)
	}
	if !sameFile() {
		return nil, fmt.Errorf("secret destination changed, revoke key %d", result.ID)
	}
	saved = true
	return &result.APIKey, nil
}
