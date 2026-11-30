package app

import (
	"fmt"
	"runtime"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

const (
	mobileBreakpoint       = 640
	mobileBottomBarHeight  = 56
	mobileMiniPlayerHeight = 58
)

// isMobile reports whether the app should render its phone layout: on Android
// and iOS, or whenever the window is narrower than mobileBreakpoint.
func (a *app) isMobile(c *ui.Context) bool {
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		return true
	}
	w, _ := c.Size()
	return w > 0 && w < mobileBreakpoint
}

// mobileTopBar is the compact header bar on phones: menu button to open the
// drawer, back button when there is history, and the current page or source.
func (a *app) mobileTopBar(c *ui.Context) {
	p := a.pal
	h := topBar(c)
	ui.Row(c.Key("mobile-top")).Absolute().Top(0).Left(0).Right(0).Height(h).
		PaddingX(10).Gap(6).AlignItems(ui.Center).
		Background(p.bg.Alpha(0.92)).Children(func() {
		if iconButton(c.Key("mobile-menu"), iconQueue, 18, p.text, T("Menu")).Clicked() {
			a.drawerOpen = !a.drawerOpen
		}
		if len(a.history) > 0 {
			if iconButton(c.Key("mobile-back"), iconBack, 18, p.text, T("Back")).Clicked() {
				a.back()
			}
		}
		title := a.src.Info().Name
		if a.route.page == pagePlugins {
			title = T("Plugins")
		} else if a.route.page == pageSearch {
			title = T("Search")
		} else if a.route.page == pageLiked {
			title = T("Liked Songs")
		}
		ui.Text(c, title).FontSize(16).FontWeight(600).TextColor(p.text).SingleLine().Grow(1).Shrink(1).MinWidth(0)
		if a.can("search") {
			if iconButton(c.Key("mobile-search-btn"), iconSearch, 18, p.muted, T("Search")).Clicked() {
				a.open(route{page: pageSearch, query: a.query})
			}
		}
	})
}

// mobileMiniPlayer floats above the bottom tab bar whenever a track is loaded,
// showing cover art, title/artist, play/pause and next.
func (a *app) mobileMiniPlayer(c *ui.Context) {
	tr := a.pl.Current()
	if tr == nil {
		return
	}
	p := a.pal
	card := ui.Row(c.Key("mobile-mini-player")).
		Absolute().Left(10).Right(10).Bottom(mobileBottomBarHeight+8).
		Height(mobileMiniPlayerHeight).PaddingX(10).Gap(10).AlignItems(ui.Center).
		Radius(14).Background(p.sidebar).Border(1, p.hairline).
		Shadow(0, 6, 18, -4, ui.RGBA(0, 0, 0, 0.25))
	card.Children(func() {
		openBtn := ui.ButtonBase(c.Key("open-np")).Grow(1).Shrink(1).MinWidth(0).
			Gap(10).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(T("Now Playing"))
		openBtn.Children(func() {
			a.cover(c, tr.Album.ImageURL, 120, 40, 8)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, tr.Name).FontSize(13.5).FontWeight(600).TextColor(p.text).SingleLine()
				a.artistLinks(c, tr, p.muted, p.text).FontSize(12).SingleLine()
			})
		})
		if openBtn.Clicked() {
			a.nowPlaying = true
		}

		playIcon := iconPlay
		playLabel := T("Play")
		if a.pl.Playing() {
			playIcon = iconPause
			playLabel = T("Pause")
		}
		if iconButton(c.Key("mobile-play"), playIcon, 20, p.text, playLabel).Clicked() {
			a.pl.TogglePlay()
		}
		if iconButton(c.Key("mobile-next"), iconNext, 18, p.muted, T("Next")).Clicked() {
			a.pl.Next()
		}
	})
}

