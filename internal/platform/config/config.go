package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	Environment string
	Http        HttpConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	Logging     LoggingConfig
}

type HttpConfig struct {
	Address                                            string
	ShutdownTimeout                                    time.Duration
	ReadHeader, ReadTimeout, WriteTimeout, IdleTimeout time.Duration
}

func newHTTPConfig() (*HttpConfig, error) {

	http_shutdown_timeout, err := parseEnv[time.Duration]("HTTP_SHUTDOWN", 10*time.Second)
	if err != nil {
		return nil, err
	}

	http_write_timeout, err := parseEnv[time.Duration]("HTTP_WRITE_TIMEOUT", 5*time.Second)
	if err != nil {
		return nil, err
	}

	http_read_timeout, err := parseEnv[time.Duration]("HTTP_READ_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}

	http_idle_timeout, err := parseEnv[time.Duration]("HTTP_IDLE_TIMEOUT", 60*time.Second)
	if err != nil {
		return nil, err
	}

	http_read_header_timeout, err := parseEnv[time.Duration]("HTTP_READ_HEADER_TIMEOUT", 20*time.Second)
	if err != nil {
		return nil, err
	}

	httpConfig := HttpConfig{
		Address:         env("HTTP_ADDR", ":8080"),
		IdleTimeout:     http_idle_timeout,
		ReadTimeout:     http_read_timeout,
		WriteTimeout:    http_write_timeout,
		ShutdownTimeout: http_shutdown_timeout,
		ReadHeader:      http_read_header_timeout,
	}

	return &httpConfig, nil
}

type DatabaseConfig struct {
	Host, Name, User, Password, SSLMode string
	Port, MaxOpenConns, MaxIdleConns    int
	ConnMaxLifetime, ConnectTimeout     time.Duration
}

func newDatabaseConfig() (*DatabaseConfig, error) {
	host, err := required("DATABASE_HOST")
	if err != nil {
		return nil, err
	}

	name, err := required("DATABASE_NAME")
	if err != nil {
		return nil, err
	}

	user, err := required("DATABASE_USER")
	if err != nil {
		return nil, err
	}

	password, err := required("DATABASE_PASSWORD")
	if err != nil {
		return nil, err
	}

	port, err := parseEnv[int]("DATABASE_PORT", 5432)
	if err != nil {
		return nil, err
	}

	connMaxLifetime, err := parseEnv[time.Duration]("DATABASE_CONNECT_MAX_LIFETIME", 10*time.Second)
	if err != nil {
		return nil, err
	}

	connectTimeout, err := parseEnv[time.Duration]("DATABASE_CONNECT_TIMEOUT", 5*time.Second)
	if err != nil {
		return nil, err
	}

	maxIdleConns, err := parseEnv[int]("DATABASE_MAX_IDLE_CONNS", 10)
	if err != nil {
		return nil, err
	}
	maxOpenConns, err := parseEnv[int]("DATABASE_MAX_OPEN_CONNS", 30)
	if err != nil {
		return nil, err
	}

	databaseConfig := DatabaseConfig{
		Host:            host,
		Name:            name,
		Port:            port,
		User:            user,
		Password:        password,
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		ConnectTimeout:  connectTimeout,
		ConnMaxLifetime: connMaxLifetime,
		SSLMode:         env("DATABASE_SSLMODE", "disable"),
	}
	return &databaseConfig, nil
}

type RedisConfig struct {
	Address, Password                      string
	DB                                     int
	TLS                                    bool
	DialTimeout, ReadTimeout, WriteTimeout time.Duration
}

func newRedisConfig() (*RedisConfig, error) {
	address, err := required("REDIS_ADDR")
	if err != nil {
		return nil, err
	}

	db, err := parseEnv[int]("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}

	password, err := required("REDIS_PASSWORD")
	if err != nil {
		return nil, err
	}

	tls, err := parseEnv[bool]("REDIS_TLS", false)
	if err != nil {
		return nil, err
	}

	dialTimeout, err := parseEnv[time.Duration]("REDIS_DIAL_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}

	readTimeout, err := parseEnv[time.Duration]("REDIS_READ_TIMEOUT", 5*time.Second)
	if err != nil {
		return nil, err
	}

	writeTimeout, err := parseEnv[time.Duration]("REDIS_WRITE_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}

	redisConfig := RedisConfig{
		Address:      address,
		DB:           db,
		TLS:          tls,
		Password:     password,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}

	return &redisConfig, nil
}

type LoggingConfig struct{ Level, Format string }

type SafeConfigSummary struct {
	Environment string
	HTTPAddr    string
	DBHost      string
	RedisAddr   string
}

func (c Config) SafeSummary() SafeConfigSummary {
	return SafeConfigSummary{
		Environment: c.Environment,
		HTTPAddr:    c.Http.Address,
		DBHost:      c.Database.Host,
		RedisAddr:   c.Redis.Address,
	}
}

func (c *Config) Validate() error {
	var problems []string

	switch c.Environment {
	case "local", "test", "ci", "staging", "production":
	default:
		problems = append(problems, "APP_ENV is unsupported")
	}

	switch {
	case c.Http.Address == "":
		problems = append(problems, "HTTP_ADDRESS must be provided")
	case c.Http.IdleTimeout < 1:
	case c.Http.ReadTimeout < 1:
	case c.Http.WriteTimeout < 1:
	case c.Http.ShutdownTimeout < 1:
		problems = append(problems, "All HTTP_*_TIMEOUT must be positive")
	}

	switch {
	case c.Database.Port <= 0, c.Database.Port > 65535:
		problems = append(problems, "DATABASE_PORT is out of range")
	case c.Database.MaxOpenConns < 1:
		problems = append(problems, "DATABASE_MAX_OPEN_CONNS must be positive")
	case c.Database.MaxIdleConns < 0, c.Database.MaxIdleConns > c.Database.MaxOpenConns:
		problems = append(problems, "DATABASE_MAX_IDLE_CONNS exceed pool bound")
	case c.Database.ConnMaxLifetime <= 0:
		problems = append(problems, "DATABASE_CONNS_MAX_LIFETIME must be positive")
	}

	switch {
	case c.Redis.WriteTimeout <= 0:
		problems = append(problems, "REDIS_WRITE_TIMEOUT must be positive")
	case c.Redis.DialTimeout <= 0:
		problems = append(problems, "REDIS_DIAL_TIMEOUT must be positive")
	case c.Redis.ReadTimeout <= 0:
		problems = append(problems, "REDIS_READ_TIMEOUT must be positive")
	case c.Redis.Address == "":
		problems = append(problems, "REDIS_ADDR must be provided")
	}

	switch {
	case c.Logging.Format == "":
		problems = append(problems, "LOGGING Format must be provided")
	case c.Logging.Level != "info":
	case c.Logging.Level != "debug":
	case c.Logging.Level != "trace":
	case c.Logging.Level != "error":
		problems = append(problems, "LOGGING Level must either be set as debug,info,trace or error")
	}

	if c.Environment == "production" && c.Database.SSLMode == "disable" {
		problems = append(problems, "production database TLS is required")
	}

	if len(problems) != 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func Load() (*Config, error) {

	httpConfig, err := newHTTPConfig()
	if err != nil {
		return nil, err
	}

	databaseConfig, err := newDatabaseConfig()
	if err != nil {
		return nil, err
	}

	redisConfig, err := newRedisConfig()
	if err != nil {
		return nil, err
	}

	cfg := Config{
		Environment: env("APP_ENV", "local"),
		Http:        *httpConfig,
		Database:    *databaseConfig,
		Redis:       *redisConfig,
		Logging: LoggingConfig{
			Level:  env("LOG_LEVEL", "debug"),
			Format: env("LOG_FORMAT", ""),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate configuration %w", err)
	}

	return &cfg, nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(value)
	}
	return fallback
}

func required(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}

func parseEnv[T int | bool | time.Duration](key string, fallback T) (T, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	switch any(fallback).(type) {
	case int:
		{
			val, err := strconv.Atoi(raw)
			if err != nil {
				var zero T
				return zero, fmt.Errorf("%s must be an integer", key)
			}
			return any(val).(T), nil
		}
	case bool:
		{
			val, err := strconv.ParseBool(raw)
			if err != nil {
				var zero T
				return zero, fmt.Errorf("%s must be a boolean", key)
			}
			return any(val).(T), nil
		}
	case time.Duration:
		{
			val, err := time.ParseDuration(raw)
			if err != nil {
				var zero T
				return zero, fmt.Errorf("%s must be a duration time", key)
			}
			return any(val).(T), nil
		}
	default:
		{
			return fallback, nil
		}
	}
}
