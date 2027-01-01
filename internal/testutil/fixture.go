// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0

// Package testutil provides shared test helpers for the poweradmin-cli commands.
// It follows the fixture pattern used by hetznercloud/cli — each test creates
// a Fixture that wires up a mock State and exposes a Run method to execute
// commands and assert their output.
package testutil

import (
	"bytes"
	"context"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/spf13/cobra"
)

// Fixture holds the test state and output buffers for a single command test.
type Fixture struct {
	State  *state.State
	Stdout *bytes.Buffer
	Stderr *bytes.Buffer
}

// NewFixture creates a new Fixture with real (but unused) credentials.
// Use NewFixtureWithMocks to inject mock sub-clients.
func NewFixture(t *testing.T) *Fixture {
	t.Helper()
	return &Fixture{
		State:  state.New("https://test.example.com", "test-key"),
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	}
}

// NewFixtureWithMocks injects the zone and record services.
func NewFixtureWithMocks(t *testing.T, zone state.ZoneClient, record state.RecordClient) *Fixture {
	t.Helper()
	return NewFixtureWithAllMocks(t, zone, record, nil, nil, nil)
}

// Run executes the given Cobra command with the provided arguments.
// The State is injected into the context so all subcommands can access it
// via state.FromContext(cmd.Context()).
func (f *Fixture) Run(cmd *cobra.Command, args []string) error {
	ctx := f.State.WithContext(context.Background())
	cmd.SetContext(ctx)
	cmd.SetOut(f.Stdout)
	cmd.SetErr(f.Stderr)
	cmd.SetArgs(args)

	// Disable usage printing on error to keep test output clean.
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	return cmd.Execute()
}

// NewFixtureWithAllMocks creates a Fixture with mock Zone, Record, User, Group
// and PermissionTemplate clients.
func NewFixtureWithAllMocks(t *testing.T, zone state.ZoneClient, record state.RecordClient, user state.UserClient, group state.GroupClient, permTemplate state.PermissionTemplateClient) *Fixture {
	t.Helper()
	f := NewFixture(t)
	f.State.MockClient = &state.Client{Zone: zone, Record: record, User: user, Group: group, PermissionTemplate: permTemplate}
	return f
}

// WithServer injects a mock Server client into the fixture's client. The
// fixture must have been created with NewFixtureWithMocks or
// NewFixtureWithAllMocks.
func (f *Fixture) WithServer(server state.ServerClient) *Fixture {
	f.State.MockClient.Server = server
	return f
}

// WithDNSSEC injects a mock DNSSEC client into the fixture's client. The
// fixture must have been created with NewFixtureWithMocks or
// NewFixtureWithAllMocks.
func (f *Fixture) WithDNSSEC(dnssec state.DNSSECClient) *Fixture {
	f.State.MockClient.DNSSEC = dnssec
	return f
}