// mobileBottomBar is the primary tab bar at the bottom of phone screens.
func (a *app) mobileBottomBar(c *ui.Context) {
	p := a.pal
	ui.Row(c.Key("mobile-bottom")).Absolute().Left(0).Right(0).Bottom(0).
		Height(mobileBottomBarHeight).PaddingX(6).AlignItems(ui.Center).Justify(ui.SpaceAround).
		Background(p.bg.Alpha(0.96)).Children(func() {
		a.mobileTab(c, "tab-home", iconHome, T("Home"), a.route.page == pageHome && !a.nowPlaying, func() {
			a.open(route{page: pageHome})
		})
		if a.can("liked") {
			a.mobileTab(c, "tab-liked", iconHeart, T("Liked"), a.route.page == pageLiked && !a.nowPlaying, func() {
				a.open(route{page: pageLiked})
			})
		} else {
			a.mobileTab(c, "tab-library", iconQueue, T("Library"), a.drawerOpen, func() {
				a.drawerOpen = true
			})
		}
		if a.can("search") {
			a.mobileTab(c, "tab-search", iconSearch, T("Search"), a.route.page == pageSearch && !a.nowPlaying, func() {
				a.open(route{page: pageSearch, query: a.query})
			})
		}
		a.mobileTab(c, "tab-plugins", iconPlug, T("Plugins"), a.route.page == pagePlugins && !a.nowPlaying, func() {
			a.open(route{page: pagePlugins})
		})
	})
}

func (a *app) mobileTab(c *ui.Context, key string, icon *ui.SVG, label string, active bool, onClick func()) {
	p := a.pal
	color := p.muted
	if active {
		color = p.accent
	}
	b := ui.ButtonBase(c.Key(key)).Grow(1).Height(mobileBottomBarHeight-8).
		Gap(3).AlignItems(ui.Center).Justify(ui.Center).FocusRing(false).Label(label)
	b.Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(2).Children(func() {
			ui.Icon(c, icon).Size(20, 20).TextColor(color)
			ui.Text(c, label).FontSize(10.5).FontWeight(500).TextColor(color).SingleLine()
		})
	})
	if b.Clicked() {
		onClick()
	}
}

// mobileDrawer slides the full sidebar over the screen so playlists, source
// switching, account, and settings remain reachable on phones.
func (a *app) mobileDrawer(c *ui.Context) {
	if !a.drawerOpen {
		return
	}
	p := a.pal
	w, _ := c.Size()
	dw := min(float32(280), max(float32(220), w*0.82))
	ui.Box(c.Key("mobile-drawer-overlay")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Children(func() {
		backdrop := ui.ButtonBase(c.Key("mobile-drawer-backdrop")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
			Background(ui.RGBA(0, 0, 0, 0.45)).FocusRing(false).Label(T("Close menu"))
		if backdrop.Clicked() {
			a.drawerOpen = false
		}
		ui.Column(c.Key("mobile-drawer-panel")).Absolute().Top(0).Bottom(0).Left(0).
			Width(dw).Background(p.sidebar).
			Shadow(6, 0, 24, 0, ui.RGBA(0, 0, 0, 0.35)).Children(func() {
			a.sidebar(c)
		})
	})
}

// mobileSettingsView renders Settings as a single-column phone screen with a
// top bar, search box, horizontal section pills, and scrollable rows.
func (a *app) mobileSettingsView(c *ui.Context, p palette, sections []settingsSection, current settingsSection, query string) {
	ui.Column(c).Fill().Background(p.bg).Children(func() {
		ui.Row(c.Key("mobile-settings-top")).Height(topBar(c)).PaddingX(12).Gap(8).
			AlignItems(ui.Center).Background(p.sidebar).Children(func() {
			if a.settingsWin != nil {
				if iconButton(c.Key("mobile-settings-close"), iconBack, 18, p.text, T("Back")).Clicked() {
					a.settingsWin.Close()
				}
			}
			ui.Text(c, T("Settings")).FontSize(17).FontWeight(700).TextColor(p.text).SingleLine().Grow(1)
		})

		ui.Box(c).Padding(10, 16, 4, 16).Children(func() {
			a.settingsSearch(c, p)
		})

		if query == "" {
			ui.ScrollHorizontal(c.Key("mobile-settings-tabs")).Height(42).Padding(0, 16, 6, 16).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					for _, sec := range sections {
						selected := sec.id == current.id
						bg := p.hover
						fg := p.muted
						if selected {
							bg = p.accent
							fg = white
						}
						b := ui.ButtonBase(c.Key("msec-"+sec.id)).Height(32).PaddingX(12).Gap(6).Radius(16).
							AlignItems(ui.Center).Background(bg).FocusRing(false).Label(sec.title)
						b.Children(func() {
							ui.Icon(c, sec.icon).Size(14, 14).TextColor(fg)
							ui.Text(c, sec.title).FontSize(13).FontWeight(500).TextColor(fg).SingleLine()
						})
						if b.Clicked() {
							a.settingsPage = sec.id
							a.settingsQuery = ""
						}
					}
				})
			})
		}

		ui.Scroll(c.Key("mscroll-"+current.id+"\x00"+query)).Grow(1).Padding(8, 16, 32, 16).Gap(8).Children(func() {
			if query == "" {
				a.settingsGroup(c, p, current, "", "")
				return
			}
			found := false
			for _, sec := range sections {
				if a.settingsFinds(sec, query) {
					found = true
					a.settingsGroup(c, p, sec, sec.title, query)
				}
			}
			if !found {
				ui.Text(c, T("No settings found")).FontSize(13.5).TextColor(p.muted).Margin(8, 4, 0, 4)
			}
		})
	})
}

