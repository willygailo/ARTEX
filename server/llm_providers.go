package server

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

type llmProviderPreset struct {
	ID             string   `json:"id"`
	Label          string   `json:"label"`
	Format         string   `json:"format"`
	BaseURL        string   `json:"base_url"`
	AltBaseURL     string   `json:"alt_base_url,omitempty"`
	DefaultModel   string   `json:"default_model"`
	Models         []string `json:"models"`
	KeyPlaceholder string   `json:"key_placeholder"`
	KeyOptional    bool     `json:"key_optional"`
	KeyURL         string   `json:"key_url,omitempty"`
}

func defaultLLMPresets() []llmProviderPreset {
	return []llmProviderPreset{
		{
			ID:             "nvidia",
			Label:          "NVIDIA Build / NIM",
			Format:         "openai",
			BaseURL:        agent.DefaultNvidiaBaseURL,
			DefaultModel:   agent.DefaultNvidiaModel,
			Models:         []string{"qwen/qwen2.5-coder-32b-instruct", "deepseek-ai/deepseek-v3.2", "meta/llama-3.3-70b-instruct", "mistralai/mistral-large-2-instruct", "nvidia/llama-3.1-nemotron-ultra-253b-v1"},
			KeyPlaceholder: "nvapi-...",
			KeyOptional:    false,
			KeyURL:         "https://build.nvidia.com/settings/api-keys",
		},
		{
			ID:             "ollama",
			Label:          "Ollama (Open-Weights)",
			Format:         "openai",
			BaseURL:        agent.DefaultOllamaBaseURL,
			AltBaseURL:     "http://host.docker.internal:11434/v1",
			DefaultModel:   agent.DefaultOllamaModel,
			Models:         []string{"qwen2.5-coder:7b", "qwen2.5-coder:14b", "llama3.1:8b", "hermes3:8b", "deepseek-r1:8b"},
			KeyPlaceholder: "ollama (optional)",
			KeyOptional:    true,
		},
		{
			ID:             "anthropic",
			Label:          "Claude (Anthropic)",
			Format:         "anthropic",
			BaseURL:        "",
			DefaultModel:   "claude-sonnet-4-6",
			Models:         []string{"claude-sonnet-4-6", "claude-opus-4-7", "claude-haiku-4-5"},
			KeyPlaceholder: "sk-ant-...",
			KeyOptional:    false,
		},
		{
			ID:             "openai",
			Label:          "GPT (OpenAI)",
			Format:         "openai",
			BaseURL:        "",
			DefaultModel:   "gpt-4o",
			Models:         []string{"gpt-4o", "gpt-4.1", "o3-mini"},
			KeyPlaceholder: "sk-...",
			KeyOptional:    false,
		},
		{
			ID:             "gemini",
			Label:          "Gemini (Google)",
			Format:         "gemini",
			BaseURL:        "",
			DefaultModel:   "gemini-2.5-pro",
			Models:         []string{"gemini-2.5-pro", "gemini-2.5-flash"},
			KeyPlaceholder: "AIza...",
			KeyOptional:    false,
		},
	}
}

// getLLMPresets returns multi-provider presets (NVIDIA NIM, Ollama, Claude, GPT, Gemini)
// and runtime strict-mode flags so the UI can offer 1-click setup and status badges.
func (s *Server) getLLMPresets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"strict_no_fallback":  agent.StrictNoFallbackEnabled(),
		"autonomous_lab_mode": agent.AutonomousLabModeEnabled(),
		"presets":             defaultLLMPresets(),
	})
}

