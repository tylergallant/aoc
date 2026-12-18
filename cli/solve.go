package cli

import (
	"github.com/tylergallant/aoc/langs"
)

type SolveCmd struct {
	Part int  `short:"p" default:"0" help:"Solve specific part (1 or 2, 0 for both)."`
	Test bool `short:"t" help:"Use sample test input instead of real input."`
}

func (s SolveCmd) Run(cli *CLI, lang langs.Lang) error {
	return lang.Solve(langs.SolveVars{
		Year: cli.Year,
		Day:  cli.Day,
	})
}
