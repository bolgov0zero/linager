//go:build !windows

package console

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/bolgov0zero/linager/backup"
)

const maxBackupList = 9

func (m *model) openRestore() tea.Cmd {
	list := backup.List(backup.DefaultDir, "linager-backup")
	if len(list) == 0 {
		m.showInfo(m.t("t.nobackup", backup.DefaultDir), true)
		return nil
	}
	var items []entry
	for i, fi := range list {
		if i == maxBackupList {
			break
		}
		path := backup.DefaultDir + "/" + fi.Name()
		items = append(items, entry{
			label: fmt.Sprintf("%s  %s  %s", fi.Name(), fi.ModTime().Format("2006-01-02 15:04"), fmtBytes(fi.Size())),
			do: func() tea.Cmd {
				r := run{argv: []string{"restore", path, "--yes"}, sudo: true, pause: true, audit: "console.restore"}
				m.scr = m.home
				return m.askConfirm(m.t("c.restore", path), func() tea.Cmd { return m.start(r) })
			},
		})
	}
	m.ch = &chooseState{title: m.t("t.restore"), items: items}
	m.scr, m.cursor = scrChoose, 0
	return nil
}

func (m *model) openFingerprint() tea.Cmd {
	fp, listen, err := m.probe.Fingerprint()
	if err != nil {
		m.showInfo(m.t("err.root"), true)
		return nil
	}
	m.info = &infoState{title: m.t("i.fp.title"), lines: []string{
		m.t("i.fp.fp") + ": " + fp,
		m.t("i.fp.port") + ": " + listen,
		"",
		m.t("i.fp.cmd"),
		"  linager install agent --server " + listen + " --fingerprint " + fp,
	}}
	m.scr = scrInfo
	return nil
}
