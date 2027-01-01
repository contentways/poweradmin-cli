// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package records_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/records"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
	"gopkg.in/yaml.v3"
)

func TestBulkValidation(t *testing.T) {
	for _, doc := range []string{"", "operations: []", "operations: [null]", "operations: [{action: update, id: x}]", "operations: [{action: delete, id: x, disabled: false}]", "operations: [{action: delete, id: x, typo: 1}]", "operations: [{action: delete, id: x}]\n---\n{}", "operations: [{action: update, id: x, ttl: -1}]", "operations: [{action: create, name: a, type: TXT, content: abc, create_ptr: true}]", "operations: [{action: create, content: abc}]", "operations: [{action: delete}]"} {
		fx := testutil.NewFixtureWithMocks(t, nil, nil)
		cmd := records.NewBulkCmd(fx.State)
		cmd.SetIn(strings.NewReader(doc))
		if err := fx.Run(cmd, []string{"apply", "--zone-id", "1", "--file", "-", "--yes"}); err == nil {
			t.Errorf("accepted %q", doc)
		}
	}
}

func TestBulkPreview(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Operations []map[string]any
			Comment    string
			Dry        bool `json:"dry_run"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !body.Dry || body.Comment != "reason" || r.URL.Path != "/api/v2/zones/5/records/bulk" || r.Method != "POST" {
			t.Errorf("bad preview: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			if len(body.Operations) != 1 || len(body.Operations[0]) != 1 {
				t.Error("expected incomplete probe")
			}
			w.WriteHeader(400)
			fmt.Fprint(w, `{"success":false,"message":"batch failed","data":{"total_operations":1,"created":0,"updated":0,"deleted":0,"failed":1,"errors":["missing required field"],"dry_run":true}}`)
			return
		}
		ops := body.Operations
		if len(ops) != 3 || ops[0]["create_ptr"] != true || ops[0]["comment"] != "note" || ops[1]["comment"] != "" || ops[1]["ttl"] != float64(0) || ops[1]["priority"] != float64(0) || ops[1]["disabled"] != false || ops[2]["id"] != "8" {
			t.Errorf("incorrect batch: %+v", ops)
		}
		fmt.Fprint(w, `{"success":true,"data":{"total_operations":3,"created":1,"updated":1,"deleted":1,"failed":0,"warnings":["PTR unavailable"],"dry_run":true}}`)
	}))
	defer server.Close()
	fx := testutil.NewFixture(t)
	fx.State.URL = server.URL
	cmd := records.NewBulkCmd(fx.State)
	cmd.SetIn(strings.NewReader(`operations:
 - {action: create, name: www, type: a, content: 192.0.2.1, comment: note, create_ptr: true}
 - {action: update, id: 7, ttl: 0, priority: 0, disabled: false, comment: ""}
 - {action: delete, id: 8}`))
	err := fx.Run(cmd, []string{"apply", "--zone-id", "5", "-f", "-", "--dry-run", "--reason", "reason", "-o", "json"})
	if err != nil || calls.Load() != 2 || !json.Valid(fx.Stdout.Bytes()) || !strings.Contains(fx.Stderr.String(), "PTR unavailable") {
		t.Fatalf("%v %s %s", err, fx.Stdout, fx.Stderr)
	}
}

func TestBulkWrite(t *testing.T) {
	fx := recordFixture(t, "POST", "/bulk", map[string]any{"operations": []any{map[string]any{"action": "delete", "id": "r"}}}, `{"total_operations":1,"created":0,"updated":0,"deleted":1,"failed":0}`)
	cmd := records.NewBulkCmd(fx.State)
	cmd.SetIn(strings.NewReader(`{"operations":[{"id":"r"}]}`))
	if err := fx.Run(cmd, []string{"delete", "--zone-id", "5", "-f", "-", "--yes"}); err != nil || !strings.Contains(fx.Stdout.String(), "1 deleted") {
		t.Fatal(err, fx.Stdout)
	}
}

func TestRecordConditionsCannotFallBack(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("unexpected write: %s", r.Method)
		}
		fmt.Fprint(w, `{"success":true,"data":{"record":{"id":"x","name":"www","type":"A"}}}`)
	}))
	defer server.Close()
	for _, args := range [][]string{
		{"create", "--type", "A", "--name", "www", "--content", "192.0.2.1"},
		{"update", "--id", "x", "--comment", "test"},
		{"delete", "--id", "x", "--yes"},
	} {
		fx := testutil.NewFixture(t)
		fx.State.URL = server.URL
		err := fx.Run(records.NewRecordsCommand(fx.State), append(args, "--zone-id", "1", "--if-match", `"`+strings.Repeat("a", 64)+`"`))
		if err == nil || !strings.Contains(err.Error(), "conditional write withheld") {
			t.Errorf("%v: %v", args, err)
		}
	}
}

func TestBulkRejectsLossyDocuments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid batch submitted") }))
	defer server.Close()
	for _, doc := range []string{
		"operations: [null, {action: delete, id: x}]",
		"operations: [{action: update, id: x, ttl: 3.5}]",
		"operations: [{action: update, id: x, disabled: 'false'}]",
		"operations: [{action: update, id: x, disabled: false, content: ''}]",
		"operations: [{action: update, id: x, ttl: 300, comment: null}]",
		"operations: [{action: delete, id: x, create_ptr: false}]",
		"operations: [{action: delete, id: x, name: ''}]",
		"operations: [{action: delete, id: x, id: y}]",
		"operations: [{action: delete, id: x}, {action: update, id: y, priority: 1.99}]",
	} {
		fx := testutil.NewFixture(t)
		fx.State.URL = server.URL
		cmd := records.NewBulkCmd(fx.State)
		cmd.SetIn(strings.NewReader(doc))
		if err := fx.Run(cmd, []string{"apply", "--zone-id", "1", "-f", "-", "--yes"}); err == nil {
			t.Errorf("accepted %q", doc)
		}
	}
}

func TestBulkPartialFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		fmt.Fprint(w, `{"success":false,"message":"Bulk operations failed","data":{"total_operations":2,"created":1,"updated":0,"deleted":0,"failed":1,"errors":["invalid IP"],"warnings":["PTR unavailable"]}}`)
	}))
	defer server.Close()
	for _, format := range []string{"json", "yaml", "table"} {
		fx := testutil.NewFixture(t)
		fx.State.URL = server.URL
		cmd := records.NewBulkCmd(fx.State)
		cmd.SetIn(strings.NewReader("operations: [{name: www, type: A, content: 192.0.2.1}, {name: other, type: A, content: invalid}]"))
		err := fx.Run(cmd, []string{"create", "--zone-id", "1", "-f", "-", "--yes", "-o", format})
		if err == nil || !strings.Contains(fx.Stderr.String(), "already") || !strings.Contains(fx.Stderr.String(), "invalid IP") {
			t.Fatal(err, fx.Stderr)
		}
		if format == "table" {
			if !strings.Contains(fx.Stdout.String(), "1 created") {
				t.Fatal(fx.Stdout)
			}
		} else {
			var report struct {
				Success          *bool
				Created, Failed  int
				Errors, Warnings []string
			}
			if err := yaml.Unmarshal(fx.Stdout.Bytes(), &report); err != nil || report.Success == nil || *report.Success || report.Created != 1 || report.Failed != 1 || len(report.Errors) != 1 || len(report.Warnings) != 1 {
				t.Fatal(err, fx.Stdout)
			}
		}
	}
}
