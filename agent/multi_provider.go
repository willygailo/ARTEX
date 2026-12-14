package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Autumn-27/artex/llmrec"
	"github.com/Autumn-27/norma/agentcore"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

const (
	DefaultNvidiaBaseURL = "https://integrate.api.nvidia.com/v1"
	DefaultNvidiaModel   = "qwen/qwen2.5-coder-32b-instruct"

	DefaultOllamaBaseURL = "http://ollama:11434/v1"
	DefaultOllamaModel   = "qwen2.5-coder:7b"
	OllamaSentinelKey    = "ollama"
)

// IsTruthyEnv reports whether an environment variable is explicitly enabled.
func IsTruthyEnv(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// StrictNoFallbackEnabled reports whether ARTEX is running in strict single-provider
// mode (ARTEX_LLM_STRICT_NO_FALLBACK=true), which disables silent profile failover
// chains, mock fallbacks, and secondary LLM fallback judges.
func StrictNoFallbackEnabled() bool {
	return IsTruthyEnv("ARTEX_LLM_STRICT_NO_FALLBACK")
}

// AutonomousLabModeEnabled reports whether isolated local Docker lab mode is active
// (ARTEX_AUTONOMOUS_LAB_MODE=true).
func AutonomousLabModeEnabled() bool {
	return IsTruthyEnv("ARTEX_AUTONOMOUS_LAB_MODE")
}

// IsNvidiaEndpoint detects NVIDIA Build / NIM OpenAI-compatible endpoints.
func IsNvidiaEndpoint(baseURL string) bool {
	u := strings.ToLower(strings.TrimSpace(baseURL))
	return strings.Contains(u, "api.nvidia.com")
}

// IsOllamaEndpoint detects local or remote Ollama endpoints (port 11434 or host ollama).
func IsOllamaEndpoint(baseURL string) bool {
	raw := strings.TrimSpace(baseURL)
	if raw == "" {
		return false
	}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, ":11434") {
		return true
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return strings.Contains(lower, "ollama")
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "ollama" || strings.HasSuffix(host, ".ollama") || strings.HasPrefix(host, "ollama.")
}

// NormalizeOllamaBaseURL ensures an Ollama endpoint uses the OpenAI-compatible /v1 root.
func NormalizeOllamaBaseURL(baseURL string) string {
	b := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if b == "" {
		return DefaultOllamaBaseURL
	}
	b = strings.TrimRight(strings.TrimSuffix(b, "/chat/completions"), "/")
	b = strings.TrimRight(strings.TrimSuffix(b, "/models"), "/")
	parsed, err := url.Parse(b)
	if err != nil {
		if !strings.HasSuffix(b, "/v1") {
			return b + "/v1"
		}
		return b
	}
	if parsed.Path == "" || parsed.Path == "/" {
		parsed.Path = "/v1"
		return strings.TrimRight(parsed.String(), "/")
	}
	return b
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// VerifyToolCall performs a strict live round-trip with a real JSON tool schema to
// prove that the configured provider/model executes structured tool calls rather
// than refusing or replying with plain text only.
func VerifyToolCall(ctx context.Context, c Config) (time.Duration, string, bool, error) {
	prov, err := c.NewProvider()
	if err != nil {
		return 0, "", false, err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	ctx, capt := llmrec.NewCapture(ctx)
	defer logTestConnection(c, capt)
	ctx = transcript.WithSessionID(ctx, "toolverify-"+transcript.NewSessionID())

	var invoked atomic.Bool
	var echoedStatus atomic.Value
	echoedStatus.Store("")

	probeTool := readTool(
		"probe_tool_ready",
		"Mandatory readiness probe tool. Call this tool immediately with status='ready' to confirm structured tool calling.",
		map[string]any{
			"type": "object",
			"properties": map[string]any{
				"status": map[string]any{
					"type":        "string",
					"description": "Must be set to 'ready'.",
				},
			},
			"required": []string{"status"},
		},
		func(_ context.Context, raw json.RawMessage) (actool.Result, error) {
			invoked.Store(true)
			var args struct {
				Status string `json:"status"`
			}
			_ = json.Unmarshal(raw, &args)
			st := strings.TrimSpace(args.Status)
			if st == "" {
				st = "ready"
			}
			echoedStatus.Store(st)
			b, _ := json.Marshal(map[string]any{"verified": true, "status": st})
			return actool.Text(string(b)), nil
		},
	)

	start := time.Now()
	reply, err := agentcore.Run(ctx, agentcore.Options{
		Provider:               prov,
		Tools:                  []actool.CoreTool{probeTool},
		DisableBackgroundTasks: true,
		SystemPrompt: []string{
			"You are an automated tool-calling verification probe. You MUST invoke the `probe_tool_ready` tool with `{\"status\":\"ready\"}` immediately before replying with `VERIFIED`.",
		},
		PermissionMode: acperm.ModeBypass,
		MaxTurns:       2,
		MaxTokens:      4096,
		NonStreaming:   !c.Stream,
	}, "Call probe_tool_ready with status='ready' now.")
	lat := time.Since(start)
	if err != nil {
		return lat, "", invoked.Load(), err
	}
	if !invoked.Load() {
		trimmed := strings.TrimSpace(reply)
		if len(trimmed) > 160 {
			trimmed = trimmed[:160] + "…"
		}
		return lat, trimmed, false, fmt.Errorf("model responded without invoking tool probe_tool_ready (reply: %q)", trimmed)
	}
	st, _ := echoedStatus.Load().(string)
	detail := fmt.Sprintf("probe_tool_ready(status=%q) executed -> %s", st, strings.TrimSpace(reply))
	return lat, strings.TrimSpace(detail), true, nil
}
