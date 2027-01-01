// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package rrsets_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/contentways/poweradmin-cli/v3/internal/cmd/rrsets"
	"github.com/contentways/poweradmin-cli/v3/internal/testutil"
)

const set = `{"name":"www","type":"A","ttl":300,"records":[{"content":"192.0.2.1","priority":0,"disabled":false}]}`
const tag = `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"`

func execute(t *testing.T, url, doc string, args ...string) (string, error) {
	t.Helper()
	fx := testutil.NewFixture(t)
	fx.State.URL = url
	cmd := rrsets.NewCommand(fx.State)
	cmd.SetIn(strings.NewReader(doc))
	err := fx.Run(cmd, append(args, "--zone-id", "1"))
	return fx.Stdout.String(), err
}

func TestVersionedWrites(t *testing.T) {
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", tag)
		if r.Method == "GET" && r.URL.Path == "/api/v2/zones/1" {
			fmt.Fprint(w, `{"success":true,"data":{"zone":{"id":1,"name":"example.org"}}}`)
			return
		}
		if r.Method != "GET" {
			writes.Add(1)
			if r.Header.Get("If-Match") != tag {
				t.Error("missing condition")
			}
			if r.Method == "DELETE" {
				w.WriteHeader(204)
				return
			}
		}
		fmt.Fprint(w, `{"success":true,"data":{"rrset":`+set+`}}`)
	}))
	defer server.Close()
	args := []string{"--name", "www", "--type", "a"}
	out, err := execute(t, server.URL, "", append([]string{"get", "-o", "json"}, args...)...)
	var v struct{ ETag string }
	if err != nil || json.Unmarshal([]byte(out), &v) != nil || v.ETag != tag {
		t.Fatal(out, err)
	}
	for _, version := range []string{"", strings.ReplaceAll(tag, "a", "b"), v.ETag} {
		_, err = execute(t, server.URL, set, "replace", "-f", "-", "--yes", "--if-match", version)
		if (err == nil) != (version == tag) {
			t.Errorf("version %s: %v", version, err)
		}
	}
	out, err = execute(t, server.URL, "", append([]string{"delete", "--yes", "--if-match", tag, "-o", "yaml"}, args...)...)
	if err != nil || !strings.Contains(out, "deleted") || writes.Load() != 2 {
		t.Fatal(out, err, writes.Load())
	}
}

func TestListAndGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/rrsets") {
			if r.URL.Query().Get("type") != "A" || r.URL.Query().Get("sort") != "name:desc" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"success":true,"data":{"rrsets":[`+set+`]}}`)
			return
		}
		fmt.Fprint(w, `{"success":true,"data":{"rrset":`+set+`}}`)
	}))
	defer server.Close()
	for _, args := range [][]string{{"list", "--sort", "name", "--order", "desc", "--query", "192", "--type", "a", "-o", "json"}, {"get", "--type", "a", "--name", "www"}} {
		out, err := execute(t, server.URL, "", args...)
		if err != nil || !strings.Contains(out, "192.0.2.1") {
			t.Fatal(out, err)
		}
	}
}

func TestPreview(t *testing.T) {
	file := filepath.Join(t.TempDir(), "change.yaml")
	if err := os.WriteFile(file, []byte("name: www\ntype: A\nttl: 300\nrecords:\n - content: 192.0.2.1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, supported := range []bool{false, true} {
		var writes atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if string(body) == `{"dry_run":"invalid"}` {
				w.WriteHeader(400)
				if supported {
					fmt.Fprint(w, `{"success":false,"data":null,"message":"Field 'dry_run' must be a boolean"}`)
				}
				return
			}
			writes.Add(1)
			if !strings.Contains(string(body), `"dry_run":true`) {
				t.Error("unexpected write")
			}
			fmt.Fprint(w, `{"success":true,"data":{"dry_run":true,"changes":{"added":[{"content":"192.0.2.1","ttl":300,"priority":0,"disabled":false}],"removed":[],"unchanged":[]}}}`)
		}))
		defer server.Close()
		for _, format := range []string{"table", "json"} {
			out, err := execute(t, server.URL, "", "replace", "--file", file, "--dry-run", "-o", format)
			if supported && (err != nil || !strings.Contains(out, "added")) || !supported && (err == nil || writes.Load() != 0) {
				t.Fatal(out, err, writes.Load())
			}
		}
	}
}

func TestRejectUnsafeChanges(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL)
	}))
	defer server.Close()
	for _, args := range [][]string{
		{"delete", "--name", "../records", "--type", "A", "--yes"},
		{"delete", "--name", "www", "--type", "A"},
		{"replace", "-f", "-"},
		{"replace", "-f", "-", "--dry-run", "--yes"},
		{"replace", "-f", "-", "--dry-run", "--if-match", tag},
	} {
		if _, err := execute(t, server.URL, set, args...); err == nil {
			t.Error(args)
		}
	}
	for _, doc := range []string{
		"{}",
		strings.Replace(set, "300", "300.5", 1),
		strings.Replace(set, "[", "[null,", 1),
		strings.Replace(set, "false", "null", 1),
		strings.Replace(set, `"priority":0`, `"priority":1.5`, 1),
		strings.Replace(set, "{", `{"etag":"*",`, 1),
		strings.Replace(set, "192.0.2.1", "", 1),
		strings.Replace(set, "300", "-1", 1),
	} {
		if _, err := execute(t, server.URL, doc, "replace", "-f", "-", "--yes"); err == nil {
			t.Error(doc)
		}
	}
	out, err := execute(t, "http://127.0.0.1:1", "", "delete", "--name", "www", "--type", "A", "--dry-run")
	if err != nil || !strings.Contains(out, "Dry run") {
		t.Fatal(err, out)
	}
}

func TestVersionedRoundTrip(t *testing.T) {
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" {
			if r.Header.Get("If-Match") != tag {
				t.Error("lost document version")
			}
			writes.Add(1)
		}
		w.Header().Set("ETag", tag)
		fmt.Fprint(w, `{"success":true,"data":{"rrset":`+set+`}}`)
	}))
	defer server.Close()
	for _, format := range []string{"json", "yaml"} {
		doc, err := execute(t, server.URL, "", "get", "--name", "www", "--type", "A", "-o", format)
		if err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"--yes"}, {"--yes", "--if-match", tag}, {"--yes", "--if-match", "*"}, {"--dry-run"}} {
			_, err = execute(t, server.URL, doc, append([]string{"replace", "-f", "-"}, args...)...)
			valid := args[0] == "--yes" && (len(args) == 1 || args[2] == tag)
			if (err == nil) != valid {
				t.Fatal(args, err)
			}
		}
	}
	if writes.Load() != 4 {
		t.Fatal(writes.Load())
	}
}
