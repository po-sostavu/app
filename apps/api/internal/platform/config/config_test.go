package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethvargo/go-envconfig"
)

func TestConfigurationRejectsUnsafeValuesWithoutEchoingThem(t *testing.T) {
	t.Parallel()
	const secret = "private-value-must-not-appear"
	for _, test := range []struct {
		name, key, value string
	}{
		{"missing password", "DB_PASSWORD", ""},
		{"invalid port", "DB_PORT", secret},
		{"zero port", "DB_PORT", "0"},
		{"invalid timeout", "DB_CONNECT_TIMEOUT", secret},
		{"unbounded query", "DB_QUERY_TIMEOUT", "0"},
		{"unbounded pool", "DB_MAX_OPEN_CONNS", "0"},
		{"oversized idle pool", "DB_MAX_IDLE_CONNS", "11"},
		{"TLS downgrade", "DB_SSLMODE", "prefer"},
		{"unverified TLS", "DB_SSLMODE", "require"},
		{"invalid log level", "LOG_LEVEL", secret},
		{"other protocol", "AI_PROVIDER", secret},
		{"plain text", "AI_BASE_URL", "http://example.test/v1"},
		{"credentials", "AI_BASE_URL", "https://user:" + secret + "@example.test/v1"},
		{"query", "AI_BASE_URL", "https://example.test/v1?value=" + secret},
		{"bad key", "AI_API_KEY", secret + "\n"},
		{"bad model", "AI_OCR_MODEL", "model 1"},
		{"bad analysis model", "AI_ANALYSIS_MODEL", "model/2"},
		{"invalid bind address", "HTTP_ADDR", secret},
		{"unbounded request", "HTTP_REQUEST_TIMEOUT", "0"},
		{"unbounded shutdown", "HTTP_SHUTDOWN_TIMEOUT", "0"},
		{"unbounded transport", "HTTP_READ_TIMEOUT", "0"},
		{"transport shorter than request", "HTTP_WRITE_TIMEOUT", "1s"},
		{"unbounded body", "HTTP_BODY_LIMIT", "0"},
		{"unbounded concurrency", "HTTP_CONCURRENCY", "0"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			values := map[string]string{"DB_PASSWORD": secret}
			values[test.key] = test.value
			_, err := load(context.Background(), envconfig.MapLookuper(values))
			if err == nil {
				t.Fatal("invalid configuration was accepted")
			}
			if !strings.Contains(err.Error(), test.key) {
				t.Fatalf("error does not name %s", test.key)
			}
			if strings.Contains(err.Error(), secret) {
				t.Fatal("configuration error exposes the supplied value")
			}
		})
	}
}

func TestSeparateProviderConfiguration(t *testing.T) {
	t.Parallel()
	env := map[string]string{"DB_PASSWORD": "db-placeholder"}
	cfg, err := load(t.Context(), envconfig.MapLookuper(env))
	if err != nil || cfg.AI.APIKey != "" || cfg.AI.Provider != "openai" || cfg.AI.OCRModel != "gpt-6-luna" || cfg.AI.AnalysisModel != "gpt-6-luna" {
		t.Fatal("missing defaults")
	}
	env["AI_OCR_MODEL"] = "vision-v2"
	env["AI_ANALYSIS_MODEL"] = "text-v2"
	env["AI_BASE_URL"] = "https://example.test/v1/"
	cfg, err = load(t.Context(), envconfig.MapLookuper(env))
	if err != nil || cfg.AI.OCRModel != "vision-v2" || cfg.AI.AnalysisModel != "text-v2" || cfg.Database.Password != env["DB_PASSWORD"] {
		t.Fatal("inconsistent configuration")
	}
}

func TestOpenRouterConfiguration(t *testing.T) {
	t.Parallel()
	const base = "https://openrouter.ai/api/v1"
	env := map[string]string{
		"DB_PASSWORD": "db-placeholder", "AI_PROVIDER": "openrouter", "AI_BASE_URL": base,
		"AI_OCR_MODEL": "openai/gpt-6-luna", "AI_ANALYSIS_MODEL": "other-org/text.v2",
	}
	cfg, err := load(t.Context(), envconfig.MapLookuper(env))
	if err != nil || cfg.AI.Provider != "openrouter" || cfg.AI.OCRModel != env["AI_OCR_MODEL"] || cfg.AI.AnalysisModel != env["AI_ANALYSIS_MODEL"] {
		t.Fatal("valid router configuration rejected", err)
	}
	for _, tc := range []struct{ key, value string }{
		{"AI_BASE_URL", "https://api.openai.com/v1"},
		{"AI_BASE_URL", base + "/responses/responses"},
		{"AI_BASE_URL", "https://openrouter.ai.example/api/v1"},
		{"AI_OCR_MODEL", "gpt-6-luna"}, {"AI_OCR_MODEL", "/model"}, {"AI_OCR_MODEL", "org/"},
		{"AI_OCR_MODEL", "org/../model"}, {"AI_OCR_MODEL", "org//model"},
		{"AI_ANALYSIS_MODEL", "org/model:online"}, {"AI_ANALYSIS_MODEL", "org/mo del"},
		{"AI_ANALYSIS_MODEL", "a/" + strings.Repeat("x", 129)},
	} {
		bad := cfg.AI
		switch tc.key {
		case "AI_BASE_URL":
			bad.BaseURL = tc.value
		case "AI_OCR_MODEL":
			bad.OCRModel = tc.value
		case "AI_ANALYSIS_MODEL":
			bad.AnalysisModel = tc.value
		}
		if err := bad.validate(); err == nil || !strings.Contains(err.Error(), tc.key) {
			t.Errorf("accepted or misreported %s = %q", tc.key, tc.value)
		}
	}
	if err := (AI{Provider: "openai", BaseURL: base, OCRModel: "vision", AnalysisModel: "text"}).validate(); err == nil {
		t.Error("wrong provider for OpenRouter")
	}
}

func TestEnvFileIsExplicitAndPreservesProcessEnvironment(t *testing.T) {
	const key = "POSOSTAVU_TEST_ENV_FILE_PRIORITY"
	t.Setenv(key, "process-value")
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(key+"=file-value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := LoadEnvFile(path); err != nil {
		t.Fatal(err)
	}
	if os.Getenv(key) != "process-value" {
		t.Fatal("env file replaced the existing process environment")
	}
	if err := LoadEnvFile(""); err != nil {
		t.Fatal("an unspecified env file must not be read")
	}
}

func TestMalformedEnvFileDoesNotExposeItsContents(t *testing.T) {
	const secret = "private-value-must-not-appear"
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("invalid key ! "+secret+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	err := LoadEnvFile(path)
	if err == nil {
		t.Fatal("malformed env file was accepted")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatal("env parser error exposes file contents")
	}
}
