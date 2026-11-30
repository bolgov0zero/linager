//go:build darwin

package clipfiles

import (
	"fmt"
	"os/exec"
	"strings"
)

// jxa lists the files that the pasteboard holds as copied files (what Finder puts there), one path to a line.
const jxa = `ObjC.import("AppKit");
var pb = $.NSPasteboard.generalPasteboard;
var opts = $.NSDictionary.dictionaryWithObjectForKey($(true), $.NSPasteboardURLReadingFileURLsOnlyKey);
var urls = pb.readObjectsForClassesOptions($.NSArray.arrayWithObject($.NSURL), opts);
var out = [];
if (urls && urls.count) { for (var i = 0; i < urls.count; i++) { out.push(ObjC.unwrap(urls.objectAtIndex(i).path)); } }
out.join("\n");`

// ReadFiles returns the files and folders that the clipboard holds as copied files (one call: it is made while a menu of the remote
// computer is open, so it has to be quick).
func ReadFiles() ([]string, error) {
	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", jxa).Output()
	if err != nil {
		return nil, fmt.Errorf("osascript: %w", err)
	}
	var paths []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			paths = append(paths, l)
		}
	}
	return paths, nil
}
