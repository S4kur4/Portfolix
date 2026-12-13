package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/S4kur4/Portfolix/internal/app"
	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/domain"
	"github.com/S4kur4/Portfolix/internal/speech"
	"github.com/S4kur4/Portfolix/internal/storage"
	"github.com/S4kur4/Portfolix/internal/ui/views"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const bundleIdentifier = "app.portfolix.mac"

type portfolixApp struct {
	repo        *storage.Repository
	state       *app.State
	voice       *speech.Recognizer
	mainWin      *mygo.Window
	settingsWin  *mygo.Window
	lastThemeSrc mygo.ThemeSource
	quitting      bool
	stopBG        chan struct{}
	updateMu      sync.Mutex
	pendingUpdate *mygo.Update
}

func newPortfolixApp(repo *storage.Repository, useKeychain bool) *portfolixApp {
	st := app.NewState(repo, useKeychain)
	a := &portfolixApp{
		repo:   repo,
		state:  st,
		stopBG: make(chan struct{}),
	}

	a.voice = speech.NewRecognizer(
		func(sec int, level float32) {
			a.updateAll(func() {
				a.state.VoiceElapsedSec = sec
				a.state.VoiceLevel = level
			})
		},
		func(text string, final bool) {
			a.updateAll(func() {
				if text != "" {
					a.state.ComposerText = speech.JoinDraft(a.state.VoiceBaseDraft, text)
				}
				if final {
					a.state.VoiceRecording = false
					a.state.VoiceElapsedSec = 0
					a.state.VoiceLevel = 0
					a.state.VoiceBaseDraft = ""
				}
			})
		},
		func(msg string) {
			a.updateAll(func() {
				a.state.ShowToast(msg)
			})
		},
	)

	st.UpdateUI = a.updateAll
	st.OnStateChanged = a.syncWindows
	st.OnOpenSettings = a.openSettings
	st.OnCloseSettings = a.hideSettings
	st.OnOpenMainWindow = a.focusMainWindow
	st.OnCopyClipboard = func(text string) {
		mygo.Clipboard.WriteText(text)
	}
	st.OnOpenExternalURL = func(rawURL string) {
		_ = mygo.Shell.OpenExternal(rawURL)
	}
	st.OnPickSaveBackup = func() (string, error) {
		home, _ := os.UserHomeDir()
		defaultName := fmt.Sprintf("Portfolix-Backup-%s.zip", time.Now().Format("2006-01-02"))
		return mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.settingsWin,
			Title:       "导出 Portfolix 账本备份",
			DefaultPath: filepath.Join(home, "Desktop", defaultName),
			ButtonLabel: "导出备份",
			Filters:     []mygo.FileFilter{{Name: "Portfolix Backup (.zip)", Extensions: []string{"zip"}}},
		})
	}
	st.OnPickOpenBackup = func() (string, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.settingsWin,
			Title:       "选择 Portfolix 账本备份文件",
			ButtonLabel: "校验备份",
			Filters:     []mygo.FileFilter{{Name: "Portfolix Backup (.zip)", Extensions: []string{"zip"}}},
		})
		if err != nil || len(paths) == 0 {
			return "", err
		}
		return paths[0], nil
	}
	st.OnSyncLoginItem = func(enabled bool) {
		_ = mygo.App.SetOpenAtLogin(enabled)
	}
	st.OnCheckUpdates = a.checkUpdates
	st.OnInstallUpdate = a.installUpdate
	st.OnRelaunchApp = a.relaunchApp
	st.OnToggleVoiceInput = func() {
		if !a.state.VoiceRecording {
			a.state.VoiceBaseDraft = a.state.ComposerText
		}
		locale := "zh-CN"
		if a.state.Language == domain.LangEN {
			locale = "en-US"
		}
		active := a.voice.Toggle(speech.StartOptions{
			Locale:       locale,
			ContextTerms: a.state.VoiceContextTerms(),
		})
		a.state.VoiceRecording = active
		if !active {
			a.state.VoiceElapsedSec = 0
			a.state.VoiceLevel = 0
		}
		a.invalidateAll()
	}
	st.OnStopVoiceInput = func() {
		a.voice.Cancel()
		a.state.VoiceRecording = false
		a.state.VoiceElapsedSec = 0
		a.state.VoiceLevel = 0
		a.state.VoiceBaseDraft = ""
		a.invalidateAll()
	}

	return a
}

func (a *portfolixApp) updateAll(fn func()) {
	if a.mainWin != nil {
		a.mainWin.Update(func() {
			fn()
			if a.settingsWin != nil {
				a.settingsWin.Invalidate()
			}
		})
	} else {
		fn()
	}
}

