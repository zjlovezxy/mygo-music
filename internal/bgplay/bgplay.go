// Package bgplay keeps music playing in the background on Android using a
// mediaPlayback foreground service and wake lock. On other platforms it is a
// no-op.
package bgplay

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

var (
	mu         sync.Mutex
	lastPlay   bool
	lastTitle  string
	lastArtist string
)

// Update starts or updates the Android background playback service while music
// is playing, and stops it when playback pauses or stops.
func Update(playing bool, title, artist string) {
	if runtime.GOOS != "android" {
		return
	}
	mu.Lock()
	if playing == lastPlay && title == lastTitle && artist == lastArtist {
		mu.Unlock()
		return
	}
	lastPlay, lastTitle, lastArtist = playing, title, artist
	mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = mygo.Native("bgplay").Call(ctx, "update", map[string]any{
			"playing": playing,
			"title":   title,
			"artist":  artist,
		}, nil)
	}()
}
