package cli

import (
	"github.com/tylergallant/aoc/langs"
)

type ScaffoldCmd struct {
	Fetch bool `short:"f" default:"true" help:"Download puzzle input using session cookie."`
}

func (s ScaffoldCmd) Run(cli *CLI, lang langs.Lang) error {
	// Generate dayXX.go, dayXX_test.go, and fetch input.txt
	// TODO Fetch input
	err := lang.Scaffold(langs.ScaffoldVars{Year: cli.Year, Day: cli.Day})
	return err
}
