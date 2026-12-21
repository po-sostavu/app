package deploy

import (
	"errors"
	"regexp"
	"strings"
)

// ValidateSecrets проверяет содержимое файлов Compose до резервного копирования и миграций.
func ValidateSecrets(files map[string]string) error {
	values := map[string]map[string]string{}
	for _, name := range []string{"postgres", "api", "migrate"} {
		entry, err := parseSecrets(files[name])
		if err != nil {
			return err
		}

		expected := []string{"DB_PASSWORD"}
		if name == "postgres" {
			expected = []string{"POSTGRES_PASSWORD", "APP_DB_PASSWORD", "MIGRATOR_DB_PASSWORD"}
		}
		if name == "api" && len(entry) > 1 {
			if err := validateModel(entry); err != nil {
				return err
			}
		} else if len(entry) != len(expected) {
			return errors.New("unexpected secret field")
		}
		for _, key := range expected {
			if len(entry[key]) < 24 {
				return errors.New("invalid database secret")
			}
		}
		values[name] = entry
	}
	passwords := values["postgres"]
	admin, app, migrator := passwords["POSTGRES_PASSWORD"], passwords["APP_DB_PASSWORD"], passwords["MIGRATOR_DB_PASSWORD"]
	if admin == app || admin == migrator || app == migrator {
		return errors.New("database roles need different passwords")
	}
	if values["api"]["DB_PASSWORD"] != app || values["migrate"]["DB_PASSWORD"] != migrator {
		return errors.New("database secret mismatch")
	}
	return nil
}

func parseSecrets(raw string) (map[string]string, error) {
	entry := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || key == "" || value == "" || strings.ContainsAny(value, "\r\x00") || entry[key] != "" {
			return nil, errors.New("invalid environment entry")
		}
		entry[key] = value
	}
	return entry, nil
}

var modelName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$`)

var routerModel = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}/[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

func validateModel(entry map[string]string) error {
	var base string
	var model *regexp.Regexp
	switch entry["AI_PROVIDER"] {
	case "openai":
		base, model = "https://api.openai.com/v1", modelName
	case "openrouter":
		base, model = "https://openrouter.ai/api/v1", routerModel
	default:
		return errors.New("invalid API model settings")
	}
	if len(entry) != 6 || strings.TrimSuffix(entry["AI_BASE_URL"], "/") != base ||
		!model.MatchString(entry["AI_OCR_MODEL"]) || !model.MatchString(entry["AI_ANALYSIS_MODEL"]) {
		return errors.New("invalid API model settings")
	}
	key := entry["AI_API_KEY"]
	if key == "" || strings.ContainsAny(key, "'\"") || strings.IndexFunc(key, func(r rune) bool { return r < 33 || r > 126 }) != -1 {
		return errors.New("invalid API model settings")
	}
	return nil
}
