package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

func TestSourcesHumanOutputContainsProd(t *testing.T) {
	restore := setupConfigEnv(t)
	defer restore()

	stdout, _, err := executeCommand("sources")
	if err != nil {
		t.Fatalf("sources returned error: %v", err)
	}

	if !strings.Contains(stdout, "prod") {
		t.Fatalf("expected human output to contain prod, got %s", stdout)
	}
	if !strings.Contains(stdout, "NAME") || !strings.Contains(stdout, "TYPE") || !strings.Contains(stdout, "ORIGIN") {
		t.Fatalf("expected table headers NAME TYPE ORIGIN, got %s", stdout)
	}
}

func TestSourcesJSONOutputContainsEnvelope(t *testing.T) {
	restore := setupConfigEnv(t)
	defer restore()

	stdout, _, err := executeCommand("sources", "--json")
	if err != nil {
		t.Fatalf("sources --json returned error: %v", err)
	}

	for _, want := range []string{`"ok":true`, `"data":[`, `"format_version":"v1"`, `"name":"prod"`} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("expected JSON output to contain %s, got %s", want, stdout)
		}
	}
}

func TestSourceGetHumanDoesNotLeakSecret(t *testing.T) {
	restore := setupConfigEnv(t)
	defer restore()

	stdout, _, err := executeCommand("source", "get", "prod")
	if err != nil {
		t.Fatalf("source get returned error: %v", err)
	}

	if !strings.Contains(stdout, "Name: prod") {
		t.Fatalf("expected source details for prod, got %s", stdout)
	}
	if strings.Contains(stdout, "super-secret-password") {
		t.Fatalf("human output leaked secret: %s", stdout)
	}
}

func TestSourceGetJSONDoesNotLeakSecret(t *testing.T) {
	restore := setupConfigEnv(t)
	defer restore()

	stdout, _, err := executeCommand("source", "get", "prod", "--json")
	if err != nil {
		t.Fatalf("source get --json returned error: %v", err)
	}

	if !strings.Contains(stdout, `"ok":true`) {
		t.Fatalf("expected ok JSON envelope, got %s", stdout)
	}
	if strings.Contains(stdout, "super-secret-password") {
		t.Fatalf("JSON output leaked secret: %s", stdout)
	}
}

func TestSourceGetMissingSourceReturnsExitCodeFour(t *testing.T) {
	restore := setupConfigEnv(t)
	defer restore()

	stdout, _, err := executeCommand("source", "get", "missing", "--json")
	if err == nil {
		t.Fatal("expected missing source error")
	}
	if got := apperr.ExitCodeFor(err); got != 4 {
		t.Fatalf("expected exit code 4, got %d", got)
	}
	if !strings.Contains(stdout, `"ok":false`) || !strings.Contains(stdout, `"code":"SOURCE_NOT_FOUND"`) {
		t.Fatalf("expected JSON error envelope, got %s", stdout)
	}
}

func TestSourcesMissingConfigReturnsExitCodeThree(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("HOME", home)
	restore := chdir(t, cwd)
	defer restore()

	stdout, _, err := executeCommand("sources", "--json")
	if err == nil {
		t.Fatal("expected missing config error")
	}
	if got := apperr.ExitCodeFor(err); got != 3 {
		t.Fatalf("expected exit code 3, got %d", got)
	}
	if !strings.Contains(stdout, `"code":"CONFIG_NOT_FOUND"`) {
		t.Fatalf("expected CONFIG_NOT_FOUND JSON, got %s", stdout)
	}
}

func setupConfigEnv(t *testing.T) func() {
	t.Helper()

	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("HOME", home)

	writeFile(t, filepath.Join(home, ".db-query-cli-config"), `
sources:
  prod:
    type: mysql
    host: global.example.com
    password: global-secret
  dev:
    type: postgresql
    host: dev.example.com
`)
	writeFile(t, filepath.Join(cwd, ".db-query-cli-config"), `
sources:
  prod:
    type: mysql
    host: local.example.com
    port: 3306
    database: app
    user: app_user
    password: super-secret-password
`)

	return chdir(t, cwd)
}

func executeCommand(args ...string) (string, string, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	root := NewRootCommand(&stdout, &stderr)
	root.SetArgs(args)
	err := root.Execute()
	return stdout.String(), stderr.String(), err
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}

func chdir(t *testing.T, dir string) func() {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("get cwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	return func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatalf("restore cwd: %v", err)
		}
	}
}
