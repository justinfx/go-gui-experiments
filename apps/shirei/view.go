package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"

	"gguix/core"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// frame is the root view, re-run for every requested frame.
func (a *App) frame() {
	a.tick()
	ModAttrs(UseSurface(SurfaceCanvas))
	Container(Attrs(Viewport), func() {
		a.shortcuts()
		a.menuBar()
		a.toolbar()
		Element(Attrs(Expand, FixHeight(1), BackgroundVec(CurrentColorScheme.Table.Separator)))
		a.mainArea()
		Element(Attrs(Expand, FixHeight(1), BackgroundVec(CurrentColorScheme.Table.Separator)))
		a.statusBar()
	})
	a.dialogs()
	a.afterFrame()
	if a.benchStart != nil {
		f := a.benchStart
		a.benchStart = nil
		f()
	}
}

func (a *App) shortcuts() {
	c := ActiveCombo()
	if c.Key == 0 {
		return
	}
	pm := PrimaryMod()
	switch c {
	case Combo(KeyE, pm):
		a.beginExport()
	case Combo(KeyO, pm):
		if a.form.has && canImport {
			a.importOpen = true
		}
	case Combo(KeyC, pm|ModShift):
		a.copyRow()
	case Combo(Key1, pm):
		a.setView(core.ViewTable)
	case Combo(Key2, pm):
		a.setView(core.ViewCards)
	case Combo(KeyR, pm):
		a.reload()
	case Combo(KeyF, pm):
		if a.searchID != nil {
			FocusImmediateOn(a.searchID)
		}
	case Combo(KeyI, pm):
		a.showHost = true
	case Combo(KeyQ, pm):
		a.quit()
	}
}

func (a *App) menuBar() {
	Container(Attrs(Row, Expand, CrossMid, Gap(2), Pad2(2, 6)), func() {
		CtrlMenuButton(NoIcon, "GGUIX", func() {
			if MenuItem(NoIcon, "About GGUIX") {
				a.showAbout = true
			}
			// gguix:target desktop
			if !isWeb {
				MenuSeparator()
				if MenuItem(NoIcon, "Quit    "+modName()+"Q") {
					a.quit()
				}
			}
			// gguix:end
		})
		CtrlMenuButton(NoIcon, "File", func() {
			if MenuItemExt("Export CSV…    "+modName()+"E", ButtonAttrs{Disabled: a.exporting}) {
				a.beginExport()
			}
			if MenuItemExt("Import Notes…    "+modName()+"O", ButtonAttrs{Disabled: !a.form.has || !canImport}) {
				a.importOpen = true
			}
			if MenuItemExt("Reveal Last Export", ButtonAttrs{Disabled: a.lastExport == "" || !a.host.Available()}) {
				a.revealLastExport()
			}
		})
		CtrlMenuButton(NoIcon, "Edit", func() {
			if MenuItemExt("Copy Row    "+modName()+"⇧C", ButtonAttrs{Disabled: !a.form.has}) {
				a.copyRow()
			}
		})
		CtrlMenuButton(NoIcon, "View", func() {
			if MenuItem(NoIcon, radio(!a.cardsView())+"Table    "+modName()+"1") {
				a.setView(core.ViewTable)
			}
			if MenuItem(NoIcon, radio(a.cardsView())+"Cards    "+modName()+"2") {
				a.setView(core.ViewCards)
			}
			MenuSeparator()
			for _, t := range themes {
				if MenuItem(NoIcon, radio(a.prefs.Theme == t.v)+"Theme: "+t.label) {
					a.setTheme(t.v)
				}
			}
			MenuSeparator()
			if MenuItem(NoIcon, "Reload    "+modName()+"R") {
				a.reload()
			}
			if MenuItem(NoIcon, "Focus Search    "+modName()+"F") {
				a.pendingFocus = a.searchID
			}
		})
		CtrlMenuButton(NoIcon, "Help", func() {
			if MenuItem(NoIcon, "Host Info…    "+modName()+"I") {
				a.showHost = true
			}
		})
	})
}

func radio(on bool) string {
	if on {
		return "● "
	}
	return "○ "
}

func modName() string {
	if PrimaryMod() == ModCmd {
		return "⌘"
	}
	return "Ctrl+"
}

var themes = []struct{ v, label string }{
	{core.ThemeSystem, "System"}, {core.ThemeLight, "Light"}, {core.ThemeDark, "Dark"},
}

func themeLabel(v string) string {
	for _, t := range themes {
		if t.v == v {
			return t.label
		}
	}
	return "System"
}

