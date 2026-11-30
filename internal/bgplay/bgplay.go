// Package bgplay keeps music playing in the background on Android using a
// mediaPlayback foreground service, MediaSession, and Notification.MediaStyle
// for lock-screen and notification-shade controls. On other platforms it is a
// no-op.
package bgplay

import (
	"context"
	"encoding/json"
	"runtime"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

var (
	mu         sync.Mutex
	lastTrack  bool
	lastPlay   bool
	lastTitle  string
	lastArtist string
	handlerSet bool
)

// SetHandler registers a callback invoked when the listener taps Play, Pause,
// Next, or Previous from the Android lock screen, notification shade, or
// Bluetooth media controls.
func SetHandler(fn func(action string)) {
	if runtime.GOOS != "android" || fn == nil {
		return
	}
	mu.Lock()
	if handlerSet {
		mu.Unlock()
		return
	}
	handlerSet = true
	mu.Unlock()

	mygo.Native("bgplay").On("command", func(raw []byte) {
		var payload struct {
			Action string `json:"action"`
		}
		if err := json.Unmarshal(raw, &payload); err == nil && payload.Action != "" {
			fn(payload.Action)
		}
	})
}

// EnableHighRefreshRate asks the Android window to use the display's highest
// supported refresh rate (90/120Hz) via preferredDisplayModeId.
func EnableHighRefreshRate() {
	if runtime.GOOS != "android" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = mygo.Native("bgplay").Call(ctx, "highRefresh", map[string]any{}, nil)
	}()
}

// Update synchronizes the current track metadata and playback state with the
// Android MediaSession and notification.
func Update(hasTrack, playing bool, title, artist string, pos, dur time.Duration) {
	if runtime.GOOS != "android" {
		return
	}
	mu.Lock()
	if hasTrack == lastTrack && playing == lastPlay && title == lastTitle && artist == lastArtist {
		mu.Unlock()
		return
	}
	lastTrack, lastPlay, lastTitle, lastArtist = hasTrack, playing, title, artist
	mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = mygo.Native("bgplay").Call(ctx, "update", map[string]any{
			"hasTrack": hasTrack,
			"playing":  playing,
			"title":    title,
			"artist":   artist,
			"posMs":    pos.Milliseconds(),
			"durMs":    dur.Milliseconds(),
		}, nil)
	}()
}
