package libparsex

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"unicode/utf8"

	liberrs "codeberg.org/bbfh/lib-errs/v2"
)

// ErrPrintHelp asks Run to call the help placeholder.
var ErrPrintHelp = errors.New("print help")

// Program defines a command and its options.
type Program struct {
	Name        string
	Version     string
	Description string
	Options     []Option
	Arguments   []Argument
	Commands    []*Program
	EntryPoint  func() error
	PrintHelp   func(*Program)
}

// Option defines one command option. Value must point to a bool, string, or int.
type Option struct {
	Name        string
	Shorthand   rune
	Description string
	Value       any
}

// Argument defines one positional argument. Value must point to a string, int, or []string.
type Argument struct {
	Name        string
	Description string
	Value       any
	Required    bool
}

// Run parses os.Args and runs the selected command.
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
		if parseError == ErrPrintHelp {
			printHelpPlaceholder(selectedProgram)
			return nil
		}
		if errors.Is(parseError, errVersionPrinted) {
			return nil
		}
		return parseError
	}
	if selectedProgram == nil || selectedProgram.EntryPoint == nil {
		return nil
	}

	entryPointError := selectedProgram.EntryPoint()
	if errors.Is(entryPointError, ErrPrintHelp) {
		printHelpPlaceholder(selectedProgram)
		return nil
	}
	return entryPointError
}

func printHelpPlaceholder(program *Program) {
	if program != nil && program.PrintHelp != nil {
		program.PrintHelp(program)
	}
}

func parseArguments(rootProgram *Program, arguments []string) (*Program, error) {
	selectedProgram := rootProgram
	var parentProgram *Program
	positionalIndex := 0
	optionsEnded := false

	for argumentIndex := 0; argumentIndex < len(arguments); argumentIndex++ {
		argument := arguments[argumentIndex]
		if optionsEnded || len(argument) < 2 || argument[0] != '-' {
			if !optionsEnded && selectedProgram == rootProgram && positionalIndex == 0 {
				if commandProgram := findCommand(rootProgram, argument); commandProgram != nil {
					parentProgram = rootProgram
					selectedProgram = commandProgram
					positionalIndex = 0
					continue
				}
			}
			if err := assignArgument(selectedProgram, positionalIndex, argument); err != nil {
				return selectedProgram, err
			}
			positionalIndex++
			continue
		}

		if argument == "--" {
			optionsEnded = true
			continue
		}

		prefixLength := 1
		allowShortOptions := argument[1] != '-'
		if !allowShortOptions {
			prefixLength = 2
		}
		disabled := false
		if prefixLength < len(argument) && argument[prefixLength] == '/' {
			disabled = true
			prefixLength++
		}

		optionText := argument[prefixLength:]
		inlineValue := ""
		hasInlineValue := false
		if equalsIndex := strings.IndexByte(optionText, '='); equalsIndex >= 0 {
			inlineValue = optionText[equalsIndex+1:]
			optionText = optionText[:equalsIndex]
			hasInlineValue = true
		}

		if isHelpOption(optionText) {
			if !disabled {
				return selectedProgram, ErrPrintHelp
			}
			continue
		}
		if isVersionOption(optionText) {
			if !disabled {
				fmt.Fprintln(os.Stdout, programVersion(rootProgram))
				return selectedProgram, errVersionPrinted
			}
			continue
		}

		option, found := findOption(selectedProgram, parentProgram, optionText)
		if found {
			if hasInlineValue {
				if err := setOptionValue(option, inlineValue, !disabled); err != nil {
					return selectedProgram, err
				}
				continue
			}
			if isBooleanTarget(option.Value) {
				if !disabled {
					if err := setOptionValue(option, "true", true); err != nil {
						return selectedProgram, err
					}
				}
				continue
			}
			argumentIndex++
			if argumentIndex == len(arguments) {
				return selectedProgram, fmt.Errorf("option --%s requires a value", option.Name)
			}
			if err := setOptionValue(option, arguments[argumentIndex], !disabled); err != nil {
				return selectedProgram, err
			}
			continue
		}

		if allowShortOptions && !hasInlineValue && optionText != "" {
			consumedArguments, parseError := parseShortOptions(
				selectedProgram,
				parentProgram,
				optionText,
				arguments,
				argumentIndex,
				disabled,
			)
			if parseError == nil {
				argumentIndex += consumedArguments
				continue
			}
			return selectedProgram, parseError
		}
		return selectedProgram, fmt.Errorf("unknown option %q", argument)
	}

	if err := checkRequiredArguments(selectedProgram, positionalIndex); err != nil {
		return selectedProgram, err
	}
	return selectedProgram, nil
}

var errVersionPrinted = errors.New("parsex: version printed")

func findCommand(program *Program, commandName string) *Program {
	for _, commandProgram := range program.Commands {
		if commandProgram != nil && commandProgram.Name == commandName {
			return commandProgram
		}
	}
	return nil
}

func findOption(program *Program, parentProgram *Program, optionName string) (Option, bool) {
	for _, option := range program.Options {
		if option.Name == optionName {
			return option, true
		}
	}
	if parentProgram != nil {
		for _, option := range parentProgram.Options {
			if option.Name == optionName {
				return option, true
			}
		}
	}
	return Option{}, false
}