func (a *App) toolbar() {
	Container(Attrs(Row, Expand, CrossMid, Gap(8), Pad2(6, 8)), func() {
		Container(Attrs(FixWidth(280)), func() {
			at := inputAttrs()
			at.Placeholder = "Search name or SKU"
			NextAccessName("search")
			TextInputExt(&a.search, at)
			a.searchID = GetLastId()
		})
		n := 0
		for _, on := range a.catChecks {
			if on {
				n++
			}
		}
		label := "Categories"
		if n > 0 {
			label = fmt.Sprintf("Categories (%d)", n)
		}
		catBtn := Container(Attrs(), func() {
			NextAccessName("categories")
			if Button(NoIcon, label) {
				a.catOpen = !a.catOpen
			}
		})
		if a.catOpen {
			PopupPanel(&a.catOpen, catBtn, Attrs(Pad(10), Gap(6)), func() {
				changed := false
				for i, c := range core.AllCategories {
					before := a.catChecks[i]
					CheckBox(&a.catChecks[i], c.String())
					if a.catChecks[i] != before {
						changed = true
					}
				}
				if Button(NoIcon, "Clear") {
					a.catChecks = [8]bool{}
					changed = true
				}
				if changed {
					a.applyQuery()
				}
			})
		}
		statusLabel := "All statuses"
		if a.prefs.Status != nil {
			statusLabel = a.prefs.Status.String()
		}
		NextAccessName("status-filter")
		MenuButton(NoIcon, statusLabel, func() {
			if MenuItem(NoIcon, "All statuses") {
				a.prefs.Status = nil
				a.applyQuery()
			}
			for _, s := range core.AllStatuses {
				if MenuItem(NoIcon, s.String()) {
					a.prefs.Status = core.StatusPtr(s)
					a.applyQuery()
				}
			}
		})
		Container(Attrs(FixWidth(90)), func() {
			at := inputAttrs()
			at.Placeholder = "Go to row"
			NextAccessName("goto")
			TextInputExt(&a.goRowText, at)
			if IdHasFocusWithin(GetLastId()) && GetFrameInput().Key == KeyEnter {
				a.goToText()
			}
		})
		NextAccessName("goto-btn")
		if Button(NoIcon, "Go") {
			a.goToText()
		}
		view := a.prefs.View
		NextAccessName("view-switch")
		if SegmentedControl(&view, func() {
			SegmentedCell("Table", core.ViewTable)
			SegmentedCell("Cards", core.ViewCards)
		}) {
			a.setView(view)
		}
		Filler(1)
		NextButtonDisabled(a.exporting)
		NextAccessName("export-btn")
		if Button(NoIcon, "Export CSV") {
			a.beginExport()
		}
		NextAccessName("theme")
		MenuButton(NoIcon, themeLabel(a.prefs.Theme), func() {
			for _, t := range themes {
				if MenuItem(NoIcon, t.label) {
					a.setTheme(t.v)
				}
			}
		})
	})
}

func (a *App) mainArea() {
	Container(Attrs(Row, Grow(1), Expand, Clip), func() {
		w := GetResolvedWidth()
		leftAttrs := Attrs(Grow(65), Expand, Extrinsic, Clip)
		rightAttrs := Attrs(Grow(35), Expand, Extrinsic, Clip)
		if w > 0 {
			split := a.split
			if split <= 0 {
				split = 0.65
			}
			leftAttrs = Attrs(FixWidth(w*split-3), Expand, Extrinsic, Clip)
			rightAttrs = Attrs(Grow(1), Expand, Extrinsic, Clip)
		}
		Container(leftAttrs, func() {
			if a.cardsView() {
				a.cardsList()
			} else {
				a.table()
			}
		})
		// draggable divider (hand-built: Shirei has no split container)
		Container(Attrs(FixWidth(6), Expand, BackgroundVec(CurrentColorScheme.Table.Separator)), func() {
			if IsHovered() {
				ModAttrs(BackgroundVec(CurrentColorScheme.FocusRing))
			}
			PressAction()
			if IsActive() && w > 0 {
				s := a.split
				if s <= 0 {
					s = 0.65
				}
				s += GetFrameInput().Motion[0] / w
				a.split = max(0.3, min(0.85, s))
			}
		})
		Container(rightAttrs, func() {
			ModAttrs(UseSurface(SurfacePanel))
			a.detailForm()
		})
	})
}

