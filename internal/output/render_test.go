package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

func TestRenderJSONSuccessEnvelope(t *testing.T) {
	var buf bytes.Buffer
	err := RenderJSON(&buf, Success(map[string]string{"name": "prod"}, map[string]any{
		"source":      "prod",
		"source_type": "mysql",
	}, nil))
	if err != nil {
		t.Fatalf("render json: %v", err)
	}

	got := buf.String()
	for _, want := range []string{`"ok":true`, `"data":`, `"meta":`, `"warnings":[]`, `"error":null`, `"format_version":"v1"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected JSON to contain %s, got %s", want, got)
		}
	}
}

func TestRenderJSONErrorEnvelope(t *testing.T) {
	var buf bytes.Buffer
	err := RenderJSON(&buf, Failure(apperr.Config(apperr.CodeConfigNotFound, "config file not found", nil), nil, nil))
	if err != nil {
		t.Fatalf("render json: %v", err)
	}

	got := buf.String()
	for _, want := range []string{`"ok":false`, `"data":null`, `"format_version":"v1"`, `"code":"CONFIG_NOT_FOUND"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected JSON to contain %s, got %s", want, got)
		}
	}
}

func TestRenderDetails(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderDetails(&buf, [][2]string{{"Name", "prod"}, {"Type", "mysql"}}); err != nil {
		t.Fatalf("render details: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "Name: prod") || !strings.Contains(got, "Type: mysql") {
		t.Fatalf("unexpected details output: %s", got)
	}
}
