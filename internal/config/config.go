package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
)

type ServerConfig struct {
	Port string `env:"SERVER_PORT" env-default:"8080" yaml:"server"`
}

type LoggerConfig struct {
	Level  string `env:"LOG_LEVEL" env-default:"debug" yaml:"logger"`
	Format string `env:"LOG_FORMAT" env-default:"text"`
}

type DatabaseConfig struct {
	Host     string `env:"DB_HOST" env-default:"localhost"`
	Port     int    `env:"DB_PORT" env-default:"5432"`
	User     string `env:"DB_USER" env-default:"admin"`
	Password string `env:"DB_PASSWORD" env-default:"romaqa123"`
	Name     string `env:"DB_NAME" env-default:"taskfocusdb"`
}

type Config struct {
	Server   ServerConfig
	Logger   LoggerConfig
	Database DatabaseConfig
}

var Cfg Config

func Init() {
	err := cleanenv.ReadEnv(&Cfg)
	if err != nil {
		log.Fatalf("failed to read config: %v", err)
	}
}