// mobileNowPlayingBody renders Now Playing as a vertical full-screen phone
// player: top bar with mode switcher (Cover / Lyrics / Queue / Comments),
// main content area, and large touch-friendly playback controls at the bottom.
func (a *app) mobileNowPlayingBody(c *ui.Context, tr *music.Track, art *artwork, accent ui.Color, w, h float32) {
	pl := a.pl
	hasComments := a.trackLib(tr).can("comments")
	if a.mobileNpTab == 3 && !hasComments {
		a.mobileNpTab = 0
	}

	ui.Column(c).Fill().Padding(0, 20, 24, 20).Children(func() {
		// Top bar: close chevron + mode pills.
		ui.Row(c.Key("mobile-np-top")).Height(max(topBar(c), 48)).AlignItems(ui.Center).Gap(8).Children(func() {
			if iconButton(c.Key("mobile-np-close"), iconDown, 22, white.Alpha(0.8), T("Close")).Clicked() {
				a.nowPlaying = false
			}
			ui.Row(c).Grow(1).Justify(ui.Center).Gap(4).Children(func() {
				secondLabel := T("Lyrics")
				if tr.ShowID != "" {
					secondLabel = T("Show")
				}
				tabs := []struct {
					id    int
					label string
				}{
					{0, T("Cover")},
					{1, secondLabel},
					{2, T("Queue")},
				}
				if hasComments {
					tabs = append(tabs, struct {
						id    int
						label string
					}{3, T("Comments")})
				}
				for _, tab := range tabs {
					active := a.mobileNpTab == tab.id
					bg := ui.Transparent
					fg := white.Alpha(0.6)
					if active {
						bg = white.Alpha(0.16)
						fg = white
					}
					b := ui.ButtonBase(c.Key("mnp-tab-"+tab.label)).Height(30).PaddingX(12).Radius(15).
						AlignItems(ui.Center).Background(bg).FocusRing(false).Label(tab.label)
					b.Children(func() {
						ui.Text(c, tab.label).FontSize(12.5).FontWeight(600).TextColor(fg).SingleLine()
					})
					if b.Clicked() {
						a.mobileNpTab = tab.id
					}
				}
			})
			a.sleepTimerButton(c, accent)
		})

		// Main content area.
		ui.Column(c.Key("mobile-np-content")).Grow(1).MinHeight(0).Children(func() {
			switch a.mobileNpTab {
			case 1:
				if tr.ShowID != "" {
					a.showPane(c, tr)
				} else {
					a.lyricsPane(c, tr, h*0.55)
				}
			case 2:
				a.queuePane(c)
			case 3:
				a.commentsPane(c, tr)
			default:
				// Cover + track info.
				coverSize := min(w-56, max(float32(180), h*0.36))
				ui.Column(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Gap(22).Children(func() {
					coverBtn := ui.ButtonBase(c.Key("mobile-np-cover")).Size(coverSize, coverSize).FocusRing(false)
					coverBtn.Children(func() {
						a.npCover(c, tr, art, coverSize)
					})
					if coverBtn.Clicked() {
						a.mobileNpTab = 1
					}
					ui.Row(c).Width(coverSize).AlignItems(ui.Center).Gap(10).Children(func() {
						ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
							ui.Text(c, tr.Name).FontSize(20).FontWeight(700).TextColor(white).SingleLine()
							a.artistLinks(c, tr, white.Alpha(0.65), white, true).FontSize(14.5).SingleLine()
						})
						a.likeButton(c, tr, 22, white.Alpha(0.8))
					})
				})
			}
		})

		// Bottom controls: scrubber + timestamps + transport buttons.
		ui.Column(c.Key("mobile-np-controls")).Gap(6).Padding(8, 0, 0, 0).Children(func() {
			a.scrubber(c, &a.npScrub, white.Alpha(0.22), white, 24, accent)
			ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, clock(pl.Position())).FontSize(11.5).FontFeatures("tnum").TextColor(white.Alpha(0.55))
				ui.Text(c, clock(pl.Duration())).FontSize(11.5).FontFeatures("tnum").TextColor(white.Alpha(0.55))
			})
			ui.Row(c).Margin(8, 0, 0, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				shufColor := white.Alpha(0.55)
				if pl.Shuffle() {
					shufColor = accent
				}
				if iconButton(c.Key("mobile-np-shuffle"), iconShuffle, 20, shufColor, T("Shuffle")).Clicked() {
					pl.ToggleShuffle()
				}
				if iconButton(c.Key("mobile-np-prev"), iconPrev, 28, white, T("Previous")).Clicked() {
					pl.Prev()
				}
				playIcon := iconPlay
				playLabel := T("Play")
				if pl.Playing() {
					playIcon = iconPause
					playLabel = T("Pause")
				}
				playBtn := ui.ButtonBase(c.Key("mobile-np-play")).Size(58, 58).Radius(29).
					Center().Background(white).FocusRing(false).Label(playLabel)
				playBtn.Children(func() {
					ui.Icon(c, playIcon).Size(24, 24).TextColor(ui.RGB(18, 18, 22))
				})
				if playBtn.Clicked() {
					pl.TogglePlay()
				}
				if iconButton(c.Key("mobile-np-next"), iconNext, 28, white, T("Next")).Clicked() {
					pl.Next()
				}
				repIcon := iconRepeat
				repColor := white.Alpha(0.55)
				if pl.Repeat() == player.RepeatOne {
					repIcon = iconRepeat1
					repColor = accent
				} else if pl.Repeat() == player.RepeatAll {
					repColor = accent
				}
				if iconButton(c.Key("mobile-np-repeat"), repIcon, 20, repColor, T("Repeat")).Clicked() {
					pl.CycleRepeat()
				}
			})
		})
	})
}

