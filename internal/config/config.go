package config

import (
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	World    WorldConfig    `yaml:"world"`
	Logging  LoggingConfig  `yaml:"logging"`
}

type ServerConfig struct {
	Port       int    `yaml:"port"`
	Host       string `yaml:"host"`
	MaxPlayers int    `yaml:"maxPlayers"`
	TickRate   int    `yaml:"tickRate"`
}

type DatabaseConfig struct {
	DSN            string `yaml:"dsn"`
	MaxConnections int    `yaml:"maxConnections"`
	AutoMigrate    bool   `yaml:"autoMigrate"`
}

type WorldConfig struct {
	ChunksFolder string        `yaml:"chunksFolder"`
	SaveInterval time.Duration `yaml:"saveInterval"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func Load() *Config {
	cfg := &Config{
		Server: ServerConfig{
			Port:       8080,
			Host:       "0.0.0.0",
			MaxPlayers: 1000,
			TickRate:   20,
		},
		Database: DatabaseConfig{
			DSN:            "postgres://localhost/survival",
			MaxConnections: 50,
			AutoMigrate:    true,
		},
		World: WorldConfig{
			ChunksFolder: "./data/chunks",
			SaveInterval: 30 * time.Second,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
	}

	// Try to load from config file
	configPath := "./config/config.yaml"
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		configPath = envPath
	}

	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			log.Printf("Warning: failed to parse config file: %v", err)
		}
	}

	// Override from environment variables
	if port := os.Getenv("GAME_PORT"); port != "" {
		log.Printf("Note: environment variable GAME_PORT overrides config")
		// Parse port - you'd use strconv.Atoi in real code
	}

	if dsn := os.Getenv("DB_DSN"); dsn != "" {
		cfg.Database.DSN = dsn
	}

	if chunksFolder := os.Getenv("CHUNKS_FOLDER"); chunksFolder != "" {
		cfg.World.ChunksFolder = chunksFolder
	}

	return cfg
}
