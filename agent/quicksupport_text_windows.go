//go:build windows

package agent

// qsText are the words of the window of Quick Support, in the language of the person at the computer.
type qsText struct {
	Connecting, ConnectingHint string
	Ready, ReadyHint           string
	Limited                    string
	Asks                       string // after the name
	AskControl, AskWatch       string
	Allow, Deny                string
	Connected                  string // before the name
	Control, Watch             string
	Disconnect                 string
	Revoked, RevokedHint       string
	Close                      string
	Broken                     string
}

func qsStrings(lang string) qsText {
	if lang == "ru" {
		return qsText{
			Connecting: "Подключение к серверу…", ConnectingHint: "Проверьте интернет, если это долго.",
			Ready: "Готово к подключению", ReadyHint: "Ничего делать не нужно: специалист подключится сам, а перед этим здесь появится вопрос. Чтобы прекратить доступ, закройте это окно.",
			Limited:    "Запущено без прав администратора: окна UAC и программы администратора будут недоступны.",
			Asks:       "хочет подключиться",
			AskControl: "Сможет видеть экран, управлять мышью и клавиатурой, открывать файлы, терминал и диспетчер задач.",
			AskWatch:   "Сможет только видеть экран, без управления.",
			Allow:      "Разрешить", Deny: "Отклонить",
			Connected: "К вам подключён", Control: "Управление: экран, мышь, клавиатура, файлы, терминал", Watch: "Только просмотр экрана",
			Disconnect: "Отключить",
			Revoked:    "Доступ отозван", RevokedHint: "Этот файл больше не действует. Окно можно закрыть.",
			Close:  "Закрыть",
			Broken: "Файл повреждён или скачан не полностью. Попросите прислать его ещё раз.",
		}
	}
	return qsText{
		Connecting: "Connecting to the server…", ConnectingHint: "Check the internet connection if it takes long.",
		Ready: "Ready for a connection", ReadyHint: "There is nothing to do: the specialist connects, and a question appears here first. Close this window to end the access.",
		Limited:    "Started without administrator rights: UAC windows and programs of an administrator are out of reach.",
		Asks:       "wants to connect",
		AskControl: "They will see the screen, use the mouse and the keyboard, and open files, a terminal and the task manager.",
		AskWatch:   "They will only see the screen, without control.",
		Allow:      "Allow", Deny: "Decline",
		Connected: "Connected to you:", Control: "Control: screen, mouse, keyboard, files, terminal", Watch: "Watching the screen only",
		Disconnect: "Disconnect",
		Revoked:    "Access revoked", RevokedHint: "This file is no longer valid. You can close the window.",
		Close:  "Close",
		Broken: "The file is damaged or incomplete. Ask for it to be sent again.",
	}
}
