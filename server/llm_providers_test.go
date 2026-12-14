package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLLMPresetsAndKeylessOllamaModelList(t *testing.T) {
	t.Setenv("ARTEX_LLM_STRICT_NO_FALLBACK", "true")
	t.Setenv("ARTEX_AUTONOMOUS_LAB_MODE", "true")

	s := &Server{}
	w := httptest.NewRecorder()
	s.getLLMPresets(w, httptest.NewRequest(http.MethodGet, "/api/llm/presets", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/llm/presets, got %d", w.Code)
	}
	var body struct {
		StrictNoFallback  bool                `json:"strict_no_fallback"`
		AutonomousLabMode bool                `json:"autonomous_lab_mode"`
		Presets           []llmProviderPreset `json:"presets"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal presets: %v", err)
	}
	if !body.StrictNoFallback || !body.AutonomousLabMode {
		t.Fatalf("expected strict_no_fallback and autonomous_lab_mode true, got %+v", body)
	}
	foundNvidia, foundOllama := false, false
	for _, p := range body.Presets {
		if p.ID == "nvidia" && strings.Contains(p.KeyURL, "build.nvidia.com") {
			foundNvidia = true
		}
		if p.ID == "ollama" && p.KeyOptional {
			foundOllama = true
		}
	}
	if !foundNvidia || !foundOllama {
		t.Fatalf("expected both nvidia and ollama presets, got %+v", body.Presets)
	}

	// Verify pgListModels works for keyless Ollama (:11434) and NVIDIA endpoints
	mockModelsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data": []map[string]any{
				{"id": "qwen2.5-coder:7b"},
				{"id": "qwen/qwen2.5-coder-32b-instruct"},
			},
		})
	}))
	defer mockModelsSrv.Close()

	reqPayload, _ := json.Marshal(map[string]any{
		"provider": "ollama",
		"base_url": mockModelsSrv.URL,
		"api_key":  "",
	})
	mw := httptest.NewRecorder()
	s.pgListModels(mw, httptest.NewRequest(http.MethodPost, "/api/llm/models", bytes.NewReader(reqPayload)))
	if mw.Code != http.StatusOK {
		t.Fatalf("expected 200 from pgListModels, got %d: %s", mw.Code, mw.Body.String())
	}
	var mres struct {
		OK     bool     `json:"ok"`
		Models []string `json:"models"`
		Error  string   `json:"error"`
	}
	if err := json.Unmarshal(mw.Body.Bytes(), &mres); err != nil {
		t.Fatalf("unmarshal pgListModels: %v", err)
	}
	if !mres.OK || len(mres.Models) != 2 {
		t.Fatalf("expected ok=true with 2 models for keyless ollama, got %+v", mres)
	}
}
