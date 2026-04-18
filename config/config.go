package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App      AppConfig      `yaml:"app"`
	HTTP     HTTPConfig     `yaml:"http"`
	Database DatabaseConfig `yaml:"database"`
	NATS     NATSConfig     `yaml:"nats"`
}

type AppConfig struct {
	Name string `yaml:"name"`
}

type HTTPConfig struct {
	Port string `yaml:"port"`
}

type DatabaseConfig struct {
	DSN             string        `yaml:"dsn"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type NATSConfig struct {
	URL           string `yaml:"url"`
	Stream        string `yaml:"stream"`
	RewardSubject string `yaml:"reward_subject"`
	MemberSubject string `yaml:"member_subject"`
}

func LoadConfig() *Config {

	cfg := &Config{}

	file, err := os.ReadFile("config/config.yaml")

	if err == nil {

		err = yaml.Unmarshal(file, cfg)

		if err != nil {
			log.Fatal("[CONFIG] yaml parse error:", err)
		}

	}

	// override ด้วย ENV ถ้ามี

	cfg.HTTP.Port = getEnv("HTTP_PORT", cfg.HTTP.Port)

	cfg.Database.DSN = getEnv("DATABASE_URL", cfg.Database.DSN)
	cfg.Database.MaxOpenConns = getEnvInt("DB_MAX_OPEN", cfg.Database.MaxOpenConns)
	cfg.Database.MaxIdleConns = getEnvInt("DB_MAX_IDLE", cfg.Database.MaxIdleConns)

	cfg.NATS.URL = getEnv("NATS_URL", cfg.NATS.URL)

	return cfg
}

func getEnv(key string, def string) string {

	val := os.Getenv(key)

	if val == "" {
		return def
	}

	return val
}

func getEnvInt(key string, def int) int {

	val := os.Getenv(key)

	if val == "" {
		return def
	}

	i, err := strconv.Atoi(val)

	if err != nil {
		return def
	}

	return i
}
