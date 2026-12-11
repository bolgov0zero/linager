package uilang

import "testing"

func TestDetectAndParse(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "ru_RU.UTF-8")
	if Detect() != RU || Parse("") != RU || Parse("EN") != EN {
		t.Fatal("LANG=ru")
	}
	t.Setenv("LANG", "de_DE.UTF-8")
	if Detect() != EN || Parse("ru") != RU {
		t.Fatal("LANG=de")
	}
	if fromTag("ru-RU") != RU || fromTag("") != EN {
		t.Fatal("tags of the system")
	}
}