// setSleepTimer schedules playback to pause after d, or cancels the timer when
// d <= 0.
func (a *app) setSleepTimer(d time.Duration) {
	if a.sleepTimer != nil {
		a.sleepTimer.Stop()
		a.sleepTimer = nil
	}
	if d <= 0 {
		a.sleepUntil = time.Time{}
		return
	}
	until := time.Now().Add(d)
	a.sleepUntil = until
	a.sleepTimer = time.AfterFunc(d, func() {
		a.post(func() {
			if !a.sleepUntil.Equal(until) {
				return
			}
			a.sleepUntil = time.Time{}
			a.sleepTimer = nil
			if a.pl.Playing() {
				a.pl.TogglePlay()
			}
			a.toast = T("Sleep timer stopped playback")
		})
	})
}

// sleepRemaining returns the remaining duration of the active sleep timer, or
// 0 when none is set.
func (a *app) sleepRemaining() time.Duration {
	if a.sleepUntil.IsZero() {
		return 0
	}
	rem := time.Until(a.sleepUntil)
	if rem < 0 {
		return 0
	}
	return rem
}

func (a *app) sleepTimerButton(c *ui.Context, accent ui.Color) {
	rem := a.sleepRemaining()
	var btn ui.Element
	if rem > 0 {
		mins := max(1, int((rem+time.Minute-1)/time.Minute))
		btn = ui.ButtonBase(c.Key("sleep-timer")).Height(28).PaddingX(8).Radius(14).
			AlignItems(ui.Center).Background(accent.Alpha(0.28)).FocusRing(false).Label(T("Sleep Timer"))
		btn.Children(func() {
			ui.Text(c, fmt.Sprintf("%dm", mins)).FontSize(11.5).FontWeight(700).TextColor(white).SingleLine()
		})
	} else {
		btn = iconButton(c.Key("sleep-timer"), iconMore, 20, white.Alpha(0.75), T("Sleep Timer"))
	}
	btn.Menu(func(m *ui.Menu) {
		if rem > 0 {
			if m.Item(T("Turn Off Timer")).Chosen() {
				a.setSleepTimer(0)
				a.toast = T("Sleep timer turned off")
			}
			m.Separator()
		}
		for _, mins := range []int{15, 30, 45, 60} {
			d := time.Duration(mins) * time.Minute
			if m.Item(Tf("Stop in %d minutes", mins)).Chosen() {
				a.setSleepTimer(d)
				a.toast = Tf("Playback will stop in %d minutes", mins)
			}
		}
	})
}


