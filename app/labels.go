package app

import (
	"context"
	"slices"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// listChips is how many label dots a list row shows.
const listChips = 3

// label is the label of an id, as the last load read it.
func (a *App) label(id int64) (core.Label, bool) {
	for _, l := range a.labels {
		if l.ID == id {
			return l, true
		}
	}
	return core.Label{}, false
}

// labelChip draws an applied label; menu and onRemove may be nil.
func (a *App) labelChip(c *ui.Context, al core.AppliedLabel, menu func(*ui.Menu), onRemove func()) {
	l, ok := a.label(al.LabelID)
	if !ok {
		return
	}
	tip := i18n.T("label.tip.manual")
	if al.Auto {
		tip = i18n.T("label.tip.auto")
	}
	o := kit.LabelChipOpts{Text: l.Name, Icon: l.Icon, Display: a.settings.LabelDisplay, Tip: tip, Color: theme.Of(c).Label(l.Color), Auto: al.Auto, Menu: menu}
	if onRemove != nil {
		o.OnRemove, o.RemoveLabel = onRemove, i18n.Tf("reader.labels.remove", l.Name)
	}
	kit.LabelChip(c, o)
}

// rowLabels is a list row's labels, quiet: a small dot in each label's colour
// (the first listChips), its name for assistive technology. The open mail
// shows them in full.
func (a *App) rowLabels(c *ui.Context, ls []core.AppliedLabel) {
	if len(ls) == 0 {
		return
	}
	t, th := theme.Of(c), c.Theme()
	ui.Row(c).Gap(th.Space(1)).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, al := range ls[:min(len(ls), listChips)] {
			if l, ok := a.label(al.LabelID); ok {
				kit.Dot(c, theme.LabelDot, t.Label(l.Color).Dot).Label(l.Name)
			}
		}
	})
}

// withLabels fills the items' labels: a thread's from any of its messages.
func withLabels(ctx context.Context, svc Service, items []mailItem) error {
	var threads, msgs []int64
	for _, it := range items {
		if it.Thread {
			threads = append(threads, it.ID)
		} else {
			msgs = append(msgs, it.ID)
		}
	}
	byThread, err := svc.ThreadLabels(ctx, threads)
	if err != nil {
		return err
	}
	byMsg, err := svc.MessageLabels(ctx, msgs)
	if err != nil {
		return err
	}
	for i, it := range items {
		if it.Thread {
			items[i].Labels = byThread[it.ID]
		} else {
			items[i].Labels = byMsg[it.ID]
		}
	}
	return nil
}

// appliedLabel is the label of an id among ls.
func appliedLabel(ls []core.AppliedLabel, id int64) (core.AppliedLabel, bool) {
	i := slices.IndexFunc(ls, func(l core.AppliedLabel) bool { return l.LabelID == id })
	if i < 0 {
		return core.AppliedLabel{}, false
	}
	return ls[i], true
}

// labelItems are the labels as a menu's items, in their colors: state says
// whether each is on, and whether a model put it on; toggle switches it.
func labelItems(m *ui.Menu, t theme.Tokens, labels []core.Label, state func(id int64) (on, auto bool), toggle func(id int64, on bool)) {
	for _, l := range labels {
		on, auto := state(l.ID)
		name := l.Name
		if on && auto {
			name += " · " + i18n.T("reader.labels.auto")
		}
		if m.Item(name).Icon(labelMenuIcon(t, l)).Checked(on).Chosen() {
			toggle(l.ID, !on)
		}
	}
}

// labelSubmenu is labelItems as a menu's submenu; none without labels.
func labelSubmenu(m *ui.Menu, t theme.Tokens, labels []core.Label, state func(id int64) (on, auto bool), toggle func(id int64, on bool)) {
	if len(labels) == 0 {
		return
	}
	m.Submenu(i18n.T("mail.menu.labels"), func(sm *ui.Menu) { labelItems(sm, t, labels, state, toggle) }).Icon(menuIcon("tag"))
}

// labelsMenuNew opens Settings › Labels with a new label's dialog.
func (p *mailPage) labelsMenuNew() {
	p.a.navigate(Route{Page: PageSettings, Settings: "labels"})
	p.a.pages[PageSettings].(*settingsPage).labels.open(core.Label{Color: "gray", Icon: "folder-3"})
}

// goneLabel reports a route to the view of a label that no longer exists.
func (a *App) goneLabel(r Route) bool {
	if r.Page != PageMail || r.View.LabelID == 0 || !a.loaded {
		return false
	}
	_, ok := a.label(r.View.LabelID)
	return !ok
}

// AccountLabels returns the labels for an account, with count and unread for that account.
func (a *App) AccountLabels(accID int64) []core.Label {
	if a.accountLabels != nil {
		return a.accountLabels[accID]
	}
	return nil
}

// labelIcon is the icon name of a label's icon, the tag for one we do not draw.
func labelIcon(icon string) string {
	if slices.Contains(core.LabelIcons, icon) {
		return "label-" + icon
	}
	return "tag"
}
