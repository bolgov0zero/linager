package server

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bolgov0zero/linager/server/store"
)

const (
	maxKeyboardBlocks  = 40 // blocks a user may make
	keyboardBlockKeys  = 4  // keys in a block, always
	maxKeyboardName    = 24 // letters of the name of a block
	maxKeyboardKeyName = 12 // letters of the name of a key ("esc", "f12", "~")
	keyboardBarSlots   = 3  // blocks on the bar (a document of an earlier build has two: it is still taken)
)

// keyboardID is the id of a block (and of a slot): the ids the application makes are short and plain.
var keyboardID = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

// keyboardGet returns the extra keyboard of the user. It is the user's own display data: every role has it, and it is not in the audit.
func (a *Admin) keyboardGet(w http.ResponseWriter, r *http.Request, u *store.User) {
	k, err := a.DB.UserKeyboard(r.Context(), u.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, k)
}

// keyboardSet replaces the extra keyboard of the user (the last one that is sent wins, on every phone). The shape is checked, the keys are
// not: a newer application may know keys this server does not.
func (a *Admin) keyboardSet(w http.ResponseWriter, r *http.Request, u *store.User) {
	var k store.Keyboard
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&k); err != nil {
		jsonErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if msg := checkKeyboard(&k); msg != "" {
		jsonErr(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if err := a.DB.SetUserKeyboard(r.Context(), u.ID, k); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, k)
}

// checkKeyboard normalizes the document (names trimmed, lists never null) and returns what is wrong with it, or "".
func checkKeyboard(k *store.Keyboard) string {
	if k.Blocks == nil {
		k.Blocks = []store.KeyboardBlock{}
	}
	if k.Slots == nil {
		k.Slots = []string{}
	}
	if len(k.Blocks) > maxKeyboardBlocks {
		return "too many blocks"
	}
	seen := map[string]bool{}
	for i := range k.Blocks {
		b := &k.Blocks[i]
		b.Name = strings.TrimSpace(b.Name)
		switch {
		case !keyboardID.MatchString(b.ID) || seen[b.ID]:
			return "bad block id"
		case !validKeyboardText(b.Name, maxKeyboardName):
			return "bad block name"
		case len(b.Keys) != keyboardBlockKeys:
			return "a block has four keys"
		}
		seen[b.ID] = true
		for _, key := range b.Keys {
			if !validKeyboardText(key, maxKeyboardKeyName) || key != strings.TrimSpace(key) {
				return "bad key"
			}
		}
	}
	if n := len(k.Slots); n != 0 && n != 2 && n != keyboardBarSlots {
		return "three blocks stand on the bar"
	}
	picked := map[string]bool{}
	for _, s := range k.Slots {
		if !keyboardID.MatchString(s) {
			return "bad slot"
		}
		if picked[s] {
			return "the blocks of the bar differ"
		}
		picked[s] = true
	}
	return ""
}

// validKeyboardText: a text of one to max letters, with no control characters.
func validKeyboardText(s string, max int) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > max {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
