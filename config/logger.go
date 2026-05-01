package config

import (
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LogsConfig map[string][]LogConfig

type LogConfig struct {
	Writer  string        `yaml:"writer"`
	Encoder string        `yaml:"encoder"`
	Level   zapcore.Level `yaml:"level"`
	*lumberjack.Logger    `yaml:",inline"`
}

func (c LogsConfig) Get(name string) []LogConfig {
	cfg, ok := c[name]
	if !ok {
		return []LogConfig{defaultLogConfig}
	}
	return cfg
}

func (c LogsConfig) Default() []LogConfig {
	for _, name := range []string{"main", "default"} {
		cfg, ok := c[name]
		if !ok {
			break
		}
		return cfg
	}
	return []LogConfig{defaultLogConfig}
}

var defaultLogConfig = LogConfig{
	Writer: "console",
	Level:  zapcore.InfoLevel,
}