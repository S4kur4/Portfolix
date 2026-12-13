package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const MCPAccessSettingKey = "mcp_read_access_enabled"

// MCPClient identifies one of the 6 supported external Agent MCP clients.
type MCPClient string

const (
	MCPClientCodex           MCPClient = "codex"
	MCPClientClaudeCode      MCPClient = "claudeCode"
	MCPClientClaudeDesktop   MCPClient = "claudeDesktop"
	MCPClientAntigravity     MCPClient = "antigravity"
	MCPClientDeepSeekHarness MCPClient = "deepSeekHarness"
	MCPClientWorkBuddy       MCPClient = "workBuddy"
)

// AllMCPClients lists the 6 supported MCP clients in UI display order.
var AllMCPClients = []MCPClient{
	MCPClientCodex,
	MCPClientClaudeCode,
	MCPClientClaudeDesktop,
	MCPClientAntigravity,
	MCPClientDeepSeekHarness,
	MCPClientWorkBuddy,
}

// Title returns the display name for an MCP client.
func (c MCPClient) Title() string {
	switch c {
	case MCPClientCodex:
		return "ChatGPT / Codex"
	case MCPClientClaudeCode:
		return "Claude Code"
	case MCPClientClaudeDesktop:
		return "Claude Desktop"
	case MCPClientAntigravity:
		return "Antigravity"
	case MCPClientDeepSeekHarness:
		return "DeepSeek Harness"
	case MCPClientWorkBuddy:
		return "WorkBuddy"
	default:
		return string(c)
	}
}

// ConfigFormat returns the syntax label (TOML, YAML, JSON) for the client configuration snippet.
func (c MCPClient) ConfigFormat() string {
	switch c {
	case MCPClientCodex:
		return "TOML"
	case MCPClientDeepSeekHarness:
		return "YAML"
	default:
		return "JSON"
	}
}

// ConfigLocation returns the human-readable config file location hint.
func (c MCPClient) ConfigLocation(en bool) string {
	switch c {
	case MCPClientCodex:
		return "~/.codex/config.toml"
	case MCPClientClaudeCode:
		if en {
			return "Claude Code user-scope MCP settings"
		}
		return "Claude Code 用户级 MCP 设置"
	case MCPClientClaudeDesktop:
		return "~/Library/Application Support/Claude/claude_desktop_config.json"
	case MCPClientAntigravity:
		return "~/.gemini/config/mcp_config.json"
	case MCPClientDeepSeekHarness:
		if en {
			return "cordis.patch.yml in your active config layer"
		}
		return "所用配置层的 cordis.patch.yml"
	case MCPClientWorkBuddy:
		if en {
			return "mcp.json in WorkBuddy custom MCP settings"
		}
		return "WorkBuddy 自定义 MCP 的 mcp.json"
	default:
		return ""
	}
}

// DocURL returns the official documentation URL for the MCP client.
func (c MCPClient) DocURL() string {
	switch c {
	case MCPClientCodex:
		return "https://learn.chatgpt.com/docs/extend/mcp"
	case MCPClientClaudeCode:
		return "https://code.claude.com/docs/en/mcp"
	case MCPClientClaudeDesktop:
		return "https://support.claude.com/en/articles/10949351-getting-started-with-local-mcp-servers-on-claude-desktop"
	case MCPClientAntigravity:
		return "https://antigravity.google/docs/mcp"
	case MCPClientDeepSeekHarness:
		return "https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/mcp/mcp-client/README.md"
	case MCPClientWorkBuddy:
		return "https://open.workbuddy.cn/docs/connector"
	default:
		return ""
	}
}

// MCPExecutablePath returns the canonical PortfolixMCP executable path inside the macOS app bundle.
func MCPExecutablePath(appBundlePath string) string {
	if appBundlePath == "" {
		appBundlePath = "/Applications/Portfolix.app"
	}
	return filepath.Join(appBundlePath, "Contents", "MacOS", "PortfolixMCP")
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func jsonStringLiteral(value string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// MCPConnectionCommand returns the CLI add command for clients that support one, or "" otherwise.
func MCPConnectionCommand(client MCPClient, executablePath string) string {
	q := shellQuote(executablePath)
	switch client {
	case MCPClientCodex:
		return "codex mcp add portfolix -- " + q
	case MCPClientClaudeCode:
		return "claude mcp add --transport stdio --scope user portfolix -- " + q
	default:
		return ""
	}
}

// MCPConfiguration returns the client configuration snippet (TOML, YAML, or JSON).
func MCPConfiguration(client MCPClient, executablePath string) (string, error) {
	if client == MCPClientCodex {
		lit, err := jsonStringLiteral(executablePath)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("[mcp_servers.portfolix]\ncommand = %s\nargs = []", lit), nil
	}
	if client == MCPClientDeepSeekHarness {
		lit, err := jsonStringLiteral(executablePath)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`- insert:
    - id: mcp-portfolix
      name: '@deepseek-ai/dsh-mcp-client'
      config:
        serverName: portfolix
        transport: stdio
        command: %s
        args: []`, lit), nil
	}
	server := map[string]any{"command": executablePath}
	if client == MCPClientWorkBuddy {
		server["type"] = "stdio"
	}
	payload := map[string]any{
		"mcpServers": map[string]any{
			"portfolix": server,
		},
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// DefaultDatabasePath returns ~/Library/Application Support/<bundleID>/portfolix.sqlite3,
// honoring PORTFOLIX_DATA_DIR when set for isolated testing.
func DefaultDatabasePath(bundleIdentifier string) string {
	if override := strings.TrimSpace(os.Getenv("PORTFOLIX_DATA_DIR")); override != "" {
		return filepath.Join(override, "portfolix.sqlite3")
	}
	safeID := sanitizeBundleIdentifier(bundleIdentifier)
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, "Library", "Application Support", safeID, "portfolix.sqlite3")
}

func sanitizeBundleIdentifier(id string) string {
	if id == "" || id == "." || id == ".." {
		return "app.portfolix.mac"
	}
	for _, r := range id {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-'
		if !ok {
			return "app.portfolix.mac"
		}
	}
	return id
}
