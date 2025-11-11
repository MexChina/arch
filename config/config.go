package config

import (
	"os"
	"sync"

	"gopkg.in/yaml.v2"
)

var (
	globalConfig *Config
	configOnce   sync.Once
)

type Config struct {
	Server struct {
		Addr string `yaml:"addr"`
		Mode string `yaml:"mode"`
	} `yaml:"server"`

	Database struct {
		DSN          string `yaml:"dsn"`
		MaxIdleConns int    `yaml:"max_idle_conns"`
		MaxOpenConns int    `yaml:"max_open_conns"`
	} `yaml:"database"`

	Log struct {
		Level      string `yaml:"level"`
		Path       string `yaml:"path"`
		MaxSize    int    `yaml:"max_size"`
		MaxBackups int    `yaml:"max_backups"`
		MaxAge     int    `yaml:"max_age"`
		Compress   bool   `yaml:"compress"`
	} `yaml:"log"`

	Key struct {
		Authorization string `yaml:"authorization"`
	} `yaml:"key"`

	Email struct {
		Email    string `yaml:"email"`
		Name     string `yaml:"name"`
		Password string `yaml:"password"`
		Smtp     string `yaml:"smtp"`
		Port     string `yaml:"port"`
	} `yaml:"email"`
}

func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 设置为全局配置
	SetGlobal(&cfg)
	return &cfg, nil
}

// SetGlobal 设置全局配置（线程安全）
func SetGlobal(cfg *Config) {
	configOnce.Do(func() {
		globalConfig = cfg
	})
}

// GetGlobal 获取全局配置
func GetGlobal() *Config {
	return globalConfig
}
