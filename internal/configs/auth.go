package configs

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v2"
)

type AuthConfig struct {
	JWTSecretKey     string        `yaml:"jwt_secret_key"`
	JWTRefreshSecret string        `yaml:"jwt_refresh_secret"`
	JWTAccessTTL     time.Duration `yaml:"jwt_access_ttl"`
	JWTRefreshTTL    time.Duration `yaml:"jwt_refresh_ttl"`
}

func LoadAuthConfig(path string) (*AuthConfig, error) {
	cfg := &AuthConfig{
		JWTSecretKey: "jwtserversecret",
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error open file %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse http config: %w", err)
	}

	if envJWTSecret := os.Getenv("JWT_SECRET_KEY"); envJWTSecret != "" {
		cfg.JWTSecretKey = envJWTSecret
	}
	return cfg, nil
}
