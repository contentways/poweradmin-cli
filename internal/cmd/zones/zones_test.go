// SPDX-License-Identifier: Apache-2.0

package zones_test

import (
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/zones"
)

func TestNewZonesCommand(t *testing.T) {
	cmd := zones.NewZonesCommand(nil)

	if cmd.Use != "zones" {
		t.Fatalf("Use = %q", cmd.Use)
	}

	if len(cmd.Commands()) != 11 {
		t.Fatalf("got %d subcommands, want 11", len(cmd.Commands()))
	}
}
