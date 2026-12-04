//go:build windows

package agent

// qsText are the words of the window and the panel of Quick Support, in the language of the person at the computer.
type qsText struct {
	Option, OptionHint         string // the switch before the start and the line under it
	Start                      string
	Connecting, ConnectingHint string
	Ready, ReadyHint           string
	Asks                       string // after the name
	AskText                    string
	AsksFiles                  string // after the name
	AskFilesText               string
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
			Option: "Терминал и файлы", OptionHint: "Перед их открытием программа спросит ещё раз.", Start: "Запустить",
			Connecting: "Подключение к серверу…", ConnectingHint: "Проверьте интернет, если это долго.",
			Ready: "Готово к подключению", ReadyHint: "Дождитесь запроса на подключение и нажмите «Разрешить». Закройте окно, чтобы прекратить доступ.",
			Asks:         "хочет подключиться",
			AskText:      "Сможет видеть экран, управлять мышью и клавиатурой и открывать диспетчер задач.",
			AsksFiles:    "просит открыть терминал и файлы",
			AskFilesText: "Сможет выполнять команды, читать, изменять и удалять файлы с вашими правами.",
			Allow:        "Разрешить", Deny: "Отклонить",
			Connected:  "К вам подключён",
			Disconnect: "Отключить",
			PanelTitle: "К вам подключены", PanelVia: "через Linager · Quick Support",
			Revoked: "Доступ отозван", RevokedHint: "Этот файл больше не действует. Окно можно закрыть.",
			Close:  "Закрыть",
			Broken: "Файл повреждён или скачан не полностью. Попросите прислать его ещё раз.",
		}
	}
	return qsText{
		Option: "Terminal and files", OptionHint: "The program asks once more before they are opened.", Start: "Start",
		Connecting: "Connecting to the server…", ConnectingHint: "Check the internet connection if it takes long.",
		Ready: "Ready for a connection", ReadyHint: "Wait for a connection request and press \"Allow\". Close the window to end the access.",
		Asks:         "wants to connect",
		AskText:      "They will see the screen, use the mouse and the keyboard, and open the task manager.",
		AsksFiles:    "asks for the terminal and files",
		AskFilesText: "They will run commands and read, change and delete files with your rights.",
		Allow:        "Allow", Deny: "Decline",
		Connected:  "Connected to you:",
		Disconnect: "Disconnect",
		PanelTitle: "Connected to you", PanelVia: "through Linager · Quick Support",
		Revoked: "Access revoked", RevokedHint: "This file is no longer valid. You can close the window.",
		Close:  "Close",
		Broken: "The file is damaged or incomplete. Ask for it to be sent again.",
	}
}
