//go:build windows

package main

import "golang.org/x/sys/windows"

func platformUILanguage() string {
	languages, err := windows.GetUserPreferredUILanguages(0x8) // MUI_LANGUAGE_NAME
	if err != nil || len(languages) == 0 {
		return ""
	}
	return languages[0]
}