// verifyLLMToolCall executes a live structured tool-calling probe against either an
// in-progress form configuration or a saved LLM profile ID. Unlike /api/llm/test
// (which only tests plain text "OK"), this endpoint proves the model actually
// invokes JSON tool calls without refusing or returning empty responses.
func (s *Server) verifyLLMToolCall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider         string `json:"provider"`
		Model            string `json:"model"`
		BaseURL          string `json:"base_url"`
		Proxy            string `json:"proxy"`
		APIKey           string `json:"api_key"`
		ThinkingType     string `json:"thinking_type"`
		ReasoningEffort  string `json:"reasoning_effort"`
		ProfileID        *int64 `json:"profile_id"`
		Streaming        *bool  `json:"streaming"`
		MaxTokensField   string `json:"max_tokens_field"`
		SessionHeaderKey string `json:"session_header_key"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	provider := strings.TrimSpace(req.Provider)
	model := strings.TrimSpace(req.Model)
	baseURL := strings.TrimSpace(req.BaseURL)
	proxy := strings.TrimSpace(req.Proxy)
	apiKey := strings.TrimSpace(req.APIKey)
	thinkingType := req.ThinkingType
	reasoningEffort := req.ReasoningEffort
	sessionHeaderKey := req.SessionHeaderKey
	maxTokensField := req.MaxTokensField
	streaming := true
	if req.Streaming != nil {
		streaming = *req.Streaming
	}

	if req.ProfileID != nil && s.m != nil && s.m.pg != nil {
		if p, err := s.m.pg.ProfileByID(*req.ProfileID); err == nil && p != nil {
			if provider == "" {
				provider = p.Format
			}
			if model == "" {
				model = p.Model
			}
			if baseURL == "" {
				baseURL = p.BaseURL
			}
			if proxy == "" {
				proxy = p.Proxy
			}
			if apiKey == "" {
				apiKey = p.APIKey
			}
			if thinkingType == "" {
				thinkingType = p.ThinkingType
			}
			if reasoningEffort == "" {
				reasoningEffort = p.ReasoningEffort
			}
			if sessionHeaderKey == "" {
				sessionHeaderKey = p.SessionHeaderKey
			}
			if maxTokensField == "" {
				maxTokensField = p.MaxTokensField
			}
			if req.Streaming == nil {
				streaming = p.Streaming
			}
		}
	}

	if strings.EqualFold(provider, "jev") {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":          false,
			"tool_called": false,
			"error":       "Jev System One is an intercept judge protocol and does not support agent tool-calling",
		})
		return
	}

	cfg := agent.ConfigFrom(provider, model, baseURL, apiKey, proxy)
	cfg.ThinkingType = thinkingType
	cfg.ReasoningEffort = reasoningEffort
	cfg.Stream = streaming
	cfg.MaxTokensField = maxTokensField
	cfg.SessionHeaderKey = sessionHeaderKey

	if cfg.APIKey == "" && agent.IsNvidiaEndpoint(cfg.BaseURL) {
		cfg.APIKey = strings.TrimSpace(os.Getenv("NVIDIA_API_KEY"))
	}
	if cfg.APIKey == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":          false,
			"tool_called": false,
			"error":       "Missing API Key for provider",
		})
		return
	}

	lat, detail, toolCalled, err := agent.VerifyToolCall(r.Context(), cfg)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":          false,
			"tool_called": toolCalled,
			"latency_ms":  lat.Milliseconds(),
			"model":       cfg.Model,
			"reply":       truncateReply(detail),
			"error":       err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"tool_called": toolCalled,
		"latency_ms":  lat.Milliseconds(),
		"model":       cfg.Model,
		"reply":       truncateReply(detail),
	})
}

// seedEnvLLMProfiles enforces strict pool lock when ARTEX_LLM_STRICT_NO_FALLBACK=true
// and seeds initial DB LLM profiles from .env (NVIDIA NIM, Ollama, Claude, GPT, Gemini)
// without overwriting existing user-saved profiles.
func (s *Server) seedEnvLLMProfiles() {
	if s.m == nil || s.m.pg == nil {
		return
	}
	if agent.StrictNoFallbackEnabled() {
		_ = s.m.SetLLMPoolEnabled(false)
		_ = s.m.SetLLMPoolBindFallback(false)
	}

	existing, err := s.m.pg.ListProfiles()
	if err != nil {
		return
	}
	byName := make(map[string]bool, len(existing))
	hasActive := false
	for _, p := range existing {
		byName[strings.ToLower(strings.TrimSpace(p.Name))] = true
		if p.IsDefault {
			hasActive = true
		}
	}

	type seedSpec struct {
		name     string
		format   string
		baseURL  string
		model    string
		apiKey   string
		activate bool
	}

	preferredProv := strings.ToLower(strings.TrimSpace(os.Getenv("ARTEX_LLM_PROVIDER")))
	var specs []seedSpec

	if k := strings.TrimSpace(os.Getenv("NVIDIA_API_KEY")); k != "" {
		base := strings.TrimSpace(os.Getenv("NVIDIA_BASE_URL"))
		if base == "" {
			base = agent.DefaultNvidiaBaseURL
		}
		m := strings.TrimSpace(os.Getenv("NVIDIA_MODEL"))
		if m == "" {
			m = agent.DefaultNvidiaModel
		}
		specs = append(specs, seedSpec{
			name:     "NVIDIA Build (NIM)",
			format:   "openai",
			baseURL:  base,
			model:    m,
			apiKey:   k,
			activate: preferredProv == "nvidia" || preferredProv == "",
		})
	}
	if k := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")); k != "" {
		specs = append(specs, seedSpec{
			name:     "Claude (Anthropic)",
			format:   "anthropic",
			baseURL:  "",
			model:    "claude-sonnet-4-6",
			apiKey:   k,
			activate: preferredProv == "anthropic",
		})
	}
	if k := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); k != "" {
		specs = append(specs, seedSpec{
			name:     "GPT (OpenAI)",
			format:   "openai",
			baseURL:  "",
			model:    "gpt-4o",
			apiKey:   k,
			activate: preferredProv == "openai",
		})
	}
	if k := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); k != "" {
		specs = append(specs, seedSpec{
			name:     "Gemini (Google)",
			format:   "gemini",
			baseURL:  "",
			model:    "gemini-2.5-pro",
			apiKey:   k,
			activate: preferredProv == "gemini",
		})
	}
	if base := strings.TrimSpace(os.Getenv("OLLAMA_BASE_URL")); base != "" || preferredProv == "ollama" {
		m := strings.TrimSpace(os.Getenv("OLLAMA_MODEL"))
		if m == "" {
			m = agent.DefaultOllamaModel
		}
		k := strings.TrimSpace(os.Getenv("OLLAMA_API_KEY"))
		if k == "" {
			k = agent.OllamaSentinelKey
		}
		specs = append(specs, seedSpec{
			name:     "Ollama (Open-Weights)",
			format:   "openai",
			baseURL:  agent.NormalizeOllamaBaseURL(base),
			model:    m,
			apiKey:   k,
			activate: preferredProv == "ollama",
		})
	}

	var candidateActiveID int64
	for _, sp := range specs {
		if byName[strings.ToLower(sp.name)] {
			continue
		}
		id, err := s.m.pg.SaveProfile(&db.LLMProfile{
			Name:        sp.name,
			Format:      sp.format,
			BaseURL:     sp.baseURL,
			Model:       sp.model,
			APIKey:      sp.apiKey,
			Streaming:   true,
			PoolExclude: agent.StrictNoFallbackEnabled(),
		})
		if err != nil {
			log.Printf("[llm-seed] failed to seed profile %q: %v", sp.name, err)
			continue
		}
		log.Printf("[llm-seed] seeded LLM profile %q (%s)", sp.name, sp.model)
		if sp.activate && candidateActiveID == 0 {
			candidateActiveID = id
		}
	}
	if !hasActive && candidateActiveID > 0 {
		if err := s.m.pg.SetActiveProfile(candidateActiveID); err != nil {
			log.Printf("[llm-seed] activate seeded profile #%d: %v", candidateActiveID, err)
		}
	}
}
