package input

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	config "github.com/lukeh990/advent-of-code/internal/config"
)

func fetch(day int, config *config.Config) ([]byte, error) {
	url := fmt.Sprintf(
		"https://adventofcode.com/%s/day/%d/input",
		config.AocYear,
		day,
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: config.AocSession,
	})

	req.Header.Set("User-Agent", config.AocUserAgent)

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"failed to fetch input: %s",
			resp.Status,
		)
	}

	if !strings.HasPrefix(
		resp.Header.Get("Content-Type"),
		"text/plain",
	) {
		return nil, errors.New("unexpected response type")
	}

	return io.ReadAll(resp.Body)
}
