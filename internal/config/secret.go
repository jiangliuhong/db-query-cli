package config

import (
	"strings"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

func ResolveSecrets(source Source, lookup func(string) (string, bool)) (Source, error) {
	var err error
	source.Password, err = resolveSecretValue(source.Password, lookup)
	if err != nil {
		return Source{}, err
	}
	source.DSN, err = resolveSecretValue(source.DSN, lookup)
	if err != nil {
		return Source{}, err
	}
	return source, nil
}

func resolveSecretValue(value string, lookup func(string) (string, bool)) (string, error) {
	envName, ok := envReference(value)
	if !ok {
		return value, nil
	}
	resolved, found := lookup(envName)
	if !found {
		return "", apperr.Secret(apperr.CodeSecretMissing, "environment variable not found", map[string]string{"env": envName})
	}
	return resolved, nil
}

func envReference(value string) (string, bool) {
	if !strings.HasPrefix(value, "${") || !strings.HasSuffix(value, "}") || len(value) <= 3 {
		return "", false
	}
	envName := strings.TrimSuffix(strings.TrimPrefix(value, "${"), "}")
	if envName == "" {
		return "", false
	}
	return envName, true
}
