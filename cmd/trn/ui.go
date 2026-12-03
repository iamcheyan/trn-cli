package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

func localText(lang, zh, ja, en string) string {
	switch lang {
	case "zh":
		return zh
	case "ja":
		return ja
	default:
		return en
	}
}

func uiText(zh, ja, en string) string {
	return localText(currentUILanguage(), zh, ja, en)
}

func uiError(zh, ja, en string, args ...any) error {
	return fmt.Errorf(uiText(zh, ja, en), args...)
}

// Parse quietly so flag does not print an English diagnostic before the CLI's
// localized error. Keep its diagnostic as the underlying technical detail.
func parseCLIFlags(fs *flag.FlagSet, args []string) error {
	output, usage := fs.Output(), fs.Usage
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	err := fs.Parse(args)
	fs.SetOutput(output)
	fs.Usage = usage
	if errors.Is(err, flag.ErrHelp) {
		usage()
	}
	return err
}
