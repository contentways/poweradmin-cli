// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0

// Package rrsets manages all records sharing a DNS owner and type.
package rrsets

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewCommand builds the RRSet command group.
func NewCommand(s *state.State) *cobra.Command {
	group := &cobra.Command{Use: "rrsets", Short: "Manage DNS record sets"}
	list := base.ZoneCommand(s, "list", "List record sets", runList)
	base.AddListFlags(list, "name", "type", "ttl")
	list.Flags().String("type", "", "Filter by record type")
	list.Flags().String("name-filter", "", "Filter by owner substring")
	list.Flags().String("content-filter", "", "Filter by record content substring")
	get := base.ZoneCommand(s, "get", "Read one record set and its version when available", runSingle)
	remove := base.ZoneCommand(s, "delete", "Delete an entire record set", runSingle)
	replace := base.ZoneCommand(s, "replace", "Create or replace an entire record set", runReplace)
	get.Example = "  poweradmin rrsets get --zone-name example.com --name www --type A -o yaml"
	replace.Example = "  poweradmin rrsets replace --zone-name example.com --file rrset.yaml --yes"
	replace.Long = "Replace all values for one name and type. An etag in the file automatically enables If-Match. Use an unversioned copy for previews."
	for _, cmd := range []*cobra.Command{get, remove} {
		cmd.Flags().String("name", "", "Record owner")
		cmd.Flags().String("type", "", "Record type")
	}
	for _, cmd := range []*cobra.Command{list, get, replace} {
		cmd.Flags().Bool("no-header", false, "Suppress table header row")
	}
	for _, cmd := range []*cobra.Command{remove, replace} {
		base.ChangeFlags(cmd, cmd == replace)
		cmd.Flags().String("if-match", "", "Require the quoted ETag from rrsets get")
	}
	remove.Flags().Bool("dry-run", false, "Show the deletion target without writing")
	remove.MarkFlagsMutuallyExclusive("dry-run", "yes")
	remove.MarkFlagsMutuallyExclusive("dry-run", "if-match")
	replace.MarkFlagsMutuallyExclusive("if-match", "dry-run")
	group.AddCommand(list, get, remove, replace)
	return group
}

// Names and types are interpolated into URL path segments by the SDK.
var owner = regexp.MustCompile(`^(@|([*]\.)?[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)*\.?|\*)$`)
var recordType = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)

func runSingle(cmd *cobra.Command, c *state.Client, zone int) error {
	name, _ := cmd.Flags().GetString("name")
	typ, _ := cmd.Flags().GetString("type")
	typ = strings.ToUpper(typ)
	if !owner.MatchString(name) || !recordType.MatchString(typ) {
		return errors.New("provide a valid --name and --type")
	}
	if cmd.Name() == "get" {
		set, resp, err := c.RRSet.Get(cmd.Context(), zone, name, typ)
		if err != nil {
			return err
		}
		if set.Name == "" || !strings.EqualFold(set.Type, typ) || len(set.Records) == 0 {
			return errors.New("incomplete RRSet response")
		}
		return printSets(cmd, []*poweradmin.RRSet{set}, resp.RRSetETag())
	}
	if err := base.CheckApproval(cmd); err != nil {
		return err
	}
	if dry, _ := cmd.Flags().GetBool("dry-run"); dry {
		if f := format(cmd); f.IsStructured() {
			return base.PrintFormatted(cmd, f, map[string]any{"dry_run": true, "action": "delete", "zone_id": zone, "name": name, "type": typ})
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Dry run: delete %s %s in zone %d\n", name, typ, zone)
		return nil
	}
	remove := c.RRSet.Delete
	if cmd.Flags().Changed("if-match") {
		tag, _ := cmd.Flags().GetString("if-match")
		remove = c.RRSet.IfMatch(tag).Delete
	}
	if _, err := remove(cmd.Context(), zone, name, typ); err != nil {
		return base.WriteError(err)
	}
	return printWrite(cmd, "deleted", name, typ)
}

func runList(cmd *cobra.Command, c *state.Client, zone int) error {
	opts := poweradmin.RRSetListOptions{ListOptions: base.ListOptions(cmd)}
	opts.Type, _ = cmd.Flags().GetString("type")
	opts.Type = strings.ToUpper(opts.Type)
	opts.Name, _ = cmd.Flags().GetString("name-filter")
	opts.Content, _ = cmd.Flags().GetString("content-filter")
	var sets []*poweradmin.RRSet
	var err error
	if opts.Page == 0 {
		sets, err = c.RRSet.AllWithOptions(cmd.Context(), zone, opts)
	} else {
		var resp *poweradmin.Response
		sets, resp, err = c.RRSet.ListWithOptions(cmd.Context(), zone, opts)
		if err == nil {
			err = base.CheckedPage(opts.ListOptions, resp, len(sets))
		}
	}
	if err != nil {
		return err
	}
	sets, err = base.FilterQuery(sets, opts.ListOptions, func(set *poweradmin.RRSet) []string {
		values := []string{set.Name}
		for _, r := range set.Records {
			values = append(values, r.Content)
		}
		return values
	})
	if err != nil {
		return err
	}
	return printSets(cmd, sets, "")
}

type entry struct {
	Content  string `json:"content"`
	Priority int    `json:"priority"`
	Disabled bool   `json:"disabled"`
}
type document struct {
	ETag    *string `json:"etag,omitempty"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	TTL     *int    `json:"ttl"`
	Records []entry `json:"records"`
}

var version = regexp.MustCompile(`^"[a-f0-9]{64}"$`)

func runReplace(cmd *cobra.Command, c *state.Client, zone int) error {
	var doc document
	if err := base.ReadChange(cmd, &doc); err != nil {
		return err
	}
	doc.Type = strings.ToUpper(doc.Type)
	if !owner.MatchString(doc.Name) || !recordType.MatchString(doc.Type) || doc.TTL == nil || *doc.TTL < 0 || *doc.TTL > 2147483647 || len(doc.Records) == 0 {
		return errors.New("replacement requires valid name, type, ttl and non-empty records")
	}
	opts := poweradmin.RRSetUpsertOpts{Name: doc.Name, Type: doc.Type, TTL: *doc.TTL}
	for i, r := range doc.Records {
		if strings.TrimSpace(r.Content) == "" || r.Priority < 0 || r.Priority > 65535 {
			return fmt.Errorf("invalid content or priority in record %d", i+1)
		}
		opts.Records = append(opts.Records, poweradmin.RRSetRecord(r))
	}
	if err := base.CheckApproval(cmd); err != nil {
		return err
	}
	tag, _ := cmd.Flags().GetString("if-match")
	conditional := cmd.Flags().Changed("if-match")
	dry, _ := cmd.Flags().GetBool("dry-run")
	if doc.ETag != nil {
		if !version.MatchString(*doc.ETag) {
			return errors.New("expected a quoted RRSet version in etag")
		}
		if conditional && tag != *doc.ETag {
			return errors.New("--if-match conflicts with the document etag")
		}
		if dry {
			return errors.New("dry runs cannot check a version: omit etag from the preview copy")
		}
		tag, conditional = *doc.ETag, true
	}
	if dry {
		diff, _, err := c.RRSet.DryRun(cmd.Context(), zone, opts)
		if err != nil {
			return err
		}
		return printDiff(cmd, doc, diff)
	}
	upsert := c.RRSet.Upsert
	if conditional {
		upsert = c.RRSet.IfMatch(tag).Upsert
	}
	if _, err := upsert(cmd.Context(), zone, opts); err != nil {
		return base.WriteError(err)
	}
	return printWrite(cmd, "replaced", doc.Name, doc.Type)
}
