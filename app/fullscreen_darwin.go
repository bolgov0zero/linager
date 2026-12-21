//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// Makes a window able to go to the full screen on its own (its Space). A window made over a window on the full screen is an auxiliary one
// (NSWindowCollectionBehaviorFullScreenAuxiliary: it stays small and floats over that Space, and macOS does not let it go to the full screen).
// Asked on the main queue, before the call that toggles the full screen, which is queued there after it.
static void linagerAllowFullscreen(void *nsWindow) {
	NSWindow *w = (__bridge NSWindow *)nsWindow;
	dispatch_async(dispatch_get_main_queue(), ^{ w.collectionBehavior = NSWindowCollectionBehaviorFullScreenPrimary; });
}
*/
import "C"

import "unsafe"

func macAllowFullscreen(nsWindow unsafe.Pointer) {
	if nsWindow != nil {
		C.linagerAllowFullscreen(nsWindow)
	}
}
