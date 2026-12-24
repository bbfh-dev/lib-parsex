package libparsex

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	liberrs "codeberg.org/bbfh/lib-errs/v2"
)

var (
	errorHintUser = []string{"Refer to --help for details"}
	errorHintDev  = []string{"This is a bug made by the developer that is using the library"}
)

func parseArguments(rootProgram *Program, arguments []string) (*Program, error) {
	if perr := applyOptionDefaults(rootProgram); perr != nil {
		return rootProgram, perr.WithTrace("applying option defaults")
	}

	selectedProgram := rootProgram
	var parentProgram *Program
	var optionsEnded bool
	var positionalIndex int

	for argumentIndex := 0; argumentIndex < len(arguments); argumentIndex++ {
		argument := arguments[argumentIndex]
		if optionsEnded || len(argument) < 2 || argument[0] != '-' {
			if !optionsEnded && selectedProgram == rootProgram && positionalIndex == 0 {
				if commandProgram := findCommand(rootProgram, argument); commandProgram != nil {
					if perr := applyOptionDefaults(commandProgram); perr != nil {
						return commandProgram, perr.WithTrace("applying option defaults")
					}
					parentProgram = rootProgram
					selectedProgram = commandProgram
					positionalIndex = 0
					continue
				}
			}
			perr := assignArgument(selectedProgram, positionalIndex, argument)
			if perr != nil {
				return selectedProgram, perr.WithTrace("assigning argument")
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
				fmt.Fprintln(os.Stdout, Version(rootProgram))
				return selectedProgram, errVersionPrinted
			}
			continue
		}

		option, found := findOption(selectedProgram, parentProgram, optionText)
		if found {
			if hasInlineValue {
				perr := setOptionValue(option, inlineValue, !disabled)
				if perr != nil {
					return selectedProgram, perr.WithTrace("setting option value")
				}
				continue
			}
			if isBooleanTarget(option.Value) {
				if !disabled {
					perr := setOptionValue(option, "true", true)
					if perr != nil {
						return selectedProgram, perr.WithTrace("setting option value")
					}
				}
				continue
			}
			argumentIndex++
			if argumentIndex == len(arguments) {
				return selectedProgram, liberrs.Detailed{
					Label:   liberrs.ErrValidate,
					Context: nil,
					Hint:    errorHintUser,
					Message: fmt.Sprintf("option '--%s' requires a value", option.Name),
				}
			}
			perr := setOptionValue(option, arguments[argumentIndex], !disabled)
			if perr != nil {
				return selectedProgram, perr.WithTrace("setting option value")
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
			return selectedProgram, parseError.WithTrace("parsing short options")
		}
		return selectedProgram, liberrs.Detailed{
			Label:   liberrs.ErrValidate,
			Context: nil,
			Hint:    errorHintUser,
			Message: fmt.Sprintf("unknown option %q", argument),
		}
	}

	perr := checkRequiredArguments(selectedProgram, positionalIndex)
	if perr != nil {
		return selectedProgram, perr.WithTrace("checking required arguments")
	}
	return selectedProgram, nil
}

var errVersionPrinted = errors.New("parsex: version printed")

func applyOptionDefaults(program *Program) liberrs.Printable {
	for _, option := range program.Options {
		if option.Default == nil {
			continue
		}

		switch target := option.Value.(type) {

		case *bool:
			defaultValue, ok := option.Default.(bool)
			if !ok || target == nil {
				goto invalid_option_default
			}
			*target = defaultValue

		case *string:
			defaultValue, ok := option.Default.(string)
			if !ok || target == nil {
				goto invalid_option_default
			}
			*target = defaultValue

		case *int:
			defaultValue, ok := option.Default.(int)
			if !ok || target == nil {
				goto invalid_option_default
			}
			*target = defaultValue

		default:
			goto invalid_option_default
		}
		continue

	invalid_option_default:
		return liberrs.Detailed{
			Label:   liberrs.ErrInternal,
			Context: nil,
			Hint:    errorHintDev,
			Message: fmt.Sprintf(
				"option '--%s' default type %q does not match its value target %q",
				option.Name,
				reflect.TypeOf(option.Default),
				reflect.TypeOf(option.Value),
			),
		}
	}

	return nil
}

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
) (int, liberrs.Printable) {
	firstShorthand, firstShorthandWidth := utf8.DecodeRuneInString(optionText)
	firstOption, found := findShorthand(program, parentProgram, firstShorthand)
	if !found {
		return 0, liberrs.Detailed{
			Label:   liberrs.ErrValidate,
			Context: nil,
			Hint:    errorHintUser,
			Message: fmt.Sprintf("unknown shorthand '-%c'", firstShorthand),
		}
	}
	if optionTargetKind(firstOption.Value) != 'b' {
		optionValue := optionText[firstShorthandWidth:]
		if optionValue == "" {
			if argumentIndex+1 == len(arguments) {
				return 0, liberrs.Detailed{
					Label:   liberrs.ErrValidate,
					Context: nil,
					Hint:    errorHintUser,
					Message: fmt.Sprintf("option '-%c' requires a value", firstShorthand),
				}
			}
			optionValue = arguments[argumentIndex+1]
			perr := setOptionValue(firstOption, optionValue, !disabled)
			if perr != nil {
				return 0, perr.WithTrace("setting option value")
			}
			return 1, nil
		}
		perr := setOptionValue(firstOption, optionValue, !disabled)
		if perr != nil {
			return 0, perr.WithTrace("setting option value")
		}
		return 0, nil
	}

	for _, shorthand := range optionText {
		option, found := findShorthand(program, parentProgram, shorthand)
		if !found {
			return 0, liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf("unknown shorthand '-%c' in '-%s'", shorthand, optionText),
			}
		}
		if optionTargetKind(option.Value) != 'b' {
			return 0, liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf(
					"shorthand options in '-%s' must have the same type",
					optionText,
				),
			}
		}
	}

	if !disabled {
		for _, shorthand := range optionText {
			option, _ := findShorthand(program, parentProgram, shorthand)
			perr := setOptionValue(option, "true", true)
			if perr != nil {
				return 0, perr.WithTrace("setting option value")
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

func isBooleanTarget(value any) bool {
	_, ok := value.(*bool)
	return ok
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

func setOptionValue(option Option, value string, setValue bool) liberrs.Printable {
	if option.Value == nil {
		return liberrs.Detailed{
			Label:   liberrs.ErrInternal,
			Context: nil,
			Hint:    errorHintDev,
			Message: fmt.Sprintf("option '--%s' has no value target", option.Name),
		}
	}
	if !setValue {
		perr := validateTargetValue(option.Value, value)
		if perr != nil {
			return perr.WithTracef("option '--%s' is misconfigured", option.Name)
		}
		return nil
	}

	switch target := option.Value.(type) {

	case *bool:
		if target == nil {
			goto error_nil_value
		}
		parsedValue, err := strconv.ParseBool(value)
		if err != nil {
			return liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf("invalid value for '--%s': %s", option.Name, err.Error()),
			}
		}
		*target = parsedValue

	case *string:
		if target == nil {
			goto error_nil_value
		}
		*target = value

	case *int:
		if target == nil {
			goto error_nil_value
		}
		parsedValue, err := strconv.Atoi(value)
		if err != nil {
			return liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf("invalid value for '--%s': %s", option.Name, err.Error()),
			}
		}
		*target = parsedValue

	default:
		return liberrs.Detailed{
			Label:   liberrs.ErrValidate,
			Context: nil,
			Hint:    errorHintUser,
			Message: fmt.Sprintf(
				"option '--%s' has an unsupposed value target %q",
				option.Name,
				reflect.TypeOf(option.Value),
			),
		}
	}

	return nil

error_nil_value:
	return liberrs.Detailed{
		Label:   liberrs.ErrInternal,
		Context: nil,
		Hint:    errorHintDev,
		Message: fmt.Sprintf("option '--%s' has a nil value target", option.Name),
	}
}

func validateTargetValue(target any, value string) liberrs.Printable {
	switch typedTarget := target.(type) {

	case *bool:
		if typedTarget == nil {
			goto error_nil_value
		}
		_, err := strconv.ParseBool(value)
		if err != nil {
			return liberrs.Detailed{
				Label:   liberrs.ErrInternal,
				Context: nil,
				Hint:    errorHintDev,
				Message: fmt.Sprintf("validating boolean target: %s", err.Error()),
			}
		}

	case *string:
		if typedTarget == nil {
			goto error_nil_value
		}

	case *int:
		if typedTarget == nil {
			goto error_nil_value
		}
		_, err := strconv.Atoi(value)
		if err != nil {
			return liberrs.Detailed{
				Label:   liberrs.ErrInternal,
				Context: nil,
				Hint:    errorHintDev,
				Message: fmt.Sprintf("validating integer target: %s", err.Error()),
			}
		}

	default:
		return liberrs.Detailed{
			Label:   liberrs.ErrInternal,
			Context: nil,
			Hint:    errorHintDev,
			Message: fmt.Sprintf("unsupported option value target %q", reflect.TypeOf(target)),
		}
	}

	return nil

error_nil_value:
	return liberrs.Detailed{
		Label:   liberrs.ErrInternal,
		Context: nil,
		Hint:    errorHintDev,
		Message: "Option.Value is nil",
	}
}

func assignArgument(program *Program, argumentIndex int, value string) liberrs.Printable {
	if argumentIndex >= len(program.Arguments) {
		if len(program.Arguments) == 0 {
			return liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf("unexpected argument %q", value),
			}
		}
		last := program.Arguments[len(program.Arguments)-1]
		if _, isVariadic := last.Value.(*[]string); !isVariadic {
			return liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf("unexpected argument %q", value),
			}
		}
		argumentIndex = len(program.Arguments) - 1
	}
	argument := program.Arguments[argumentIndex]
	switch target := argument.Value.(type) {

	case *string:
		if target == nil {
			goto error_nil_value
		}
		*target = value

	case *int:
		if target == nil {
			goto error_nil_value
		}
		parsedValue, err := strconv.Atoi(value)
		if err != nil {
			return liberrs.Detailed{
				Label:   liberrs.ErrValidate,
				Context: nil,
				Hint:    errorHintUser,
				Message: fmt.Sprintf(
					"invalid value for argument %q (%s)",
					argument.Name,
					err.Error(),
				),
			}
		}
		*target = parsedValue

	case *[]string:
		if target == nil {
			goto error_nil_value
		}
		*target = append(*target, value)

	default:
		return liberrs.Detailed{
			Label:   liberrs.ErrInternal,
			Context: nil,
			Hint:    errorHintDev,
			Message: fmt.Sprintf(
				"argument %q has an unsupported value target (%s)",
				argument.Name,
				reflect.TypeOf(argument.Value),
			),
		}
	}

	return nil

error_nil_value:
	return liberrs.Detailed{
		Label:   liberrs.ErrInternal,
		Context: nil,
		Hint:    errorHintDev,
		Message: fmt.Sprintf("argument %s has a nil value target", argument.Name),
	}
}

func checkRequiredArguments(program *Program, providedArgumentCount int) liberrs.Printable {
	for argumentIndex, argument := range program.Arguments {
		if _, isVariadic := argument.Value.(*[]string); isVariadic {
			continue
		}
		if argument.Required && argumentIndex >= providedArgumentCount {
			var builder strings.Builder
			for _, argument := range program.Arguments {
				fmt.Fprint(&builder, argument.String())
			}
			return liberrs.Detailed{
				Label: liberrs.ErrValidate,
				Context: []string{
					"$ " + strings.Join(os.Args, " "),
					"Syntax:" + builder.String(),
				},
				Hint: errorHintUser,
				Message: fmt.Sprintf(
					"missing required argument %q (%s)",
					argument.Name,
					reflect.TypeOf(argument.Value),
				),
			}
		}
	}
	return nil
}
