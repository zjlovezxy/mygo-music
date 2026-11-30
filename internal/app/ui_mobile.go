package app

import (
	"runtime"

	"github.com/egoist/mygo/ui"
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
