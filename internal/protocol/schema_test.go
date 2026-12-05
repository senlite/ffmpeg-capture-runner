// SPDX-License-Identifier: MIT

package protocol_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/senlite/ffmpeg-capture-runner/internal/protocol"
)

func TestSamplesMatchSchema(t *testing.T) {
	root := protocolRepoRoot(t)
	schemaPath := filepath.Join(root, "schema", "v1", "message.schema.json")
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	required := []string{
		"request-record.json",
		"request-still.json",
		"request-still-session.json",
		"request-stop.json",
		"request-status.json",
		"request-probe.json",
		"request-devices.json",
		"request-recover.json",
		"request-health.json",
		"request-version.json",
		"response-ok.json",
		"response-error.json",
		"response-health.json",
		"event-started.json",
		"event-progress.json",
		"event-warning.json",
		"event-stopping.json",
		"event-finalised.json",
		"result-still-during.json",
	}
	dir := filepath.Join(root, "schema", "v1", "samples")
	for _, name := range required {
		if strings.Contains(strings.ToLower(name), "http") {
			t.Fatalf("http message is out of scope: %s", name)
		}
		validateFile(t, schema, filepath.Join(dir, name))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.Name()), "http") {
			t.Fatalf("http schema sample %s", entry.Name())
		}
	}
}

func TestGoEnvelopesMatchSchema(t *testing.T) {
	root := protocolRepoRoot(t)
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(filepath.Join(root, "schema", "v1", "message.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	samples := []any{
		protocol.Request{ID: "1", Op: "health", Args: map[string]any{}},
		protocol.Response{ID: "1", OK: false, Error: &protocol.ErrorBody{Code: "E_USAGE", Message: "bad"}},
		protocol.Event{ID: "1", Name: "warning", Data: map[string]any{"code": "E_DISK_LOW"}},
	}
	for _, sample := range samples {
		raw, err := json.Marshal(sample)
		if err != nil {
			t.Fatal(err)
		}
		inst, err := jsonschema.UnmarshalJSON(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(inst); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
	}
}

func validateFile(t *testing.T, schema *jsonschema.Schema, path string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	inst, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := schema.Validate(inst); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func protocolRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}
