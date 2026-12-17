package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	ErrNoAccountSelected = errors.New("no account selected")
	ErrAccountNotFound   = errors.New("account not found")
)

type Config struct {
	CurrentAccount string          `yaml:"current_account"`
	Accounts       []AccountConfig `yaml:"accounts,omitempty"`
}

type AccountConfig struct {
	Name         string `yaml:"name"`
	Provider     string `yaml:"provider,omitempty"`
	Driver       string `yaml:"driver"`
	AuthMethod   string `yaml:"auth_method,omitempty"`
	Path         string `yaml:"path,omitempty"`
	Host         string `yaml:"host,omitempty"`
	Port         int    `yaml:"port,omitempty"`
	Username     string `yaml:"username,omitempty"`
	Password     string `yaml:"password,omitempty"`
	TLS          bool   `yaml:"tls,omitempty"`
	Mailbox      string `yaml:"mailbox,omitempty"`
	SMTPHost     string            `yaml:"smtp_host,omitempty"`
	SMTPPort     int               `yaml:"smtp_port,omitempty"`
	SMTPUsername string            `yaml:"smtp_username,omitempty"`
	SMTPPassword string            `yaml:"smtp_password,omitempty"`
	SMTPTLS      bool              `yaml:"smtp_tls,omitempty"`
	BaseURL      string            `yaml:"base_url,omitempty"`
	Headers      map[string]string `yaml:"headers,omitempty"`
	Timeout      string            `yaml:"timeout,omitempty"`
}

func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".mailcli.yaml"
	}

	return filepath.Join(home, ".config", "mailcli", "config.yaml")
}

func Marshal(cfg Config) ([]byte, error) {
	return yaml.Marshal(cfg)
}

func UnmarshalRaw(data []byte) (Config, error) {
	var cfg Config
	err := yaml.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Unmarshal(data []byte) (Config, error) {
	cfg, err := UnmarshalRaw(data)
	if err != nil {
		return Config{}, err
	}
	for i := range cfg.Accounts {
		cfg.Accounts[i].Password = expandSecretEnv(cfg.Accounts[i].Password)
		cfg.Accounts[i].SMTPPassword = expandSecretEnv(cfg.Accounts[i].SMTPPassword)
		if len(cfg.Accounts[i].Headers) > 0 {
			expanded := make(map[string]string, len(cfg.Accounts[i].Headers))
			for k, v := range cfg.Accounts[i].Headers {
				expanded[k] = expandSecretEnv(v)
			}
			cfg.Accounts[i].Headers = expanded
		}
	}

	return cfg, nil
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	cfg, err := Unmarshal(data)
	if err != nil {
		return Config{}, err
	}

	baseDir := filepath.Dir(path)
	resolveConfigPaths(baseDir, &cfg)

	return cfg, nil
}

func LoadRaw(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	cfg, err := UnmarshalRaw(data)
	if err != nil {
		return Config{}, err
	}

	baseDir := filepath.Dir(path)
	resolveConfigPaths(baseDir, &cfg)

	return cfg, nil
}

func (c Config) ResolveAccount(name string) (AccountConfig, error) {
	target := name
	if target == "" {
		target = c.CurrentAccount
	}

	for _, account := range c.Accounts {
		if account.Name == target {
			return account, nil
		}
	}

	if target == "" {
		return AccountConfig{}, ErrNoAccountSelected
	}

	return AccountConfig{}, fmt.Errorf("%w: %s", ErrAccountNotFound, target)
}

func expandSecretEnv(value string) string {
	if value == "" {
		return ""
	}
	return os.ExpandEnv(value)
}

func resolveConfigPath(baseDir, value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || filepath.IsAbs(trimmed) {
		return trimmed
	}
	return filepath.Clean(filepath.Join(baseDir, trimmed))
}

func resolveConfigPaths(baseDir string, cfg *Config) {
	for i := range cfg.Accounts {
		cfg.Accounts[i].Path = resolveConfigPath(baseDir, cfg.Accounts[i].Path)
	}
}
