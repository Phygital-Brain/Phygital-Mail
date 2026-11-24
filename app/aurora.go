package app

import (
	"slices"
	"strconv"
	"strings"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/icons"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// The Aurora frame (design/SPEC.md): a backdrop of two glows, a floating icon
// rail, and a main area whose top bar is 76 high.
// backdrop paints the window's soft light: two radial glows over the base
// colour (the root's own), under the window's glass tint. mygo has no blur, so
// the glows are plain radial gradients that fade out by themselves. They sit
// over the glass at 45%, as the window shows them in the design.
func (a *App) backdrop(c *ui.Context) {
	t := theme.Of(c)
	glow := func(col ui.Color, w, h float32, at ui.Point, radius float32) ui.Element {
		return ui.Box(c).Absolute().ZIndex(-2).Size(w, h).PassThrough().RadialGradient(ui.RadialGradient{
			Stops:  []ui.GradientStop{{Color: col.Alpha(0.45), At: 0}, {Color: col.Alpha(0), At: 1}},
			Center: at, Radius: radius,
		})
	}
	ui.Box(c).Absolute().ZIndex(-3).Left(0).Right(0).Top(0).Bottom(0).Background(t.WindowGlass).PassThrough()
	glow(t.GlowA, 900, 600, ui.Point{X: 0, Y: 1}, 540).Left(0).Bottom(0)
	glow(t.GlowB, 800, 500, ui.Point{X: 1, Y: 0}, 480).Right(0).Top(0)
}

// roleRoute is a rail folder button's view (Sent, Drafts, Junk, Trash): that
// folder of the account in view, else of the first account that has one
// (there is no all-accounts view of these).
func (a *App) roleRoute(role string) (Route, bool) {
	p := a.mail
	pick := func(acc int64) (Route, bool) {
		for _, f := range p.folders[acc] {
			if f.Role == role {
				return Route{Page: PageMail, View: core.View{FolderID: f.ID}}, true
			}
		}
		return Route{}, false
	}
	if r, ok := pick(p.scopeAccount()); ok {
		return r, true
	}
	for _, acc := range a.accounts {
		if r, ok := pick(acc.ID); ok {
			return r, true
		}
	}
	return Route{}, false
}

// railFolders are the folder roles with a rail button, after Mail.
var railFolders = []string{"sent", "drafts"}

// railBin are the folder roles with a rail button after Starred.
var railBin = []string{"junk", "trash"}

// railSection is which rail button the route lights: mail, a rail folder's
// role, starred, contacts, assistant or settings.
func (a *App) railSection() string {
	switch a.route.Page {
	case PageContacts:
		return "contacts"
	case PageAssistant:
		return "assistant"
	case PageSettings:
		return "settings"
	case PageKit:
		return "kit"
	case PageMail:
		v := a.route.View
		if v.Unified == "starred" || strings.HasPrefix(v.Unified, "starred:") {
			return "starred"
		}
		if f, ok := a.mail.folder(v.FolderID); ok && (slices.Contains(railFolders, f.Role) || slices.Contains(railBin, f.Role)) {
			return f.Role
		}
		return "mail"
	}
	return ""
}

// railLogo and railLogoDots are the brand mark
// (brand/phygital-mail-logo-white.svg) cut close to its shape, so it fills
// the rail's 30 points as the design draws it. An icon takes one colour, so
// the envelope (text colour) and its two dots (accent blue) are two layers.
// The app's logo.svg sits small in a 512 square, which made it look like a
// page button.
const railLogoBox = `<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="7 7 50 50">`

var (
	railLogo = ui.MustParseSVG([]byte(railLogoBox +
		`<path d="M12 30 L32 14 L52 30 V48 H12 Z M12 30 L32 42 L52 30" stroke="currentColor" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	railLogoDots = ui.MustParseSVG([]byte(railLogoBox +
		`<circle cx="12" cy="30" r="3.6" fill="currentColor"/><circle cx="52" cy="30" r="3.6" fill="currentColor"/></svg>`))
)

// rail is the floating icon rail: the logo (Mail), the pages, then Settings
// and Settings.
func (a *App) rail(c *ui.Context) {
	t := theme.Of(c)
	bar := c.TitleBar()
	top := float32(theme.RailTop)
	if bar.Height > 0 { // the window's own buttons sit in the rail's top
		top = max(top, bar.Height-theme.RailMargin+c.Theme().Space(1.5))
	}
	on := a.railSection()
	opts := func(section string) kit.TileOpts {
		return kit.TileOpts{Size: theme.TileSize, Radius: theme.TileRadius, Icon: theme.TileIcon, Active: on == section}
	}
	btn := func(section, icon, label string, click func()) {
		if !core.RailShown(a.settings, section) {
			return
		}
		kit.TileButton(c, icon, label, opts(section)).OnClick(click)
	}
	ui.Column(c).Width(theme.RailWidth).Shrink(0).AlignItems(ui.Center).Margin(theme.RailMargin, 0, theme.RailMargin, theme.RailMargin).
		Padding(top, 0, theme.RailBottom, 0).Radius(theme.RailRadius).Background(t.Rail).Gap(theme.RailGap).DragWindow().Children(func() {
		if splitChrome() { // Windows and Linux have the app menu (About, updates, quit) under the mark
			a.brandButton(c, true)
		} else {
			// The brand mark is the Mail button (the owner's choice): one
			// envelope at the top, not a logo above a second mail icon.
			mail := opts("mail")
			mail.Content = func() {
				ui.Box(c).Size(theme.RailLogo, theme.RailLogo).Shrink(0).Role(ui.RoleNone).Children(func() {
					ui.Icon(c, railLogo).Size(theme.RailLogo, theme.RailLogo).Role(ui.RoleNone)
					ui.Icon(c, railLogoDots).Absolute().Left(0).Top(0).Size(theme.RailLogo, theme.RailLogo).TextColor(t.Accent).Role(ui.RoleNone)
				})
			}
			kit.TileButton(c, "", i18n.T("shell.nav.mail"), mail).Margin(0, 0, c.Theme().Space(3), 0).OnClick(func() {
				a.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}})
			})
		}
		if splitChrome() {
			btn("mail", "mail", i18n.T("shell.nav.mail"), func() {
				a.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}})
			})
		}
		folder := func(role string) {
			if !core.RailShown(a.settings, role) {
				return
			}
			r, ok := a.roleRoute(role)
			if !ok { // no account has this folder: a button that does nothing only confuses
				return
			}
			kit.TileButton(c, folderIcons[role], i18n.T("mail.folder."+role), opts(role)).OnClick(func() { a.navigate(r) })
		}
		for _, role := range railFolders {
			folder(role)
		}
		btn("starred", "star", i18n.T("mail.unified.starred"), func() {
			a.navigate(Route{Page: PageMail, View: core.View{Unified: "starred"}})
		})
		for _, role := range railBin {
			folder(role)
		}
		btn("contacts", "contacts", i18n.T("shell.nav.contacts"), func() { a.navigate(Route{Page: PageContacts}) })
		btn("assistant", "sparkles", i18n.T("shell.nav.assistant"), func() { a.navigate(Route{Page: PageAssistant}) })
		ui.Spacer(c)
		if a.dev {
			btn("kit", "component", "Kit", func() { a.navigate(Route{Page: PageKit}) })
		}
		// The theme is chosen in Settings › General › Appearance (the owner's choice): no switch on the rail.
		btn("settings", "sliders-horizontal", i18n.T("shell.nav.settings"), func() { a.navigate(Route{Page: PageSettings}) })
	})
}

// mailBody is the Mail page's content: one column on the window, its own top
// bar and the list or the open mail under it. The page's dialogs and toasts
// hang off it.
func (a *App) mailBody(c *ui.Context) {
	panel := ui.Column(c).Grow(1).MinWidth(0)
	kit.ToastAnchor(c, panel)
	panel.Children(func() { a.mail.Content(c) })
}

func (a *App) accountDot(acc core.Account) ui.Color {
	for i, x := range a.accounts {
		if x.ID == acc.ID {
			return theme.AccountDot(i)
		}
	}
	return theme.AccountDot(0)
}

// scopeAccount is the account the folder menu lists folders of: the one the
// view belongs to, else the last one picked, else the first mail account.
func (p *mailPage) scopeAccount() int64 {
	a := p.a
	v := a.route.View
	known := func(id int64) bool { _, ok := a.accountByID(id); return ok }
	if f, ok := p.folder(v.FolderID); ok && known(f.AccountID) {
		return f.AccountID
	}
	if v.AccountID != 0 && known(v.AccountID) {
		return v.AccountID
	}
	if p.menuAcc != 0 && known(p.menuAcc) {
		return p.menuAcc
	}
	for _, acc := range a.accounts {
		if !isArchive(acc) {
			return acc.ID
		}
	}
	if len(a.accounts) > 0 {
		return a.accounts[0].ID
	}
	return 0
}

// groupLabel heads a group of the folder menu: small, spaced capitals.
// A group that can make one (a view, a label) has a + in its row, named add.
func groupLabel(c *ui.Context, text, extra string, add string, onAdd func()) {
	t, th := theme.Of(c), c.Theme()
	ui.Row(c).Padding(th.Space(2.5), th.Space(1.5), th.Space(1), th.Space(3)).Gap(th.Space(1.5)).AlignItems(ui.Center).Children(func() {
		kit.Text(c, strings.ToUpper(text), theme.TextGroup).FontWeight(theme.Semibold).LetterSpacing(theme.GroupTracking).TextColor(t.Faint).SingleLine().Shrink(0)
		if extra != "" {
			kit.Text(c, extra, theme.TextGroup).TextColor(t.Faint).SingleLine().Shrink(1)
		}
		if onAdd != nil {
			ui.Spacer(c)
			kit.IconButton(c, "plus", add, kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeXs}).OnClick(onAdd)
		}
	})
}

// menuRow is an item of the folder menu: lead, name, count.
func (p *mailPage) menuRow(c *ui.Context, v core.View, label string, count int, lead func(on bool)) ui.Element {
	t := theme.Of(c)
	on := p.viewShown(v)
	item := kit.SidebarItem(c, kit.SidebarItemOpts{Selected: on, Covered: p.viewEdit != nil,
		OnClick: func() { p.a.navigate(Route{Page: PageMail, View: v}) }}).Label(label)
	item.Children(func() {
		lead(on)
		ui.Text(c, label).SingleLine().Grow(1).Shrink(1).Role(ui.RoleNone).FontSize(theme.TextControl)
		if count > 0 {
			kit.Text(c, strconv.Itoa(count), theme.TextCount).TextColor(t.Faint)
		}
	})
	return item
}

// foldersMenu is the folder and account menu under the title: the accounts and
// their inboxes, the folders of the account in view with Starred, Outbox and
// Scheduled, the saved views and the labels. Everything the old sidebar held.
func (p *mailPage) foldersMenu(c *ui.Context) {
	a, t, th := p.a, theme.Of(c), c.Theme()
	_, winH := c.Size()
	maxH := max(th.Space(60), winH-theme.TopBar-th.Space(10))
	scope := p.scopeAccount()
	ui.Column(c).Width(theme.MenuWidth - th.Space(4)).MaxHeight(maxH).Children(func() {
		ui.Scroll(c).Shrink(1).Margin(0, -th.Space(2), 0, 0).Children(func() {
			ui.Column(c).Padding(0, th.Space(2), 0, 0).Gap(th.Space(0.5)).Children(func() {
				groupLabel(c, i18n.T("settings.accounts"), "", "", nil)
				dot := func(col ui.Color) func(bool) {
					return func(bool) { kit.Dot(c, theme.MenuDot, col).Margin(0, th.Space(0.75), 0, th.Space(0.75)) }
				}
				p.menuRow(c, core.View{Unified: "inbox"}, i18n.T("mail.unified.inbox"), p.inboxUnread(), dot(t.Accent)).
					ContextMenu(func(m *ui.Menu) {
						if m.Item(i18n.T("mail.mark_all_read")).Disabled(p.inboxUnread() == 0).Chosen() {
							p.markViewAsRead(core.View{Unified: "inbox"})
						}
					})
				for _, acc := range a.accounts {
					if isArchive(acc) {
						continue
					}
					f, ok := p.inboxFolder(acc.ID)
					if !ok {
						continue
					}
					v := core.View{FolderID: f.ID}
					item := p.menuRow(c, v, accountName(acc), f.Unread, dot(a.accountDot(acc)))
					item.ContextMenu(func(m *ui.Menu) {
						if m.Item(i18n.T("mail.mark_all_read")).Disabled(f.Unread == 0).Chosen() {
							p.markViewAsRead(v)
						}
						m.Separator()
						p.accountItems(m, acc, f.ID)
					})
				}

				extra := ""
				if len(a.accounts) > 1 {
					if acc, ok := a.accountByID(scope); ok {
						extra = accountName(acc)
					}
				}
				groupLabel(c, i18n.T("mail.menu.folders"), extra, "", nil)
				lead := func(name string) func(bool) {
					return func(bool) {
						ui.Icon(c, icons.Get(name)).Size(theme.MenuIcon, theme.MenuIcon).Shrink(0).TextColor(t.Muted)
					}
				}
				p.menuRow(c, core.View{Unified: "starred"}, i18n.T("mail.unified.starred"), 0, lead("star")).
					ContextMenu(func(m *ui.Menu) {
						if m.Item(i18n.T("mail.mark_all_read")).Disabled(p.starredUnreadTotal == 0).Chosen() {
							p.markViewAsRead(core.View{Unified: "starred"})
						}
					})
				if n := len(p.outbox); n > 0 {
					p.menuRow(c, core.View{Unified: "outbox"}, i18n.T("mail.outbox"), n, lead("outbox"))
				}
				if n := len(p.scheduled); n > 0 {
					p.menuRow(c, core.View{Unified: "scheduled"}, i18n.T("mail.scheduled"), n, lead("time"))
				}
				if acc, ok := a.accountByID(scope); ok {
					hide := "" // the subtree of a folded folder
					for _, f := range sidebarFolders(acc.ID, p.folders[acc.ID]) {
						if f.Role == "inbox" && !isArchive(acc) {
							continue // the account's row above
						}
						if f.Role == "flagged" && len(a.accounts) < 2 {
							continue // the same mail as Starred
						}
						if f.Role == "drafts" {
							p.accountLabelsNav(c, acc.ID)
						}
						if hide != "" && strings.HasPrefix(f.key, hide) {
							continue
						}
						hide = ""
						open := boolAt(p.folderOpen, folderKey{acc.ID, f.key}, true)
						if f.kids && !*open {
							hide = f.key + "\x00"
						}
						p.folderRow(c, f, open)
					}
				}

				groupLabel(c, i18n.T("view.title"), "", i18n.T("view.new"), func() {
					p.menuOpen = false
					p.openViewEditor(newViewEditor(p))
				})
				for _, b := range p.views {
					p.viewRow(c.Key(b.ID), b)
				}
				groupLabel(c, i18n.T("mail.labels"), "", i18n.T("settings.labels.new"), func() {
					p.menuOpen = false
					p.labelsMenuNew()
				})
				p.labelRows(c)
				groupLabel(c, i18n.T("mail.other_folders"), "", "", nil)
				p.accountsFoot(c)
				p.syncRow(c)
			})
		})
	})
}

// accountsFoot is the end of the folder menu: the other accounts' folders as
// a click away (an account picks its folders), adding an account or an archive.
func (p *mailPage) accountsFoot(c *ui.Context) {
	a, th := p.a, c.Theme()
	for _, acc := range a.accounts {
		if acc.ID == p.scopeAccount() {
			continue
		}
		acc := acc
		name := accountName(acc)
		item := kit.SidebarItem(c, kit.SidebarItemOpts{Muted: true, OnClick: func() {
			p.menuAcc = acc.ID
			if f, ok := p.inboxFolder(acc.ID); ok {
				a.navigate(Route{Page: PageMail, View: core.View{FolderID: f.ID}})
			}
		}}).Label(name)
		item.Children(func() {
			kit.Dot(c, theme.MenuDot, a.accountDot(acc)).Margin(0, th.Space(0.75), 0, th.Space(0.75))
			ui.Text(c, name).SingleLine().Grow(1).Shrink(1).FontSize(theme.TextControl)
			ui.Icon(c, icons.Get("chevron-right")).Size(theme.IconXs, theme.IconXs).Shrink(0)
		})
		item.ContextMenu(func(m *ui.Menu) { p.accountItems(m, acc, 0) })
	}
	add := kit.SidebarItem(c, kit.SidebarItemOpts{Muted: true, OnClick: func() {
		p.menuOpen = false
		a.navigate(Route{Page: PageSettings})
		a.openAddAccount()
	}}).Label(i18n.T("mail.add_account"))
	add.Children(func() {
		ui.Icon(c, icons.Get("plus")).Size(theme.MenuIcon, theme.MenuIcon).Shrink(0)
		ui.Text(c, i18n.T("mail.add_account")).SingleLine().Grow(1).Shrink(1).FontSize(theme.TextControl)
	})
	arch := kit.SidebarItem(c, kit.SidebarItemOpts{Muted: true, OnClick: func() {
		p.menuOpen = false
		p.newArchive()
	}}).Label(i18n.T("mail.archive.new"))
	arch.Children(func() {
		ui.Icon(c, icons.Get("archive")).Size(theme.MenuIcon, theme.MenuIcon).Shrink(0)
		ui.Text(c, i18n.T("mail.archive.new")).SingleLine().Grow(1).Shrink(1).FontSize(theme.TextControl)
	})
}

// labelRows are the labels on some mail, a row each.
func (p *mailPage) labelRows(c *ui.Context) {
	a, t := p.a, theme.Of(c)
	for _, l := range a.labels {
		if l.Count == 0 {
			continue
		}
		v := core.View{LabelID: l.ID}
		item := p.menuRow(c, v, l.Name, l.Unread, func(bool) {
			ui.Icon(c, icons.Get("label-"+l.Icon)).Size(theme.MenuIcon, theme.MenuIcon).Shrink(0).TextColor(t.Label(l.Color).Text)
		})
		item.ContextMenu(func(m *ui.Menu) {
			if m.Item(i18n.T("mail.mark_all_read")).Disabled(l.Unread == 0).Chosen() {
				p.markViewAsRead(core.View{LabelID: l.ID})
			}
		})
	}
}

// syncRow is the folder menu's last row: sync every account now, and when the
// last sync finished.
func (p *mailPage) syncRow(c *ui.Context) {
	a, t := p.a, theme.Of(c)
	if len(a.syncHealths()) == 0 {
		return
	}
	item := kit.SidebarItem(c, kit.SidebarItemOpts{Muted: true, OnClick: func() { p.menuOpen = false; a.SyncAll() }}).Label(i18n.T("shell.sync.all"))
	item.Children(func() {
		ui.Icon(c, icons.Get("refresh-cw")).Size(theme.MenuIcon, theme.MenuIcon).Shrink(0)
		ui.Text(c, i18n.T("shell.sync.all")).SingleLine().Grow(1).Shrink(1).FontSize(theme.TextControl)
		if !a.syncedAt.IsZero() {
			kit.Text(c, a.syncedAgo(), theme.TextCount).TextColor(t.Faint).SingleLine().Shrink(1)
		}
	})
}
