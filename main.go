package main

import (
	"github.com/alecthomas/kong"
	"github.com/tylergallant/advent-of-code/cli"
	"strconv"
)

func main() {
	cli := *cli.DefaultConfig()
	ctx := kong.Parse(
		&cli,
		kong.Name("aoc"),
		kong.Description("Advent of Code CLI runner and scaffolder."),
		kong.Vars{
			"year": strconv.Itoa(cli.Year),
			"day":  strconv.Itoa(cli.Day),
		},
	)
	err := ctx.Run(&cli)
	ctx.FatalIfErrorf(err)
}
