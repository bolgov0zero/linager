package server

import "testing"

const markA = "abcdefgh12345678"

func TestTermMarks(t *testing.T) {
	a := &Admin{}
	forget, ok := a.markTerm(markA, "srv-1", 7)
	if !ok {
		t.Fatal("a good mark is refused")
	}
	if !a.termMarked(markA, "srv-1", 7) {
		t.Error("the terminal is not found")
	}
	// another computer or another person does not find it
	if a.termMarked(markA, "srv-2", 7) || a.termMarked(markA, "srv-1", 8) {
		t.Error("a terminal of someone else is found")
	}
	// a mark that is taken is not given again, and the second terminal's end does not forget the first
	forget2, ok := a.markTerm(markA, "srv-9", 9)
	if ok {
		t.Error("a mark that is taken was given again")
	}
	forget2()
	if !a.termMarked(markA, "srv-1", 7) {
		t.Error("the end of a refused terminal forgot the first")
	}
	forget()
	if a.termMarked(markA, "srv-1", 7) {
		t.Error("a closed terminal is found")
	}
	for _, bad := range []string{"", "short", "has space 12345678901", "a/b/c/d/e/f/g/h/i/j"} {
		if _, ok := a.markTerm(bad, "srv-1", 7); ok {
			t.Errorf("%q is accepted", bad)
		}
	}
}
