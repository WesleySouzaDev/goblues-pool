package config

import (
	"errors"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

// Config groups everything the application needs to start.
type Config struct {
	Env *Env
	DB  *gorm.DB
}

// Load reads .env (if present), validates the environment and opens the database.
func Load() (*Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return nil, err
	}

	env, err := LoadEnv(os.Getenv)
	if err != nil {
		return nil, err
	}

	db, err := OpenSQLite(env.DBPath)
	if err != nil {
		return nil, err
	}
	return &Config{Env: env, DB: db}, nil
}

// loadDotEnv loads variables from path. A missing file is not an error,
// because in Docker the variables come from the environment.
func loadDotEnv(path string) error {
	err := godotenv.Load(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
