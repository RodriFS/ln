package main

import (
	"log"
	"os"

	"github.com/rodrifs/ln/internal/commands"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:    "lnutils",
		Usage:   "Lightning Network utilities CLI",
		Version: "1.0.0",
		Commands: []*cli.Command{
			commands.LNURLCommands(),
		},
		Authors: []*cli.Author{
			{
				Name:  "Lightning Network Utils",
				Email: "ln@example.com",
			},
		},
		Description: "A collection of utilities for working with Lightning Network protocols and standards",
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
