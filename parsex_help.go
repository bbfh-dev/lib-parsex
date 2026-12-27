package libparsex

import (
	"errors"
	"os"
	"runtime/debug"
	"slices"

	libclog "codeberg.org/bbfh/lib-clog/v3"
)

const defaultVersion = "(dev-build)"

// ErrPrintHelp asks Run to call the help placeholder.
var ErrPrintHelp = errors.New("print help")

var helpOption = Option{
	Name:        "help",
	Shorthand:   'h',
	Description: "Print this help message and exit",
	Value:       nil,
}

var versionOption = Option{
	Name:        "version",
	Shorthand:   0,
	Description: "Print program version and exit",
	Value:       nil,
}

var runProfiling = false

var profileOption = Option{
	Name:        "enable-performance-profiling",
	Shorthand:   0,
	Description: "Perform CPU & memory profiling and time the program execution",
	Value:       nil,
}

// Help prints help for a program. No-op when [Program] is nil.
func Help(program *Program) {
	PrintHelp(program, libclog.NewPrinterDetect(os.Stdout))
}

// PrintHelp writes help to a printer. No-op when [Program] is nil.
func PrintHelp(program *Program, printer *libclog.Printer) {
	if program == nil || printer == nil {
		return
	}
	printHelp(program, []*Program{program}, printer)
}

func printHelp(program *Program, programPath []*Program, printer *libclog.Printer) {
	if program == nil || printer == nil {
		return
	}
	version := Version(program)
	printer.
		Writeln(version).
		Writeln(program.Description).
		WriteString("\n")

	printer.Styledln(libclog.FgBrightYellow, "[?] Usage:")
	program.PrintUsage(printer)

	printer.
		WriteString("\n").
		Styledln(libclog.FgBrightBlue, "[>] Commands:")

	for _, command := range program.Commands {
		if command == nil {
			continue
		}
		command.PrintUsage(printer)
		printer.Styledf(libclog.FgBrightBlack, "        # %s\n", command.Description)
	}

	printer.
		WriteString("\n").
		Styledln(libclog.FgBrightMagenta, "[#] Options:")

	options := effectiveOptions(programPath)
	options = append(
		options,
		helpOption,
		profileOption,
	)
	if program.parent == nil {
		options = append(options, versionOption)
	}
	for _, option := range options {
		printer.Writef("    --%s", option.Name)
		if option.Shorthand != 0 {
			printer.Writef("/-%c", option.Shorthand)
		}
		switch option.Value.(type) {
		case *int:
			printer.StyledString(libclog.FgBrightYellow, " <int>")
		case *string:
			printer.StyledString(libclog.FgBrightYellow, " <string>")
		}
		if option.Default != nil {
			printer.Styledf(libclog.FgBrightGreen, " (default: %v)", option.Default)
		}
		printer.Styledf(libclog.FgBrightBlack, "\n        # %s\n", option.Description)
	}

	printer.
		WriteString("\n").
		Styledln(libclog.FgBrightBlack, "[*] Parsex library:\n    — Add '/' before option name to disable it (e.g. '-/count 15' will be parsed but not used)")
}

func effectiveOptions(programPath []*Program) []Option {
	options := make([]Option, 0, 10)
	seenNames := make(map[string]struct{})
	seenShorthands := make(map[rune]struct{})
	for _, program := range slices.Backward(programPath) {
		for _, option := range program.Options {
			if _, shadowed := seenNames[option.Name]; shadowed {
				continue
			}
			if option.Shorthand != 0 {
				if _, shadowed := seenShorthands[option.Shorthand]; shadowed {
					option.Shorthand = 0
				} else {
					seenShorthands[option.Shorthand] = struct{}{}
				}
			}
			seenNames[option.Name] = struct{}{}
			options = append(options, option)
		}
	}
	return options
}

// Version returns the program version or the build version.
func Version(program *Program) string {
	if program == nil {
		return defaultVersion
	}
	if program.Version != "" {
		return program.Version
	}
	buildInfo, found := debug.ReadBuildInfo()
	if found && buildInfo.Main.Version != "" {
		return buildInfo.Main.Version
	}
	return defaultVersion
}
