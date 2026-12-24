package libparsex

import "errors"

// ErrPrintHelp asks Run to call the help placeholder.
var ErrPrintHelp = errors.New("print help")

func PrintHelp(program *Program) {
	panic("TODO")
}
