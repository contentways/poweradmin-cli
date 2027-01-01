// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package apikeys

import (
	"errors"
	"fmt"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/spf13/cobra"
)

func scopeCommand() *cobra.Command {
	cmd := command("check-scope", "Evaluate record restrictions locally, without authorizing or writing", true, checkScope)
	f := cmd.Flags()
	f.String("operation", "", "Record operation: view|create|update|delete|replace")
	idFlag(cmd, "zone-id", "Zone ID")
	f.String("zone-name", "", "Zone name")
	f.String("name", "", "Absolute record owner")
	f.String("type", "", "Record type")
	for _, key := range []string{"operation", "zone-id", "zone-name", "name", "type"} {
		cmd.MarkFlagRequired(key)
	}
	f.Int("current-count", -1, "Existing RRSet size for replace (unknown requires delete)")
	f.Int("distinct-count", -1, "Distinct proposed values for replace")
	f.Bool("acme-only", false, "Also simulate an ACME-only deployment policy")
	f.StringSlice("record-names", nil, "Additional absolute owner restrictions to simulate")
	f.StringSlice("record-types", nil, "Additional record types to simulate")
	return cmd
}

func checkScope(cmd *cobra.Command, c *state.Client, id int) error {
	f := cmd.Flags()
	op, _ := f.GetString("operation")
	zoneID, _ := f.GetInt("zone-id")
	zone, _ := f.GetString("zone-name")
	owner, _ := f.GetString("name")
	typ, _ := f.GetString("type")
	current, _ := f.GetInt("current-count")
	proposed, _ := f.GetInt("distinct-count")
	switch op {
	case "view", "create", "update", "delete":
		if f.Changed("current-count") || f.Changed("distinct-count") {
			return errors.New("counts are only valid for replace")
		}
	case "replace":
		if current < -1 || proposed < -1 {
			return errors.New("invalid RRSet counts")
		}
	default:
		return errors.New("invalid operation")
	}
	if zoneID <= 0 || zone == "" || owner == "" || typ == "" {
		return errors.New("provide a zone ID, zone name, absolute owner and type")
	}
	key, _, err := c.APIKey.GetByID(cmd.Context(), id)
	if err != nil {
		return err
	}
	scope, active := key.Scope()
	scope.ACMEOnly, _ = f.GetBool("acme-only")
	if f.Changed("record-names") {
		scope.RecordNames, _ = f.GetStringSlice("record-names")
	}
	if f.Changed("record-types") {
		scope.RecordTypes, _ = f.GetStringSlice("record-types")
	}
	if err := scope.Validate(); err != nil {
		return err
	}
	match := active && scope.AllowsRecord(op, zoneID, zone, owner, typ)
	if op == "replace" {
		match = active && scope.AllowsRRSetReplacement(zoneID, zone, owner, typ, current, proposed)
	}
	if out := format(cmd); out.IsStructured() {
		return base.PrintFormatted(cmd, out, map[string]any{"id": id, "active": active, "scope_matches": match, "authorization_checked": false})
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Scope matches: %t (local check only, server permissions not checked)\n", match)
	return nil
}
