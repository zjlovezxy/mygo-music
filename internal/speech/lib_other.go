//go:build !darwin && !linux && !windows

package speech

import "errors"

var errUnsupportedPlatform = errors.New("live captions are not supported on this platform")

func openLibrary(string) (uintptr, error) { return 0, errUnsupportedPlatform }

func librarySymbol(uintptr, string) (uintptr, error) { return 0, errUnsupportedPlatform }
