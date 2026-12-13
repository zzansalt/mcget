package models

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func TestTrimLastRune(t *testing.T) {
	if got := trimLastRune(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
	if got := trimLastRune(`C:\마인크래프트\서버`); got != `C:\마인크래프트\서` {
		t.Fatalf("unexpected result: %q", got)
	}
	if !utf8.ValidString(trimLastRune("한글")) {
		t.Fatal("result is not valid UTF-8")
	}
}

func TestKoreanInputAndBackspace(t *testing.T) {
	state := &AppState{Language: "ko", Bukkit: "purpur", Version: "1.21.4", Build: "1"}
	m := NewLastCheckModel(state)
	m.inputMode = true
	m.inputText = "C:\\"

	updated, _ := m.Update(tea.KeyPressMsg{Text: "서버"})
	m = updated.(lastCheckModel)
	if m.inputText != "C:\\서버" {
		t.Fatalf("expected Korean text to be appended, got %q", m.inputText)
	}

	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m = updated.(lastCheckModel)
	if m.inputText != "C:\\서" || !utf8.ValidString(m.inputText) {
		t.Fatalf("expected clean rune backspace, got %q", m.inputText)
	}
}

func TestVersionTitleUsesSelectedServer(t *testing.T) {
	state := &AppState{Language: "ko", Bukkit: "purpur"}
	m := versionModel{state: state, choices: []string{"1.21.4", "<"}}
	view := m.View().Content
	if !strings.Contains(view, "Purpur 버전") {
		t.Fatalf("expected Purpur title in view, got:\n%s", view)
	}
}

func TestScriptConfigFlow(t *testing.T) {
	state := &AppState{Language: "ko", Bukkit: "paper", Version: "1.21.4", Build: "1"}

	// Choosing "No" skips directly to downloadModel with Create=false.
	m := NewScriptConfigModel(state, "/tmp/mc")
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	dl, ok := updated.(downloadModel)
	if !ok || dl.scriptOpts.Create {
		t.Fatalf("expected downloadModel with Create=false, got %#v", updated)
	}

	// Choosing "Yes" prompts for JVM flags and then transitions to downloadModel.
	m = NewScriptConfigModel(state, "/tmp/mc")
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	updated, _ = updated.Update(tea.KeyPressMsg{Text: "-Xms2G -Xmx4G -XX:+UseG1GC"})
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	dl, ok = updated.(downloadModel)
	if !ok || !dl.scriptOpts.Create || dl.scriptOpts.Flags != "-Xms2G -Xmx4G -XX:+UseG1GC" {
		t.Fatalf("unexpected downloadModel opts: %#v", updated)
	}

	// Forge/NeoForge asks for auto-install instead of start script generation.
	forgeState := &AppState{Language: "ko", Bukkit: "forge", Version: "1.21.4", Build: "54.0.0"}
	m = NewScriptConfigModel(forgeState, "/tmp/mc")
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	dl, ok = updated.(downloadModel)
	if !ok || !dl.scriptOpts.AutoInstall || dl.scriptOpts.Create {
		t.Fatalf("expected forge auto-install downloadModel, got %#v", updated)
	}

	m = NewScriptConfigModel(forgeState, "/tmp/mc")
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	dl, ok = updated.(downloadModel)
	if !ok || dl.scriptOpts.AutoInstall || dl.scriptOpts.Create {
		t.Fatalf("expected forge installer-only downloadModel, got %#v", updated)
	}
}
