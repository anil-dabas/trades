package config

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Server        ServerConfig        `mapstructure:"server"`
	Migration     MigrationConfig     `mapstructure:"migration"`
	DataIngestion DataIngestionConfig `mapstructure:"data_ingestion"`
	API           APIConfig           `mapstructure:"api"`
	Trading       TradingConfig       `mapstructure:"trading"`
	Intervals     IntervalDurationMap `mapstructure:"intervals"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	SSLMode  string `mapstructure:"sslmode"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type MigrationConfig struct {
	Path string `mapstructure:"path"`
}

type DataIngestionConfig struct {
	MockDataEnabled bool     `mapstructure:"mock_data_enabled"`
	Symbols         []string `mapstructure:"symbols"`
	MockDataCount   int      `mapstructure:"mock_data_count"`
}

type APIConfig struct {
	ValidIntervals  []string `mapstructure:"valid_intervals"`
	DefaultInterval string   `mapstructure:"default_interval"`
}

type TradingConfig struct {
	MaxTradesPerRequest    int     `mapstructure:"max_trades_per_request"`
	RedisCacheMinutes      int     `mapstructure:"redis_cache_minutes"`
	MaxTradesInRedis       int     `mapstructure:"max_trades_in_redis"`
	MockDataBasePrice      float64 `mapstructure:"mock_data_base_price"`
	MockDataPriceVariation float64 `mapstructure:"mock_data_price_variation"`
	MockDataMaxSize        float64 `mapstructure:"mock_data_max_size"`
	MockDataHoursBack      int     `mapstructure:"mock_data_hours_back"`
}

// IntervalDurationMap maps interval strings to their durations in minutes
type IntervalDurationMap map[string]int

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// Set default values
	setDefaults()

	// Try to read config file first
	if err := viper.ReadInConfig(); err != nil {
		if !errors.Is(err, viper.ConfigFileNotFoundError{}) {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	// Enable reading from environment variables (after config file)
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Explicitly bind environment variables
	bindEnv("database.host", "DB_HOST")
	bindEnv("database.port", "DB_PORT")
	bindEnv("database.user", "DB_USER")
	bindEnv("database.password", "DB_PASSWORD")
	bindEnv("database.name", "DB_NAME")
	bindEnv("database.sslmode", "DB_SSLMODE")
	bindEnv("redis.host", "REDIS_HOST")
	bindEnv("redis.port", "REDIS_PORT")
	bindEnv("redis.password", "REDIS_PASSWORD")
	bindEnv("redis.db", "REDIS_DB")
	bindEnv("migration.path", "MIGRATION_PATH")
	bindEnv("data_ingestion.mock_data_enabled", "MOCK_DATA_ENABLED")
	bindEnv("data_ingestion.symbols", "DATA_INGESTION_SYMBOLS")
	bindEnv("data_ingestion.mock_data_count", "DATA_INGESTION_MOCK_DATA_COUNT")
	bindEnv("api.valid_intervals", "API_VALID_INTERVALS")
	bindEnv("api.default_interval", "API_DEFAULT_INTERVAL")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Handle comma-separated symbols from environment variable
	if symbolsStr := viper.GetString("data_ingestion.symbols"); symbolsStr != "" {
		// Split by comma and trim spaces
		symbols := strings.Split(symbolsStr, ",")
		for i, symbol := range symbols {
			symbols[i] = strings.TrimSpace(symbol)
		}
		config.DataIngestion.Symbols = symbols
	}

	// Handle comma-separated valid intervals from environment variable
	if intervalsStr := viper.GetString("api.valid_intervals"); intervalsStr != "" {
		intervals := strings.Split(intervalsStr, ",")
		for i, interval := range intervals {
			intervals[i] = strings.TrimSpace(interval)
		}
		config.API.ValidIntervals = intervals
	}

	return &config, nil
}

func setDefaults() {
	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "trades_user")
	viper.SetDefault("database.password", "trades_password")
	viper.SetDefault("database.name", "trades_db")
	viper.SetDefault("database.sslmode", "disable")

	// Redis defaults
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)

	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")

	// Migration defaults
	viper.SetDefault("migration.path", "./migrations")

	// Data ingestion defaults
	viper.SetDefault("data_ingestion.mock_data_enabled", true)
	viper.SetDefault("data_ingestion.symbols", []string{"BTC-PERP", "ETH-PERP", "SOL-PERP"})
	viper.SetDefault("data_ingestion.mock_data_count", 100)
	viper.SetDefault("api.valid_intervals", []string{"1m", "5m", "15m", "1h"})
	viper.SetDefault("api.default_interval", "1m")

	// Trading defaults
	viper.SetDefault("trading.max_trades_per_request", 50)
	viper.SetDefault("trading.redis_cache_minutes", 10)
	viper.SetDefault("trading.max_trades_in_redis", 1000)
	viper.SetDefault("trading.mock_data_base_price", 50000.0)
	viper.SetDefault("trading.mock_data_price_variation", 1000.0)
	viper.SetDefault("trading.mock_data_max_size", 10.0)
	viper.SetDefault("trading.mock_data_hours_back", 24)

	// Interval duration defaults (in minutes)
	viper.SetDefault("intervals.1m", 1)
	viper.SetDefault("intervals.5m", 5)
	viper.SetDefault("intervals.15m", 15)
	viper.SetDefault("intervals.1h", 60)

}

func (c *Config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}

// bindEnv safely binds environment variables with error handling
func bindEnv(env string, envVar string) {
	if err := viper.BindEnv(env, envVar); err != nil {
		log.Printf("Warning: Could not bind environment variable %s: %v", env, err)
	}
}
