package validator

import "testing"

func TestAlias(t *testing.T) {
	valid := []string{"work", "personal_1", "client-a", "x.y"}
	for _, alias := range valid {
		if err := Alias(alias); err != nil {
			t.Fatalf("expected %q to be valid: %v", alias, err)
		}
	}
	invalid := []string{"", "../x", "x/y", "has space"}
	for _, alias := range invalid {
		if err := Alias(alias); err == nil {
			t.Fatalf("expected %q to be invalid", alias)
		}
	}
}

func TestParseAuthAndRedact(t *testing.T) {
	raw := []byte(`{"access_token":"secret-token","refresh_token":"refresh-token"}`)
	meta, fp, err := ParseAuth(raw, "personal")
	if err != nil {
		t.Fatal(err)
	}
	if meta.AuthType != "chatgpt-oauth" {
		t.Fatalf("expected oauth auth type, got %q", meta.AuthType)
	}
	if fp == "" {
		t.Fatal("expected fingerprint")
	}
	redacted := Redact(`access_token=secret-token refresh_token=refresh-token Authorization: Bearer abc.def`)
	if redacted == "" || redacted == `access_token=secret-token refresh_token=refresh-token Authorization: Bearer abc.def` {
		t.Fatal("expected redaction to change the string")
	}
}
