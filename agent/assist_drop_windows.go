//go:build windows

package agent

import (
	"errors"
	"runtime"

	"golang.org/x/sys/windows"
)

// resolveDropPlace finds the person of a session and their folders. The paths come from Windows for that person (the desktop and
// the documents are often moved to OneDrive or to a network drive), and the file is written while the agent acts as them, so it
// is theirs and they can change and delete it.
func resolveDropPlace(session string) (dropPlace, error) {
	id, err := resolveDropSession(session)
	if err != nil {
		return dropPlace{}, err
	}
	user := sessionUser(id)
	if user == "" {
		return dropPlace{}, errDropNobody
	}
	var token windows.Token
	if err := windows.WTSQueryUserToken(id, &token); err != nil {
		return dropPlace{}, errDropNobody // the session has no person to act as: the sign-in screen
	}
	defer func() { _ = token.Close() }()
	dirs := map[string]string{}
	for key, folder := range map[string]*windows.KNOWNFOLDERID{"desk": windows.FOLDERID_Desktop, "docs": windows.FOLDERID_Documents, "down": windows.FOLDERID_Downloads} {
		if p, err := token.KnownFolderPath(folder, 0); err == nil && p != "" {
			dirs[key] = p
		}
	}
	if len(dirs) == 0 {
		return dropPlace{}, errors.New("cannot find the folders of " + user)
	}
	enter := func() (func(), error) {
		var t windows.Token
		if err := windows.WTSQueryUserToken(id, &t); err != nil {
			return nil, errors.New("the person has just signed out")
		}
		runtime.LockOSThread()
		if r, _, _ := procImpersonateLoggedOnUser.Call(uintptr(t)); r == 0 {
			runtime.UnlockOSThread()
			_ = t.Close()
			return nil, errors.New("cannot act as " + user)
		}
		return func() {
			_ = windows.RevertToSelf()
			runtime.UnlockOSThread()
			_ = t.Close()
		}, nil
	}
	return dropPlace{User: user, Dirs: dirs, enter: enter}, nil
}

// resolveDropSession is the number of the session the panel means: "console" or the number of a Windows session. With nobody at the
// console it says so, instead of the "no session" of the picture.
func resolveDropSession(s string) (uint32, error) {
	if s == "" || s == "console" {
		id := windows.WTSGetActiveConsoleSessionId()
		if id == noSession {
			return 0, errDropNobody
		}
		return id, nil
	}
	return resolveAssistSession(s)
}
