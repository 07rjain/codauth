package validator

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/rishabh/codex-auth-tui/internal/model"
)

var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)

func Alias(alias string) error {
	if !aliasPattern.MatchString(alias) {
		return fmt.Errorf("invalid alias %q: use 1-64 letters, numbers, dot, underscore, or dash", alias)
	}
	return nil
}

func ParseAuth(raw []byte, label string) (model.Metadata, string, error) {
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return model.Metadata{}, "", fmt.Errorf("invalid auth json: %w", err)
	}
	if len(data) == 0 {
		return model.Metadata{}, "", fmt.Errorf("auth json is empty")
	}
	meta := model.Metadata{Label: label, AuthType: "unknown"}
	if _, ok := data["OPENAI_API_KEY"]; ok {
		meta.AuthType = "api-key"
	}
	if token, ok := stringValue(data, "access_token"); ok {
		meta.AuthType = "chatgpt-oauth"
		if email, plan := claimsFromJWT(token); email != "" || plan != "" {
			meta.Email = email
			meta.Plan = plan
		}
	}
	if account, ok := data["account"].(map[string]any); ok {
		if email, ok := stringValue(account, "email"); ok {
			meta.Email = email
		}
		if team, ok := stringValue(account, "team"); ok {
			meta.Team = team
		}
	}
	sum := sha256.Sum256(raw)
	return meta, "sha256:" + fmt.Sprintf("%x", sum[:]), nil
}

func Redact(s string) string {
	fields := []string{"access_token", "refresh_token", "id_token", "OPENAI_API_KEY", "api_key", "cookie"}
	out := s
	for _, field := range fields {
		re := regexp.MustCompile(`(?i)("?` + regexp.QuoteMeta(field) + `"?\s*[:=]\s*)"?[^",\s}]+`)
		out = re.ReplaceAllString(out, `${1}"[REDACTED]"`)
	}
	reBearer := regexp.MustCompile(`(?i)bearer\s+[a-z0-9._\-]+`)
	out = reBearer.ReplaceAllString(out, "Bearer [REDACTED]")
	return out
}

func stringValue(m map[string]any, key string) (string, bool) {
	v, ok := m[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok && s != ""
}

func claimsFromJWT(token string) (string, string) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return "", ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ""
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", ""
	}
	email, _ := stringValue(claims, "email")
	plan, _ := stringValue(claims, "https://api.openai.com/auth/plan_type")
	if plan == "" {
		plan, _ = stringValue(claims, "plan")
	}
	return email, plan
}
