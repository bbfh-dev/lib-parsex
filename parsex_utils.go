package libparsex

func isBool(value any) bool {
	_, ok := value.(bool)
	return ok
}

func isBoolPointer(value any) bool {
	_, ok := value.(*bool)
	return ok
}

func isHelpOption(optionName string) bool {
	return optionName == "help" || optionName == "h"
}

func isVersionOption(optionName string) bool {
	return optionName == "version"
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
