package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

func TestMultiProviderConfigFromAndEnv(t *testing.T) {
	// 1. NVIDIA Build / NIM preset
	nvCfg := ConfigFrom("nvidia", "", "", "nvapi-test-1234", "")
	if nvCfg.Format != llm.FormatOpenAI {
		t.Fatalf("expected openai format for nvidia, got %v", nvCfg.Format)
	}
	if nvCfg.BaseURL != DefaultNvidiaBaseURL {
		t.Fatalf("expected default nvidia base url %q, got %q", DefaultNvidiaBaseURL, nvCfg.BaseURL)
	}
	if nvCfg.Model != DefaultNvidiaModel {
		t.Fatalf("expected default nvidia model %q, got %q", DefaultNvidiaModel, nvCfg.Model)
	}

	// 2. Keyless Ollama preset auto-fills sentinel key and normalizes /v1
	olCfg := ConfigFrom("ollama", "llama3.1:8b", "http://localhost:11434", "", "")
	if olCfg.Format != llm.FormatOpenAI {
		t.Fatalf("expected openai format for ollama, got %v", olCfg.Format)
	}
	if olCfg.BaseURL != "http://localhost:11434/v1" {
		t.Fatalf("expected normalized ollama /v1 URL, got %q", olCfg.BaseURL)
	}
	if olCfg.APIKey != OllamaSentinelKey {
		t.Fatalf("expected sentinel ollama key %q, got %q", OllamaSentinelKey, olCfg.APIKey)
	}

	// 3. OpenAI format pointing to :11434 also normalizes /v1 and injects sentinel key
	olOpenAI := ConfigFrom("openai", "qwen2.5-coder:7b", "http://ollama:11434/", "", "")
	if olOpenAI.BaseURL != "http://ollama:11434/v1" || olOpenAI.APIKey != OllamaSentinelKey {
		t.Fatalf("unexpected openai-ollama normalization: base=%q key=%q", olOpenAI.BaseURL, olOpenAI.APIKey)
	}

	// 4. FromEnv auto-detects NVIDIA_API_KEY
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	t.Setenv("ARTEX_LLM_PROVIDER", "")
	t.Setenv("ARTEX_LLM_BASE_URL", "")
	t.Setenv("ARTEX_LLM_MODEL", "")
	t.Setenv("NVIDIA_API_KEY", "nvapi-env-key")
	t.Setenv("NVIDIA_MODEL", "deepseek-ai/deepseek-v3.2")

	envCfg, ok := FromEnv()
	if !ok {
		t.Fatalf("expected FromEnv() ok=true when NVIDIA_API_KEY is set")
	}
	if envCfg.BaseURL != DefaultNvidiaBaseURL || envCfg.Model != "deepseek-ai/deepseek-v3.2" || envCfg.APIKey != "nvapi-env-key" {
		t.Fatalf("unexpected NVIDIA FromEnv config: %+v", envCfg)
	}

	// 5. FromEnv explicit ollama provider without API key succeeds
	t.Setenv("NVIDIA_API_KEY", "")
	t.Setenv("ARTEX_LLM_PROVIDER", "ollama")
	t.Setenv("OLLAMA_BASE_URL", "http://ollama:11434")
	t.Setenv("OLLAMA_MODEL", "qwen2.5-coder:7b")
	olEnv, ok := FromEnv()
	if !ok {
		t.Fatalf("expected FromEnv() ok=true for keyless ollama")
	}
	if olEnv.BaseURL != "http://ollama:11434/v1" || olEnv.APIKey != OllamaSentinelKey {
		t.Fatalf("unexpected Ollama FromEnv config: %+v", olEnv)
	}
}

func TestVerifyToolCallStrictCheck(t *testing.T) {
	var turns atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		turn := turns.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if turn == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "chatcmpl-1",
				"object":  "chat.completion",
				"model":   "qwen/qwen2.5-coder-32b-instruct",
				"choices": []map[string]any{{
					"index":         0,
					"finish_reason": "tool_calls",
					"message": map[string]any{
						"role": "assistant",
						"tool_calls": []map[string]any{{
							"id":   "call_probe_1",
							"type": "function",
							"function": map[string]any{
								"name":      "probe_tool_ready",
								"arguments": `{"status":"ready"}`,
							},
						}},
					},
				}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-2",
			"object":  "chat.completion",
			"model":   "qwen/qwen2.5-coder-32b-instruct",
			"choices": []map[string]any{{
				"index":         0,
				"finish_reason": "stop",
				"message": map[string]any{
					"role":    "assistant",
					"content": "VERIFIED",
				},
			}},
		})
	}))
	defer srv.Close()

	cfg := ConfigFrom("nvidia", "qwen/qwen2.5-coder-32b-instruct", srv.URL+"/v1", "nvapi-mock-server", "")
	cfg.Stream = false
	_, detail, called, err := VerifyToolCall(context.Background(), cfg)
	if err != nil || !called {
		t.Fatalf("expected VerifyToolCall to succeed, called=%v err=%v detail=%q", called, err, detail)
	}
}
