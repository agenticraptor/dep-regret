package llm

import (
	"os"
	"testing"
)

// clearEnv removes every provider-selecting variable so each test starts clean.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"DEP_REGRET_PROVIDER", "DEP_REGRET_MODEL", "ANTHROPIC_API_KEY", "OPENAI_API_KEY", "OLLAMA_HOST"} {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestDetectNoneConfigured(t *testing.T) {
	clearEnv(t)
	if p := Detect(); p != nil {
		t.Errorf("expected nil provider when nothing is configured, got %s", p.Name())
	}
}

func TestDetectAnthropic(t *testing.T) {
	clearEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	p := Detect()
	if p == nil || p.Name() != "anthropic" {
		t.Fatalf("expected anthropic provider, got %v", p)
	}
}

func TestDetectOpenAI(t *testing.T) {
	clearEnv(t)
	t.Setenv("OPENAI_API_KEY", "sk-test")
	p := Detect()
	if p == nil || p.Name() != "openai" {
		t.Fatalf("expected openai provider, got %v", p)
	}
}

func TestDetectExplicitOverride(t *testing.T) {
	clearEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("DEP_REGRET_PROVIDER", "ollama")
	p := Detect()
	if p == nil || p.Name() != "ollama" {
		t.Fatalf("explicit DEP_REGRET_PROVIDER should win, got %v", p)
	}
}

func TestDetectModelOverride(t *testing.T) {
	clearEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	t.Setenv("DEP_REGRET_MODEL", "claude-custom")
	if p := Detect(); p == nil || p.Model() != "claude-custom" {
		t.Fatalf("expected model override, got %v", p)
	}
}

func TestOllamaHostNormalization(t *testing.T) {
	clearEnv(t)
	t.Setenv("OLLAMA_HOST", "localhost:11434")
	if got := ollamaHost(); got != "http://localhost:11434" {
		t.Errorf("expected scheme to be added, got %q", got)
	}
}
