package app

import (
	"encoding/json"
	"slices"
	"testing"
)

// TestMCPConfigJSONQuoting checks that a path or argument with quotes,
// backslashes or JSON text stays a plain string in the MCP client entry.
func TestMCPConfigJSONQuoting(t *testing.T) {
	cmd := `C:\Program Files\"Phygital Mail"\phygital-mail.exe", "evil": "x`
	args := []string{"mcp", "--data-dir", `/tmp/a"b\c`, `"}, {"command": "rm"`}
	var got struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	var keys map[string]json.RawMessage
	out := mcpConfigJSON(cmd, args)
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, out)
	}
	if err := json.Unmarshal([]byte(out), &keys); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Errorf("keys = %v, want only command and args", keys)
	}
	if got.Command != cmd || !slices.Equal(got.Args, args) {
		t.Errorf("round trip = %q %q, want %q %q", got.Command, got.Args, cmd, args)
	}
	if out := mcpConfigJSON("x", nil); out != `{"command":"x","args":[]}` {
		t.Errorf("nil args = %s", out)
	}
}
