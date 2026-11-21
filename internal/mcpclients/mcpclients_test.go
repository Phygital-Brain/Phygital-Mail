package mcpclients

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var srv = Server{Command: "/Applications/Phygital Mail.app/Contents/MacOS/Phygital Mail", Args: []string{"mcp"}}

func env(t *testing.T) Env {
	return Env{Home: t.TempDir(), OS: "linux", Temp: t.TempDir(), Run: func(string, ...string) error { t.Fatal("ran a command"); return nil }}
}

func write(t *testing.T, path, text string) {
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
}

func read(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func state(t *testing.T, e Env, app string) State {
	st, err := e.State(app, srv)
	require.NoError(t, err)
	return st
}

// Claude's config keeps the user's other servers, settings and the fields
// they gave phygital-mail's entry; phygital-mail's goes and comes back alone.
func TestClaudeKeepsTheRest(t *testing.T) {
	e := env(t)
	assert.Equal(t, Absent, state(t, e, Claude))
	path := filepath.Join(e.Home, ".config", "Claude", "claude_desktop_config.json")
	write(t, path, `{"globalShortcut": "Alt+Space", "mcpServers": {"files": {"command": "npx", "args": ["fs"]}, "phygital-mail": {"command": "/old/Phygital Mail", "env": {"X": "1"}}}}`)
	assert.Equal(t, Other, state(t, e, Claude), "phygital-mail points at another program")

	require.NoError(t, e.Connect(Claude, srv))
	assert.Equal(t, On, state(t, e, Claude))
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(read(t, path)), &got))
	assert.Equal(t, "Alt+Space", got["globalShortcut"])
	servers := got["mcpServers"].(map[string]any)
	assert.Equal(t, map[string]any{"command": "npx", "args": []any{"fs"}}, servers["files"])
	assert.Equal(t, map[string]any{"command": srv.Command, "args": []any{"mcp"}, "env": map[string]any{"X": "1"}}, servers["phygital-mail"])

	require.NoError(t, e.Disconnect(Claude))
	assert.Equal(t, Off, state(t, e, Claude))
	require.NoError(t, json.Unmarshal([]byte(read(t, path)), &got))
	assert.NotContains(t, got["mcpServers"], "phygital-mail")
	assert.Contains(t, got["mcpServers"], "files")
}

// null where an object goes is no object yet, not a crash.
func TestClaudeNulls(t *testing.T) {
	for _, text := range []string{`null`, `{"mcpServers": null}`, `{"mcpServers": {"phygital-mail": null}}`} {
		e := env(t)
		path := filepath.Join(e.Home, ".config", "Claude", "claude_desktop_config.json")
		write(t, path, text)
		require.NoError(t, e.Connect(Claude, srv), text)
		assert.Equal(t, On, state(t, e, Claude), text)
		require.NoError(t, e.Disconnect(Claude), text)
		assert.Equal(t, Off, state(t, e, Claude), text)
	}
}

// A config that is not JSON is left as it was.
func TestClaudeLeavesBrokenJSON(t *testing.T) {
	e := env(t)
	path := filepath.Join(e.Home, ".config", "Claude", "claude_desktop_config.json")
	write(t, path, `{"mcpServers": {`)
	assert.Error(t, e.Connect(Claude, srv))
	assert.Equal(t, `{"mcpServers": {`, read(t, path))
}

// The app's folder there but no config yet: Connect makes one.
func TestClaudeWithoutConfig(t *testing.T) {
	e := env(t)
	require.NoError(t, os.MkdirAll(filepath.Join(e.Home, ".config", "Claude"), 0o755))
	assert.Equal(t, Off, state(t, e, Claude))
	require.NoError(t, e.Connect(Claude, srv))
	assert.Equal(t, On, state(t, e, Claude))
}

// A config that is a link (a dotfiles folder's) stays a link, and keeps its mode.
func TestWriteKeepsALink(t *testing.T) {
	e := env(t)
	real := filepath.Join(e.Home, "dotfiles", "claude.json")
	write(t, real, `{}`)
	dir := filepath.Join(e.Home, ".config", "Claude")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	link := filepath.Join(dir, "claude_desktop_config.json")
	require.NoError(t, os.Symlink(real, link))
	require.NoError(t, e.Connect(Claude, srv))
	fi, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, fi.Mode()&os.ModeSymlink, "still a link")
	assert.Contains(t, read(t, real), "phygital-mail")
	if runtime.GOOS == "windows" {
		return // no Unix mode there
	}
	fi, err = os.Stat(real)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), fi.Mode().Perm())
}

