// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package apikeys

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

func cell(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return strconv.Quote(s)
	}
	return s
}

func deleted(cmd *cobra.Command, id int) error {
	if f := format(cmd); f.IsStructured() {
		return base.PrintFormatted(cmd, f, map[string]any{"id": id, "deleted": true})
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Deleted ID", id)
	return nil
}

func number(id *int) string {
	if id == nil {
		return "-"
	}
	return strconv.Itoa(*id)
}

func printKeys(cmd *cobra.Command, keys []*poweradmin.APIKey, list bool) error {
	if f := format(cmd); f.IsStructured() {
		rows := make([]keyMetadata, 0, len(keys))
		for _, k := range keys {
			rows = append(rows, keyMetadata{
				ID: k.ID, Name: k.Name, OwnerID: k.OwnerID, Status: k.Status,
				CreatedAt: k.CreatedAt.Format(time.RFC3339Nano), LastUsedAt: timestamp(k.LastUsedAt), ExpiresAt: timestamp(k.ExpiresAt),
				Disabled: k.Disabled, ReadOnly: k.ReadOnly, AllowedOperations: &k.AllowedOperations,
				ZoneIDs: k.ZoneIDs, PermissionTemplateID: k.PermissionTemplateID,
			})
			if k.AllowedOperations == nil {
				rows[len(rows)-1].AllowedOperations = nil
			}
		}
		if list {
			return base.PrintFormatted(cmd, f, map[string]any{"api_keys": rows, "count": len(rows)})
		}
		return base.PrintFormatted(cmd, f, rows[0])
	}
	table := base.NewTable(cmd)
	table.AddHeader("ID", "NAME", "OWNER", "STATUS", "READ ONLY", "OPERATIONS", "ZONE IDS", "TEMPLATE", "EXPIRES")
	for _, k := range keys {
		expiry := "-"
		if k.ExpiresAt != nil {
			expiry = k.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z")
		}
		ops := strings.Join(k.AllowedOperations, ",")
		if k.AllowedOperations == nil {
			ops = "all"
		}
		zones := "all"
		if len(k.ZoneIDs) > 0 {
			zones = fmt.Sprint(k.ZoneIDs)
		}
		table.AddRow(strconv.Itoa(k.ID), cell(k.Name), number(k.OwnerID), cell(k.Status), strconv.FormatBool(k.ReadOnly), cell(ops), zones, number(k.PermissionTemplateID), expiry)
	}
	table.Flush()
	return nil
}

func printTemplates(cmd *cobra.Command, templates []*poweradmin.PermissionTemplate, list bool) error {
	rows := make([]map[string]any, 0, len(templates))
	table := base.NewTable(cmd)
	table.AddHeader("ID", "NAME", "PERMISSION IDS", "DESCRIPTION")
	for _, t := range templates {
		row := map[string]any{"id": t.ID, "name": t.Name, "description": t.Descr, "template_type": t.TemplateType}
		permissions := "-"
		if !list {
			ids := make([]int, 0, len(t.Permissions))
			for _, p := range t.Permissions {
				ids = append(ids, p.ID)
			}
			row["permissions"] = ids
			permissions = fmt.Sprint(ids)
		}
		rows = append(rows, row)
		table.AddRow(strconv.Itoa(t.ID), cell(t.Name), permissions, cell(t.Descr))
	}
	if f := format(cmd); f.IsStructured() {
		if list {
			return base.PrintFormatted(cmd, f, map[string]any{"permission_templates": rows, "count": len(rows)})
		}
		return base.PrintFormatted(cmd, f, rows[0])
	}
	table.Flush()
	return nil
}

func timestamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	return new(t.Format(time.RFC3339Nano))
}

// A nil pointer encodes unrestricted operations as null even in YAML.
type keyMetadata struct {
	ID                   int       `json:"id" yaml:"id"`
	Name                 string    `json:"name" yaml:"name"`
	OwnerID              *int      `json:"owner_id" yaml:"owner_id"`
	Status               string    `json:"status" yaml:"status"`
	CreatedAt            string    `json:"created_at" yaml:"created_at"`
	LastUsedAt           *string   `json:"last_used_at" yaml:"last_used_at"`
	ExpiresAt            *string   `json:"expires_at" yaml:"expires_at"`
	Disabled             bool      `json:"disabled" yaml:"disabled"`
	ReadOnly             bool      `json:"read_only" yaml:"read_only"`
	AllowedOperations    *[]string `json:"allowed_operations" yaml:"allowed_operations"`
	ZoneIDs              []int     `json:"zone_ids" yaml:"zone_ids"`
	PermissionTemplateID *int      `json:"permission_template_id" yaml:"permission_template_id"`
}
