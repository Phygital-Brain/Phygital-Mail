package app

import (
	"cmp"
	"strconv"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/icons"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// contactsBody is the Contacts page in the Aurora frame (design "contacts v2"):
// its own top bar (the title and count, the filter chips, the search field),
// then the list of contacts and the chosen one's card, on the window's glow.
func (a *App) contactsBody(c *ui.Context) {
	p := a.contacts()
	panel := ui.Column(c).Grow(1).MinWidth(0)
	kit.ToastAnchor(c, panel)
	panel.Children(func() { p.auroraView(c) })
}

func (p *contactsPage) auroraView(c *ui.Context) {
	a, th := p.a, c.Theme()
	if !p.unsubDlg && c.Shortcut(ui.Cmd, ui.KeyR) {
		p.syncAddressBooks()
	}
	p.topBar(c)
	// Both columns fill the height from the top: a row centres what it holds,
	// which pushed a long card up under the top bar.
	ui.Row(c).Grow(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Gap(th.Space(6)).
		Padding(0, theme.MainPadRight, th.Space(4), theme.MainPadLeft).Children(func() {
		ui.Column(c).Width(min(max(a.listWidth(), theme.ListMinWidth), theme.ListMaxWidth)).Shrink(0).MinHeight(0).FillHeight().Children(func() {
			p.auroraList(c)
		})
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).FillHeight().Children(func() { p.card(c) })
	})
	if p.unsubDlg {
		id, u := p.unsubID, p.unsub
		unsubscribeDialog(c, &p.unsubDlg, u, func() { p.sendUnsubscribe(id, u) })
	}
}

// topBar: Contacts and how many show, the filters as quiet chips (each with its
// count where it helps), then the search field and the address book sync.
func (p *contactsPage) topBar(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	p.a.mail.bar(c).Children(func() {
		ui.Text(c, i18n.T("shell.nav.contacts")).FontSize(theme.TextTitle).FontWeight(theme.Semibold).LetterSpacing(theme.TitleTracking).SingleLine().Shrink(0)
		if len(p.all) > 0 {
			kit.Text(c, i18n.Tf("contacts.count", len(p.shown())), theme.TextControl).TextColor(t.Faint).SingleLine().Shrink(0)
		}
		ui.Row(c).Gap(th.Space(0.5)).AlignItems(ui.Center).Shrink(1).MinWidth(0).Margin(0, 0, 0, th.Space(2)).Children(func() {
			for i, cat := range contactCats {
				n := 0
				if cat.key == "waiting" || cat.key == "subscriptions" {
					for _, ct := range p.all {
						if cat.in(p.a, ct) {
							n++
						}
					}
				}
				label := i18n.T("contacts.cat." + cat.key)
				on := p.cat == i
				b := kit.Pressable(c, kit.PressableOpts{Bare: true, OnClick: func() { p.cat = i }}).Label(label).
					Height(theme.FilterHeight).Padding(0, th.Space(2)).Gap(th.Space(1.5)).Radius(theme.ControlRadius).AlignItems(ui.Center).Shrink(0)
				if on {
					b.Background(t.Field)
				} else if b.Hovered() {
					b.Background(t.Hover)
				}
				b.Children(func() {
					col := t.Faint
					if on || b.Hovered() {
						col = t.Foreground
					}
					kit.Text(c, label, theme.TextDate).FontWeight(500).TextColor(col).SingleLine().Role(ui.RoleNone)
					if n > 0 {
						numCol := t.Faint
						if cat.key == "waiting" {
							numCol = t.Attention
						}
						kit.Text(c, strconv.Itoa(n), theme.TextDate).TextColor(numCol).SingleLine().Role(ui.RoleNone)
					}
				})
			}
		})
		ui.Spacer(c)
		box := ui.Row(c.Key("contacts-search")).Width(theme.SearchWidth).Height(theme.SearchHeight).Padding(0, theme.SearchPad).Gap(th.Space(2.5)).AlignItems(ui.Center).
			Radius(theme.ControlRadius).Shrink(1).MinWidth(theme.SearchMin).Background(t.Field).Role(ui.RoleGroup).Label(i18n.T("contacts.filter"))
		ring := ui.Transparent
		if box.FocusWithin() {
			ring = t.Accent.Alpha(0.4)
		}
		box.Shadow(0, 0, 0, theme.SearchRing, ring)
		box.Children(func() {
			ui.Icon(c, icons.Get("search")).Size(theme.SearchIcon, theme.SearchIcon).Shrink(0).TextColor(t.Faint).Role(ui.RoleNone)
			kit.Input(c, &p.query, kit.InputOpts{Bare: true, Placeholder: i18n.T("contacts.filter")}).Label(i18n.T("contacts.filter")).FocusRing(false).
				Grow(1).Shrink(1).MinWidth(0).Height(theme.SearchHeight).FontSize(theme.TextControl)
		})
		refresh := kit.TileOpts{Size: theme.TileSize, Radius: theme.ControlRadius, Icon: theme.BarIcon, Disabled: p.syncing}
		kit.TileButton(c, "refresh-cw", i18n.T("contacts.refresh"), refresh).OnClick(p.syncAddressBooks)
	})
}

// auroraList is the contacts by day of their last mail, each a row: the
// avatar, the name over the job and company (or the address), the day, the
// unread dot and what kind of contact it is.
func (p *contactsPage) auroraList(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	rows := p.shown()
	es := p.contactEntries(rows)
	_, cur := findContact(rows, p.a.route.Contact)
	p.cur = -1
	for i, e := range es {
		if e.head == "" && e.row == cur {
			p.cur = i
		}
	}
	p.list.Key = func(i int) any {
		if es[i].head != "" {
			return "h:" + es[i].head
		}
		return rows[es[i].row].Address
	}
	p.list.Header = func(i int) bool { return es[i].head != "" }
	p.list.Selected = &p.cur
	l := kit.List(c, p.list, len(es), func(i int) {
		if es[i].head != "" {
			cap := kit.Text(c, es[i].head, theme.TextCaption).FontWeight(500).TextColor(t.Faint).
				Padding(th.Space(3), th.Space(2), th.Space(1), th.Space(3))
			if first, _ := p.list.Visible(); i < first { // blurred only while pinned over rows (mail_list.go)
				cap.Material(kit.Clear())
			}
			return
		}
		p.auroraRow(c, rows[es[i].row])
	}).Grow(1).Gap(theme.Stroke)
	l.Children(func() {
		if len(rows) == 0 && !p.read.loading {
			icon, msg := "contacts", i18n.T("contacts.empty")
			if p.query != "" {
				icon, msg = "search", i18n.T("contacts.no_match")
			}
			ui.Column(c).Absolute().Left(0).Top(0).Right(0).AlignItems(ui.Center).Children(func() { kit.Empty(c, kit.EmptyOpts{Icon: icon, Title: msg}) })
		}
	})
	if l.Changed() && p.cur >= 0 && p.cur < len(es) && es[p.cur].head == "" {
		p.choose(rows[es[p.cur].row].Address)
	}
}

func (p *contactsPage) auroraRow(c *ui.Context, ct core.Contact) ui.Element {
	t, th := theme.Of(c), c.Theme()
	name := cmp.Or(ct.Name, ct.Address)
	second := cmp.Or(ct.Subtitle, ct.Address)
	return ui.Row(c).Gap(th.Space(3)).AlignItems(ui.Center).Padding(th.Space(2.5), th.Space(3)).Children(func() {
		kit.AvatarImage(c, name, p.avatar(ct))
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(th.Space(0.5)).Children(func() {
			ui.Text(c, name).FontWeight(theme.Semibold).SingleLine().Shrink(1)
			kit.Text(c, second, theme.TextCaption).TextColor(t.Muted).SingleLine().Shrink(1)
		})
		ui.Column(c).Shrink(0).AlignItems(ui.End).Gap(th.Space(1)).Children(func() {
			if !ct.Last.IsZero() {
				kit.Text(c, listTime(p.a.clock.Now(), ct.Last), theme.TextDate).TextColor(t.Faint).SingleLine()
			}
			switch {
			case contactAllBlocked(p.a, ct):
				kit.BadgeWith(c, i18n.T("reader.blocked_badge"), kit.BadgeOpts{Muted: true})
			case ct.Unread > 0:
				kit.Dot(c, theme.RowDotSize, t.Unread).Label(i18n.Tf("mail.row.unread", ct.Unread))
			case ct.ListMessage != 0:
				kit.BadgeWith(c, i18n.T("contacts.subscription"), kit.BadgeOpts{Muted: true})
			case ct.FromAddressBook:
				kit.BadgeWith(c, i18n.T("contacts.cat.addressbook"), kit.BadgeOpts{Muted: true})
			}
		})
	})
}

// card is the chosen contact: who (the photo, the name, the job and company,
// the address), Write and the other actions, what you two add up to, a hint
// when their mail waits, then the mail between you.
func (p *contactsPage) card(c *ui.Context) {
	a := p.a
	t, th := theme.Of(c), c.Theme()
	ct, ok := p.current()
	if !ok {
		if !p.read.loading {
			ui.Column(c).Grow(1).Center().Children(func() {
				ui.Icon(c, icons.Bird).Size(theme.Watermark, theme.Watermark).TextColor(t.Border)
			})
		}
		return
	}
	addrs, name, ready := contactAddrs(ct), cmp.Or(ct.Name, ct.Address), p.ready(ct)
	mail, d := p.mail, p.detail
	if !ready {
		mail, d = nil, core.ContactDetail{}
	}
	blocked := contactAllBlocked(a, ct)
	ui.Column(c).FillWidth().Shrink(0).Gap(th.Space(5)).Padding(th.Space(2), th.Space(2), th.Space(4), th.Space(2)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(th.Space(4)).Children(func() {
			p.bigAvatar(c, ct, name)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(th.Space(1)).Children(func() {
				ui.Text(c, name).FontSize(theme.TextTitle).FontWeight(theme.Semibold).LetterSpacing(theme.TitleTracking).SingleLine().Shrink(1)
				if ct.Subtitle != "" {
					kit.Text(c, ct.Subtitle, t.Text.Sm).TextColor(t.Foreground.Alpha(0.8)).SingleLine().Shrink(1)
				}
				p.addressLine(c, addrs)
			})
			ui.Row(c).Shrink(0).Gap(th.Space(2)).AlignItems(ui.Center).Children(func() {
				if ct.ListMessage != 0 && !ct.FromAddressBook { // a newsletter: leaving it is what you do
					kit.Button(c, i18n.T("reader.unsubscribe"), kit.ButtonOpts{Icon: "mail-forbid"}).OnClick(func() { p.unsubscribe(ct) })
				} else {
					write := kit.Button(c, i18n.T("palette.action.compose"), kit.ButtonOpts{Icon: "square-pen", Disabled: len(addrs) == 0})
					if len(addrs) <= 1 {
						write.OnClick(func() { a.composeTo(ct.Address) })
					} else {
						write.Menu(func(m *ui.Menu) {
							for _, ea := range addrs {
								if m.Item(ea.Address).Chosen() {
									a.composeTo(ea.Address)
								}
							}
						})
					}
				}
				tile := kit.TileOpts{Size: theme.TileSize, Radius: theme.ControlRadius, Icon: theme.BarIcon, Field: true}
				kit.TileButton(c, "copy", i18n.T("contacts.copy_address"), tile).OnClick(func() {
					c.WriteClipboard(ct.Address)
					a.toast(i18n.T("contacts.address_copied"))
				})
				more := kit.TileButton(c, "ellipsis", i18n.T("reader.more"), tile)
				more.Menu(func(m *ui.Menu) {
					if ct.ListMessage != 0 && ct.FromAddressBook && m.Item(i18n.T("reader.unsubscribe")).Icon(menuIcon("mail-forbid")).Chosen() {
						p.unsubscribe(ct)
					}
					if m.Item(archiveLabel(d, ready)).Icon(menuIcon("archive")).Disabled(d.Archivable == 0).Chosen() {
						p.archive(ct.Address)
					}
					label := i18n.T("reader.block_sender")
					if blocked {
						label = i18n.T("reader.unblock_sender")
					}
					if m.Item(label).Icon(menuIcon("spam")).Disabled(len(addrs) == 0).Chosen() {
						p.blockAll(addrs, !blocked)
					}
				})
			})
		})
		ui.Row(c).Gap(th.Space(7)).Children(func() {
			last := "—"
			if !ct.Last.IsZero() {
				last = listTime(a.clock.Now(), ct.Last)
			}
			for _, f := range []struct{ value, label string }{
				{strconv.Itoa(ct.Received), i18n.T("contacts.stat.received")},
				{strconv.Itoa(ct.Sent), i18n.T("contacts.stat.sent")},
				{strconv.Itoa(ct.Unread), i18n.T("mail.filter.unread")},
				{last, i18n.T("contacts.stat.last")},
			} {
				ui.Column(c).Gap(th.Space(0.5)).Children(func() {
					kit.Text(c, f.value, t.Text.Xl).FontWeight(theme.Semibold).SingleLine()
					kit.Text(c, f.label, theme.TextCaption).TextColor(t.Muted).SingleLine()
				})
			}
		})
		// The hint: their unread mail, and the older mail of theirs still in the
		// inbox, with the archive that clears it (undone from its toast).
		if ready && (ct.Unread > 0 || d.Archivable > 0) {
			hint := kit.Block(c, ui.Row(c), kit.ToneInfo).FillWidth().AlignItems(ui.Center).Gap(th.Space(3)).Padding(th.Space(3), th.Space(3.5))
			hint.Children(func() {
				ui.Icon(c, icons.Get("sparkles")).Size(theme.IconSm, theme.IconSm).TextColor(t.Accent).Shrink(0).Role(ui.RoleNone)
				var parts []string
				if ct.Unread > 0 {
					parts = append(parts, i18n.Tf("contacts.hint.unread", ct.Unread))
				}
				if d.Archivable > 0 {
					parts = append(parts, i18n.Tf("contacts.hint.inbox", d.Archivable))
				}
				text := parts[0]
				if len(parts) > 1 {
					text += " " + parts[1]
				}
				kit.Text(c, text, t.Text.Sm).Grow(1).Shrink(1)
				if d.Archivable > 0 {
					kit.Button(c, archiveLabel(d, ready), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSm}).TextColor(t.Accent).Shrink(0).
						OnClick(func() { p.archive(ct.Address) })
				}
			})
		}
		if len(mail) > 0 {
			kit.Text(c, i18n.T("contacts.mail_together"), theme.TextGroup).FontWeight(theme.Semibold).LetterSpacing(theme.GroupTracking).TextColor(t.Faint)
		}
	})
	p.mailList.Key = func(i int) any { return mail[i].ID }
	kit.List(c, p.mailList, len(mail), func(i int) { p.mailRow(c, ct, mail[i]) }).Grow(1).Gap(th.Space(2))
	if _, last := p.mailList.Visible(); ready && last >= len(mail)-5 {
		p.loadMore()
	}
}
