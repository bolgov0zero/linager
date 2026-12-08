//go:build !windows

package agent

import (
	"encoding/json"
	"errors"
	"strings"
)

// The permissions macOS asks a person for before the Assistant can show and control their Mac, and the words of the
// window that leads the person through them. This part is plain logic, compiled and tested everywhere.

// MacPermissions is what the system allows the agent now.
type MacPermissions struct {
	Screen bool `json:"screen"` // Screen & System Audio Recording: the screen can be shown
	Input  bool `json:"input"`  // Accessibility: the mouse and the keys can be pressed
	Disk   bool `json:"disk"`   // Full Disk Access: every folder can be read (optional)
}

// Ready says whether the Assistant can do its work; Full Disk Access is not needed for it.
func (p MacPermissions) Ready() bool { return p.Screen && p.Input }

// Text is the state as `linager agent permissions` prints it.
func (p MacPermissions) Text() string {
	word := func(ok bool) string {
		if ok {
			return "allowed"
		}
		return "not allowed"
	}
	return "Screen & System Audio Recording:  " + word(p.Screen) + "\n" +
		"Accessibility:                    " + word(p.Input) + "\n" +
		"Full Disk Access (optional):      " + word(p.Disk) + "\n"
}

// parsePermissions reads the line of JSON the probe prints; anything the system wrote around it is passed over.
func parsePermissions(out string) (MacPermissions, error) {
	var p MacPermissions
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if strings.HasPrefix(l, "{") && strings.HasSuffix(l, "}") {
			err := json.Unmarshal([]byte(l), &p)
			return p, err
		}
	}
	return p, errors.New("the state of the permissions was not told")
}

// permissionTexts are the words of the window, by language.
var permissionTexts = map[string]map[string]string{
	"ru": {
		"title":       "Linager",
		"heading":     "Разрешите доступ к этому Mac",
		"headingDone": "Всё готово",
		"intro":       "Linager установлен и подключён к серверу вашей организации. Чтобы администратор мог помогать вам, включите разрешения в настройках macOS.",
		"introDone":   "Администратор сможет помочь вам на этом Mac. Окно можно закрыть.",
		"footer":      "macOS может попросить пароль администратора.",
		"footerDone":  "Разрешения можно отключить в настройках macOS.",
		"screen":      "Запись экрана",
		"screenAbout": "Администратор увидит ваш экран при подключении",
		"input":       "Универсальный доступ",
		"inputAbout":  "Администратор сможет управлять мышью и клавиатурой",
		"disk":        "Полный доступ к диску",
		"diskAbout":   "Администратору будут доступны все ваши папки и файлы",
		"optional":    "необязательно",
		"open":        "Открыть настройки",
		"allowed":     "Разрешено",
		"off":         "Не разрешено",
		"waiting":     "Ожидает включения",
		"toggle":      "Включите переключатель linager в открывшемся окне.",
		"restart":     "Если macOS предложит перезапустить linager, согласитесь.",
		"missing":     "Нет в списке? Нажмите «+», затем Cmd+Shift+G и вставьте путь:",
		"copy":        "Копировать",
		"copied":      "Скопировано",
		"later":       "Позже",
		"done":        "Готово",
	},
	"en": {
		"title":       "Linager",
		"heading":     "Allow access to this Mac",
		"headingDone": "All set",
		"intro":       "Linager is installed and connected to the server of your organisation. So that an administrator can help you, switch the permissions on in the settings of macOS.",
		"introDone":   "An administrator can now help you on this Mac. You may close this window.",
		"footer":      "macOS may ask for an administrator password.",
		"footerDone":  "The permissions can be switched off in the settings of macOS.",
		"screen":      "Screen recording",
		"screenAbout": "The administrator sees your screen when connected",
		"input":       "Accessibility",
		"inputAbout":  "The administrator can use the mouse and the keyboard",
		"disk":        "Full disk access",
		"diskAbout":   "The administrator can open all your folders and files",
		"optional":    "optional",
		"open":        "Open settings",
		"allowed":     "Allowed",
		"off":         "Not allowed",
		"waiting":     "Waiting to be switched on",
		"toggle":      "Switch linager on in the window that opened.",
		"restart":     "If macOS offers to restart linager, agree.",
		"missing":     "Not in the list? Press +, then Cmd+Shift+G and paste the path:",
		"copy":        "Copy",
		"copied":      "Copied",
		"later":       "Later",
		"done":        "Done",
	},
}
