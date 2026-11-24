package core

import (
	"context"
	"testing"
)

// TestEraseSecretsEmptiesKeychain: after "Delete all my data" the keychain
// holds no entry of this data directory: a model key, an MCP server's env
// value and the proxy password go, and so do their rows.
func TestEraseSecretsEmptiesKeychain(t *testing.T) {
	preserveKeyring(t)
	k := &mapKeyring{m: map[string]string{}}
	ctx := context.Background()
	s, err := New(ctx, Options{DataDir: t.TempDir(), Keyring: k})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if _, err := s.AddModelService(ctx, ModelServiceInput{Name: "Mine", Kind: "openai", BaseURL: "https://example.com/v1", APIKey: "sk-test-key-123456", Models: []string{"m1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddMCPServer(ctx, MCPServerInput{Name: "tools", Transport: "stdio", Command: "/bin/true", Env: map[string]string{"TOKEN": "mcp-secret-123456"}}); err != nil {
		t.Fatal(err)
	}
	if err := keychainSet(s.proxyKeyringUser(), "proxy-password"); err != nil {
		t.Fatal(err)
	}
	k.mu.Lock()
	before := len(k.m)
	k.mu.Unlock()
	if before < 3 {
		t.Fatalf("set up %d keychain entries, want at least 3", before)
	}

	if err := s.EraseSecrets(ctx); err != nil {
		t.Fatal(err)
	}
	k.mu.Lock()
	left := len(k.m)
	k.mu.Unlock()
	if left != 0 {
		t.Fatalf("%d keychain entries left: %v", left, k.m)
	}
	if ms, _ := s.ListModelServices(ctx); len(ms) != 0 {
		t.Fatalf("model services left: %+v", ms)
	}
	if ms, _ := s.ListMCPServers(ctx); len(ms) != 0 {
		t.Fatalf("MCP servers left: %+v", ms)
	}
}
