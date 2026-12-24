package libparsex

import (
	"errors"
	"testing"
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

func TestRunArgsPrintHelpPlaceholder(t *testing.T) {
	helpPrinted := false
	program := &Program{
		PrintHelp: func(*Program) { helpPrinted = true },
	}

	if err := RunArgs(program, []string{"--help"}); err != nil {
		t.Fatalf("RunArgs() error = %v", err)
	}
	if !helpPrinted {
		t.Fatal("help placeholder was not called")
	}
}
