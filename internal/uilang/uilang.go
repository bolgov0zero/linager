// Package uilang is the language of the texts the program shows in a terminal.
package uilang

import (
	"os"
	"strings"
)

// Lang selects the interface language.
type Lang string

// Supported languages.
const (
	RU Lang = "ru"
	EN Lang = "en"
)

// Detect picks the language from LC_ALL, LC_MESSAGES and LANG: "ru*" is Russian, anything else English. When none is
// set (the usual case on Windows) the language of the system decides.
func Detect() Lang {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return fromTag(v)
		}
	}
	return fromTag(systemLanguage())
}

func fromTag(tag string) Lang {
	if strings.HasPrefix(strings.ToLower(tag), "ru") {
		return RU
	}
	return EN
}

// Parse converts a flag value to a Lang; unknown values fall back to detection.
func Parse(s string) Lang {
	switch strings.ToLower(s) {
	case "ru":
		return RU
	case "en":
		return EN
	}
	return Detect()
}
