package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sirupsen/logrus"
)

const (
	envPort     = "PORT"
	envEnv      = "ENV"
	envNodeEnv  = "NODE_ENV"
	envLogLevel = "LOG_LEVEL"
	envDebug    = "DEBUG"

	defaultPort     = 3000
	defaultEnv      = "dev"
	defaultNodeEnv  = "development"
	defaultLogLevel = "info"
)

// Env represents which deployment stage the server is running in. The JS
// version treats "prod" specially (HTTPS redirect) and we preserve that.
type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
	EnvTest Env = "test"
)

type Config struct {
	Port     int
	Env      Env
	NodeEnv  string
	LogLevel logrus.Level
	Debug    bool
}

func NewConfig() (*Config, error) {
	port, err := readIntEnv(envPort, defaultPort)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s while loading config: %w", envPort, err)
	}

	env, err := parseEnvChoice(envEnv, defaultEnv, []string{string(EnvDev), string(EnvProd), string(EnvTest)})
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s while loading config: %w", envEnv, err)
	}

	nodeEnv, err := parseEnvChoice(envNodeEnv, defaultNodeEnv, []string{"development", "production", "test"})
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s while loading config: %w", envNodeEnv, err)
	}

	rawLevel, err := parseEnvChoice(envLogLevel, defaultLogLevel, []string{"error", "warn", "info", "debug"})
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s while loading config: %w", envLogLevel, err)
	}
	level, err := logrus.ParseLevel(rawLevel)
	if err != nil {
		return nil, fmt.Errorf("failed to parse logrus level while loading config: %w", err)
	}

	debug, err := readBoolEnv(envDebug, false)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s while loading config: %w", envDebug, err)
	}

	return &Config{
		Port:     port,
		Env:      Env(env),
		NodeEnv:  nodeEnv,
		LogLevel: level,
		Debug:    debug,
	}, nil
}

// NewLogger returns the canonical app logger. JSON formatter is chosen because
// we want structured logs that downstream aggregators can parse without glue code.
func (c *Config) NewLogger() *logrus.Logger {
	logger := logrus.New()
	logger.SetLevel(c.LogLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})
	return logger
}

func readIntEnv(key string, fallback int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("value %q is not a valid integer: %w", raw, err)
	}
	return v, nil
}

func readBoolEnv(key string, fallback bool) (bool, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("value %q is not a valid boolean: %w", raw, err)
	}
	return v, nil
}

func parseEnvChoice(key, fallback string, choices []string) (string, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	lowered := strings.ToLower(raw)
	for _, c := range choices {
		if c == lowered {
			return c, nil
		}
	}
	return "", fmt.Errorf("value %q is not one of %v", raw, choices)
}
