package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func GetConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}

	defer f.Close()

	var cfg Config
	if err = yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

type Config struct {
	Port        string      `yaml:"port"`
	DatabaseURL string      `yaml:"database_url"`
	JWTSecret   string      `yaml:"jwt_secret"`
	GraylogCfg  *GraylogCfg `yaml:"graylog_cfg"`
	CorsCfg     *CorsCfg    `yaml:"cors_cfg"`
}

type GraylogCfg struct {
	Facility string `yaml:"facility"`
	Level    string `yaml:"level"`
}

type CorsCfg struct {
	AllowOrigins     []string `yaml:"allow_origins"`
	AllowMethods     []string `yaml:"allow_methods"`
	AllowHeaders     []string `yaml:"allow_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
}
