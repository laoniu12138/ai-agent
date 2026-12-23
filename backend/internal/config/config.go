package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	DeepSeek DeepSeekConfig `mapstructure:"deepseek"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type DeepSeekConfig struct {
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
	Model   string `mapstructure:"model"`
}

// Load 使用 viper 读取 config/config.yaml，环境变量优先
// （SERVER_PORT / DEEPSEEK_API_KEY / DEEPSEEK_BASE_URL / DEEPSEEK_MODEL）
func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("config")

	v.SetDefault("server.port", "8080")
	v.SetDefault("deepseek.base_url", "https://api.deepseek.com")
	v.SetDefault("deepseek.model", "deepseek-chat")

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.BindEnv("server.port")
	v.BindEnv("deepseek.api_key")
	v.BindEnv("deepseek.base_url")
	v.BindEnv("deepseek.model")

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config.yaml: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if cfg.DeepSeek.APIKey == "" {
		return nil, errors.New("deepseek.api_key 未配置：请在 config.yaml 中填写，或设置环境变量 DEEPSEEK_API_KEY")
	}
	return &cfg, nil
}