// Claude Code's servers are in ~/.claude.json, beside its other state.
func TestClaudeCodeEditsItsJSON(t *testing.T) {
	e := env(t)
	assert.Equal(t, Absent, state(t, e, ClaudeCode))
	require.NoError(t, os.MkdirAll(filepath.Join(e.Home, ".claude"), 0o755))
	assert.Equal(t, Off, state(t, e, ClaudeCode))
	path := filepath.Join(e.Home, ".claude.json")
	write(t, path, `{"projects": {"/x": {}}, "mcpServers": {"files": {"command": "npx"}}}`)
	require.NoError(t, e.Connect(ClaudeCode, srv))
	assert.Equal(t, On, state(t, e, ClaudeCode))
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(read(t, path)), &got))
	assert.Contains(t, got, "projects")
	assert.Contains(t, got["mcpServers"], "files")
	require.NoError(t, e.Disconnect(ClaudeCode))
	assert.Equal(t, Off, state(t, e, ClaudeCode))
}

// On macOS Claude is opened with an extension to install, in place of
// the entry in its config; installed, it is what State reads, and only
// Claude can take it away.
func TestClaudeExtension(t *testing.T) {
	e := env(t)
	e.OS = "darwin"
	dir := filepath.Join(e.Home, "Library", "Application Support", "Claude")
	config := filepath.Join(dir, "claude_desktop_config.json")
	write(t, config, `{"mcpServers": {"phygital-mail": {"command": "/old/Phygital Mail", "args": ["mcp"]}}}`)
	assert.Equal(t, Other, state(t, e, Claude), "the config's entry, before the extension")
	var ran []string
	e.Run = func(name string, args ...string) error {
		ran = append(ran, name+" "+strings.Join(args, " "))
		return nil
	}
	s := srv
	s.Version = "1.2.3"
	require.NoError(t, e.Connect(Claude, s))
	bundle := filepath.Join(e.Temp, "Phygital Mail.mcpb")
	assert.Equal(t, []string{"open -b com.anthropic.claudefordesktop " + bundle}, ran)
	assert.NotContains(t, read(t, config), "phygital-mail")
	assert.Equal(t, Off, state(t, e, Claude), "not installed yet")

	z, err := zip.OpenReader(bundle)
	require.NoError(t, err)
	defer z.Close()
	files := map[string][]byte{}
	for _, f := range z.File {
		r, err := f.Open()
		require.NoError(t, err)
		files[f.Name], _ = io.ReadAll(r)
		r.Close()
	}
	assert.NotEmpty(t, files["icon.png"])
	var m struct {
		Name, Version string
		Server        struct {
			Type      string
			MCPConfig jsonServer `json:"mcp_config"`
		}
	}
	require.NoError(t, json.Unmarshal(files["manifest.json"], &m))
	assert.Equal(t, "phygital-mail", m.Name)
	assert.Equal(t, "1.2.3", m.Version)
	assert.Equal(t, "binary", m.Server.Type)
	assert.Equal(t, jsonServer{Command: srv.Command, Args: []string{"mcp"}}, m.Server.MCPConfig)

	write(t, filepath.Join(dir, "Claude Extensions", "local.mcpb.phygital-mail.phygital-mail", "manifest.json"), string(files["manifest.json"])) // as Claude installs it
	assert.Equal(t, On, state(t, e, Claude))
	assert.Equal(t, ErrRemoveInClaude, e.Disconnect(Claude))
}

// Antigravity keeps its servers in ~/.gemini/config, and is on this
// computer when its own folder there is.
func TestAntigravity(t *testing.T) {
	e := env(t)
	require.NoError(t, os.MkdirAll(filepath.Join(e.Home, ".gemini"), 0o755)) // Gemini CLI's alone
	assert.Equal(t, Absent, state(t, e, Antigravity))
	require.NoError(t, os.MkdirAll(filepath.Join(e.Home, ".gemini", "antigravity"), 0o755))
	assert.Equal(t, Off, state(t, e, Antigravity))
	require.NoError(t, e.Connect(Antigravity, srv))
	assert.Equal(t, On, state(t, e, Antigravity))
	assert.Contains(t, read(t, filepath.Join(e.Home, ".gemini", "config", "mcp_config.json")), srv.Command)
}

// Grok's config.toml is Codex's format, in ~/.grok.
func TestGrok(t *testing.T) {
	e := env(t)
	assert.Equal(t, Absent, state(t, e, Grok))
	path := filepath.Join(e.Home, ".grok", "config.toml")
	write(t, path, "model = \"grok-4\"\n")
	require.NoError(t, e.Connect(Grok, srv))
	assert.Equal(t, On, state(t, e, Grok))
	assert.Equal(t, "model = \"grok-4\"\n\n"+codexHeader+"\ncommand = \""+srv.Command+"\"\nargs = [\"mcp\"]\n", read(t, path))
	require.NoError(t, e.Disconnect(Grok))
	assert.Equal(t, Off, state(t, e, Grok))
}

