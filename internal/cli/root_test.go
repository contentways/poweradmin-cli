// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package cli_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cli"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func TestNewRootCommand(t *testing.T) {
	s := state.New(
		"https://dns.example.com",
		"secret",
	)

	cmd := cli.NewRootCommand(s)

	if cmd.Use != "poweradmin" {
		t.Fatalf("Use = %q", cmd.Use)
	}

	if len(cmd.Commands()) != 9 {
		t.Fatalf("got %d commands, want 9", len(cmd.Commands()))
	}
}

// TestRootCommandPersistentFlagsExist verifies that --url, --api-key, and
// --verbose (with their short forms) are registered on the root command.
func TestRootCommandPersistentFlagsExist(t *testing.T) {
	s := state.New("https://dns.example.com", "secret")
	cmd := cli.NewRootCommand(s)

	for _, name := range []string{"url", "api-key", "verbose"} {
		if cmd.PersistentFlags().Lookup(name) == nil {
			t.Errorf("expected persistent flag --%s to be registered", name)
		}
	}

	shorthands := map[string]string{"u": "url", "k": "api-key", "v": "verbose"}
	for short, long := range shorthands {
		f := cmd.PersistentFlags().ShorthandLookup(short)
		if f == nil {
			t.Errorf("expected shorthand -%s to be registered", short)
			continue
		}
		if f.Name != long {
			t.Errorf("expected -%s to map to --%s, got --%s", short, long, f.Name)
		}
	}
}

// TestRootCommandURLFlagOverridesState verifies that --url takes precedence
// over the URL the State was constructed with (simulating config/env values).
func TestRootCommandURLFlagOverridesState(t *testing.T) {
	s := state.New("https://config.example.com", "secret")
	cmd := cli.NewRootCommand(s)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--url", "https://flag.example.com", "version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.URL != "https://flag.example.com" {
		t.Errorf("expected URL to be overridden to https://flag.example.com, got %q", s.URL)
	}
}

// TestRootCommandAPIKeyFlagOverridesState verifies that --api-key takes
// precedence over the API key the State was constructed with.
func TestRootCommandAPIKeyFlagOverridesState(t *testing.T) {
	s := state.New("https://config.example.com", "config-key")
	cmd := cli.NewRootCommand(s)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--api-key", "flag-key", "version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.APIKey != "flag-key" {
		t.Errorf("expected APIKey to be overridden to flag-key, got %q", s.APIKey)
	}
}

// TestRootCommandVerboseFlagEnablesState verifies that --verbose sets
// State.Verbose to true.
func TestRootCommandVerboseFlagEnablesState(t *testing.T) {
	s := state.New("https://dns.example.com", "secret")
	cmd := cli.NewRootCommand(s)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--verbose", "version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !s.Verbose {
		t.Error("expected Verbose to be true after --verbose flag")
	}
}

// TestRootCommandNoFlagsPreservesState verifies that omitting --url,
// --api-key, and --verbose leaves the State exactly as constructed —
// config/env-sourced values are not clobbered by absent flags.
func TestRootCommandNoFlagsPreservesState(t *testing.T) {
	s := state.New("https://config.example.com", "config-key")
	cmd := cli.NewRootCommand(s)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.URL != "https://config.example.com" {
		t.Errorf("expected URL to remain https://config.example.com, got %q", s.URL)
	}
	if s.APIKey != "config-key" {
		t.Errorf("expected APIKey to remain config-key, got %q", s.APIKey)
	}
	if s.Verbose {
		t.Error("expected Verbose to remain false")
	}
}

// Exercise flag resolution and error propagation through the real SDK.
func TestListCommandUsesFlagCredentials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/zones" || r.Header.Get("Authorization") != "Bearer flag-token" {
			t.Error("expected SDK v5 request with the command-line token")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"success":false,"message":"access denied","data":{"secret":"private diagnostic"}}`)
	}))
	defer server.Close()

	cmd := cli.NewRootCommand(state.New("invalid", "config-token"))
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"zones", "list", "--url", server.URL, "--api-key", "flag-token", "-o", "json"})
	err := cmd.Execute()
	var apiErr *poweradmin.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected wrapped HTTP 403, got %v", err)
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "access denied") {
		t.Fatalf("expected an error on stderr only, got %q and %q", stdout.String(), stderr.String())
	}
	for _, secret := range []string{"private diagnostic", "flag-token", "config-token"} {
		if strings.Contains(stderr.String(), secret) {
			t.Error("sensitive data in CLI error")
		}
	}
}
