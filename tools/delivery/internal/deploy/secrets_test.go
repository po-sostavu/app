package deploy

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"
)

func TestServerEnvironment(t *testing.T) {
	template, err := os.ReadFile("../../../../infra/production/api.env.example")
	if err != nil {
		t.Fatal(err)
	}
	admin, app, migrator, key := rand.Text()+"$literal", rand.Text()+"$literal", rand.Text()+"$literal", rand.Text()
	api := strings.NewReplacer("DB_PASSWORD=", "DB_PASSWORD="+app, "AI_API_KEY=", "AI_API_KEY="+key).Replace(strings.ReplaceAll(string(template), "\r\n", "\n"))
	router := strings.NewReplacer("AI_PROVIDER=openai", "AI_PROVIDER=openrouter", "https://api.openai.com/v1", "https://openrouter.ai/api/v1", "gpt-6-luna", "openai/gpt-6-luna").Replace(api)
	postgres := "POSTGRES_PASSWORD=" + admin + "\nAPP_DB_PASSWORD=" + app + "\nMIGRATOR_DB_PASSWORD=" + migrator + "\n"
	migrate := "DB_PASSWORD=" + migrator + "\n"
	for _, tc := range []struct {
		name     string
		api      string
		postgres string
		migrate  string
		valid    bool
	}{
		{"server example", api, postgres, migrate, true},
		{"router", router, postgres, migrate, true},
		{"router wrong base", strings.Replace(router, "openrouter.ai/api", "api.openai.com", 1), postgres, migrate, false},
		{"router missing owner", strings.Replace(router, "openai/gpt", "gpt", 1), postgres, migrate, false},
		{"router extra separator", strings.ReplaceAll(router, "openai/gpt", "openai//gpt"), postgres, migrate, false},
		{"router search", strings.ReplaceAll(router, "gpt-6-luna", "gpt-6-luna:online"), postgres, migrate, false},
		{"previous release", "DB_PASSWORD=" + app, postgres, migrate, true},
		{"model override", strings.ReplaceAll(api, "gpt-6-luna", "custom-2"), postgres, migrate, true},
		{"missing key", strings.ReplaceAll(api, "AI_API_KEY="+key+"\n", ""), postgres, migrate, false},
		{"blank key", strings.ReplaceAll(api, key, ""), postgres, migrate, false},
		{"malformed key", strings.ReplaceAll(api, key, key+" more"), postgres, migrate, false},
		{"unknown option", api + "\nEXTRA=" + key, postgres, migrate, false},
		{"duplicate", api + "\nAI_API_KEY=" + key, postgres, migrate, false},
		{"unsupported provider", strings.Replace(api, "AI_PROVIDER=openai", "AI_PROVIDER=other", 1), postgres, migrate, false},
		{"unexpected destination", strings.ReplaceAll(api, "api.openai.com", "invalid.example"), postgres, migrate, false},
		{"bad model", strings.ReplaceAll(api, "gpt-6-luna", "bad/model"), postgres, migrate, false},
		{"truncated password", strings.ReplaceAll(api, app, "short"), strings.ReplaceAll(postgres, app, "short"), migrate, false},
		{"duplicate role passwords", api, strings.ReplaceAll(postgres, admin, app), migrate, false},
		{"mismatched password", strings.ReplaceAll(api, app, admin), postgres, migrate, false},
		{"model settings on migrator", api, postgres, strings.ReplaceAll(api, app, migrator), false},
		{"model settings on database", api, postgres + "AI_API_KEY=" + key, migrate, false},
		{"wrong line ending", strings.ReplaceAll(api, "\n", "\r\n"), postgres, migrate, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSecrets(map[string]string{"api": tc.api, "postgres": tc.postgres, "migrate": tc.migrate})
			if err != nil {
				for _, v := range []string{admin, app, migrator, key} {
					if strings.Contains(err.Error(), v) {
						t.Fatal("secret in error")
					}
				}
			}
			if (err == nil) != tc.valid {
				t.Fatalf("valid: got %t, want %t", err == nil, tc.valid)
			}
		})
	}
}
