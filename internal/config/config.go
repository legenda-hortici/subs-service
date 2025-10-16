package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTPServer
	Database
	Env string `yaml:"env"`
}

type HTTPServer struct {
	Port        string        `yaml:"port" env-default:"8000"`
	Host        string        `yaml:"host" env-default:"localhost"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"5s"`
	Timeout     time.Duration `yaml:"timeout" env-default:"60s"`
}

type Database struct {
	Host                string        `yaml:"host" env-default:"localhost"`
	Port                string        `yaml:"port" env-default:"5432"`
	Username            string        `yaml:"user" env-default:"postgres"`
	Password            string        `yaml:"password"`
	Name                string        `yaml:"name"`
	SSLMode             string        `yaml:"ssl_mode" env-default:"disable"`
	PoolMaxConns        int           `yaml:"pool_max_conns" env-default:"10"`
	PoolMaxConnLifetime time.Duration `yaml:"pool_max_conn_lifetime" env-default:"300s"`
	PoolMaxConnIdleTime time.Duration `yaml:"pool_max_conn_idle_time" env-default:"150s"`
}

func MustConfig() *Config {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error loading .env file")
	}

	configPath := os.Getenv("CONFIG_PATH")

	if _, err = os.Stat(configPath); os.IsNotExist(err) {
		log.Fatal("config file does not exist")
	}

	var cfg Config
	if err = cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatal("error loading config")
	}

	return &cfg
}
