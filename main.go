package main

import (
	"github.com/tylergallant/aoc/cli"
	"github.com/tylergallant/aoc/langs"
	_ "github.com/tylergallant/aoc/solutions/go"
	"os"
	"time"
)

func main() {
	ctx, cli, err := cli.ParseArgs(os.Args[1:], time.Now())
	if err != nil {
		panic(err)
	}

	lang, err := langs.GetLangByName(cli.Lang)
	if err != nil {
		panic(err)
	}

	err = ctx.Run(cli, *lang)
	ctx.FatalIfErrorf(err)
}
