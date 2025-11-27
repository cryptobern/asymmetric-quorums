// Package main provides the generator command.
package main

import (
	"github.com/alecthomas/kong"
)

func main() {
	cli := CLI{
		Globals: Globals{},
	}

	ctx := kong.Parse(&cli)
	err := ctx.Run(cli.Globals)
	ctx.FatalIfErrorf(err)
}
