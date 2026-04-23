package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

func TestLoadFileLoadsYAMLWithMultipleSources(t *testing.T) {
	path := writeTempConfig(t, `
sources:
  prod:
    type: mysql
    host: db.example.com
    port: 3306
    database: app
    user: app_user
    password: ${DB_PASSWORD}
    timeout: 5s
    default_limit: 100
  analytics:
    type: postgresql
    dsn: ${PG_DSN}
`)

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	if len(cfg.Sources) != 2 {
		t.Fatalf("expected 2 sources, got %d", len(cfg.Sources))
	}
	if cfg.Sources["prod"].Host != "db.example.com" {
		t.Fatalf("expected prod host db.example.com, got %q", cfg.Sources["prod"].Host)
	}
	if cfg.Sources["analytics"].Type != "postgresql" {
		t.Fatalf("expected analytics type postgresql, got %q", cfg.Sources["analytics"].Type)
	}
}

func TestDefaultConfigPaths(t *testing.T) {
	if got := DefaultGlobalPath("/home/tester"); got != filepath.Join("/home/tester", ".db-query-cli-config") {
		t.Fatalf("unexpected global path: %s", got)
	}
	if got := DefaultLocalPath("/workspace/project"); got != filepath.Join("/workspace/project", ".db-query-cli-config") {
		t.Fatalf("unexpected local path: %s", got)
	}
}

func TestLoadFileInvalidYAMLReturnsConfigError(t *testing.T) {
	path := writeTempConfig(t, `sources: [`)

	_, err := LoadFile(path)
	appErr, ok := err.(*apperr.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.ExitCode != 3 {
		t.Fatalf("expected exit code 3, got %d", appErr.ExitCode)
	}
}

func TestMergeLocalSourceReplacesGlobalSource(t *testing.T) {
	global := Config{Sources: map[string]Source{
		"prod": {Type: "mysql", Host: "global.example.com", User: "global", Password: "global-only-password"},
		"dev":  {Type: "mysql", Host: "dev.example.com"},
	}}
	local := Config{Sources: map[string]Source{
		"prod": {Type: "postgresql", Host: "local.example.com", User: "local"},
	}}

	merged := Merge(global, local)
	prod := merged["prod"]

	if prod.Origin != OriginLocal {
		t.Fatalf("expected local origin, got %q", prod.Origin)
	}
	if prod.Source.Type != "postgresql" {
		t.Fatalf("expected local source type, got %q", prod.Source.Type)
	}
	if prod.Source.Host != "local.example.com" {
		t.Fatalf("expected local host, got %q", prod.Source.Host)
	}
	if prod.Source.Password == "global-only-password" {
		t.Fatal("local source unexpectedly kept a global-only password")
	}
	if merged["dev"].Origin != OriginGlobal {
		t.Fatalf("expected dev source to remain global, got %q", merged["dev"].Origin)
	}
}

func TestGetSource(t *testing.T) {
	sources := Merge(Config{Sources: map[string]Source{
		"prod": {Type: "mysql", Host: "db.example.com"},
	}}, Config{})

	source, err := GetSource(sources, "prod")
	if err != nil {
		t.Fatalf("GetSource returned error: %v", err)
	}
	if source.Name != "prod" {
		t.Fatalf("expected source name prod, got %q", source.Name)
	}

	_, err = GetSource(sources, "missing")
	appErr, ok := err.(*apperr.AppError)
	if !ok {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.ExitCode != 4 {
		t.Fatalf("expected source exit code 4, got %d", appErr.ExitCode)
	}
}

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".db-query-cli-config")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}
