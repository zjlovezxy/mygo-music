package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// Exporting and importing plugin data preserves storage.json and settings.json
// across devices while ignoring unsafe plugin IDs.
func TestPluginDataExportImport(t *testing.T) {
	srcDir := t.TempDir()
	pDir := filepath.Join(srcDir, "demo")
	if err := os.MkdirAll(pDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pDir, "storage.json"), []byte(`{"cookie":"sid=123"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pDir, "settings.json"), []byte(`{"quality":"high"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(t.TempDir(), "plugins.json")
	n, err := exportPluginData(srcDir, archivePath)
	if err != nil {
		t.Fatalf("exportPluginData: %v", err)
	}
	if n != 1 {
		t.Fatalf("exported %d plugins, want 1", n)
	}

	dstDir := t.TempDir()
	ids, err := importPluginData(dstDir, archivePath)
	if err != nil {
		t.Fatalf("importPluginData: %v", err)
	}
	if len(ids) != 1 || ids[0] != "demo" {
		t.Fatalf("imported %v, want [demo]", ids)
	}
	var gotStorage map[string]string
	rawStorage, err := os.ReadFile(filepath.Join(dstDir, "demo", "storage.json"))
	if err != nil || json.Unmarshal(rawStorage, &gotStorage) != nil || gotStorage["cookie"] != "sid=123" {
		t.Fatalf("storage.json = %q, err = %v", rawStorage, err)
	}
	var gotSettings map[string]string
	rawSettings, err := os.ReadFile(filepath.Join(dstDir, "demo", "settings.json"))
	if err != nil || json.Unmarshal(rawSettings, &gotSettings) != nil || gotSettings["quality"] != "high" {
		t.Fatalf("settings.json = %q, err = %v", rawSettings, err)
	}
}

// On a phone-sized viewport, the mobile layout opens the drawer from the menu
// button, switches pages from the bottom bar, and opens Now Playing from the
// mini player.
func TestMobileLayoutNavigation(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{{ID: "1", Source: a.id, Name: "Song One"}})

	tr := ui.NewTester(a.view, 390, 844)
	tr.Frame()

	// Opening the drawer from the top-left menu button.
	if err := tr.Click(T("Menu")); err != nil {
		t.Fatalf("click Menu: %v", err)
	}
	if !a.drawerOpen {
		t.Fatal("expected mobile drawer to open after clicking Menu")
	}

	// Back closes the drawer before navigating.
	a.back()
	tr.Frame()
	if a.drawerOpen {
		t.Fatal("expected back to close mobile drawer")
	}

	// Bottom bar switches to Plugins.
	if err := tr.Click(T("Plugins")); err != nil {
		t.Fatalf("click Plugins: %v", err)
	}
	if a.route.page != pagePlugins {
		t.Fatalf("route.page = %v, want pagePlugins", a.route.page)
	}

	// Tapping the mini player opens Now Playing.
	if err := tr.Click(T("Now Playing")); err != nil {
		t.Fatalf("click Now Playing: %v", err)
	}
	if !a.nowPlaying {
		t.Fatal("expected tapping mini player to open Now Playing")
	}
	tr.Advance(time.Second)

	// Switch between Lyrics and Queue in mobile Now Playing, then close it.
	if err := tr.Click(T("Lyrics")); err != nil {
		t.Fatalf("click Lyrics: %v", err)
	}
	if a.mobileNpTab != 1 {
		t.Fatalf("mobileNpTab = %d, want 1", a.mobileNpTab)
	}
	if err := tr.Click(T("Queue")); err != nil {
		t.Fatalf("click Queue: %v", err)
	}
	if a.mobileNpTab != 2 {
		t.Fatalf("mobileNpTab = %d, want 2", a.mobileNpTab)
	}
	if err := tr.Click(T("Close")); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	if a.nowPlaying {
		t.Fatal("expected Close to dismiss mobile Now Playing")
	}
}

// On a phone-sized viewport, Settings switches sections via the horizontal
// section pills.
func TestMobileSettingsSections(t *testing.T) {
	a := newTestApp()
	tr := ui.NewTester(a.settingsView, 390, 844)
	tr.Frame()

	if err := tr.Click(T("Playback")); err != nil {
		t.Fatalf("click Playback: %v", err)
	}
	if a.settingsPage != "playback" {
		t.Fatalf("settingsPage = %q, want playback", a.settingsPage)
	}
}

// Setting and cancelling the sleep timer updates its remaining duration.
func TestSleepTimer(t *testing.T) {
	a := newTestApp()
	if a.sleepRemaining() != 0 {
		t.Fatal("expected no sleep timer initially")
	}
	a.setSleepTimer(15 * time.Minute)
	if rem := a.sleepRemaining(); rem <= 14*time.Minute || rem > 15*time.Minute {
		t.Fatalf("sleepRemaining = %v, want ~15m", rem)
	}
	a.setSleepTimer(0)
	if a.sleepRemaining() != 0 {
		t.Fatal("expected sleep timer to be cleared after cancelling")
	}
}
