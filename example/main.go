package main

import (
	"fmt"
	"os"

	liberrs "codeberg.org/bbfh/lib-errs/v2"
	libparsex "codeberg.org/bbfh/lib-parsex/v3"
)

var Count int
var Debug bool
var Paths []string

var Subcommand = libparsex.Program{
	Name:        "cmd",
	Description: "This is a subcommand",
	Options: []libparsex.Option{
		{
			Name:        "count",
			Description: "Some integer",
			Value:       &Count,
			Default:     123,
		},
	},
	Arguments: []libparsex.Argument{
		{
			Name:        "path",
			Description: "the path to some file",
			Value:       &Paths,
			Required:    true,
		},
	},
	Commands: nil,
	EntryPoint: func() error {
		fmt.Printf("Count = %#v\nDebug = %#v\nPath = %#v\n", Count, Debug, Paths)
		return nil
	},
}

var Program = libparsex.Program{
	Name:        "example",
	Version:     "v1.0.0",
	Description: "This is an example program",
	Options: []libparsex.Option{
		{
			Name:        "debug",
			Shorthand:   'd',
			Description: "Print verbose debug information",
			Value:       &Debug,
		},
	},
	Arguments: []libparsex.Argument{
		{
			Name:        "path",
			Description: "the path to some file",
			Value:       &Paths,
			Required:    false,
		},
	},
	Commands: []*libparsex.Program{
		&Subcommand,
	},
	EntryPoint: func() error {
		return libparsex.ErrPrintHelp
	},
}

func main() {
	err := libparsex.Run(&Program)
	if err != nil {
		liberrs.Print(err)
		os.Exit(1)
	}
}
