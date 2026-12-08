package main

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type ServerConfig struct {
	Port string `yaml:"port"`
}

type RouteConfig struct {
	Prefix string `yaml:"prefix"`
	Target string `yaml:"target"`
}

type Config struct {
	ProxyServer ServerConfig `yaml:"proxy-server"`
	AdminServer ServerConfig `yaml:"admin-server"`
	Routes []RouteConfig `yaml:"routes"`
}

// Parses the yml config file of given path and stores in a Config struct
func LoadConfig(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	err = yaml.Load(data, &cfg, yaml.WithKnownFields())
	if err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	return &cfg, nil
}