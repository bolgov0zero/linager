//go:build linux

package agent

import "errors"

// resolveDropPlace finds the person of a graphical session of this computer (the one in front on the first seat is "console").
func resolveDropPlace(session string) (dropPlace, error) {
	s, err := resolveAssistSession(session)
	if err != nil {
		if session == "" || session == "console" {
			return dropPlace{}, errDropNobody
		}
		return dropPlace{}, err
	}
	if s.User == "" {
		return dropPlace{}, errors.New("no person in this session")
	}
	return userDropPlace(s.UID, s.User, false)
}
