package config

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

var std *CoreConfig

type CoreConfig struct {
	MainConf MainConfig `yaml:"main"`
	LogsConf LogsConfig `yaml:"logger"`
}

func Conf() *CoreConfig {
	if std == nil {
		fmt.Println("config is nil")
		std = &CoreConfig{}
	}
	return std
}

type MainConfig struct {
	App           string            `yaml:"app"`
	HttpAddr      string            `yaml:"http_addr"`
	DatabaseConns map[string]string `yaml:"database_conns"`
	Redis         RedisConfig       `yaml:"redis"`
	JWT           JwtConfig         `yaml:"jwt"`
	Env           string            `yaml:"env"`
}

func LoadCoreConfigFromFile(filepath string) (*CoreConfig, error) {
	cfg := &CoreConfig{}
	err := LoadYamlLocalFile(filepath, cfg)
	if err != nil {
		return nil, err
	}
	std = cfg
	return cfg, nil
}

func LoadCoreConfig(configPath ...string) (*CoreConfig, error) {
	if len(configPath) > 0 && configPath[0] != "" {
		return LoadCoreConfigFromFile(configPath[0])
	}
	return nil, fmt.Errorf("config path is empty")
}

func LoadYamlLocalFile(file string, cfg interface{}) error {
	f, err := os.Open(file)
	if err != nil {
		fmt.Printf("[config] load %s failed, %s\n", file, err)
		return err
	}
	defer f.Close()
	err = yaml.NewDecoder(f).Decode(cfg)
	if err != nil {
		fmt.Printf("[config] decode %s failed, %s\n", file, err)
		return err
	}
	return nil
}

func LoadYamlReader(r io.Reader, cfg interface{}) error {
	err := yaml.NewDecoder(r).Decode(cfg)
	if err != nil {
		fmt.Printf("[config] decode %T failed, %s\n", r, err)
		return err
	}
	return nil
}

func Env() string {
	if cfgEnv := Conf().MainConf.Env; cfgEnv != "" {
		return cfgEnv
	}
	if env := os.Getenv("ENV"); env != "" {
		return env
	}
	return ""
}

func IsProd() bool { return Env() == "prod" }
func IsDev() bool  { return Env() == "dev" }