package cli

import "fmt"

type ScaffoldCmd struct {
	Fetch bool `short:"f" default:"true" help:"Download puzzle input using session cookie."`
}

func (s *ScaffoldCmd) Run(cli *CLI) error {
	// Generate dayXX.go, dayXX_test.go, and fetch input.txt
	fmt.Printf("Scaffolding %d Day %02d (Fetch input: %v)\n", cli.Year, cli.Day, cli.Scaffold.Fetch)
	return nil
}
