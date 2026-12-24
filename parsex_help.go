package libparsex

import (
	"errors"
	"runtime/debug"
)

// ErrPrintHelp asks Run to call the help placeholder.
var ErrPrintHelp = errors.New("print help")

func PrintHelp(program *Program) {
	panic("TODO")
}

func Version(program *Program) string {
	if program.Version != "" {
		return program.Version
	}
	buildInfo, found := debug.ReadBuildInfo()
	if found && buildInfo.Main.Version != "" {
		return buildInfo.Main.Version
	}
	return "(dev-build)"
}