func parseShortOptions(
	program *Program,
	parentProgram *Program,
	optionText string,
	arguments []string,
	argumentIndex int,
	disabled bool,
) (int, error) {
	firstShorthand, firstShorthandWidth := utf8.DecodeRuneInString(optionText)
	firstOption, found := findShorthand(program, parentProgram, firstShorthand)
	if !found {
		return 0, fmt.Errorf("unknown shorthand -%c", firstShorthand)
	}
	if optionTargetKind(firstOption.Value) != 'b' {
		optionValue := optionText[firstShorthandWidth:]
		if optionValue == "" {
			if argumentIndex+1 == len(arguments) {
				return 0, fmt.Errorf("option -%c requires a value", firstShorthand)
			}
			optionValue = arguments[argumentIndex+1]
			if err := setOptionValue(firstOption, optionValue, !disabled); err != nil {
				return 0, err
			}
			return 1, nil
		}
		if err := setOptionValue(firstOption, optionValue, !disabled); err != nil {
			return 0, err
		}
		return 0, nil
	}

	for _, shorthand := range optionText {
		option, found := findShorthand(program, parentProgram, shorthand)
		if !found {
			return 0, fmt.Errorf("unknown shorthand -%c", shorthand)
		}
		if optionTargetKind(option.Value) != 'b' {
			return 0, fmt.Errorf("shorthand options in -%s must have the same type", optionText)
		}
	}

	if !disabled {
		for _, shorthand := range optionText {
			option, _ := findShorthand(program, parentProgram, shorthand)
			if err := setOptionValue(option, "true", true); err != nil {
				return 0, err
			}
		}
	}
	return 0, nil
}

func findShorthand(program *Program, parentProgram *Program, shorthand rune) (Option, bool) {
	for _, option := range program.Options {
		if option.Shorthand == shorthand {
			return option, true
		}
	}
	if parentProgram != nil {
		for _, option := range parentProgram.Options {
			if option.Shorthand == shorthand {
				return option, true
			}
		}
	}
	return Option{}, false
}

func isHelpOption(optionName string) bool {
	return optionName == "help" || optionName == "h"
}

func isVersionOption(optionName string) bool {
	return optionName == "version"
}

func programVersion(program *Program) string {
	if program.Version != "" {
		return program.Version
	}
	buildInfo, found := debug.ReadBuildInfo()
	if found {
		return buildInfo.Main.Version
	}
	return ""
}

func isBooleanTarget(value any) bool {
	_, found := value.(*bool)
	return found
}

func optionTargetKind(value any) byte {
	switch value.(type) {
	case *bool:
		return 'b'
	case *string:
		return 's'
	case *int:
		return 'i'
	default:
		return 0
	}
}

func setOptionValue(option Option, value string, setValue bool) error {
	if option.Value == nil {
		return fmt.Errorf("option --%s has no value target", option.Name)
	}
	if !setValue {
		return validateTargetValue(option.Value, value)
	}
	switch target := option.Value.(type) {
	case *bool:
		if target == nil {
			return fmt.Errorf("option --%s has a nil value target", option.Name)
		}
		parsedValue, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("invalid value for --%s: %w", option.Name, err)
		}
		*target = parsedValue
	case *string:
		if target == nil {
			return fmt.Errorf("option --%s has a nil value target", option.Name)
		}
		*target = value
	case *int:
		if target == nil {
			return fmt.Errorf("option --%s has a nil value target", option.Name)
		}
		parsedValue, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid value for --%s: %w", option.Name, err)
		}
		*target = parsedValue
	default:
		return fmt.Errorf("option --%s has an unsupported value target", option.Name)
	}
	return nil
}

func validateTargetValue(target any, value string) error {
	switch typedTarget := target.(type) {
	case *bool:
		if typedTarget == nil {
			return errors.New("parsex: nil option value target")
		}
		_, err := strconv.ParseBool(value)
		return err
	case *string:
		if typedTarget == nil {
			return errors.New("parsex: nil option value target")
		}
		return nil
	case *int:
		if typedTarget == nil {
			return errors.New("parsex: nil option value target")
		}
		_, err := strconv.Atoi(value)
		return err
	default:
		return errors.New("parsex: unsupported option value target")
	}
}

func assignArgument(program *Program, argumentIndex int, value string) error {
	if argumentIndex >= len(program.Arguments) {
		return fmt.Errorf("unexpected argument %q", value)
	}
	argument := program.Arguments[argumentIndex]
	switch target := argument.Value.(type) {
	case *string:
		if target == nil {
			return fmt.Errorf("argument %s has a nil value target", argument.Name)
		}
		*target = value
	case *int:
		if target == nil {
			return fmt.Errorf("argument %s has a nil value target", argument.Name)
		}
		parsedValue, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid value for argument %s: %w", argument.Name, err)
		}
		*target = parsedValue
	case *[]string:
		if target == nil {
			return fmt.Errorf("argument %s has a nil value target", argument.Name)
		}
		*target = append(*target, value)
	default:
		return fmt.Errorf("argument %s has an unsupported value target", argument.Name)
	}
	return nil
}

func checkRequiredArguments(program *Program, providedArgumentCount int) error {
	for argumentIndex, argument := range program.Arguments {
		if argument.Required && argumentIndex >= providedArgumentCount {
			return fmt.Errorf("missing required argument %s", argument.Name)
		}
	}
	return nil
}