// Codex's config.toml is edited as text: comments, other tables and the
// keys and subtables the user gave phygital-mail's table stay.
func TestCodexKeepsTheRest(t *testing.T) {
	e := env(t)
	assert.Equal(t, Absent, state(t, e, Codex))
	path := filepath.Join(e.Home, ".codex", "config.toml")
	write(t, path, `# my settings
model = "gpt-5"

[mcp_servers.phygital-mail]
command = "/old/Phygital Mail"
args = ["mcp"]
startup_timeout_sec = 20

[mcp_servers.phygital-mail.env]
X = "1"

[mcp_servers.files]
command = "npx"
`)
	assert.Equal(t, Other, state(t, e, Codex))
	require.NoError(t, e.Connect(Codex, srv))
	assert.Equal(t, On, state(t, e, Codex))
	assert.Equal(t, `# my settings
model = "gpt-5"

[mcp_servers.phygital-mail]
command = "/Applications/Phygital Mail.app/Contents/MacOS/Phygital Mail"
args = ["mcp"]
startup_timeout_sec = 20

[mcp_servers.phygital-mail.env]
X = "1"

[mcp_servers.files]
command = "npx"
`, read(t, path))

	require.NoError(t, e.Disconnect(Codex))
	assert.Equal(t, Off, state(t, e, Codex))
	assert.Equal(t, `# my settings
model = "gpt-5"

[mcp_servers.files]
command = "npx"
`, read(t, path))

	require.NoError(t, e.Connect(Codex, srv)) // a new table goes at the end
	assert.Equal(t, `# my settings
model = "gpt-5"

[mcp_servers.files]
command = "npx"

[mcp_servers.phygital-mail]
command = "/Applications/Phygital Mail.app/Contents/MacOS/Phygital Mail"
args = ["mcp"]
`, read(t, path))
}

// $CODEX_HOME is where Codex is, when set.
func TestCodexHome(t *testing.T) {
	e := env(t)
	e.CodexHome = filepath.Join(e.Home, "elsewhere")
	require.NoError(t, os.MkdirAll(e.CodexHome, 0o755))
	require.NoError(t, e.Connect(Codex, srv))
	assert.Contains(t, read(t, filepath.Join(e.CodexHome, "config.toml")), "[mcp_servers.phygital-mail]")
}

// A header with a comment after it, or spelt with quotes and spaces, is
// phygital-mail's table still: Connect updates it rather than adding a second.
func TestCodexHeaderAsTOMLSpellsIt(t *testing.T) {
	for _, header := range []string{`[mcp_servers.phygital-mail] # local mail`, `[ mcp_servers . "phygital-mail" ]`, `[mcp_servers.'phygital-mail']`} {
		e := env(t)
		path := filepath.Join(e.Home, ".codex", "config.toml")
		write(t, path, header+"\ncommand = \"/old/Phygital Mail\"\n")
		assert.Equal(t, Other, state(t, e, Codex), header)
		require.NoError(t, e.Connect(Codex, srv), header)
		got := read(t, path)
		assert.Equal(t, 1, strings.Count(got, "phygital-mail"+`]`)+strings.Count(got, `"phygital-mail" ]`)+strings.Count(got, `'phygital-mail']`), "%s: one table\n%s", header, got)
		assert.True(t, strings.HasPrefix(got, header+"\n"), "the header kept as written:\n%s", got)
		assert.Equal(t, On, state(t, e, Codex), header)
	}
}

// A value over several lines goes whole, whether it is phygital-mail's (replaced)
// or the user's (kept).
func TestCodexMultilineValues(t *testing.T) {
	e := env(t)
	path := filepath.Join(e.Home, ".codex", "config.toml")
	write(t, path, `[mcp_servers.phygital-mail]
args = [
  'mcp',
  "--data-dir", # where
]
command = """/old/
Phygital Mail"""
tools = [ "a",
  "]" ]

[other]
a = 1
`)
	require.NoError(t, e.Connect(Codex, srv))
	assert.Equal(t, `[mcp_servers.phygital-mail]
command = "/Applications/Phygital Mail.app/Contents/MacOS/Phygital Mail"
args = ["mcp"]
tools = [ "a",
  "]" ]

[other]
a = 1
`, read(t, path))
	require.NoError(t, e.Disconnect(Codex))
	assert.Equal(t, "[other]\na = 1\n", read(t, path))
}

