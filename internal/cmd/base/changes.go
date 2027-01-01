// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package base

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// ZoneCommand configures commands operating on exactly one zone.
func ZoneCommand(s *state.State, use, short string, run func(*cobra.Command, *state.Client, int) error) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		name, _ := cmd.Flags().GetString("zone-name")
		id, _ := cmd.Flags().GetString("zone-id")
		if strings.TrimSpace(name) == "" && id == "" {
			return errors.New("provide a zone name or ID")
		}
		client, err := state.FromContext(cmd.Context()).Client()
		if err != nil {
			return err
		}
		zone, err := ResolveZoneID(cmd, client)
		if err != nil {
			return err
		}
		if zone <= 0 {
			return errors.New("zone ID must be positive")
		}
		return run(cmd, client, zone)
	}}
	f := cmd.Flags()
	f.String("zone-name", "", "Zone name")
	f.String("zone-id", "", "Zone ID")
	cmd.MarkFlagsMutuallyExclusive("zone-name", "zone-id")
	cmd.RegisterFlagCompletionFunc("zone-name", ZoneNameCompletion(s))
	f.StringP("output", "o", "table", "Output format. One of: table|full|json|yaml")
	return cmd
}

// ChangeFlags requires explicit approval for batch and whole-set writes.
func ChangeFlags(cmd *cobra.Command, fromFile bool) {
	f := cmd.Flags()
	f.BoolP("quiet", "q", false, "Suppress successful write output, keeping previews and diagnostics")
	f.BoolP("yes", "y", false, "Approve the write")
	if fromFile {
		f.StringP("file", "f", "", "YAML or JSON document, or - for stdin")
		cmd.MarkFlagRequired("file")
		f.Bool("dry-run", false, "Preview on a server with verified dry-run support")
		cmd.MarkFlagsMutuallyExclusive("dry-run", "yes")
	}
}

// CheckApproval never consumes stdin, which may contain the change document.
func CheckApproval(cmd *cobra.Command) error {
	yes, _ := cmd.Flags().GetBool("yes")
	dry, _ := cmd.Flags().GetBool("dry-run")
	if !yes && !dry {
		return errors.New("explicit --yes is required to write changes")
	}
	return nil
}

// ReadChange accepts one bounded document. Reject typos instead of silently
// dropping fields from an operation that replaces existing data.
func ReadChange(cmd *cobra.Command, dst any) error {
	path, _ := cmd.Flags().GetString("file")
	r := cmd.InOrStdin()
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		r = f
	}
	const limit = 8 << 20
	buf, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return err
	}
	if len(buf) > limit {
		return errors.New("change document exceeds 8 MiB")
	}
	dec := yaml.NewDecoder(bytes.NewReader(buf))
	var root yaml.Node
	if err := dec.Decode(&root); err != nil {
		return fmt.Errorf("invalid change document: %w", err)
	}
	if dec.Decode(new(yaml.Node)) != io.EOF {
		return errors.New("expected exactly one YAML or JSON document")
	}
	if err := validateObject(root.Content[0], true); err != nil {
		return err
	}
	// Keep the decoder's unknown and duplicate field checks on the typed pass.
	dec = yaml.NewDecoder(bytes.NewReader(buf))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid change document: %w", err)
	}
	return nil
}

var decimal = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

// Validate the syntax tree before yaml can drop null slice elements, coerce
// strings to booleans or truncate fractional numbers assigned to integers.
// Both document formats contain a single flat list of mapping objects.
func validateObject(node *yaml.Node, root bool) error {
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" || node.Style&yaml.TaggedStyle != 0 {
		return fmt.Errorf("line %d: expected an object", node.Line)
	}
	for i := 0; i < len(node.Content); i += 2 {
		k, v := node.Content[i], node.Content[i+1]
		if k.ShortTag() != "!!str" || k.Kind != yaml.ScalarNode || v.Style&yaml.TaggedStyle != 0 {
			return fmt.Errorf("line %d: invalid change field", k.Line)
		}
		key := k.Value
		if root && (key == "records" || key == "operations") {
			if v.Kind != yaml.SequenceNode || v.ShortTag() != "!!seq" {
				return fmt.Errorf("line %d: expected a list for %s", v.Line, key)
			}
			for _, item := range v.Content {
				if err := validateObject(item, false); err != nil {
					return err
				}
			}
			continue
		}
		if v.Kind != yaml.ScalarNode || !validScalar(key, v) {
			return fmt.Errorf("line %d: invalid value or type for %q", v.Line, key)
		}
	}
	return nil
}

func validScalar(key string, v *yaml.Node) bool {
	switch key {
	case "ttl", "priority":
		return v.ShortTag() == "!!int" && decimal.MatchString(v.Value)
	case "disabled", "create_ptr":
		return v.ShortTag() == "!!bool"
	case "id":
		if v.ShortTag() == "!!int" {
			return decimal.MatchString(v.Value)
		}
	case "comment":
		return v.ShortTag() == "!!str"
	}
	return v.ShortTag() == "!!str" && strings.TrimSpace(v.Value) != ""
}

// WriteError explains local version mismatches and HTTP 412 alike.
func WriteError(err error) error {
	if poweradmin.IsPreconditionFailed(err) {
		return fmt.Errorf("RRSet changed, read it again and reconcile edits before retrying: %w", err)
	}
	return err
}
