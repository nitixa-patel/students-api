package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Addr string `yaml:"address" env-required:"true"`
}

type Config struct {
	Env         string `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer  `yaml:"http_server"`
}

func MustLoad() *Config {
	var configPath string

	// First, try from environment variable
	configPath = os.Getenv("CONFIG_PATH")

	// If not found, try from command-line flag
	if configPath == "" {
		flagConfigPath := flag.String("config", "", "path to the configuration file")
		flag.Parse()
		configPath = *flagConfigPath
	}

	if configPath == "" {
		log.Fatal("config path is not set via CONFIG_PATH or --config flag")
	}

	// Load configuration
	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read config file: %s", err)
	}

	return &cfg
}
