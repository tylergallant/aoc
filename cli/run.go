package cli

import "fmt"

type RunCmd struct {
	Part int  `short:"p" default:"0" help:"Run specific part (1 or 2, 0 for both)."`
	Test bool `short:"t" help:"Use sample test input instead of real input."`
}

func (r *RunCmd) Run(cli *CLI) error {
	fmt.Printf(
		"Running %d Day %02d (Part: %d, Test: %v)\n",
		cli.Year,
		cli.Day,
		cli.Run.Part,
		cli.Run.Test,
	)
	return nil
}
