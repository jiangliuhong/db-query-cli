package config

import (
	"errors"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

const (
	ConfigFileName = ".db-query-cli-config"
	OriginGlobal   = "global"
	OriginLocal    = "local"
)

type Config struct {
	Sources map[string]Source `yaml:"sources"`
}

type Source struct {
	Type         string `yaml:"type"`
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Database     string `yaml:"database"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	DSN          string `yaml:"dsn"`
	Timeout      string `yaml:"timeout"`
	DefaultLimit int    `yaml:"default_limit"`
}

type ResolvedSource struct {
	Name   string
	Source Source
	Origin string
}

func DefaultGlobalPath(home string) string {
	return filepath.Join(home, ConfigFileName)
}

func DefaultLocalPath(cwd string) string {
	return filepath.Join(cwd, ConfigFileName)
}

func LoadFile(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, apperr.Config(apperr.CodeConfigNotFound, "config file not found", map[string]string{"path": path})
		}
		return Config{}, apperr.Config(apperr.CodeConfigError, "failed to read config file", map[string]string{"path": path})
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return Config{}, apperr.Config(apperr.CodeConfigError, "invalid YAML config", map[string]string{"path": path})
	}
	if cfg.Sources == nil {
		cfg.Sources = map[string]Source{}
	}
	return cfg, nil
}

func LoadOptional(path string) (Config, bool, error) {
	cfg, err := LoadFile(path)
	if err == nil {
		return cfg, true, nil
	}
	if appErr, ok := err.(*apperr.AppError); ok && appErr.Code == apperr.CodeConfigNotFound {
		return Config{Sources: map[string]Source{}}, false, nil
	}
	return Config{}, false, err
}

func LoadResolved(globalPath, localPath string) (map[string]ResolvedSource, error) {
	global, globalExists, err := LoadOptional(globalPath)
	if err != nil {
		return nil, err
	}
	local, localExists, err := LoadOptional(localPath)
	if err != nil {
		return nil, err
	}
	if !globalExists && !localExists {
		return nil, apperr.Config(apperr.CodeConfigNotFound, "config file not found", map[string]string{
			"global": globalPath,
			"local":  localPath,
		})
	}
	return Merge(global, local), nil
}

func Merge(global Config, local Config) map[string]ResolvedSource {
	out := make(map[string]ResolvedSource, len(global.Sources)+len(local.Sources))
	for name, source := range global.Sources {
		out[name] = ResolvedSource{Name: name, Source: source, Origin: OriginGlobal}
	}
	for name, source := range local.Sources {
		out[name] = ResolvedSource{Name: name, Source: source, Origin: OriginLocal}
	}
	return out
}

func GetSource(sources map[string]ResolvedSource, name string) (ResolvedSource, error) {
	if name == "" {
		return ResolvedSource{}, apperr.Source(apperr.CodeSourceNotFound, "source name is required", nil)
	}
	source, ok := sources[name]
	if !ok {
		return ResolvedSource{}, apperr.Source(apperr.CodeSourceNotFound, "source not found", map[string]string{"source": name})
	}
	if source.Source.Type == "" {
		return ResolvedSource{}, apperr.Source(apperr.CodeSourceError, "source type is required", map[string]string{"source": name})
	}
	return source, nil
}
