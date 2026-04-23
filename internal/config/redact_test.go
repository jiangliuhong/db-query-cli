package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestRedactDoesNotExposeSecrets(t *testing.T) {
	redacted := Redact("prod", ResolvedSource{
		Name:   "prod",
		Origin: OriginLocal,
		Source: Source{
			Type:     "mysql",
			Host:     "db.example.com",
			Port:     3306,
			Database: "app",
			User:     "app_user",
			Password: "super-secret-password",
			DSN:      "mysql://user:super-secret-password@db.example.com/app",
		},
	})

	rendered := fmt.Sprintf("%+v", redacted)
	if strings.Contains(rendered, "super-secret-password") {
		t.Fatalf("redacted struct leaked secret: %s", rendered)
	}

	payload, err := json.Marshal(redacted)
	if err != nil {
		t.Fatalf("marshal redacted source: %v", err)
	}
	if strings.Contains(string(payload), "super-secret-password") {
		t.Fatalf("redacted JSON leaked secret: %s", payload)
	}
	if !redacted.HasPassword {
		t.Fatal("expected HasPassword to be true")
	}
	if !redacted.HasDSN {
		t.Fatal("expected HasDSN to be true")
	}
}
