//go:build windows

package uilang

import "golang.org/x/sys/windows"

// systemLanguage is the display language of the person, such as "ru-RU".
func systemLanguage() string {
	l, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(l) == 0 {
		return ""
	}
	return l[0]
}
