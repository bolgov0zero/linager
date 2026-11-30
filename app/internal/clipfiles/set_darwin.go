//go:build darwin

package clipfiles

import (
	"fmt"
	"os/exec"
	"strings"
)

// writeJXA puts the paths on the pasteboard as file URLs, the way Finder does when it copies files (the paths come as arguments, so no name
// can break the script). The AppleScript "set the clipboard to" makes a list of its own kind instead, which Finder does not paste.
const writeJXA = `function run(argv) {
  ObjC.import("AppKit");
  var pb = $.NSPasteboard.generalPasteboard;
  pb.clearContents;
  var urls = $.NSMutableArray.array;
  for (var i = 0; i < argv.length; i++) { urls.addObject($.NSURL.fileURLWithPath(argv[i])); }
  return pb.writeObjects(urls) ? "ok" : "failed";
}`

// SetFiles puts files on the pasteboard of macOS the way Finder does when it copies them.
func SetFiles(paths []string) error {
	args := append([]string{"-l", "JavaScript", "-e", writeJXA}, paths...)
	out, err := exec.Command("osascript", args...).CombinedOutput() //nolint:gosec // the paths are inside the batch folder of the application
	if err != nil || !strings.Contains(string(out), "ok") {
		return fmt.Errorf("osascript: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
