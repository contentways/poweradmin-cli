// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package apikeys_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/apikeys"
	"github.com/contentways/poweradmin-cli/v3/internal/state"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
	"gopkg.in/yaml.v3"
)

const metadata = `{"id":7,"name":"reader","owner_id":1,"created_at":"2027-01-01T10:00:00Z","expires_at":"2031-01-01T00:00:00Z","last_used_at":null,"disabled":false,"read_only":true,"allowed_operations":["view"],"zone_ids":[1],"permission_template_id":9,"status":"active","secret_key":"single-use-fixture"}`

func fixture(t *testing.T, handler http.HandlerFunc) *testutil.Fixture {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	fx := testutil.NewFixture(t)
	sdk, err := poweradmin.NewClient(poweradmin.WithHTTPClient(srv.Client()), poweradmin.WithBaseURL(srv.URL), poweradmin.WithAPIKey("caller-fixture"), poweradmin.WithDebugWriter(fx.Stderr))
	if err != nil {
		t.Fatal(err)
	}
	fx.State.MockClient = &state.Client{APIKey: &sdk.APIKey, APIKeyTemplate: sdk.APIKey.PermissionTemplates()}
	return fx
}

func execute(t *testing.T, fx *testutil.Fixture, args ...string) error {
	t.Helper()
	fx.Stdout.Reset()
	fx.Stderr.Reset()
	err := fx.Run(apikeys.NewCommand(), args)
	out := fx.Stdout.String() + fx.Stderr.String() + fmt.Sprint(err)
	for _, secret := range []string{"single-use-fixture", "caller-fixture", "secret_key"} {
		if strings.Contains(out, secret) {
			t.Fatal("sensitive output")
		}
	}
	return err
}

func TestIssue(t *testing.T) {
	var calls atomic.Int32
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body map[string]any
		if r.Method != "POST" || r.URL.Path != "/api/v2/api-keys" || json.NewDecoder(r.Body).Decode(&body) != nil || body["read_only"] != true || body["permission_template_id"] != float64(9) || body["expires_at"] != "2031-01-01T00:00:00Z" {
			t.Error("wrong creation request")
		}
		w.WriteHeader(201)
		fmt.Fprintf(w, `{"success":true,"data":%s}`, metadata)
	})
	dir := t.TempDir()
	path := filepath.Join(dir, "reader")
	args := []string{"create", "--yes", "--name", "reader", "--zone-ids", "1", "--read-only", "--operations", "view", "--owner-id", "1", "--template-id", "9", "--expires-at", "2031-01-01T01:00:00+01:00", "-o", "json", "--secret-file"}
	if err := execute(t, fx, append(args, path)...); err != nil || !json.Valid(fx.Stdout.Bytes()) {
		t.Fatal(err)
	}
	if err := execute(t, fx, append(args, path)...); err == nil {
		t.Error("overwrote a secret")
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := execute(t, fx, append(args, link)...); err == nil {
		t.Error("followed symlink")
	}
	data, err := os.ReadFile(path)
	info, statErr := os.Stat(path)
	if err != nil || statErr != nil || string(data) != "single-use-fixture" || info.Mode().Perm() != 0600 || calls.Load() != 1 {
		t.Error("incorrect secret storage")
	}
}

func TestNoSecretOnFailure(t *testing.T) {
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		fmt.Fprint(w, `{"success":false,"message":"caller-fixture"}`)
	})
	path := filepath.Join(t.TempDir(), "token")
	if err := execute(t, fx, "create", "--yes", "--name", "reader", "--secret-file", path); err == nil {
		t.Fatal("accepted rejection")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("left an incomplete file")
	}
}