func (a *portfolixApp) syncAppearance() {
	if a.mainWin == nil && a.settingsWin == nil {
		return
	}
	src := mygo.ThemeSystem
	switch a.state.Appearance {
	case domain.AppearanceLight:
		src = mygo.ThemeLight
	case domain.AppearanceDark:
		src = mygo.ThemeDark
	}
	if src != a.lastThemeSrc {
		a.lastThemeSrc = src
		mygo.Theme.SetSource(src)
	}
	btnTheme := mygo.ThemeLight
	if a.state.IsDark() {
		btnTheme = mygo.ThemeDark
	}
	if a.mainWin != nil {
		a.mainWin.SetWindowButtonsTheme(btnTheme)
	}
	if a.settingsWin != nil {
		a.settingsWin.SetWindowButtonsTheme(btnTheme)
	}
}

func (a *portfolixApp) syncWindows() {
	a.syncAppearance()
	a.invalidateAll()
}

func (a *portfolixApp) invalidateAll() {
	if a.mainWin != nil {
		a.mainWin.Invalidate()
	}
	if a.settingsWin != nil {
		a.settingsWin.Invalidate()
	}
}

func (a *portfolixApp) mainView(c *ui.Context) {
	views.MainWindowView(c, a.state)
}

func (a *portfolixApp) settingsView(c *ui.Context) {
	views.SettingsWindowView(c, a.state)
}

func (a *portfolixApp) openSettings() {
	if a.settingsWin == nil {
		return
	}
	if !a.settingsWin.IsVisible() {
		a.settingsWin.Center()
	}
	a.settingsWin.Show()
	a.settingsWin.Focus()
	a.settingsWin.Invalidate()
}

func (a *portfolixApp) hideSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Hide()
	}
}

func (a *portfolixApp) focusMainWindow() {
	if a.mainWin != nil {
		a.mainWin.Show()
		a.mainWin.Focus()
		a.mainWin.Invalidate()
	}
}

func (a *portfolixApp) checkUpdates() {
	if a.state.UpdateChecking || a.state.UpdateInstalling {
		return
	}
	a.state.UpdateChecking = true
	a.state.UpdateStatusLabel = "正在检查更新…"
	a.invalidateAll()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		upd, err := mygo.Updater.Check(ctx)
		a.updateAll(func() {
			a.state.UpdateChecking = false
			if err != nil {
				if errors.Is(err, mygo.ErrUpdatesDisabled) {
					a.state.UpdateStatusLabel = "当前目录无写入权限，请移至「应用程序」目录后更新"
					a.state.ShowToast("请将 Portfolix 移至「应用程序」目录后使用应用内更新")
					return
				}
				if strings.Contains(err.Error(), "404") {
					a.state.UpdateStatusLabel = "当前已是最新版本 (v0.2.0)"
					a.state.ShowToast("当前已是最新版本")
					return
				}
				a.state.UpdateStatusLabel = "检查更新失败，请检查网络后重试"
				a.state.ShowToast("检查更新失败，请稍后重试")
				return
			}
			if upd == nil {
				a.updateMu.Lock()
				a.pendingUpdate = nil
				a.updateMu.Unlock()
				a.state.UpdateAvailableVersion = ""
				a.state.UpdateAvailableNotes = ""
				a.state.UpdateStatusLabel = "当前已是最新版本 (v0.2.0)"
				a.state.ShowToast("当前已是最新版本")
				return
			}
			a.updateMu.Lock()
			a.pendingUpdate = upd
			a.updateMu.Unlock()
			a.state.UpdateAvailableVersion = upd.Version
			a.state.UpdateAvailableNotes = strings.TrimSpace(upd.Notes)
			a.state.UpdateReadyToRelaunch = false
			a.state.UpdateDownloadPct = 0
			a.state.UpdateStatusLabel = fmt.Sprintf("发现新版本 v%s，可立即下载安装", upd.Version)
			a.state.ShowToast("发现新版本 v" + upd.Version)
		})
	}()
}

func (a *portfolixApp) installUpdate() {
	if a.state.UpdateInstalling || a.state.UpdateReadyToRelaunch {
		return
	}
	a.updateMu.Lock()
	upd := a.pendingUpdate
	a.updateMu.Unlock()
	if upd == nil {
		a.checkUpdates()
		return
	}
	a.state.UpdateInstalling = true
	a.state.UpdateDownloadPct = 0
	a.state.UpdateStatusLabel = fmt.Sprintf("正在下载 v%s…", upd.Version)
	a.invalidateAll()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		lastTick := time.Now()
		err := upd.Install(ctx, func(downloaded, total int64) {
			if total <= 0 {
				return
			}
			if time.Since(lastTick) < 120*time.Millisecond && downloaded < total {
				return
			}
			lastTick = time.Now()
			pct := float32(downloaded) / float32(total)
			if pct > 1 {
				pct = 1
			}
			a.updateAll(func() {
				a.state.UpdateDownloadPct = pct
				a.state.UpdateStatusLabel = fmt.Sprintf("正在下载并校验 v%s（%.0f%%）…", upd.Version, pct*100)
			})
		})
		a.updateAll(func() {
			a.state.UpdateInstalling = false
			if err != nil {
				a.state.UpdateStatusLabel = "下载或校验更新失败，请稍后重试"
				a.state.ShowToast("更新安装失败，请稍后重试")
				return
			}
			a.state.UpdateDownloadPct = 1
			a.state.UpdateReadyToRelaunch = true
			a.state.UpdateStatusLabel = fmt.Sprintf("v%s 已安装就绪，重启 Portfolix 即可生效", upd.Version)
			a.state.ShowToast("更新已安装就绪，点击「立即重启」生效")
		})
	}()
}

