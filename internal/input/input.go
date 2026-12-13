// Package input
package input

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	config "github.com/lukeh990/advent-of-code/internal/config"
)

func Load(day int, config *config.Config) (string, error) {
	working, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(working, "inputs")

	path := filepath.Join(
		dir,
		config.AocYear,
		fmt.Sprintf("day%02d.txt", day),
	)

	data, err := os.ReadFile(path)

	if err == nil {
		return string(data), nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	data, err = fetch(day, config)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}

	return string(data), nil
}