func TestValidationBeforeWrites(t *testing.T) {
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected request") })
	for _, args := range [][]string{
		{"revoke", "--id", "1"}, {"disable", "--id", "0", "--yes"}, {"create", "--name", "x", "--yes", "--secret-file", "-"},
		{"update", "--id", "1", "--yes", "--operations="}, {"update", "--id", "1", "--yes", "--zone-ids", "1", "--all-zones"},
		{"update", "--id", "1", "--yes", "--expires-at", "2030-01-01T10:00:00.1Z"},
		{"templates", "delete", "--id", "1"}, {"templates", "update", "--id", "1", "--yes", "--permissions", "43", "--clear-permissions"},
		{"templates", "get", "--id", "1", "--name", "x"},
	} {
		if err := execute(t, fx, args...); err == nil {
			t.Fatal(args)
		}
	}
	fx = testutil.NewFixture(t)
	fx.State.URL = "http://127.0.0.1:1"
	if err := execute(t, fx, "list"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatal(err)
	}
}

func TestMetadataAndScope(t *testing.T) {
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		data := metadata
		if r.URL.Path == "/api/v2/api-keys" {
			data = "[" + data + "]"
		}
		fmt.Fprintf(w, `{"success":true,"data":%s}`, data)
	})
	for _, args := range [][]string{{"list"}, {"get", "--id", "7"}, {"list", "-o", "json"}, {"get", "--id", "7", "-o", "yaml"}} {
		if err := execute(t, fx, args...); err != nil || !strings.Contains(fx.Stdout.String(), "reader") {
			t.Fatal(args, err)
		}
	}
	var key map[string]any
	if err := yaml.Unmarshal(fx.Stdout.Bytes(), &key); err != nil || key["read_only"] != true || key["last_used_at"] != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		op    string
		extra []string
		want  bool
	}{
		{"view", nil, true}, {"view", []string{"--acme-only"}, false}, {"view", []string{"--record-types", "TXT"}, false}, {"view", []string{"--record-names", "other.example.test"}, false}, {"replace", nil, false}, {"update", nil, false},
	} {
		args := []string{"check-scope", "--id", "7", "--zone-id", "1", "--zone-name", "example.test", "--name", "www.example.test", "--type", "A", "--operation", tc.op, "-o", "json"}
		if err := execute(t, fx, append(args, tc.extra...)...); err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if json.Unmarshal(fx.Stdout.Bytes(), &result) != nil || result["scope_matches"] != tc.want || result["authorization_checked"] != false {
			t.Error(tc)
		}
	}
}

func TestLifecycle(t *testing.T) {
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			w.WriteHeader(204)
			return
		}
		var patch map[string]any
		if r.Method != "PATCH" || json.NewDecoder(r.Body).Decode(&patch) != nil || len(patch) != 1 {
			t.Error("not a partial patch")
		}
		data := metadata
		if patch["disabled"] == true {
			data = strings.ReplaceAll(strings.Replace(data, `"disabled":false`, `"disabled":true`, 1), `"active"`, `"disabled"`)
		} else if patch["name"] == "new" {
			data = strings.Replace(data, "reader", "new", 1)
		} else {
			t.Error("wrong patch")
		}
		fmt.Fprintf(w, `{"success":true,"data":%s}`, data)
	})
	for _, args := range [][]string{{"update", "--name", "new"}, {"disable"}, {"revoke"}} {
		if err := execute(t, fx, append(args, "--id", "7", "--yes", "-o", "json")...); err != nil || !json.Valid(fx.Stdout.Bytes()) {
			t.Fatal(err)
		}
	}
}

