package libparsex

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strings"
	"time"

	libclog "codeberg.org/bbfh/lib-clog/v3"
	liberrs "codeberg.org/bbfh/lib-errs/v2"
)

var RunsProfiling = false

// Program defines a command, its options, arguments, and subcommands.
type Program struct {
	parent      *Program
	Name        string
	Version     string
	Description string
	Options     []Option
	Arguments   []Argument
	Commands    []*Program
	EntryPoint  func() error
}

func (program Program) FullName() string {
	if program.parent == nil {
		return program.Name
	}
	return fmt.Sprintf("%s %s", program.parent.FullName(), program.Name)
}

// PrintUsage writes the program usage line.
func (program Program) PrintUsage(printer *libclog.Printer) {
	if printer == nil {
		return
	}
	printer.Writef("    %s [options...]", program.FullName())
	for _, argument := range program.Arguments {
		printer.WriteString(argument.String())
	}
	printer.WriteString("\n")
}

// Option defines one command option.
// [Option.Value] must point to a bool, string, or int.
// [Option.Default] may be a matching bool, string, or int.
// [Option.Shorthand] is 0 when the option has no shorthand.
type Option struct {
	Name        string
	Shorthand   rune
	Description string
	Value       any
	Default     any
}

func (option Option) IsReserved() bool {
	return isHelpOption(option.Name) || isVersionOption(option.Name) ||
		option.Name == profileOption.Name
}

// Argument defines one positional argument.
// [Argument.Value] must point to a string, int, or []string.
// A *[]string value must be last, collects all remaining arguments, and is always optional.
type Argument struct {
	Name        string
	Description string
	Value       any
	Required    bool
}

func (argument Argument) String() string {
	argumentName := argument.Name
	_, isVariadic := argument.Value.(*[]string)
	if isVariadic {
		argumentName += "..."
	}
	if argument.Required && !isVariadic {
		return fmt.Sprintf(" <%s>", argumentName)
	}
	return fmt.Sprintf(" [<%s>]", argumentName)
}

// Run is sugar code to call [RunArgs] with [os.Args].
func Run(program *Program) error {
	return RunArgs(program, os.Args[1:])
}

// RunArgs parses arguments without the program name and runs the selected command.
func RunArgs(program *Program, arguments []string) error {
	if program == nil {
		return liberrs.Detailed{
			Label: liberrs.ErrAssert,
			Context: []string{
				fmt.Sprintf("libparsex.RunArgs(nil, %+v)", arguments),
			},
			Hint:    errorHintDev,
			Message: "parsex: nil program",
		}
	}

	selectedProgram, parseError := parseArguments(program, arguments)
	if parseError != nil {
		if errors.Is(parseError, ErrPrintHelp) {
			printHelp(
				selectedProgram,
				findProgramPath(program, selectedProgram),
				libclog.NewPrinterDetect(os.Stdout),
			)
			return nil
		}
		if errors.Is(parseError, errVersionPrinted) {
			return nil
		}
		return liberrs.WithTrace(parseError, "parsex library")
	}
	if selectedProgram == nil || selectedProgram.EntryPoint == nil {
		return nil
	}

	var entryPointError error
	if RunsProfiling {
		cpuProfileFile, err := os.Create(filepath.Join(os.TempDir(), program.Name+".cpu.prof"))
		if err != nil {
			return liberrs.NewDetailed(liberrs.ErrInternal, err).WithTrace("starting profiling")
		}
		defer cpuProfileFile.Close()

		err = pprof.StartCPUProfile(cpuProfileFile)
		if err != nil {
			return liberrs.NewDetailed(liberrs.ErrInternal, err).WithTrace("starting profiling")
		}
		defer pprof.StopCPUProfile()

		memProfileFile, err := os.Create(filepath.Join(os.TempDir(), program.Name+".mem.prof"))
		if err != nil {
			return liberrs.NewDetailed(liberrs.ErrInternal, err).WithTrace("starting profiling")
		}
		defer memProfileFile.Close()

		defer pprof.WriteHeapProfile(memProfileFile)

		start := time.Now()
		entryPointError = selectedProgram.EntryPoint()
		ellapsed := time.Since(start)
		printer := libclog.NewPrinterDetect(os.Stdout)
		printer.
			StyledString(libclog.FgBrightBlack, "\n┏━┥ ").
			WriteString("PROFILING").
			Styledln(libclog.FgBrightBlack, " ┝"+strings.Repeat("━", 50)).
			StyledString(libclog.FgBrightBlack, "┃\n┃").
			WriteString("   → CPU profiling saved to ").
			Styledln(libclog.FgBrightYellow, cpuProfileFile.Name()).
			StyledString(libclog.FgBrightBlack, "┃   Explore using `").
			Styledf(
				libclog.FgBrightMagenta,
				"go tool pprof -http=:8080 %s",
				cpuProfileFile.Name(),
			).
			Styledln(libclog.FgBrightBlack, "`").
			StyledString(libclog.FgBrightBlack, "┃").
			StyledString(libclog.FgBrightBlack, "\n┃").
			WriteString("   → Memory profiling saved to ").
			Styledln(libclog.FgBrightYellow, memProfileFile.Name()).
			StyledString(libclog.FgBrightBlack, "┃   Explore using `").
			Styledf(
				libclog.FgBrightMagenta,
				"go tool pprof -http=:8080 %s",
				memProfileFile.Name(),
			).
			Styledln(libclog.FgBrightBlack, "`").
			StyledString(libclog.FgBrightBlack, "┃\n┃").
			WriteString("   → Program finished in ").
			Styledln(libclog.FgBrightGreen, ellapsed.String()).
			Styledln(libclog.FgBrightBlack, "┃")

		if ellapsed < 10*time.Millisecond {
			printer.
				StyledString(libclog.FgBrightBlack, "┃   ").
				Styledln(libclog.FgBrightRed, "[!] The program exited too fast for CPU profiling to occur.").
				StyledString(libclog.FgBrightBlack, "┃   ").
				Styledln(libclog.FgBrightRed, "Usually, Go samples at 100 Hz.").
				Styledln(libclog.FgBrightBlack, "┃")
		}

		printer.Styledln(libclog.FgBrightBlack, "┗"+strings.Repeat("━", 64))
	} else {
		entryPointError = selectedProgram.EntryPoint()
	}
	if errors.Is(entryPointError, ErrPrintHelp) {
		printHelp(
			selectedProgram,
			findProgramPath(program, selectedProgram),
			libclog.NewPrinterDetect(os.Stdout),
		)
		return nil
	}
	return entryPointError
}