func (a *App) statusBar() {
	Container(Attrs(Row, Expand, CrossMid, Gap(10), Pad2(4, 10)), func() {
		t := a.total()
		var b strings.Builder
		if t < 0 {
			b.WriteString("Loading…")
		} else {
			b.WriteString(core.FormatCount(t) + " items")
			if t > 0 {
				fmt.Fprintf(&b, " · rows %d-%d", a.visFirst+1, min(a.visLast, t-1)+1)
			}
		}
		st := a.pager.Stats()
		fmt.Fprintf(&b, " · last fetch %d ms · %d pages cached", st.LastFetch.Milliseconds(), st.CachedPages)
		valueLabel("status-count", b.String())
		if a.transient != "" {
			valueLabel("transient", a.transient)
		}
		Filler(1)
		if a.exporting {
			frac := float32(0)
			if a.exportTotal > 0 {
				frac = float32(a.exportDone) / float32(a.exportTotal)
			}
			ProgressBarExt(frac, ProgressBarAttrs{Width: 200})
			Container(Attrs(FixWidth(40), CrossAlign(AlignEnd)), func() { Label(fmt.Sprintf("%d%%", int(frac*100))) })
			NextAccessName("export-cancel")
			if Button(NoIcon, "Cancel") {
				a.cancelExport()
			}
		}
		valueLabel("identity", a.host.Identity())
		NextAccessName("host-btn")
		if Button(NoIcon, "Host") {
			a.showHost = true
		}
	})
}

func (a *App) dialogs() {
	if a.confirm != nil {
		c := a.confirm
		Modal(360, func() { a.confirm = nil }, func() {
			Container(Attrs(Pad(16), Gap(14), Expand), func() {
				valueLabel("confirm-text", c.text)
				Container(Attrs(Row, Gap(8)), func() {
					Filler(1)
					NextButtonType(ButtonDestructive)
					NextAccessName("confirm-discard")
					if Button(NoIcon, "Discard") {
						a.confirm = nil
						c.discard()
					}
					NextAccessName("confirm-cancel")
					if Button(NoIcon, "Cancel") {
						a.confirm = nil
					}
				})
			})
		})
	}
	if a.showAbout {
		Modal(320, func() { a.showAbout = false }, func() {
			Container(Attrs(Pad(16), Gap(6), Expand), func() {
				Label(appTitle, FontWeight(WeightBold))
				Label("Shirei " + shireiVersion)
				Label(runtime.Version())
				Label("BuildMarker " + BuildMarker)
				Container(Attrs(Row), func() {
					Filler(1)
					if Button(NoIcon, "OK") {
						a.showAbout = false
					}
				})
			})
		})
	}
	if a.showHost {
		a.hostDialog()
	}
	if a.errorText != "" {
		Modal(380, func() { a.errorText = "" }, func() {
			Container(Attrs(Pad(16), Gap(12), Expand), func() {
				Label("Error", FontWeight(WeightBold))
				valueLabel("error-text", a.errorText, TextColorVec(CurrentColorScheme.List.Error))
				Container(Attrs(Row), func() {
					Filler(1)
					if Button(NoIcon, "OK") {
						a.errorText = ""
					}
				})
			})
		})
	}
	a.platformDialogs()
}

func (a *App) hostDialog() {
	h := a.host
	Modal(560, func() { a.showHost = false }, func() {
		Container(Attrs(Pad(16), Gap(6), Expand), func() {
			Label("Host Info", FontWeight(WeightBold))
			for _, r := range h.Rows() {
				Container(Attrs(Row, Gap(10), Expand), func() {
					Container(Attrs(FixWidth(130)), func() { Label(r.Label, TextColorVec(CurrentColorScheme.List.Muted)) })
					valueLabel("host-"+strings.ToLower(strings.ReplaceAll(r.Label, " ", "-")), r.Value)
				})
			}
			for _, n := range h.Notes {
				Label(n, TextColorVec(CurrentColorScheme.List.Muted))
			}
			Container(Attrs(Row, Gap(8), CrossMid), func() {
				avail := h.Available()
				NextButtonDisabled(!avail)
				if Button(NoIcon, "Reveal Config Folder") {
					a.reveal(h.ConfigDir)
				}
				NextButtonDisabled(!avail || a.lastExport == "")
				if Button(NoIcon, "Reveal Last Export") {
					a.revealLastExport()
				}
				if !avail {
					Label(hostActionsNote, TextColorVec(CurrentColorScheme.List.Muted))
				}
				Filler(1)
				NextAccessName("host-close")
				if Button(NoIcon, "Close") {
					a.showHost = false
				}
			})
		})
	})
}

func (a *App) revealLastExport() {
	if a.lastExport != "" && a.host.Available() {
		a.reveal(a.lastExport)
	}
}

func (a *App) afterFrame() {
	if a.pendingFocus != nil {
		FocusImmediateOn(a.pendingFocus)
		a.pendingFocus = nil
	}
	a.recordWindowSize()
}

var _ = strconv.Itoa
