package cli

import (
	"time"
)

type CLI struct {
	Year     int         `short:"y" default:"${year}" help:"Advent of Code year."`
	Day      int         `short:"d" default:"${day}" help:"Puzzle day (defaults to today in Dec)"`
	Run      RunCmd      `cmd:"" default:"withargs" help:"Run the solution for a specific day."`
	Scaffold ScaffoldCmd `cmd:"" help:"Generate boilerplate files and download input for a day."`
}

func DefaultConfig() *CLI {
	cli := CLI{}
	now := time.Now()
	cli.Year = now.Year()
	cli.Day = 1
	// Default Day to the current day of the month if it's December
	if now.Month() == time.December && now.Day() <= 25 {
		cli.Day = now.Day()
	}
	return &cli
}
