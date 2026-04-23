package config

import (
	"testing"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

func TestResolveSecretsFromEnvironmentReference(t *testing.T) {
	source := Source{
		Type:     "mysql",
		Password: "${DB_PASSWORD}",
		DSN:      "${DB_DSN}",
	}

	resolved, err := ResolveSecrets(source, func(name string) (string, bool) {
		values := map[string]string{
			"DB_PASSWORD": "super-secret-password",
			"DB_DSN":      "mysql://user:pass@example/db",
		}
		value, ok := values[name]
		return value, ok
	})
	if err != nil {
		t.Fatalf("ResolveSecrets returned error: %v", err)
	}

	if resolved.Password != "super-secret-password" {
		t.Fatalf("expected password to resolve, got %q", resolved.Password)
	}
	if resolved.DSN != "mysql://user:pass@example/db" {
		t.Fatalf("expected DSN to resolve, got %q", resolved.DSN)
	}
}

func TestResolveSecretsAllowsDirectValues(t *testing.T) {
	source := Source{Type: "mysql", Password: "direct-secret"}
	resolved, err := ResolveSecrets(source, func(name string) (string, bool) {
		t.Fatalf("lookup should not be called for direct value %q", name)
		return "", false
	})
	if err != nil {
		t.Fatalf("ResolveSecrets returned error: %v", err)
	}
	if resolved.Password != "direct-secret" {
		t.Fatalf("expected direct value, got %q", resolved.Password)
	}
}

func TestResolveSecretsMissingEnvironmentReturnsExitCodeFive(t *testing.T) {
	_, err := ResolveSecrets(Source{Password: "${DB_PASSWORD}"}, func(name string) (string, bool) {
		return "", false
	})

	appErr, ok := err.(*apperr.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.ExitCode != 5 {
		t.Fatalf("expected secret exit code 5, got %d", appErr.ExitCode)
	}
	if appErr.Details["env"] != "DB_PASSWORD" {
		t.Fatalf("expected env detail DB_PASSWORD, got %q", appErr.Details["env"])
	}
}
