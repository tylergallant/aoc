package cli

import (
	"fmt"
	"github.com/alecthomas/kong"
	"github.com/tylergallant/aoc/langs"
	"strconv"
	"strings"
	"time"
)

func ArgParseError(originalError error) error {
	return fmt.Errorf("ArgParseError: %w", originalError)
}

func ArgParseConfigError(originalError error) error {
	return fmt.Errorf("ArgParseConfigError: %w", originalError)
}

type CLI struct {
	Config        kong.ConfigFlag `help:"Path to config file."`
	SessionCookie string          `short:"c" env:"AOC_SESSION_COOKIE" json:"sessionCookie" required:"" help:"Advent of Code Session Cookie, used to fetch inputs"`
	Year          int             `short:"y" default:"${year}" help:"Advent of Code year."`
	Day           int             `short:"d" default:"${day}" help:"Puzzle day (defaults to today in Dec)"`
	Lang          string          `short:"l" enum:"${langs}" default:"go" help:"The language to generate the scaffold in. Supported languages are: ${langs}"`
	Solve         SolveCmd        `cmd:"" default:"withargs" help:"Run the solution for a specific day."`
	Scaffold      ScaffoldCmd     `cmd:"" help:"Generate boilerplate files and download input for a day."`
}

func DefaultConfig(now time.Time) CLI {
	cli := CLI{}
	cli.Year = now.Year()
	cli.Day = 1
	// Default Day to the current day of the month if it's December
	if now.Month() == time.December && now.Day() <= 25 {
		cli.Day = now.Day()
	}
	return cli
}

func ArgParser(cli *CLI) (*kong.Kong, error) {
	return kong.New(
		cli,
		kong.Name("aoc"),
		kong.Description("Advent of Code CLI runner and scaffolder."),
		kong.Configuration(
			kong.JSON,
			"/etc/aoc/config.json",
			"~/.aoc/config.json",
			"./config.json",
		),
		// Make sure the defaults are handled correctly for Kong
		kong.Vars{
			"year":  strconv.Itoa(cli.Year),
			"day":   strconv.Itoa(cli.Day),
			"langs": strings.Join(langs.LangNames(), ","),
		},
	)
}

func ParseArgs(args []string, now time.Time) (*kong.Context, *CLI, error) {
	cli := DefaultConfig(now)
	p, err := ArgParser(&cli)

	if err != nil {
		return nil, nil, ArgParseConfigError(err)
	}

	ctx, err := p.Parse(args)
	if err != nil {
		return nil, nil, ArgParseError(err)
	}

	return ctx, &cli, nil
}
