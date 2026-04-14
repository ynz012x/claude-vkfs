// Package config loads the vkfs configuration file (~/.vkfs/config.yaml).
// It mirrors the vkfs internal config structure so we can call vkfs public
// factory functions without importing the internal package.
package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config mirrors github.com/ZeroZ-lab/vkfs/internal/config.Config.
type Config struct {
	VectorStore struct {
		Backend string `yaml:"backend"`
		Zilliz  struct {
			Endpoint   string `yaml:"endpoint"`
			APIKey     string `yaml:"api_key"`
			Collection string `yaml:"collection"`
		} `yaml:"zilliz"`
		Milvus struct {
			Endpoint   string `yaml:"endpoint"`
			APIKey     string `yaml:"api_key"`
			Collection string `yaml:"collection"`
		} `yaml:"milvus"`
		Qdrant struct {
			Endpoint   string `yaml:"endpoint"`
			APIKey     string `yaml:"api_key"`
			Collection string `yaml:"collection"`
		} `yaml:"qdrant"`
		SQLite struct {
			Path string `yaml:"path"`
		} `yaml:"sqlite"`
	} `yaml:"vectorstore"`

	Embedding struct {
		Provider string `yaml:"provider"`
		OpenAI   struct {
			APIKey  string `yaml:"api_key"`
			Model   string `yaml:"model"`
			BaseURL string `yaml:"base_url"`
		} `yaml:"openai"`
		Cohere struct {
			APIKey string `yaml:"api_key"`
			Model  string `yaml:"model"`
		} `yaml:"cohere"`
		SiliconFlow struct {
			APIKey string `yaml:"api_key"`
			Model  string `yaml:"model"`
		} `yaml:"siliconflow"`
		Ollama struct {
			BaseURL   string `yaml:"base_url"`
			Model     string `yaml:"model"`
			APIKey    string `yaml:"api_key"`
			Dimension int    `yaml:"dimension"`
		} `yaml:"ollama"`
	} `yaml:"embedding"`
}

// LoadDefault loads config from $VKFS_CONFIG or ~/.vkfs/config.yaml.
func LoadDefault() (*Config, error) {
	if path := os.Getenv("VKFS_CONFIG"); path != "" {
		return Load(path)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}
	return Load(home + "/.vkfs/config.yaml")
}

// Load reads and parses a config file at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	expandEnvVars(&cfg)
	return &cfg, nil
}

func expandEnvVars(cfg *Config) {
	expand := func(s string) string {
		return os.Expand(s, func(k string) string { return os.Getenv(strings.TrimSpace(k)) })
	}
	cfg.VectorStore.SQLite.Path = expand(cfg.VectorStore.SQLite.Path)
	cfg.VectorStore.Zilliz.Endpoint = expand(cfg.VectorStore.Zilliz.Endpoint)
	cfg.VectorStore.Zilliz.APIKey = expand(cfg.VectorStore.Zilliz.APIKey)
	cfg.VectorStore.Zilliz.Collection = expand(cfg.VectorStore.Zilliz.Collection)
	cfg.Embedding.OpenAI.APIKey = expand(cfg.Embedding.OpenAI.APIKey)
	cfg.Embedding.OpenAI.Model = expand(cfg.Embedding.OpenAI.Model)
	cfg.Embedding.OpenAI.BaseURL = expand(cfg.Embedding.OpenAI.BaseURL)
	cfg.Embedding.Ollama.BaseURL = expand(cfg.Embedding.Ollama.BaseURL)
	cfg.Embedding.Ollama.Model = expand(cfg.Embedding.Ollama.Model)
	cfg.Embedding.Ollama.APIKey = expand(cfg.Embedding.Ollama.APIKey)
	cfg.Embedding.SiliconFlow.APIKey = expand(cfg.Embedding.SiliconFlow.APIKey)
	cfg.Embedding.SiliconFlow.Model = expand(cfg.Embedding.SiliconFlow.Model)
	cfg.Embedding.Cohere.APIKey = expand(cfg.Embedding.Cohere.APIKey)
	cfg.Embedding.Cohere.Model = expand(cfg.Embedding.Cohere.Model)
}
