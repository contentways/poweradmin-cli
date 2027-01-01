// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package records_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/records"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

func recordFixture(t *testing.T, method, suffix string, body map[string]any, response string) *testutil.Fixture {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method || r.URL.Path != "/api/v2/zones/5/records"+suffix {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		if body != nil {
			var got map[string]any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !reflect.DeepEqual(got, body) {
				t.Errorf("request body %v, want %v (decode error %v)", got, body, err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"success":true,"data":`+response+`}`)
	}))
	t.Cleanup(server.Close)
	fx := testutil.NewFixture(t)
	fx.State.URL = server.URL
	return fx
}

func TestCreateCommentAndPTR(t *testing.T) {
	for _, tc := range []struct {
		name, result string
		confirmed    bool
	}{
		{"stored", `{"record":{"id":"a","comment":"ops","ptr_created":true}}`, true},
		{"legacy", `{"record":{"id":"a"}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := recordFixture(t, "POST", "", map[string]any{
				"name": "www", "content": "192.0.2.1", "type": "A", "ttl": float64(300), "comment": "ops", "create_ptr": true,
			}, tc.result)
			err := fx.Run(records.NewCreateCmd(), []string{"--zone-id", "5", "--name", "www", "--content", "192.0.2.1", "--type", "A", "--ttl", "300", "--comment", "ops", "--create-ptr", "-o", "json"})
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(fx.Stdout.Bytes(), &got); err != nil || got["ptr_created"] != tc.confirmed || (got["comment"] == "ops") != tc.confirmed {
				t.Fatalf("unexpected result %s", fx.Stdout)
			}
			if tc.confirmed && fx.Stderr.Len() != 0 || !tc.confirmed && (!strings.Contains(fx.Stderr.String(), "PTR") || !strings.Contains(fx.Stderr.String(), "comment")) {
				t.Fatalf("unexpected diagnostics %q", fx.Stderr)
			}
		})
	}
}

func TestUpdateCommentAndPTR(t *testing.T) {
	for _, tc := range []struct {
		name   string
		flags  []string
		body   map[string]any
		result string
		want   string
	}{
		{"omit", []string{"--disabled=false"}, map[string]any{"disabled": false}, `{"record":{"id":"a","comment":"existing"}}`, "comment: existing"},
		{"clear", []string{"--comment="}, map[string]any{"comment": ""}, `{"record":{"id":"a","comment":null}}`, "id: a"},
		{"replace", []string{"--comment=team", "--update-ptr"}, map[string]any{"comment": "team", "update_ptr": true}, `{"record":{"id":"a","comment":"team","ptr_updated":true}}`, "ptr_updated: true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := recordFixture(t, "PUT", "/a", tc.body, tc.result)
			args := append([]string{"--zone-id", "5", "--id", "a", "-o", "yaml"}, tc.flags...)
			if err := fx.Run(records.NewUpdateCmd(nil), args); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(fx.Stdout.String(), tc.want) || fx.Stderr.Len() != 0 {
				t.Fatalf("stdout %q stderr %q", fx.Stdout, fx.Stderr)
			}
		})
	}
}

func TestGetStoredComment(t *testing.T) {
	fx := recordFixture(t, "GET", "", nil, `{"records":[{"id":"a","comment":"ops"}]}`)
	if err := fx.Run(records.NewGetCmd(nil), []string{"--zone-id", "5", "--id", "a"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fx.Stdout.String(), "Comment:  ops") {
		t.Fatalf("missing comment %q", fx.Stdout)
	}
}

func TestInvalidPTRType(t *testing.T) {
	fx := testutil.NewFixture(t)
	err := fx.Run(records.NewCreateCmd(), []string{"--zone-id", "5", "--type", "TXT", "--create-ptr"})
	if err == nil || !strings.Contains(err.Error(), "--create-ptr") {
		t.Fatalf("unexpected error %v", err)
	}
	err = fx.Run(records.NewUpdateCmd(nil), []string{"--zone-id", "5", "--id", "a", "--type", "MX", "--update-ptr"})
	if err == nil || !strings.Contains(err.Error(), "--update-ptr") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestGetMultilineComment(t *testing.T) {
	fx := recordFixture(t, "GET", "", nil, `{"records":[{"id":"a","comment":"ops\n\u001b[0m"}]}`)
	if err := fx.Run(records.NewGetCmd(nil), []string{"--zone-id", "5", "--id", "a"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fx.Stdout.String(), `"ops\n\x1b[0m"`) {
		t.Fatalf("unescaped comment %q", fx.Stdout)
	}
}

func TestClearCommentRequiresConfirmation(t *testing.T) {
	fx := recordFixture(t, "PUT", "/a", map[string]any{"comment": ""}, `{"record":{"id":"a"}}`)
	err := fx.Run(records.NewUpdateCmd(nil), []string{"--zone-id=5", "--id=a", "--comment=", "-o=json"})
	if err != nil || !strings.Contains(fx.Stderr.String(), "did not confirm") || !json.Valid(fx.Stdout.Bytes()) {
		t.Fatalf("error %v, stdout %q, stderr %q", err, fx.Stdout, fx.Stderr)
	}
}

func TestUnconfirmedRecordWriteProducesNoOutput(t *testing.T) {
	for _, method := range []string{"POST", "PUT"} {
		t.Run(method, func(t *testing.T) {
			var err error
			var fx *testutil.Fixture
			if method == "POST" {
				fx = recordFixture(t, method, "", nil, "{}")
				err = fx.Run(records.NewCreateCmd(), []string{"--zone-id=5", "--type=A", "--name=www", "--content=192.0.2.1", "--quiet"})
			} else {
				fx = recordFixture(t, method, "/a", nil, `{"record":{"id":""}}`)
				err = fx.Run(records.NewUpdateCmd(nil), []string{"--zone-id=5", "--id=a", "--ttl=300", "-o=json"})
			}
			if !errors.Is(err, poweradmin.ErrRecordWriteUnconfirmed) || fx.Stdout.Len() != 0 {
				t.Fatalf("error %v, stdout %q", err, fx.Stdout)
			}
		})
	}
}
