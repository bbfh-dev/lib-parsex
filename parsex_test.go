// Pretty much the entire file is AI-generated slop.
// I do NOT care to read it.
// It just LGTM.
// Tests are never included in the final binary, they are development tools only.
package libparsex

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	libclog "codeberg.org/bbfh/lib-clog/v2"
)

func TestRunArgsParsesCommandsAndInheritedOptions(t *testing.T) {
	var debugEnabled bool
	var verboseEnabled bool
	var outputName string
	var actionCalled bool

	commandProgram := &Program{
		Name: "show",
		Options: []Option{
			{Name: "output", Shorthand: 'o', Value: &outputName},
		},
		EntryPoint: func() error {
			actionCalled = debugEnabled && verboseEnabled && outputName == "result.txt"
			return nil
		},
	}
	rootProgram := &Program{
		Options: []Option{
			{Name: "debug", Shorthand: 'd', Value: &debugEnabled},
			{Name: "verbose", Shorthand: 'v', Value: &verboseEnabled},
		},
		Commands: []*Program{commandProgram},
	}

	if err := RunArgs(rootProgram, []string{"show", "-dv", "-oresult.txt"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !actionCalled {
		t.Fatal("command did not receive its local and inherited options")
	}
}

func TestRunArgsDisabledOptionsDoNotSetValues(t *testing.T) {
	var debugEnabled bool
	var outputName string
	commandProgram := &Program{
		Name: "show",
		Options: []Option{
			{Name: "output", Shorthand: 'o', Value: &outputName},
		},
	}
	rootProgram := &Program{
		Options:  []Option{{Name: "debug", Shorthand: 'd', Value: &debugEnabled}},
		Commands: []*Program{commandProgram},
	}

	if err := RunArgs(rootProgram, []string{"show", "--/debug", "-/o", "ignored"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if debugEnabled || outputName != "" {
		t.Fatalf("disabled options changed values: debug=%t output=%q", debugEnabled, outputName)
	}
}

func TestRunArgsReturnsActionErrorAsIs(t *testing.T) {
	actionError := errors.New("action failed")
	program := &Program{EntryPoint: func() error { return actionError }}

	if err := RunArgs(program, nil); err != actionError {
		t.Fatalf("RunArgs() error = %v, want the original error", err)
	}
}

func TestRunArgsPrintHelpIncludesAncestorOptions(t *testing.T) {
	var rootOption, middleOption, leafOption bool
	leafProgram := &Program{
		Name:    "leaf",
		Options: []Option{{Name: "leaf-option", Description: "leaf setting", Value: &leafOption}},
	}
	middleProgram := &Program{
		Name: "middle",
		Options: []Option{
			{Name: "middle-option", Description: "middle setting", Value: &middleOption},
		},
		Commands: []*Program{leafProgram},
	}
	rootProgram := &Program{
		Options:  []Option{{Name: "root-option", Description: "root setting", Value: &rootOption}},
		Commands: []*Program{middleProgram},
	}

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalStdout := os.Stdout
	os.Stdout = writePipe
	runError := RunArgs(rootProgram, []string{"middle", "leaf", "--help"})
	os.Stdout = originalStdout
	if closeError := writePipe.Close(); closeError != nil {
		t.Fatal(closeError)
	}
	helpOutput, readError := io.ReadAll(readPipe)
	_ = readPipe.Close()
	if runError != nil {
		t.Fatalf("RunArgs() error = %v", runError)
	}
	if readError != nil {
		t.Fatal(readError)
	}
	for _, optionName := range []string{"--root-option", "--middle-option", "--leaf-option"} {
		if !strings.Contains(string(helpOutput), optionName) {
			t.Errorf("help output does not include inherited option %q: %s", optionName, helpOutput)
		}
	}
}

func TestRunArgsPrintHelp(t *testing.T) {
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalStdout := os.Stdout
	os.Stdout = writePipe
	defer func() {
		os.Stdout = originalStdout
		_ = writePipe.Close()
		_ = readPipe.Close()
	}()

	if err := RunArgs(&Program{Name: "test"}, []string{"--help"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if err := writePipe.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = originalStdout

	helpOutput, err := io.ReadAll(readPipe)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(helpOutput), "Usage:") {
		t.Fatalf("help output = %q, want usage text", helpOutput)
	}
}

func TestRunArgsUsesOptionDefaults(t *testing.T) {
	var enabled bool
	var outputName string
	var retries int

	program := &Program{
		Options: []Option{
			{Name: "enabled", Value: &enabled, Default: true},
			{Name: "output", Value: &outputName, Default: "default.txt"},
			{Name: "retries", Value: &retries, Default: 3},
		},
		EntryPoint: func() error {
			if !enabled || outputName != "default.txt" || retries != 3 {
				t.Errorf(
					"unexpected default values: enabled=%t output=%q retries=%d",
					enabled,
					outputName,
					retries,
				)
			}
			return nil
		},
	}

	if err := RunArgs(program, nil); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
}

func TestRunArgsProvidedOptionsOverrideDefaults(t *testing.T) {
	var enabled bool
	var outputName string
	var retries int
	entryPointCalled := false

	program := &Program{
		Options: []Option{
			{Name: "enabled", Value: &enabled, Default: true},
			{Name: "output", Value: &outputName, Default: "default.txt"},
			{Name: "retries", Value: &retries, Default: 3},
		},
		EntryPoint: func() error {
			entryPointCalled = true
			if enabled || outputName != "custom.txt" || retries != 9 {
				t.Errorf(
					"unexpected parsed values: enabled=%t output=%q retries=%d",
					enabled,
					outputName,
					retries,
				)
			}
			return nil
		},
	}

	if err := RunArgs(
		program,
		[]string{"--enabled=false", "--output", "custom.txt", "--retries=9"},
	); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !entryPointCalled {
		t.Fatal("entry point was not called")
	}
}

func TestRunArgsDisabledOptionKeepsDefault(t *testing.T) {
	var retries int
	program := &Program{
		Options: []Option{{Name: "retries", Value: &retries, Default: 3}},
		EntryPoint: func() error {
			if retries != 3 {
				t.Errorf("retries = %d, want the default 3", retries)
			}
			return nil
		},
	}

	if err := RunArgs(program, []string{"--/retries", "10"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
}

func TestRunArgsAppliesCommandDefaults(t *testing.T) {
	var inheritedValue int
	var commandValue string
	commandProgram := &Program{
		Name: "show",
		Options: []Option{
			{Name: "command-value", Value: &commandValue, Default: "command default"},
		},
		EntryPoint: func() error {
			if inheritedValue != 7 || commandValue != "command default" {
				t.Errorf(
					"unexpected command defaults: inherited=%d command=%q",
					inheritedValue,
					commandValue,
				)
			}
			return nil
		},
	}
	rootProgram := &Program{
		Options:  []Option{{Name: "inherited", Value: &inheritedValue, Default: 7}},
		Commands: []*Program{commandProgram},
	}

	if err := RunArgs(rootProgram, []string{"show"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
}

func TestRunArgsRejectsDefaultWithWrongType(t *testing.T) {
	var retries int
	program := &Program{
		Options: []Option{{Name: "retries", Value: &retries, Default: "three"}},
	}

	if err := RunArgs(program, nil); err == nil {
		t.Fatal("RunArgs() error = nil, want invalid default error")
	}
}

func TestRunArgsVariadicArgumentCollectsRemainingArguments(t *testing.T) {
	var paths []string
	commandProgram := &Program{
		Name:      "cmd",
		Arguments: []Argument{{Name: "path", Value: &paths, Required: true}},
		EntryPoint: func() error {
			if len(paths) != 2 || paths[0] != "--count" || paths[1] != "15" {
				t.Errorf("paths = %#v, want []string{\"--count\", \"15\"}", paths)
			}
			return nil
		},
	}
	rootProgram := &Program{Commands: []*Program{commandProgram}}

	if err := RunArgs(rootProgram, []string{"cmd", "--", "--count", "15"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
}

func TestRunArgsAllowsNoValuesForVariadicArgument(t *testing.T) {
	var paths []string
	entryPointCalled := false
	program := &Program{
		Arguments: []Argument{{Name: "path", Value: &paths, Required: true}},
		EntryPoint: func() error {
			entryPointCalled = true
			if len(paths) != 0 {
				t.Errorf("paths = %#v, want no values", paths)
			}
			return nil
		},
	}

	if err := RunArgs(program, nil); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !entryPointCalled {
		t.Fatal("entry point was not called")
	}
}

func TestRunArgsRecognizesDisabledShorthand(t *testing.T) {
	var outputName string
	program := &Program{
		Options: []Option{{Name: "output", Shorthand: 'o', Value: &outputName, Default: "default"}},
	}

	if err := RunArgs(program, []string{"-/o", "ignored"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if outputName != "default" {
		t.Fatalf("output = %q, want default", outputName)
	}
}

func TestRunArgsDisabledLongOptionFormsAreConsistent(t *testing.T) {
	var debug bool
	program := &Program{
		Options: []Option{{Name: "debug", Shorthand: 'd', Value: &debug, Default: true}},
	}

	for _, disabledOption := range []string{"--/debug", "-/debug"} {
		t.Run(disabledOption, func(t *testing.T) {
			if err := RunArgs(program, []string{disabledOption}); err != nil {
				t.Fatalf("RunArgs() error = %v", err)
			}
			if !debug {
				t.Fatal("disabled option changed its default value")
			}
		})
	}
}

func TestRunArgsRejectsUnsetShorthandToken(t *testing.T) {
	var value bool
	program := &Program{Options: []Option{{Name: "value", Value: &value}}}

	for _, shorthandArgument := range []string{"-0", "-\x00"} {
		if err := RunArgs(program, []string{shorthandArgument}); err == nil {
			t.Errorf("RunArgs(%q) error = nil, want unknown shorthand error", shorthandArgument)
		}
	}
}

func TestRunArgsRejectsNilOptionTarget(t *testing.T) {
	program := &Program{Options: []Option{{Name: "value", Value: (*bool)(nil)}}}

	if err := RunArgs(program, nil); err == nil {
		t.Fatal("RunArgs() error = nil, want invalid program error")
	}
}

func TestRunArgsRejectsNilArgumentTarget(t *testing.T) {
	program := &Program{Arguments: []Argument{{Name: "value", Value: (*string)(nil)}}}

	if err := RunArgs(program, nil); err == nil {
		t.Fatal("RunArgs() error = nil, want invalid program error")
	}
}

func TestRunArgsSupportsExplicitZeroCharacterShorthand(t *testing.T) {
	var value bool
	program := &Program{Options: []Option{{Name: "value", Shorthand: '0', Value: &value}}}

	if err := RunArgs(program, []string{"-0"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !value {
		t.Fatal("explicit '0' shorthand did not set its option")
	}
}

func TestRunArgsRejectsDuplicateShorthands(t *testing.T) {
	var firstValue bool
	var secondValue bool
	program := &Program{
		Options: []Option{
			{Name: "first", Shorthand: 'x', Value: &firstValue},
			{Name: "second", Shorthand: 'x', Value: &secondValue},
		},
	}

	if err := RunArgs(program, nil); err == nil {
		t.Fatal("RunArgs() error = nil, want duplicate shorthand error")
	}
}

func TestRunArgsRejectsVariadicArgumentBeforeLastPosition(t *testing.T) {
	var paths []string
	var finalPath string
	program := &Program{
		Arguments: []Argument{
			{Name: "paths", Value: &paths},
			{Name: "final", Value: &finalPath},
		},
	}

	if err := RunArgs(program, nil); err == nil {
		t.Fatal("RunArgs() error = nil, want variadic position error")
	}
}

func TestRunArgsParsesNestedCommandsAndAncestorOptions(t *testing.T) {
	var rootOption bool
	var middleOption bool
	var leafOption bool
	entryPointCalled := false
	leafProgram := &Program{
		Name:    "leaf",
		Options: []Option{{Name: "leaf-option", Shorthand: 'l', Value: &leafOption}},
		EntryPoint: func() error {
			entryPointCalled = rootOption && middleOption && leafOption
			return nil
		},
	}
	middleProgram := &Program{
		Name:    "middle",
		Options: []Option{{Name: "middle-option", Shorthand: 'm', Value: &middleOption}},
		Commands: []*Program{
			leafProgram,
		},
	}
	rootProgram := &Program{
		Options:  []Option{{Name: "root-option", Shorthand: 'r', Value: &rootOption}},
		Commands: []*Program{middleProgram},
	}

	if err := RunArgs(rootProgram, []string{"middle", "-r", "leaf", "-m", "-l"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !entryPointCalled {
		t.Fatal("nested command did not receive ancestor and local options")
	}
}

func TestRunArgsPrefersCommandOverRootPositionalArgument(t *testing.T) {
	var rootArgument string
	commandCalled := false
	commandProgram := &Program{
		Name: "run",
		EntryPoint: func() error {
			commandCalled = true
			return nil
		},
	}
	rootProgram := &Program{
		Arguments: []Argument{{Name: "name", Value: &rootArgument}},
		Commands:  []*Program{commandProgram},
	}

	if err := RunArgs(rootProgram, []string{"run"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !commandCalled || rootArgument != "" {
		t.Fatalf("commandCalled=%t rootArgument=%q", commandCalled, rootArgument)
	}

	if err := RunArgs(rootProgram, []string{"plain"}); err != nil {
		t.Fatalf("RunArgs() with positional argument error = %v", err)
	}
	if rootArgument != "plain" {
		t.Fatalf("root argument = %q, want plain", rootArgument)
	}
}

func TestRunArgsDoubleDashAppliesToNestedCommand(t *testing.T) {
	var commandPaths []string
	var leafPaths []string
	leafProgram := &Program{
		Name:      "leaf",
		Arguments: []Argument{{Name: "path", Value: &leafPaths}},
	}
	commandProgram := &Program{
		Name:      "cmd",
		Arguments: []Argument{{Name: "path", Value: &commandPaths}},
		Commands:  []*Program{leafProgram},
	}
	rootProgram := &Program{Commands: []*Program{commandProgram}}

	if err := RunArgs(rootProgram, []string{"cmd", "--", "leaf", "--option"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if len(commandPaths) != 2 || commandPaths[0] != "leaf" || commandPaths[1] != "--option" ||
		len(leafPaths) != 0 {
		t.Fatalf("commandPaths=%#v leafPaths=%#v", commandPaths, leafPaths)
	}
}

func TestArgumentStringMarksVariadicAsOptional(t *testing.T) {
	var values []string
	argument := Argument{Name: "path", Value: &values, Required: true}

	if got := argument.String(); got != " [<path...>]" {
		t.Fatalf("Argument.String() = %q, want %q", got, " [<path...>]")
	}
}

func TestPrintUsageWritesVariadicSyntax(t *testing.T) {
	var output bytes.Buffer
	var paths []string
	program := Program{
		Name:      "test",
		Arguments: []Argument{{Name: "path", Value: &paths}},
	}

	program.PrintUsage(libclog.NewPrinter(&output))
	if got, want := output.String(), "    test [options...] [<path...>]\n"; got != want {
		t.Fatalf("PrintUsage() = %q, want %q", got, want)
	}
}

func TestPrintUsageAcceptsNilPrinter(t *testing.T) {
	Program{Name: "test"}.PrintUsage(nil)
}

func TestPrintHelpDoesNotMutateOptions(t *testing.T) {
	optionBacking := make([]Option, 1, 3)
	optionBacking[0] = Option{Name: "debug", Description: "debug option"}
	program := &Program{Options: optionBacking}

	PrintHelp(program, libclog.NewPrinter(io.Discard))
	optionBacking = optionBacking[:cap(optionBacking)]
	if optionBacking[1] != (Option{}) {
		t.Fatalf("PrintHelp mutated option backing array: %#v", optionBacking[1])
	}
}

func TestHelpFunctionsAcceptNilPointers(t *testing.T) {
	Help(nil)
	PrintHelp(nil, libclog.NewPrinter(io.Discard))
	PrintHelp(&Program{}, nil)
}
