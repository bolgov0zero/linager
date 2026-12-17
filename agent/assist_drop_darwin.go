//go:build darwin

package agent

// resolveDropPlace finds the person at the screen of a Mac: the owner of /dev/console. There is only that one session.
func resolveDropPlace(string) (dropPlace, error) {
	uid, ok := consoleOwner()
	if !ok {
		return dropPlace{}, errDropNobody
	}
	return userDropPlace(int(uid), userName(uid), true)
}
