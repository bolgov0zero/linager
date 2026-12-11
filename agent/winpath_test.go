package agent

import "testing"

func TestPathWith(t *testing.T) {
	const dir = `C:\Program Files\Linager\`
	cases := []struct {
		in, want string
		added    bool
	}{
		{`%SystemRoot%\system32;%SystemRoot%`, `%SystemRoot%\system32;%SystemRoot%;` + dir, true},
		{`C:\Windows;`, `C:\Windows;` + dir, true},
		{``, dir, true},
		{`C:\Windows;c:\program files\linager`, `C:\Windows;c:\program files\linager`, false},
		{`"C:\Program Files\Linager\";C:\Windows`, `"C:\Program Files\Linager\";C:\Windows`, false},
		{`C:\Program Files\Linager Old`, `C:\Program Files\Linager Old;` + dir, true},
	}
	for _, c := range cases {
		got, added := pathWith(c.in, dir)
		if got != c.want || added != c.added {
			t.Errorf("pathWith(%q) = %q, %v; want %q, %v", c.in, got, added, c.want, c.added)
		}
	}
}
