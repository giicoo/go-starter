package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string   `yaml:"env"`
	Database Database `yaml:"database"`
}

type Database struct {
	Name           string `yaml:"name" env:"DB_NAME" env-default:"db"`
	Host           string `yaml:"host" env:"DB_HOST" env-default:"db"`
	Port           string `yaml:"port" env:"DB_PORT" env-default:"5432"`
	Username       string `yaml:"username" env:"DB_USER" env-default:"admin"`
	Password       string `yaml:"password" env:"DB_PASSWORD" env-default:"admin"`
	MigrationsPath string `yaml:"migration_path" env:"MIGRATION_PATH" env-default:"migrations"`
}

func (cfg Config) DatabaseUrl() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)
}

func MustLoad() Config {
	var cfg Config

	if err := cleanenv.ReadConfig("configs/config.yaml", &cfg); err != nil {
		panic("cannot read config: " + err.Error())
	}

	return cfg
}
