package main

import (
	"path/filepath"
	"testing"

	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/S4kur4/Portfolix/internal/theme"
	"github.com/egoist/mygo/ui"
)

func TestPortfolixAppAllWindowsAndThemes(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "app-test.sqlite3")
	repo, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer repo.Close()

	a := newPortfolixApp(repo, false)
	a.state.ReducedMotion = true

	ttMain := ui.NewTester(a.mainView, 1120, 760)
	for _, pal := range theme.AllPalettes {
		a.state.Palette = pal
		ttMain.Frame()
		if !ttMain.HasText("组合总值") {
			t.Fatalf("missing Overview hero text for palette %s", pal)
		}
	}

	// Switch across all 4 tabs
	for _, tab := range []app.MainTab{app.TabPositions, app.TabAI, app.TabRisk, app.TabOverview} {
		a.state.SwitchMainTab(tab, true)
		ttMain.Frame()
	}

	// Standalone Settings Window
	ttSet := ui.NewTester(a.settingsView, 820, 600)
	ttSet.Frame()
	if !ttSet.HasText("显示设置") {
		t.Fatalf("missing Settings display title")
	}
}

func TestPortfolixAppVoiceToggle(t *testing.T) {
	a := newPortfolixApp(nil, false)
	if a.state.VoiceRecording {
		t.Fatalf("expected VoiceRecording=false initially")
	}
	a.state.OnToggleVoiceInput()
	if !a.state.VoiceRecording {
		t.Fatalf("expected VoiceRecording=true after toggle")
	}
	a.state.OnToggleVoiceInput()
	if a.state.VoiceRecording {
		t.Fatalf("expected VoiceRecording=false after second toggle")
	}
}
