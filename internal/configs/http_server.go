package configs

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v2"
)

type HTTPConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	IdleTimeout     time.Duration `yaml:"idle_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	StaticDir       string        `yaml:"static_dir"`
}

func LoadHTTPConfig(path string) (*HTTPConfig, error) {
	cfg := &HTTPConfig{
		Host:            "0.0.0.0",
		Port:            8080,
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 5 * time.Second,
		StaticDir:       "./web/static",
	}

	data, err := os.ReadFile(path)
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse http config: %w", err)
		}
	}

	if envPort := os.Getenv("HTTP_PORT"); envPort != "" {
		fmt.Sscanf(envPort, "%d", &cfg.Port)
	}
	if envHost := os.Getenv("HTTP_HOST"); envHost != "" {
		cfg.Host = envHost
	}
	if envStatic := os.Getenv("STATIC_DIR"); envStatic != "" {
		cfg.StaticDir = envStatic
	}

	return cfg, nil
}

func (c *HTTPConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
