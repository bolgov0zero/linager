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

// ReadFiles returns the files and folders that the clipboard holds as copied files. The question is cheap: the list of the formats on the
// pasteboard says whether there are any at all, and only then the paths are read.
func ReadFiles() ([]string, error) {
	info, err := exec.Command("osascript", "-e", "clipboard info").Output()
	if err != nil {
		return nil, fmt.Errorf("osascript: %w", err)
	}
	if !strings.Contains(string(info), "furl") {
		return nil, nil
	}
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
