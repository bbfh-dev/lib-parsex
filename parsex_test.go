package libparsex

import (
	"errors"
	"io"
	"os"
	"strings"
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
				t.Errorf("unexpected default values: enabled=%t output=%q retries=%d", enabled, outputName, retries)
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
				t.Errorf("unexpected parsed values: enabled=%t output=%q retries=%d", enabled, outputName, retries)
			}
			return nil
		},
	}

	if err := RunArgs(program, []string{"--enabled=false", "--output", "custom.txt", "--retries=9"}); err != nil {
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
		Name:    "show",
		Options: []Option{{Name: "command-value", Value: &commandValue, Default: "command default"}},
		EntryPoint: func() error {
			if inheritedValue != 7 || commandValue != "command default" {
				t.Errorf("unexpected command defaults: inherited=%d command=%q", inheritedValue, commandValue)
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
