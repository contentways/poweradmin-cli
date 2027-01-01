// SPDX-License-Identifier: Apache-2.0

package records_test

import (
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/records"
)

func TestNewRecordsCommand(t *testing.T) {
	cmd := records.NewRecordsCommand(nil)

	if cmd.Use != "records" {
		t.Fatalf("Use = %q", cmd.Use)
	}

	if len(cmd.Commands()) != 6 {
		t.Fatalf("got %d subcommands, want 6", len(cmd.Commands()))
	}
}
