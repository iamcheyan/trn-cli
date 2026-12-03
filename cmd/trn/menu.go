package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

type menuPicker func(title, lang string, choices []string, selected int) (int, error)

func terminalMenu(command string, run func(menuPicker) error) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return uiError("trn %s 需要交互式终端", "trn %s には対話型端末が必要です", "trn %s requires an interactive terminal", command)
	}
	restoreOutput, err := enableTerminalOutput(os.Stdout)
	if err != nil {
		return err
	}
	defer restoreOutput()
	input := bufio.NewReader(os.Stdin)
	return run(func(title, lang string, choices []string, selected int) (choice int, err error) {
		fd := int(os.Stdin.Fd())
		state, err := term.MakeRaw(fd)
		if err != nil {
			return -1, err
		}
		defer func() { err = errors.Join(err, term.Restore(fd, state)) }()
		fmt.Fprint(os.Stdout, "\x1b[?1049h\x1b[?25l")
		defer fmt.Fprint(os.Stdout, "\x1b[?25h\x1b[?1049l")
		return pickMenu(input, os.Stdout, title, lang, choices, selected)
	})
}

func pickMenu(input *bufio.Reader, output io.Writer, title, lang string, choices []string, selected int) (int, error) {
	draw := func() {
		fmt.Fprint(output, "\x1b[H\x1b[2J", title, "\r\n\r\n")
		for i, label := range choices {
			if i == selected {
				fmt.Fprintf(output, "\x1b[7m❯ %s\x1b[0m\r\n", label)
			} else {
				fmt.Fprintf(output, "  %s\r\n", label)
			}
		}
		fmt.Fprint(output, "\r\n", settingsText(lang, "keys"), "\r\n")
	}
	draw()
	var escape bool
	var arrow bool
	for {
		key, err := input.ReadByte()
		if errors.Is(err, io.EOF) {
			return -1, nil
		}
		if err != nil {
			return -1, err
		}
		if key == 3 {
			return -1, errors.New(localText(lang, "菜单操作已中断", "メニュー操作を中断しました", "Menu interrupted"))
		}
		if arrow {
			if key >= 0x40 && key <= 0x7e {
				arrow = false
				switch key {
				case 'A':
					selected = (selected + len(choices) - 1) % len(choices)
				case 'B':
					selected = (selected + 1) % len(choices)
				case 'D':
					return -1, nil
				default:
					continue
				}
				draw()
			}
			continue
		}
		if escape {
			escape = false
			if key == '[' || key == 'O' {
				arrow = true
				continue
			}
		}
		switch key {
		case '\x1b':
			escape = true
		case '\r', '\n':
			return selected, nil
		case 'q', 'Q', 4:
			return -1, nil
		}
	}
}
