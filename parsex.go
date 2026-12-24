package libparsex

import (
	"errors"
	"fmt"
	"os"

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

// Option defines one command option. [Option.Value] must point to a bool, string, or int.
type Option struct {
	Name        string
	Shorthand   rune
	Description string
	Value       any
}

// Argument defines one positional argument. [Argument.Value] must point to a string, int, or []string.
type Argument struct {
	Name        string
	Description string
	Value       any
	Required    bool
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
			Hint: []string{
				"This is a bug made by the developer that is using the library",
			},
			Message: "parsex: nil program",
		}
	}

	selectedProgram, parseError := parseArguments(program, arguments)
	if parseError != nil {
		if errors.Is(parseError, ErrPrintHelp) {
			PrintHelp(selectedProgram)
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
		PrintHelp(selectedProgram)
		return nil
	}
	return entryPointError
}