func (a *portfolixApp) relaunchApp() {
	a.quitting = true
	a.voice.Cancel()
	mygo.App.Relaunch()
}

func (a *portfolixApp) startBackgroundQuoteScheduler() {
	go func() {
		tk := time.NewTicker(5 * time.Minute)
		defer tk.Stop()
		for {
			select {
			case <-a.stopBG:
				return
			case now := <-tk.C:
				if a.repo == nil || a.state.DemoMode || !a.state.AutoQuote {
					continue
				}
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				claimed, err := a.repo.ClaimScheduledPriceUpdate(ctx, now)
				cancel()
				if err == nil && claimed {
					a.updateAll(func() {
						a.state.RefreshAllQuotes()
					})
				}
			}
		}
	}()
}

func (a *portfolixApp) installNativeMenu() {
	root := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "Portfolix",
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout},
				{Type: mygo.MenuItemSeparator},
				{Label: "设置…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
				{Type: mygo.MenuItemSeparator},
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				{Type: mygo.MenuItemSeparator},
				{Role: mygo.RoleQuit},
			},
		},
		{
			Label: "编辑",
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleUndo},
				{Role: mygo.RoleRedo},
				{Type: mygo.MenuItemSeparator},
				{Role: mygo.RoleCut},
				{Role: mygo.RoleCopy},
				{Role: mygo.RolePaste},
				{Role: mygo.RoleSelectAll},
			},
		},
		{
			Label: "窗口",
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleMinimize},
				{Role: mygo.RoleClose},
			},
		},
	})
	mygo.App.SetMenu(root)
}

func (a *portfolixApp) ready() {
	// Sync system dark mode & accessibility reduced motion.
	a.state.SystemDark = mygo.Theme.IsDark()
	if prefs := mygo.Theme.Preferences(); prefs.ReduceMotion {
		a.state.ReducedMotion = true
	}

	a.installNativeMenu()

	a.mainWin = mygo.NewWindow(mygo.WindowOptions{
		Title:                "Portfolix",
		Width:                1120,
		Height:               760,
		MinWidth:             920,
		MinHeight:            680,
		Hidden:               mygo.App.WasOpenedAtLogin(),
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 28, Y: 22},
		Content:              ui.View(a.mainView),
	})
	a.mainWin.OnResize(func() {
		a.mainWin.Invalidate()
	})
	a.mainWin.OnClose(func(e *mygo.CloseEvent) {
		// Standard macOS desktop app lifecycle: hide window on red-button close; reopen via Dock icon or Quit with ⌘Q.
		if runtime.GOOS == "darwin" && !a.quitting {
			e.PreventDefault()
			a.mainWin.Hide()
		}
	})

	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:                "设置",
		Width:                820,
		Height:               600,
		Hidden:               true,
		DisableResize:        true,
		DisableMinimize:      true,
		DisableMaximize:      true,
		DisableFullScreen:    true,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 16, Y: 16},
		Content:              ui.View(a.settingsView),
	})
	a.settingsWin.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.settingsWin.Hide()
		}
	})
	a.syncAppearance()
	mygo.Theme.OnUpdated(func() {
		if a.state.Appearance == domain.AppearanceSystem {
			a.state.SystemDark = mygo.Theme.IsDark()
			a.invalidateAll()
		}
	})

	mygo.App.OnActivate(func(hasVisible bool) {
		if !hasVisible {
			a.focusMainWindow()
		}
	})
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		a.focusMainWindow()
	})

	a.startBackgroundQuoteScheduler()
	a.state.RefreshPricesOnLaunchIfNeeded()
	if a.state.LLMConfigured() {
		a.state.RefreshLLMModels(true)
	}
}

func main() {
	mygo.App.SetName("Portfolix")

	// Skip single-instance lock only if explicitly running isolated test dir concurrently.
	if os.Getenv("PORTFOLIX_DATA_DIR") == "" {
		if !mygo.App.RequestSingleInstanceLock() {
			os.Exit(0)
		}
	}

	dbPath := core.DefaultDatabasePath(bundleIdentifier)
	repo, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("Portfolix failed to open SQLite ledger at %s: %v", dbPath, err)
	}
	defer repo.Close()

	application := newPortfolixApp(repo, false)

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		application.quitting = true
		application.voice.Cancel()
		select {
		case <-application.stopBG:
		default:
			close(application.stopBG)
		}
	})
	mygo.App.WhenReady(application.ready)

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
