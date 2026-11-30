package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
)

// pluginDataBackup holds one plugin's portable login and settings files.
type pluginDataBackup struct {
	Storage  json.RawMessage `json:"storage,omitempty"`
	Settings json.RawMessage `json:"settings,omitempty"`
}

// pluginDataArchive is the JSON file exported from desktop and imported on
// mobile (or another computer) to carry plugin sign-in state across devices.
type pluginDataArchive struct {
	Version int                         `json:"version"`
	Plugins map[string]pluginDataBackup `json:"plugins"`
}

var (
	savePluginDataFile = func() (string, error) {
		return mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       T("Export Plugin Data"),
			DefaultPath: "mygo-music-plugins.json",
			Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
		})
	}
	pickPluginDataFile = func() (string, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   T("Import Plugin Data"),
			Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
		})
		if err != nil || len(paths) == 0 {
			return "", err
		}
		return paths[0], nil
	}
)

// exportPluginData writes every plugin's storage.json and settings.json under
// dataDir into outPath as a single JSON archive.
func exportPluginData(dataDir, outPath string) (int, error) {
	entries, err := os.ReadDir(dataDir)
	if err != nil && !os.IsNotExist(err) {
		return 0, err
	}
	archive := pluginDataArchive{
		Version: 1,
		Plugins: map[string]pluginDataBackup{},
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(dataDir, e.Name())
		var b pluginDataBackup
		if raw, err := os.ReadFile(filepath.Join(dir, "storage.json")); err == nil && json.Valid(raw) {
			b.Storage = raw
		}
		if raw, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil && json.Valid(raw) {
			b.Settings = raw
		}
		if len(b.Storage) > 0 || len(b.Settings) > 0 {
			archive.Plugins[e.Name()] = b
		}
	}
	if len(archive.Plugins) == 0 {
		return 0, errors.New(T("No plugin data to export"))
	}
	data, err := json.MarshalIndent(archive, "", "  ")
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(outPath, data, 0o600); err != nil {
		return 0, err
	}
	return len(archive.Plugins), nil
}

// importPluginData reads a JSON archive from inPath and restores each plugin's
// storage.json and settings.json under dataDir.
func importPluginData(dataDir, inPath string) ([]string, error) {
	raw, err := os.ReadFile(inPath)
	if err != nil {
		return nil, err
	}
	var archive pluginDataArchive
	if err := json.Unmarshal(raw, &archive); err != nil {
		return nil, fmt.Errorf("invalid plugin data file: %w", err)
	}
	if len(archive.Plugins) == 0 {
		return nil, errors.New(T("No plugin data found in file"))
	}
	var ids []string
	for id, b := range archive.Plugins {
		if !filepath.IsLocal(id) || filepath.Clean(id) == "." || filepath.Base(id) != id {
			continue
		}
		dir := filepath.Join(dataDir, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		if len(b.Storage) > 0 && json.Valid(b.Storage) {
			if err := os.WriteFile(filepath.Join(dir, "storage.json"), b.Storage, 0o600); err != nil {
				return nil, err
			}
		}
		if len(b.Settings) > 0 && json.Valid(b.Settings) {
			if err := os.WriteFile(filepath.Join(dir, "settings.json"), b.Settings, 0o600); err != nil {
				return nil, err
			}
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids, nil
}

func (a *app) exportPluginsData() {
	dataDir := userDataDir("plugin-data")
	go func() {
		path, err := savePluginDataFile()
		if err != nil || path == "" {
			return
		}
		n, err := exportPluginData(dataDir, path)
		a.post(func() {
			if err != nil {
				a.toast = err.Error()
				return
			}
			a.toast = Tf("Exported data for %d plugins", n)
		})
	}()
}

func (a *app) importPluginsData() {
	dataDir := userDataDir("plugin-data")
	go func() {
		path, err := pickPluginDataFile()
		if err != nil || path == "" {
			return
		}
		ids, err := importPluginData(dataDir, path)
		a.post(func() {
			if err != nil {
				a.toast = err.Error()
				return
			}
			// Reload any installed plugins whose data was updated.
			reloaded := 0
			for i, p := range a.plugins {
				if !slices.Contains(ids, p.Info().ID) {
					continue
				}
				np, err := p.Reloaded(dataDir)
				if err != nil {
					continue
				}
				a.plugins[i] = np
				for _, lib := range a.allLibs {
					if lib.id == p.Info().ID {
						lib.src = np
						lib.mine, lib.saved = nil, nil
						lib.home = nil
						a.loadAccount(lib)
					}
				}
				p.Close()
				reloaded++
			}
			if a.headers != nil {
				a.headers.set(a.plugins)
			}
			if reloaded > 0 {
				a.freshen()
				a.toast = Tf("Imported data for %d plugins", reloaded)
			} else {
				a.toast = Tf("Imported data for %d plugins (install them to use)", len(ids))
			}
		})
	}()
}
