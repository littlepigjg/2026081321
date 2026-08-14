package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              int
	Host              string
	MaxHistory        int
	ShutdownTimeout   time.Duration
	SnapshotFile      string
	BackgroundInterval time.Duration
	LogLevel          string
	EnableSnapshot    bool
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

func Default() *Config {
	return &Config{
		Port:               8080,
		Host:               "0.0.0.0",
		MaxHistory:         1000,
		ShutdownTimeout:    5 * time.Second,
		SnapshotFile:       "history_snapshot.json",
		BackgroundInterval: 60 * time.Second,
		LogLevel:           "info",
		EnableSnapshot:     true,
		ReadTimeout:        10 * time.Second,
		WriteTimeout:       10 * time.Second,
		IdleTimeout:        120 * time.Second,
	}
}

func LoadFromEnv() (*Config, error) {
	cfg := Default()

	if v := os.Getenv("TP_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_PORT: %w", err)
		}
		cfg.Port = p
	}

	if v := os.Getenv("TP_HOST"); v != "" {
		cfg.Host = v
	}

	if v := os.Getenv("TP_MAX_HISTORY"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_MAX_HISTORY: %w", err)
		}
		cfg.MaxHistory = n
	}

	if v := os.Getenv("TP_SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_SHUTDOWN_TIMEOUT: %w", err)
		}
		cfg.ShutdownTimeout = d
	}

	if v := os.Getenv("TP_SNAPSHOT_FILE"); v != "" {
		cfg.SnapshotFile = v
	}

	if v := os.Getenv("TP_BG_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_BG_INTERVAL: %w", err)
		}
		cfg.BackgroundInterval = d
	}

	if v := os.Getenv("TP_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}

	if v := os.Getenv("TP_ENABLE_SNAPSHOT"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_ENABLE_SNAPSHOT: %w", err)
		}
		cfg.EnableSnapshot = b
	}

	if v := os.Getenv("TP_READ_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_READ_TIMEOUT: %w", err)
		}
		cfg.ReadTimeout = d
	}

	if v := os.Getenv("TP_WRITE_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_WRITE_TIMEOUT: %w", err)
		}
		cfg.WriteTimeout = d
	}

	if v := os.Getenv("TP_IDLE_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid TP_IDLE_TIMEOUT: %w", err)
		}
		cfg.IdleTimeout = d
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", c.Port)
	}
	if c.MaxHistory < 1 {
		return fmt.Errorf("max_history must be positive, got %d", c.MaxHistory)
	}
	if c.ShutdownTimeout < 1*time.Second {
		return fmt.Errorf("shutdown_timeout must be at least 1s, got %v", c.ShutdownTimeout)
	}
	if c.BackgroundInterval < 1*time.Second {
		return fmt.Errorf("background_interval must be at least 1s, got %v", c.BackgroundInterval)
	}
	if c.ReadTimeout < 1*time.Second {
		return fmt.Errorf("read_timeout must be at least 1s, got %v", c.ReadTimeout)
	}
	if c.WriteTimeout < 1*time.Second {
		return fmt.Errorf("write_timeout must be at least 1s, got %v", c.WriteTimeout)
	}
	validLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true, "fatal": true,
	}
	if !validLevels[c.LogLevel] {
		return fmt.Errorf("invalid log_level: %s", c.LogLevel)
	}
	return nil
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c *Config) String() string {
	return fmt.Sprintf(
		"Config{Port:%d, Host:%s, MaxHistory:%d, ShutdownTimeout:%v, BackgroundInterval:%v, LogLevel:%s, EnableSnapshot:%v}",
		c.Port, c.Host, c.MaxHistory, c.ShutdownTimeout, c.BackgroundInterval, c.LogLevel, c.EnableSnapshot,
	)
}

type ConfigOption func(*Config) error

func WithPort(port int) ConfigOption {
	return func(c *Config) error {
		c.Port = port
		return nil
	}
}

func WithHost(host string) ConfigOption {
	return func(c *Config) error {
		c.Host = host
		return nil
	}
}

func WithMaxHistory(n int) ConfigOption {
	return func(c *Config) error {
		c.MaxHistory = n
		return nil
	}
}

func WithShutdownTimeout(d time.Duration) ConfigOption {
	return func(c *Config) error {
		c.ShutdownTimeout = d
		return nil
	}
}

func WithLogLevel(level string) ConfigOption {
	return func(c *Config) error {
		c.LogLevel = level
		return nil
	}
}

func ApplyOptions(cfg *Config, opts ...ConfigOption) error {
	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			return err
		}
	}
	return cfg.Validate()
}