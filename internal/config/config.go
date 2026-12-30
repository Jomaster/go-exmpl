package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config — основная структура конфигурации приложения
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	Templates TemplatesConfig `yaml:"templates"`
	Static    StaticConfig    `yaml:"static"`
	Logging   LoggingConfig   `yaml:"logging"`
}

// ServerConfig — настройки сервера
type ServerConfig struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
}

// DatabaseConfig — настройки базы данных
type DatabaseConfig struct {
	Path string `yaml:"path"`
}

// TemplatesConfig — настройки шаблонов
type TemplatesConfig struct {
	Dir string `yaml:"dir"`
	Ext string `yaml:"ext"`
}

// StaticConfig — настройки статических файлов
type StaticConfig struct {
	Dir    string `yaml:"dir"`
	Prefix string `yaml:"prefix"`
}

// LoggingConfig — настройки логирования
type LoggingConfig struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

// Load загружает конфигурацию из YAML-файла
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	// Установить значения по умолчанию
	setDefaults(cfg)

	return cfg, nil
}

// setDefaults устанавливает значения по умолчанию
func setDefaults(cfg *Config) {
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}
	if cfg.Server.Host == "" {
		cfg.Server.Host = "localhost"
	}
	if cfg.Database.Path == "" {
		cfg.Database.Path = "./data/app.db"
	}
	if cfg.Templates.Dir == "" {
		cfg.Templates.Dir = "./templates"
	}
	if cfg.Templates.Ext == "" {
		cfg.Templates.Ext = ".html"
	}
	if cfg.Static.Dir == "" {
		cfg.Static.Dir = "./static"
	}
	if cfg.Static.Prefix == "" {
		cfg.Static.Prefix = "/static/"
	}
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = "info"
	}
}
