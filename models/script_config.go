package models

import (
	"fmt"

	util "mcget/utils"

	tea "charm.land/bubbletea/v2"
)

const (
	scriptStepAsk = iota
	scriptStepFlags
)

type scriptConfigModel struct {
	state   *AppState
	destDir string
	step    int
	cursor  int
	opts    util.StartScriptOptions
}

func NewScriptConfigModel(state *AppState, destDir string) scriptConfigModel {
	return scriptConfigModel{
		state:   state,
		destDir: destDir,
		step:    scriptStepAsk,
	}
}

func (m scriptConfigModel) Init() tea.Cmd {
	return nil
}

func (m scriptConfigModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	if m.step == scriptStepAsk {
		switch keyMsg.String() {
		case "ctrl+c", "q", "esc":
			prev := NewLastCheckModel(m.state)
			prev.destDir = m.destDir
			return prev, prev.Init()
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < 1 {
				m.cursor++
			}
		case "enter", "space":
			if util.IsInstallerServer(m.state.Bukkit) {
				m.opts.AutoInstall = m.cursor == 0
				next := NewDownloadModel(m.state, m.destDir, m.opts)
				return next, next.Init()
			}
			if m.cursor == 0 {
				m.opts.Create = true
				m.step = scriptStepFlags
				return m, nil
			}
			m.opts.Create = false
			next := NewDownloadModel(m.state, m.destDir, m.opts)
			return next, next.Init()
		}
		return m, nil
	}

	switch keyMsg.String() {
	case "ctrl+c":
		prev := NewLastCheckModel(m.state)
		prev.destDir = m.destDir
		return prev, prev.Init()
	case "esc":
		m.step = scriptStepAsk
		return m, nil
	case "enter":
		next := NewDownloadModel(m.state, m.destDir, m.opts)
		return next, next.Init()
	case "backspace":
		m.opts.Flags = trimLastRune(m.opts.Flags)
	case "space":
		m.opts.Flags += " "
	default:
		if keyMsg.Text != "" {
			m.opts.Flags += keyMsg.Text
		}
	}

	return m, nil
}

func (m scriptConfigModel) View() tea.View {
	if util.IsInstallerServer(m.state.Bukkit) {
		s := tr(m.state, "script.install_title") + "\n\n"
		s += tr(m.state, "script.install_ask") + "\n\n"
		choices := []string{tr(m.state, "script.install_yes"), tr(m.state, "script.install_no")}
		for i, choice := range choices {
			cursor := "○"
			if i == m.cursor {
				cursor = selectedStyle.Render("●")
			}
			s += fmt.Sprintf("%s %s\n", cursor, choice)
		}
		s += "\n" + tr(m.state, "script.back_hint") + "\n"
		return tea.NewView(s)
	}

	s := tr(m.state, "script.title") + "\n\n"

	if m.step == scriptStepAsk {
		s += tr(m.state, "script.ask", "run.bat", "run.sh") + "\n\n"
		choices := []string{tr(m.state, "script.yes"), tr(m.state, "script.no")}
		for i, choice := range choices {
			cursor := "○"
			if i == m.cursor {
				cursor = selectedStyle.Render("●")
			}
			s += fmt.Sprintf("%s %s\n", cursor, choice)
		}
		s += "\n" + tr(m.state, "script.back_hint") + "\n"
		return tea.NewView(s)
	}

	s += tr(m.state, "script.flags_prompt") + "\n"
	s += fmt.Sprintf("  > %s█\n\n", m.opts.Flags)
	preview := util.FormatJavaCommand(m.state.Bukkit, "<server>.jar", m.opts)
	s += tr(m.state, "script.preview", preview) + "\n\n"
	s += "  " + tr(m.state, "script.input_hint") + "\n"
	return tea.NewView(s)
}
