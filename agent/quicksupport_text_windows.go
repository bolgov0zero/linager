//go:build windows

package agent

// qsText are the words of the window and the panel of Quick Support, in the language of the person at the computer.
type qsText struct {
	Connecting, ConnectingHint string
	Ready, ReadyHint           string
	Full, FullHint             string // the button "full access" and the line beside it
	FullWaiting, FullFailed    string
	Asks                       string // after the name
	AskText                    string
	Allow, Deny                string
	Connected                  string // before the name
	Disconnect                 string
	PanelTitle, PanelVia       string
	Revoked, RevokedHint       string
	Close                      string
	Broken                     string
}

func qsStrings(lang string) qsText {
	if lang == "ru" {
		return qsText{
			Connecting: "Подключение к серверу…", ConnectingHint: "Проверьте интернет, если это долго.",
			Ready: "Готово к подключению", ReadyHint: "Дождитесь запроса на подключение и нажмите «Разрешить». Закройте окно, чтобы прекратить доступ.",
			Full: "Полный доступ", FullHint: "Полный доступ может блокироваться антивирусом.",
			FullWaiting: "Ждём ответа Windows…", FullFailed: "Не удалось получить права (код %d). Закройте окно и запустите программу правой кнопкой: «Запуск от имени администратора».",
			Asks:    "хочет подключиться",
			AskText: "Сможет видеть экран, управлять мышью и клавиатурой, открывать файлы, терминал и диспетчер задач.",
			Allow:   "Разрешить", Deny: "Отклонить",
			Connected:  "К вам подключён",
			Disconnect: "Отключить",
			PanelTitle: "К вам подключены", PanelVia: "через Linager · Quick Support",
			Revoked: "Доступ отозван", RevokedHint: "Этот файл больше не действует. Окно можно закрыть.",
			Close:  "Закрыть",
			Broken: "Файл повреждён или скачан не полностью. Попросите прислать его ещё раз.",
		}
	}
	return qsText{
		Connecting: "Connecting to the server…", ConnectingHint: "Check the internet connection if it takes long.",
		Ready: "Ready for a connection", ReadyHint: "Wait for a connection request and press \"Allow\". Close the window to end the access.",
		Full: "Full access", FullHint: "An antivirus may block full access.",
		FullWaiting: "Waiting for Windows…", FullFailed: "Could not get the rights (code %d). Close the window and start the program with a right click: \"Run as administrator\".",
		Asks:    "wants to connect",
		AskText: "They will see the screen, use the mouse and the keyboard, and open files, a terminal and the task manager.",
		Allow:   "Allow", Deny: "Decline",
		Connected:  "Connected to you:",
		Disconnect: "Disconnect",
		PanelTitle: "Connected to you", PanelVia: "through Linager · Quick Support",
		Revoked: "Access revoked", RevokedHint: "This file is no longer valid. You can close the window.",
		Close:  "Close",
		Broken: "The file is damaged or incomplete. Ask for it to be sent again.",
	}
}
