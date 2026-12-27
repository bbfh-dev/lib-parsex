# Lib-parsex

> [!NOTE]
> ![ai-w-icon](./.github/ai_usage_icon.svg)
>
> some parts of this project's code are written by a clanker (and the absolute majority of the tests are).
> This document isn't.

Parsex `/pɑːrsɛks/` — a GNU-/POSIX-compiant CLI argument parsing and validation library.

<!-- vim-markdown-toc GFM -->

* [Features](#features)
* [Usage](#usage)
* [Generated help message](#generated-help-message)

<!-- vim-markdown-toc -->

# Features

- Supports [tsoding](https://github.com/tsoding)-style "supressed" options (e.g. `-/count 15` would ignore `-count`, but still parse it).
- Supports [POSIX '--' (double-dash)](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap12.html#tag_12_02) to signify end of command options.
- High-performance with minimal reflection & allocations.
- Built-in `--enable-performance-profiling`, `--version` & `--help` flags.

# Usage

```bash
# Get parsex
go get -u codeberg.org/bbfh/lib-parsex/v4
```

Working example can be found in the [example/](./example) directory.

```go
var Count int
var Debug bool
var Path string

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
    Arguments: nil,
    Commands: nil,
    EntryPoint: func() error {
        fmt.Printf("Count = %#v\nDebug = %#v\nPath = %#v\n", Count, Debug, Path)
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
            Value:       &Path,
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
```

# Generated help message

Every program has an automatically generated colorful (when possible) `--help`/`-help`,`-h` message.

```
$ example --help
v1.0.0
This is an example program

[?] Usage:
    example [options...] [<path>]

[>] Commands:
    cmd [options...] <path>
        # This is a subcommand

[#] Options:
    --debug/-d
        # Print verbose debug information
    --help/-h
        # Print this help message and exit
    --version
        # Print program version and exit

[*] Parsex library:
    — Add '/' before option name to disable it (e.g. '-/count 15' will be parsed but not used)
```
