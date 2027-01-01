// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package zones

import (
	"fmt"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/base"
	"github.com/contentways/poweradmin-cli/v3/internal/output"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"github.com/spf13/cobra"
)

// NewCreateCmd returns a new "zones create" command instance.
func NewCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Create a DNS zone",
		Long: `Create a new DNS zone in Poweradmin.

DNSSEC signing runs during creation, before any --nameserver records are added.
Use a template with NS records if signing requires them. A signing warning
leaves the zone in place. Check its DNSSEC status before publishing DS records.`,
		// Name can be given positionally, or supplied via --interactive prompt.
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := state.FromContext(cmd.Context())

			interactive, _ := cmd.Flags().GetBool("interactive")

			var name string
			if len(args) == 1 {
				name = args[0]
			}

			zoneType, _ := cmd.Flags().GetString("type")
			ttl, _ := cmd.Flags().GetInt("ttl")
			nameservers, _ := cmd.Flags().GetStringSlice("nameserver")

			enableDNSSEC, _ := cmd.Flags().GetBool("enable-dnssec")
			templateID, _ := cmd.Flags().GetInt("template-id")
			if cmd.Flags().Changed("template-id") && templateID <= 0 {
				return fmt.Errorf("--template-id must be a positive integer")
			}

			if interactive {
				var err error

				if name == "" {
					name, err = base.PromptString("Zone name", "e.g. example.com", true)
					if err != nil {
						return err
					}
				}

				if !cmd.Flags().Changed("type") {
					zoneType, err = base.PromptSelect(
						"Zone type",
						[]string{"NATIVE", "MASTER", "SLAVE"},
						zoneType,
					)
					if err != nil {
						return err
					}
				}

				if !cmd.Flags().Changed("nameserver") {
					nameservers, err = base.PromptStringSlice(
						"Nameservers",
						"Comma-separated, e.g. ns1.example.com,ns2.example.com (optional)",
					)
					if err != nil {
						return err
					}
				}

				if len(nameservers) > 0 && !cmd.Flags().Changed("ttl") {
					ttl, err = base.PromptInt("TTL for NS records", "in seconds", ttl)
					if err != nil {
						return err
					}
				}

				summary := fmt.Sprintf(
					"Create zone:\n  Name:        %s\n  Type:        %s\n  Nameservers: %v\n  TTL:         %d\n",
					name, zoneType, nameservers, ttl,
				)
				if templateID > 0 {
					summary += fmt.Sprintf("  Template ID: %d\n", templateID)
				}
				if enableDNSSEC {
					summary += "  DNSSEC:      request signing\n"
				}
				if !base.Confirm(cmd, summary+"\nProceed? [y/N] ") {
					return nil
				}
			}

			if name == "" {
				return fmt.Errorf("zone name is required (pass it as an argument or use --interactive)")
			}

			client, err := s.Client()
			if err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}

			created, resp, err := client.Zone.CreateWithResult(cmd.Context(), poweradmin.ZoneCreateOpts{
				Name:         name,
				Type:         poweradmin.ZoneType(zoneType),
				TemplateID:   templateID,
				EnableDNSSEC: enableDNSSEC,
			})
			if err != nil {
				if resp != nil && resp.Response != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
					return fmt.Errorf("could not read creation result for %s, check whether the zone exists before retrying: %w", name, err)
				}
				return fmt.Errorf("failed to create zone: %w", err)
			}

			id := created.ZoneID
			printCreationWarnings(cmd, created, enableDNSSEC)
			for i, ns := range nameservers {
				_, _, err := client.Record.Create(cmd.Context(), id, poweradmin.RecordCreateOpts{
					Name:    name,
					Type:    "NS",
					Content: ns,
					TTL:     ttl,
				})
				if err != nil {
					return fmt.Errorf("created zone %s (id %d) and %d of %d NS records, failed to create NS record for %s: %w",
						name, id, i, len(nameservers), ns, err)
				}
			}

			outputStr, _ := cmd.Flags().GetString("output")
			outputFmt := output.ParseFormat(outputStr)

			if outputFmt.IsStructured() {
				result := map[string]any{
					"id":          id,
					"name":        name,
					"type":        zoneType,
					"nameservers": nameservers,
					"ttl":         ttl,
				}
				if created.DNSSEC != nil {
					result["dnssec"] = string(*created.DNSSEC)
				}
				if hidden := created.ShadowedRecords; hidden != nil {
					records := make([]map[string]string, 0, len(hidden.Records))
					for _, record := range hidden.Records {
						records = append(records, map[string]string{"name": record.Name, "type": record.Type})
					}
					result["shadowed_records"] = map[string]any{"parent_zone": hidden.ParentZone, "records": records}
				}
				return base.PrintFormatted(cmd, outputFmt, result)
			}

			if base.IsQuiet(cmd) {
				fmt.Fprintln(cmd.OutOrStdout(), id)
				return nil
			}

			fmt.Fprintf(cmd.OutOrStdout(), "created zone %s (id %d)\n", name, id)
			if created.DNSSEC != nil && *created.DNSSEC == poweradmin.ZoneSigningSigned {
				fmt.Fprintln(cmd.OutOrStdout(), "DNSSEC: signed")
			}
			return nil
		},
	}

	cmd.Flags().String("type", "NATIVE", "Zone type. One of: NATIVE|MASTER|SLAVE")
	cmd.Flags().Bool("enable-dnssec", false, "Request DNSSEC signing during zone creation")
	cmd.Flags().Int("template-id", 0, "Zone template ID to apply during creation")
	cmd.Flags().StringSlice("nameserver", []string{}, "Nameserver to add (comma-separated or multiple flags)")
	cmd.Flags().Int("ttl", 3600, "TTL for the created NS records")
	cmd.Flags().StringP("output", "o", "table", "Output format. One of: table|json|yaml")
	cmd.Flags().BoolP("quiet", "q", false, "Only print the ID of the created zone")
	cmd.Flags().BoolP("interactive", "i", false, "Prompt interactively for missing values (feature preview)")
	return cmd
}

// Keep warnings visible even when stdout is reserved for an ID or structured data.
func printCreationWarnings(cmd *cobra.Command, created *poweradmin.ZoneCreateResult, requested bool) {
	w := cmd.ErrOrStderr()
	if created.DNSSEC == nil {
		if requested {
			fmt.Fprintf(w, "warning: server did not report a DNSSEC signing outcome for zone %d\n", created.ZoneID)
		}
	} else if *created.DNSSEC != poweradmin.ZoneSigningSigned {
		fmt.Fprintf(w, "warning: DNSSEC signing outcome for zone %d: %q\n", created.ZoneID, *created.DNSSEC)
	}
	if hidden := created.ShadowedRecords; hidden != nil {
		for _, record := range hidden.Records {
			fmt.Fprintf(w, "warning: zone %d shadows %q %q in parent zone %q\n", created.ZoneID, record.Name, record.Type, hidden.ParentZone)
		}
	}
}
