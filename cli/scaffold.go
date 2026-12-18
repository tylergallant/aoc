package cli

import (
	"errors"
	"fmt"
	"github.com/tylergallant/aoc/langs"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

type ScaffoldCmd struct {
	Fetch bool `short:"f" default:"false" help:"Download puzzle input using session cookie."`
}

func ScaffoldCLIError(originalError error) error {
	return fmt.Errorf("ScaffoldCLIError: %w", originalError)
}

func fetchInput(session string, year, day int) ([]byte, error) {
	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: session,
	})

	req.Header.Set("User-Agent", "https://github.com/tylergallant/aoc by tylergallant@live.com")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func inputPath(year, day int) (string, error) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("unable to get current file path")
	}

	currentDir := filepath.Dir(currentFile)
	targetPath := filepath.Join(currentDir, fmt.Sprintf("/../puzzle-inputs/%d-%02d.txt", year, day))
	return targetPath, nil
}

func cacheInput(input []byte, year, day int) error {
	path, err := inputPath(year, day)
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(path), 0755)
	if err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	file.Write(input)
	return nil
}

func fetchAndCache(session string, year, day int) error {
	input, err := fetchInput(session, year, day)
	if err != nil {
		return err
	}
	err = cacheInput(input, year, day)
	return err
}

func (s ScaffoldCmd) Run(cli *CLI, lang langs.Lang) error {
	if cli.Scaffold.Fetch {
		err := fetchAndCache(cli.SessionCookie, cli.Year, cli.Day)
		if err != nil {
			return ScaffoldCLIError(err)
		}
	}

	err := lang.Scaffold(langs.ScaffoldVars{Year: cli.Year, Day: cli.Day})
	if err != nil {
		return ScaffoldCLIError(err)
	}
	return nil
}
