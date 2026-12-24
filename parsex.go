package libparsex

import (
	"errors"
	"fmt"
	"os"

	libclog "codeberg.org/bbfh/lib-clog/v2"
	liberrs "codeberg.org/bbfh/lib-errs/v2"
)

// Program defines a command and its options.
type Program struct {
	Name        string
	Version     string
	Description string
	Options     []Option
	Arguments   []Argument
	Commands    []*Program
	EntryPoint  func() error
}

// PrintUsage writes the program usage line.
func (program Program) PrintUsage(printer *libclog.Printer) {
	if printer == nil {
		return
	}
	printer.Writef("    %s [options...]", program.Name)
	for _, argument := range program.Arguments {
		printer.WriteString(argument.String())
	}
	printer.WriteString("\n")
}

// Option defines one command option.
// [Option.Value] must point to a bool, string, or int.
// [Option.Default] may be a matching bool, string, or int.
type Option struct {
	Name        string
	Shorthand   rune
	Description string
	Value       any
	Default     any
}

// Argument defines one positional argument.
// [Argument.Value] must point to a string, int, or []string.
// A *[]string value collects all remaining arguments and is always optional.
type Argument struct {
	Name        string
	Description string
	Value       any
	Required    bool
}

func (argument Argument) String() string {
	if argument.Required {
		return fmt.Sprintf(" <%s>", argument.Name)
	}
	return fmt.Sprintf(" [<%s>]", argument.Name)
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
			Help(selectedProgram)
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

	entryPointError := selectedProgram.EntryPoint()
	if errors.Is(entryPointError, ErrPrintHelp) {
		Help(selectedProgram)
		return nil
	}
	return entryPointError
}