// Two phygital-mail tables are a file Codex can't read: it is left as it was.
func TestCodexLeavesTwoTables(t *testing.T) {
	e := env(t)
	path := filepath.Join(e.Home, ".codex", "config.toml")
	text := "[mcp_servers.phygital-mail]\ncommand = \"a\"\n\n[mcp_servers.phygital-mail]\ncommand = \"b\"\n"
	write(t, path, text)
	assert.Error(t, e.Connect(Codex, srv))
	assert.Error(t, e.Disconnect(Codex))
	assert.Equal(t, text, read(t, path))
}

// phygital-mail set with dotted keys or an inline table, outside its own table:
// adding [mcp_servers.phygital-mail] would break the file, so it is left as it was.
func TestCodexLeavesDottedKeys(t *testing.T) {
	for _, text := range []string{
		"mcp_servers.phygital-mail.command = '/old/Phygital Mail'\nmcp_servers.phygital-mail.args = ['mcp']\n",
		"[mcp_servers]\nphygital-mail.command = '/old/Phygital Mail'\n",
		"[mcp_servers]\nphygital-mail = { command = '/old/Phygital Mail' }\n",
	} {
		e := env(t)
		path := filepath.Join(e.Home, ".codex", "config.toml")
		write(t, path, text)
		assert.Equal(t, Other, state(t, e, Codex), text)
		assert.Error(t, e.Connect(Codex, srv), text)
		assert.Error(t, e.Disconnect(Codex), text)
		assert.Equal(t, text, read(t, path))
	}
	e := env(t) // mcp_servers as an inline table: no table can be added to it
	path := filepath.Join(e.Home, ".codex", "config.toml")
	text := "mcp_servers = { files = { command = 'npx' } }\n"
	write(t, path, text)
	assert.Equal(t, Off, state(t, e, Codex))
	assert.Error(t, e.Connect(Codex, srv))
	require.NoError(t, e.Disconnect(Codex))
	assert.Equal(t, text, read(t, path))
}

// A phygital-mail table this can't edit as text is read for what it is, and left
// alone: one spelt with escapes, or a subtable after another server's
// table, which taking the table away would leave behind.
func TestCodexLeavesWhatItCantEdit(t *testing.T) {
	e := env(t)
	path := filepath.Join(e.Home, ".codex", "config.toml")
	text := "[mcp_servers.\"phygital-ma\\u0069l\"]\ncommand = '/old/Phygital Mail'\n"
	write(t, path, text)
	assert.Equal(t, Other, state(t, e, Codex))
	assert.Error(t, e.Connect(Codex, srv))
	assert.Error(t, e.Disconnect(Codex))
	assert.Equal(t, text, read(t, path))

	text = "[mcp_servers.phygital-mail]\ncommand = '/old/Phygital Mail'\n\n[mcp_servers.files]\ncommand = 'npx'\n\n[mcp_servers.phygital-mail.env]\nX = '1'\n"
	write(t, path, text)
	require.NoError(t, e.Connect(Codex, srv), "the subtable stays where it is")
	assert.Equal(t, On, state(t, e, Codex))
	text = read(t, path)
	assert.Error(t, e.Disconnect(Codex))
	assert.Equal(t, text, read(t, path))
}

// A config that is not TOML is left as it was.
func TestCodexLeavesBrokenTOML(t *testing.T) {
	e := env(t)
	path := filepath.Join(e.Home, ".codex", "config.toml")
	write(t, path, "model = \n")
	_, err := e.State(Codex, srv)
	assert.Error(t, err)
	assert.Error(t, e.Connect(Codex, srv))
	assert.Equal(t, "model = \n", read(t, path))
}

// A header inside a multiline string is the string's text, not a table.
func TestCodexHeaderInAString(t *testing.T) {
	e := env(t)
	path := filepath.Join(e.Home, ".codex", "config.toml")
	text := "developer_instructions = '''\n[mcp_servers.phygital-mail]\ncommand = \"x\"\n'''\nmodel = \"gpt-5\"\n"
	write(t, path, text)
	assert.Equal(t, Off, state(t, e, Codex))
	require.NoError(t, e.Disconnect(Codex))
	assert.Equal(t, text, read(t, path))
	require.NoError(t, e.Connect(Codex, srv))
	assert.Equal(t, text+"\n"+codexHeader+"\ncommand = \""+srv.Command+"\"\nargs = [\"mcp\"]\n", read(t, path))
	assert.Equal(t, On, state(t, e, Codex))
}
