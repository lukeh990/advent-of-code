// Package config
package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AocSession   string
	AocYear      string
	AocUserAgent string
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	config := Config{
		AocSession:   os.Getenv("AOC_SESSION"),
		AocYear:      os.Getenv("AOC_YEAR"),
		AocUserAgent: os.Getenv("AOC_USER_AGENT"),
	}

	if config.AocSession == "" {
		return nil, errors.New("must have a session token")
	}

	if config.AocYear == "" {
		config.AocYear = "2026"
	}

	if config.AocUserAgent == "" {
		return nil, errors.New("must have a user agent")
	}

	return &config, nil
}