func TestTemplates(t *testing.T) {
	const tpl = `{"id":9,"name":"dns","descr":"records","template_type":"api_key","permissions":[{"id":43,"name":"view","descr":"View zones"}]}`
	var cleared atomic.Bool
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && r.URL.Path == "/api/v2/permission-templates" {
			if r.URL.Query().Get("type") != "api_key" {
				t.Error("wrong type")
			}
			fmt.Fprintf(w, `{"success":true,"data":{"templates":[%s]}}`, tpl)
			return
		}
		if r.Method == "GET" {
			data := tpl
			if cleared.Load() {
				data = strings.Replace(data, `[{"id":43,"name":"view","descr":"View zones"}]`, "[]", 1)
			}
			fmt.Fprintf(w, `{"success":true,"data":{"template":%s}}`, data)
			return
		}
		if r.Method == "DELETE" {
			fmt.Fprint(w, `{"success":true,"data":null}`)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["template_type"] != "api_key" || body["name"] != "dns" || body["descr"] != "records" {
			t.Error("bad template body")
		}
		if r.Method == "POST" {
			w.WriteHeader(201)
			fmt.Fprint(w, `{"success":true,"data":{"id":9}}`)
			return
		}
		if grants, ok := body["permissions"].([]any); ok {
			if len(grants) != 0 {
				t.Error("expected explicit clear")
			}
			cleared.Store(true)
		}
		fmt.Fprint(w, `{"success":true,"data":null}`)
	})
	for _, args := range [][]string{
		{"create", "--name", "dns", "--description", "records", "--permissions", "43", "--yes"},
		{"list", "--query", "dns"}, {"get", "--id", "9"}, {"get", "--name", "dns", "-o", "json"},
		{"update", "--id", "9", "--description", "records", "--yes"},
		{"update", "--id", "9", "--clear-permissions", "--yes"},
		{"delete", "--id", "9", "--yes"},
	} {
		if err := execute(t, fx, append([]string{"templates"}, args...)...); err != nil || fx.Stdout.Len() == 0 {
			t.Fatal(args, err)
		}
	}
	if !cleared.Load() {
		t.Fatal("did not clear permissions")
	}
}

func TestDecimalIDsOnly(t *testing.T) {
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) { t.Errorf("unexpected request %s", r.URL) })
	for _, id := range []string{"010", "0x10", "+1", "0", "2147483648", "-1", "1_0"} {
		for _, args := range [][]string{
			{"revoke", "--id", id, "--yes"},
			{"templates", "delete", "--id", id, "--yes"},
			{"templates", "update", "--id", "7", "--permissions", "43," + id, "--yes"},
			{"update", "--id", "7", "--template-id", id, "--yes"},
			{"update", "--id", "7", "--zone-ids", "1," + id, "--yes"},
			{"create", "--name", "x", "--owner-id", id, "--yes", "--secret-file", filepath.Join(t.TempDir(), "token")},
			{"check-scope", "--id", "7", "--operation", "view", "--zone-id", id, "--zone-name", "example.test", "--name", "www.example.test", "--type", "A"},
		} {
			if err := execute(t, fx, args...); err == nil {
				t.Error(args)
			}
		}
	}
}

func TestOperationScopeEncoding(t *testing.T) {
	for _, ops := range []string{"null", "[]", `["view"]`} {
		fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"success":true,"data":%s}`, strings.Replace(metadata, `["view"]`, ops, 1))
		})
		for _, format := range []string{"json", "yaml"} {
			if err := execute(t, fx, "get", "--id", "7", "-o", format); err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err := yaml.Unmarshal(fx.Stdout.Bytes(), &fields); err != nil {
				t.Fatal(err)
			}
			value, present := fields["allowed_operations"]
			encoded, err := json.Marshal(value)
			if !present || err != nil || string(encoded) != ops {
				t.Errorf("%s: got %s, expected %s", format, encoded, ops)
			}
		}
	}
}

func TestTemplatePatchReadsOnceBeforeWrite(t *testing.T) {
	var reads atomic.Int32
	fx := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			reads.Add(1)
			fmt.Fprint(w, `{"success":true,"data":{"template":{"id":9,"name":"latest","descr":"records","template_type":"api_key","permissions":[{"id":43,"name":"view","descr":"Read"}]}}}`)
			return
		}
		var body map[string]any
		if reads.Load() != 1 || json.NewDecoder(r.Body).Decode(&body) != nil || body["name"] != "latest" || body["descr"] != "records" {
			t.Error("wrong snapshot")
		}
		fmt.Fprint(w, `{"success":true,"data":null}`)
	})
	if err := execute(t, fx, "templates", "update", "--id", "9", "--permissions", "43", "--yes"); err != nil || reads.Load() != 2 {
		t.Fatal(err, reads.Load())
	}
}
